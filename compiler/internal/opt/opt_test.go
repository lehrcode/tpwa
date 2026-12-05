package opt

import (
	"testing"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// newFunc legt eine Funktion mit einem Entry-Block an.
func newFunc(name string) *ir.Func {
	f := &ir.Func{Name: name}
	f.Entry = f.NewBlock()
	return f
}

func newVar(f *ir.Func, name string, vt ir.ValType) *ir.Var {
	v := &ir.Var{Name: name, Scalar: true, VT: vt, Mem: ir.MemI32}
	return f.NewVar(v)
}

func set(b *ir.Block, v *ir.Var, val ir.Expr) {
	b.Instrs = append(b.Instrs, ir.Set{Var: v, Val: val})
}

func setVal(t *testing.T, f *ir.Func, i int) ir.Expr {
	t.Helper()
	s, ok := f.Entry.Instrs[i].(ir.Set)
	if !ok {
		t.Fatalf("instr %d ist kein Set: %v", i, f.Entry.Instrs[i])
	}
	return s.Val
}

// TestFoldConstPropagation pr\u00fcft Faltung und Ausbreitung \u00fcber Set-Ketten.
func TestFoldConstPropagation(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	b := newVar(f, "b", ir.I32)
	c := newVar(f, "c", ir.I32)
	e := f.Entry
	set(e, a, ir.IntConst{V: 2})
	set(e, b, ir.IntConst{V: 3})
	set(e, c, ir.Bin{Op: ir.AddI, X: ir.Get{Var: a}, Y: ir.Get{Var: b}})
	set(e, a, ir.Bin{Op: ir.MulI, X: ir.Get{Var: c}, Y: ir.IntConst{V: 4}})
	res := newVar(f, "res", ir.I32)
	set(e, res, ir.Bin{Op: ir.AddI, X: ir.Get{Var: a}, Y: ir.Get{Var: c}})
	f.Result = res
	e.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	// Nach vollstaendiger Propagation und DCE bleibt nur res := 25.
	if len(f.Entry.Instrs) != 1 {
		t.Fatalf("Instrs = %v", f.Entry.Instrs)
	}
	if got, w := setVal(t, f, 0), ir.Expr(ir.IntConst{V: 25}); got != w {
		t.Errorf("got %s, want %s", got, w)
	}
}

// TestFoldBranch pr\u00fcft, dass eine Verzweigung mit konstanter Bedingung zum Jump wird.
func TestFoldBranch(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	thenB := f.NewBlock()
	elseB := f.NewBlock()
	set(f.Entry, a, ir.IntConst{V: 1})
	f.Entry.Term = ir.Branch{
		Cond: ir.Bin{Op: ir.LtI, X: ir.Get{Var: a}, Y: ir.IntConst{V: 2}},
		Then: thenB, Else: elseB,
	}
	thenB.Term = ir.Return{}
	elseB.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	j, ok := f.Entry.Term.(ir.Jump)
	if !ok || j.To != thenB {
		t.Fatalf("Term = %v, want jump to then", f.Entry.Term)
	}
}

// TestNoFoldDivZero: Division durch 0 darf nicht gefaltet werden (Trap in WASM).
func TestNoFoldDivZero(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	set(f.Entry, a, ir.Bin{Op: ir.DivI, X: ir.IntConst{V: 1}, Y: ir.IntConst{V: 0}})
	f.Result = a
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	if _, ok := setVal(t, f, 0).(ir.Bin); !ok {
		t.Fatalf("Div durch 0 wurde gefaltet: %s", f.Entry.Instrs[0])
	}
}

// TestNoFoldMinIntDivMinus1: MinInt/-1 trapt in WASM und darf nicht gefaltet werden.
func TestNoFoldMinIntDivMinus1(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	set(f.Entry, a, ir.Bin{Op: ir.DivI, X: ir.IntConst{V: -2147483648}, Y: ir.IntConst{V: -1}})
	f.Result = a
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	if _, ok := setVal(t, f, 0).(ir.Bin); !ok {
		t.Fatalf("MinInt/-1 wurde gefaltet: %s", f.Entry.Instrs[0])
	}
}

// TestFoldShifts: Shift-Zähler werden modulo Wortbreite genommen (WASM-Semantik).
func TestFoldShifts(t *testing.T) {
	one := ir.Expr(ir.IntConst{V: 1})
	if got, ok := foldBin(ir.ShlI, one, ir.IntConst{V: 33}); !ok || got != (ir.IntConst{V: 2}) {
		t.Errorf("1 shl 33: got %v (%v), want 2", got, ok)
	}
	m1 := ir.Expr(ir.IntConst{V: -1})
	if got, ok := foldBin(ir.ShrI, m1, ir.IntConst{V: 28}); !ok || got != (ir.IntConst{V: 15}) {
		t.Errorf("-1 shr 28: got %v (%v), want 15", got, ok)
	}
}

// TestFoldComparisons: Vergleiche liefern i32-Konstanten, auch bei i64/f64.
func TestFoldComparisons(t *testing.T) {
	one := ir.Expr(ir.IntConst{V: 1})
	if got, ok := foldBin(ir.LtL, ir.Int64Const{V: -5}, ir.Int64Const{V: 3}); !ok || got != one {
		t.Errorf("llt: got %v (%v), want 1", got, ok)
	}
	if got, ok := foldBin(ir.GeF, ir.FloatConst{V: 2.5}, ir.FloatConst{V: 2.5}); !ok || got != one {
		t.Errorf("fge: got %v (%v), want 1", got, ok)
	}
	if got, ok := foldBin(ir.EqI, ir.IntConst{V: 7}, ir.IntConst{V: 7}); !ok || got != one {
		t.Errorf("eq: got %v (%v), want 1", got, ok)
	}
}

// TestLoopNotConstant: In einer Schleife darf die Z\u00e4hlvariable nicht als
// Konstante propagiert werden (der Pass muss terminieren und Get nicht ersetzen).
func TestLoopNotConstant(t *testing.T) {
	f := newFunc("f")
	i := newVar(f, "i", ir.I32)
	loop := f.NewBlock()
	done := f.NewBlock()
	set(f.Entry, i, ir.IntConst{V: 0})
	f.Entry.Term = ir.Jump{To: loop}
	set(loop, i, ir.Bin{Op: ir.AddI, X: ir.Get{Var: i}, Y: ir.IntConst{V: 1}})
	loop.Term = ir.Branch{
		Cond: ir.Bin{Op: ir.LtI, X: ir.Get{Var: i}, Y: ir.IntConst{V: 10}},
		Then: loop, Else: done,
	}
	done.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}}) // terminiert

	setInstr := loop.Instrs[0].(ir.Set)
	if _, ok := setInstr.Val.(ir.Bin); !ok {
		t.Fatalf("i := i+1 wurde zu %s gefaltet", setInstr.Val)
	}
	if _, ok := loop.Term.(ir.Branch); !ok {
		t.Fatalf("Branch wurde gefaltet: %v", loop.Term)
	}
}

// TestUnaryOps: einstellige Operatoren (Ext8, FToInt im Bereich, SqrtF).
func TestUnaryOps(t *testing.T) {
	if got, ok := foldUn(ir.Ext8, ir.IntConst{V: 0x1FF}); !ok || got != (ir.IntConst{V: -1}) {
		t.Errorf("ext8: got %v (%v), want -1", got, ok)
	}
	if got, ok := foldUn(ir.FToInt, ir.FloatConst{V: -3.7}); !ok || got != (ir.IntConst{V: -3}) {
		t.Errorf("ftoi: got %v (%v), want -3", got, ok)
	}
	if got, ok := foldUn(ir.SqrtF, ir.FloatConst{V: 16}); !ok || got != (ir.FloatConst{V: 4}) {
		t.Errorf("sqrt: got %v (%v), want 4", got, ok)
	}
}

// TestFToIntOutOfRange: FToInt au\u00dferhalb des i32-Bereichs trapt in WASM.
func TestFToIntOutOfRange(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	set(f.Entry, a, ir.Un{Op: ir.FToInt, X: ir.FloatConst{V: 1e30}})
	f.Result = a
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	if _, ok := setVal(t, f, 0).(ir.Un); !ok {
		t.Fatalf("FToInt au\u00dferhalb des Bereichs wurde gefaltet: %s", f.Entry.Instrs[0])
	}
}

// TestNotTrackable: Variablen mit Adresszugriff d\u00fcrfen nicht propagiert werden.
func TestNotTrackable(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	a.Addressed = true
	b := newVar(f, "b", ir.I32)
	set(f.Entry, a, ir.IntConst{V: 5})
	set(f.Entry, b, ir.Get{Var: a})
	f.Result = b
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	w := ir.Get{Var: a}
	if got := setVal(t, f, 1); got != w {
		t.Fatalf("Addressed-Variable wurde propagiert: %s, want %s", got, w)
	}
}

// TestStrengthReduce: x*8 -> shl, x div 1 -> x, x mod 1 -> 0, x+0 -> x.
func TestStrengthReduce(t *testing.T) {
	x := ir.Expr(ir.Get{Var: &ir.Var{Name: "x"}})
	shl := ir.Bin{Op: ir.ShlI, X: x, Y: ir.IntConst{V: 3}}
	if got, ok := foldBin(ir.MulI, x, ir.IntConst{V: 8}); !ok || got != shl {
		t.Errorf("x*8: got %v (%v), want %s", got, ok, shl)
	}
	if got, ok := foldBin(ir.DivI, x, ir.IntConst{V: 1}); !ok || got != x {
		t.Errorf("x div 1: got %v (%v), want x", got, ok)
	}
	zero := ir.Expr(ir.IntConst{V: 0})
	if got, ok := foldBin(ir.RemI, x, ir.IntConst{V: 1}); !ok || got != zero {
		t.Errorf("x rem 1: got %v (%v), want 0", got, ok)
	}
	if got, ok := foldBin(ir.AddI, x, ir.IntConst{V: 0}); !ok || got != x {
		t.Errorf("x+0: got %v (%v), want x", got, ok)
	}
	// 5*4 bleibt Konstantenfaltung (nicht shl)
	if got, ok := foldBin(ir.MulI, ir.IntConst{V: 5}, ir.IntConst{V: 4}); !ok || got != (ir.IntConst{V: 20}) {
		t.Errorf("5*4: got %v (%v), want 20", got, ok)
	}
}

// TestDCE: Set auf eine nie gelesene Variable wird entfernt (auch Ketten).
func TestDCE(t *testing.T) {
	f := newFunc("f")
	dead := newVar(f, "dead", ir.I32)
	t1 := newVar(f, "t1", ir.I32)
	used := newVar(f, "used", ir.I32)
	set(f.Entry, dead, ir.IntConst{V: 1})
	set(f.Entry, t1, ir.Bin{Op: ir.AddI, X: ir.Get{Var: dead}, Y: ir.IntConst{V: 2}})
	set(f.Entry, used, ir.IntConst{V: 42})
	f.Result = used
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	if len(f.Entry.Instrs) != 1 || f.Entry.Instrs[0].(ir.Set).Var != used {
		t.Fatalf("DCE: Instrs = %v", f.Entry.Instrs)
	}
}

// TestPruneBlocks: Nach der Branch-Faltung nicht erreichbare Blöcke fallen weg.
func TestPruneBlocks(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	thenB := f.NewBlock()
	deadB := f.NewBlock()
	set(f.Entry, a, ir.IntConst{V: 5})
	f.Entry.Term = ir.Branch{Cond: ir.IntConst{V: 1}, Then: thenB, Else: deadB}
	thenB.Term = ir.Return{}
	deadB.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	if len(f.Blocks) != 2 || f.Blocks[0] != f.Entry || f.Blocks[1] != thenB {
		t.Fatalf("pruneBlocks: Blocks = %v", f.Blocks)
	}
}

// TestCSE: gleicher Ausdruck zweimal -> zweite Zuweisung liest die erste Variable.
func TestCSE(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	b := newVar(f, "b", ir.I32)
	s1 := newVar(f, "s1", ir.I32)
	s2 := newVar(f, "s2", ir.I32)
	res := newVar(f, "res", ir.I32)
	set(f.Entry, s1, ir.Bin{Op: ir.AddI, X: ir.Get{Var: a}, Y: ir.Get{Var: b}})
	set(f.Entry, s2, ir.Bin{Op: ir.AddI, X: ir.Get{Var: a}, Y: ir.Get{Var: b}})
	set(f.Entry, res, ir.Bin{Op: ir.MulI, X: ir.Get{Var: s1}, Y: ir.Get{Var: s2}})
	f.Result = res
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	getS1 := ir.Get{Var: s1}
	if got := setVal(t, f, 1); got != getS1 {
		t.Errorf("s2: got %s, want %s", got, getS1)
	}
}

// TestCSEInvalidatedBySet: nach a := ... darf a+b nicht mehr aus s1 kommen.
func TestCSEInvalidatedBySet(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	b := newVar(f, "b", ir.I32)
	s1 := newVar(f, "s1", ir.I32)
	s2 := newVar(f, "s2", ir.I32)
	res := newVar(f, "res", ir.I32)
	set(f.Entry, s1, ir.Bin{Op: ir.AddI, X: ir.Get{Var: a}, Y: ir.Get{Var: b}})
	set(f.Entry, a, ir.IntConst{V: 1})
	set(f.Entry, s2, ir.Bin{Op: ir.AddI, X: ir.Get{Var: a}, Y: ir.Get{Var: b}})
	set(f.Entry, res, ir.Bin{Op: ir.AddI, X: ir.Get{Var: s1}, Y: ir.Get{Var: s2}})
	f.Result = res
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	if got := setVal(t, f, 2); got == (ir.Get{Var: s1}) {
		t.Errorf("s2 wurde trotz neuem a aus s1 übernommen: %s", got)
	}
}

// TestCSEInvalidatedByStore: nach einem Store darf ein Load nicht übernommen werden.
func TestCSEInvalidatedByStore(t *testing.T) {
	f := newFunc("f")
	p := newVar(f, "p", ir.I32)
	p.Addressed = true
	t1 := newVar(f, "t1", ir.I32)
	t2 := newVar(f, "t2", ir.I32)
	res := newVar(f, "res", ir.I32)
	l := ir.Load{Addr: ir.Addr{Var: p}, Mem: ir.MemI32}
	set(f.Entry, t1, l)
	f.Entry.Instrs = append(f.Entry.Instrs, ir.Store{Addr: ir.Addr{Var: p}, Mem: ir.MemI32, Val: ir.IntConst{V: 9}})
	set(f.Entry, t2, l)
	set(f.Entry, res, ir.Bin{Op: ir.AddI, X: ir.Get{Var: t1}, Y: ir.Get{Var: t2}})
	f.Result = res
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	got := f.Entry.Instrs[2].(ir.Set).Val
	if _, ok := got.(ir.Load); !ok {
		t.Errorf("t2 nach Store: got %s, want Load (nicht Get t1)", got)
	}
}

// TestCSESelfAssign: N := N+1 darf nicht zu N := N werden (Regression:
// Eintrag nach Invalidation registriert, Schlüssel kollidiert mit neuem N).
func TestCSESelfAssign(t *testing.T) {
	f := newFunc("f")
	n := newVar(f, "n", ir.I32)
	res := newVar(f, "res", ir.I32)
	set(f.Entry, n, ir.Bin{Op: ir.AddI, X: ir.Get{Var: n}, Y: ir.IntConst{V: 1}})
	set(f.Entry, n, ir.Bin{Op: ir.AddI, X: ir.Get{Var: n}, Y: ir.IntConst{V: 1}})
	set(f.Entry, res, ir.Get{Var: n})
	f.Result = res
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	add := ir.Bin{Op: ir.AddI, X: ir.Get{Var: n}, Y: ir.IntConst{V: 1}}
	if got := setVal(t, f, 1); got != add {
		t.Errorf("zweites n := n+1: got %s, want %s", got, add)
	}
}
