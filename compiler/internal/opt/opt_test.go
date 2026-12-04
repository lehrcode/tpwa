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
	e.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	want := []ir.Expr{
		ir.IntConst{V: 2},
		ir.IntConst{V: 3},
		ir.IntConst{V: 5},
		ir.IntConst{V: 20},
	}
	for i, w := range want {
		if got := setVal(t, f, i); got != w {
			t.Errorf("instr %d: got %s, want %s", i, got, w)
		}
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
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	if _, ok := setVal(t, f, 0).(ir.Bin); !ok {
		t.Fatalf("MinInt/-1 wurde gefaltet: %s", f.Entry.Instrs[0])
	}
}

// TestFoldShifts: Shift-Z\u00e4hler werden modulo Wortbreite genommen (WASM-Semantik).
func TestFoldShifts(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	b := newVar(f, "b", ir.I32)
	set(f.Entry, a, ir.Bin{Op: ir.ShlI, X: ir.IntConst{V: 1}, Y: ir.IntConst{V: 33}})  // 1 << 1
	set(f.Entry, b, ir.Bin{Op: ir.ShrI, X: ir.IntConst{V: -1}, Y: ir.IntConst{V: 28}}) // 0xF
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	want := []ir.Expr{ir.IntConst{V: 2}, ir.IntConst{V: 15}}
	for i, w := range want {
		if got := setVal(t, f, i); got != w {
			t.Errorf("instr %d: got %s, want %s", i, got, w)
		}
	}
}

// TestFoldComparisons: Vergleiche liefern i32-Konstanten, auch bei i64/f64.
func TestFoldComparisons(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	b := newVar(f, "b", ir.I32)
	c := newVar(f, "c", ir.I32)
	set(f.Entry, a, ir.Bin{Op: ir.LtL, X: ir.Int64Const{V: -5}, Y: ir.Int64Const{V: 3}})
	set(f.Entry, b, ir.Bin{Op: ir.GeF, X: ir.FloatConst{V: 2.5}, Y: ir.FloatConst{V: 2.5}})
	set(f.Entry, c, ir.Bin{Op: ir.EqI, X: ir.IntConst{V: 7}, Y: ir.IntConst{V: 7}})
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	w := ir.IntConst{V: 1}
	for i := 0; i < 3; i++ {
		if got := setVal(t, f, i); got != w {
			t.Errorf("instr %d: got %s, want %s", i, got, w)
		}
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
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	b := newVar(f, "b", ir.I32)
	c := newVar(f, "c", ir.F64)
	set(f.Entry, a, ir.Un{Op: ir.Ext8, X: ir.IntConst{V: 0x1FF}})    // -1
	set(f.Entry, b, ir.Un{Op: ir.FToInt, X: ir.FloatConst{V: -3.7}}) // -3
	set(f.Entry, c, ir.Un{Op: ir.SqrtF, X: ir.FloatConst{V: 16}})    // 4
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	want := []ir.Expr{ir.IntConst{V: -1}, ir.IntConst{V: -3}, ir.FloatConst{V: 4}}
	for i, w := range want {
		if got := setVal(t, f, i); got != w {
			t.Errorf("instr %d: got %s, want %s", i, got, w)
		}
	}
}

// TestFToIntOutOfRange: FToInt au\u00dferhalb des i32-Bereichs trapt in WASM.
func TestFToIntOutOfRange(t *testing.T) {
	f := newFunc("f")
	a := newVar(f, "a", ir.I32)
	set(f.Entry, a, ir.Un{Op: ir.FToInt, X: ir.FloatConst{V: 1e30}})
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
	f.Entry.Term = ir.Return{}

	Optimize(&ir.Module{Funcs: []*ir.Func{f}})

	w := ir.Get{Var: a}
	if got := setVal(t, f, 1); got != w {
		t.Fatalf("Addressed-Variable wurde propagiert: %s, want %s", got, w)
	}
}
