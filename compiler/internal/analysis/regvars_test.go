package analysis

import (
	"slices"
	"testing"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// regTest baut Routinen mit einer Schleife: Entry → Kopf ⇄ Rumpf, Kopf →
// Ende. Zugriffe vor der Schleife landen in Entry, in der Schleife im Rumpf.
type regTest struct {
	fn                *ir.Func
	entry, head, body *ir.Block
}

func newRegTest(name string) *regTest {
	f := &ir.Func{Name: name}
	t := &regTest{fn: f}
	t.entry = f.NewBlock()
	f.Entry = t.entry
	t.head = f.NewBlock()
	t.body = f.NewBlock()
	exit := f.NewBlock()
	t.entry.Term = ir.Jump{To: t.head}
	t.head.Term = ir.Branch{Cond: ir.IntConst{V: 1}, Then: t.body, Else: exit}
	t.body.Term = ir.Jump{To: t.head}
	exit.Term = ir.Return{}
	return t
}

// local legt eine skalare 32-Bit-Variable im Frame von fn an.
func (t *regTest) local(name string) *ir.Var {
	v := &ir.Var{Name: name, Scalar: true, VT: ir.I32, Mem: ir.MemI32, Storage: ir.Frame, Param: -1, Owner: t.fn}
	t.fn.Vars = append(t.fn.Vars, v)
	return v
}

// sink nimmt gelesene Werte auf; sie ist nie Kandidat (in keiner Liste).
var sink = &ir.Var{Name: "sink", Scalar: true, VT: ir.I32, Mem: ir.MemI32, Storage: ir.Global, Param: -1}

// use liest v n-mal in b (n Zugriffe).
func use(b *ir.Block, v *ir.Var, n int) {
	for range n {
		b.Instrs = append(b.Instrs, ir.Set{Var: sink, Val: ir.Get{Var: v}})
	}
}

func names(vs []*ir.Var) []string {
	var out []string
	for _, v := range vs {
		out = append(out, v.Name)
	}
	return out
}

// RegCandidates (Etappe 34): Ausschlussgründe, Gewicht mit Schleifentiefe,
// Gleichstand nach Deklaration, Mindestzahl der Zugriffe, Grenze maxInt.
func TestRegCandidates(t *testing.T) {
	rt := newRegTest("p")
	inner := &ir.Func{Name: "inner"}
	inner.Entry = inner.NewBlock()
	inner.Entry.Term = ir.Return{}

	loop := rt.local("loop")   // 1 Zugriff in der Schleife: Gewicht 8
	often := rt.local("often") // 9 Zugriffe außerhalb: Gewicht 9
	few := rt.local("few")     // 3 Zugriffe außerhalb: zu wenige
	tieA := rt.local("tieA")   // Gleichstand mit tieB (je 8)
	tieB := rt.local("tieB")   //
	addr := rt.local("addr")   // Adresse genommen
	addressed := rt.local("addressed")
	addressed.Addressed = true
	nested := rt.local("nested") // eine verschachtelte Routine greift zu
	byte8 := rt.local("byte8")   // Byte: falscher Speichertyp
	byte8.Mem = ir.MemU8
	agg := rt.local("agg") // Aggregat
	agg.Scalar = false
	ind := rt.local("ind") // var-Parameter
	ind.Storage = ir.Indirect
	excl := rt.local("excl") // vom Codegenerator ausgeschlossen
	sl := rt.local("sl")     // Static Link
	rt.fn.StaticLink = sl
	param := rt.local("param") // Werteparameter: 5 Zugriffe reichen nicht
	param.Param = 0
	param6 := rt.local("param6") // 6 reichen
	param6.Param = 1
	dbl := rt.local("dbl") // Double in der Schleife
	dbl.VT, dbl.Mem = ir.F64, ir.MemF64

	use(rt.body, loop, 1)
	use(rt.entry, often, 9)
	use(rt.entry, few, 3)
	use(rt.body, tieB, 1)
	use(rt.body, tieA, 1)
	for _, v := range []*ir.Var{addr, addressed, nested, byte8, agg, ind, excl, sl, dbl} {
		use(rt.body, v, 1)
	}
	rt.body.Instrs = append(rt.body.Instrs, ir.Set{Var: sink, Val: ir.Addr{Var: addr}})
	use(rt.entry, param, 5)
	use(rt.entry, param6, 6)
	use(inner.Entry, nested, 1)

	main := &ir.Func{Name: "main"}
	main.Entry = main.NewBlock()
	main.Entry.Term = ir.Return{}
	m := &ir.Module{Funcs: []*ir.Func{main, rt.fn, inner}, Main: main}
	exclude := func(v *ir.Var) bool { return v == excl }

	ints, floats := RegCandidates(m, rt.fn, exclude, 10, 10)
	want := []string{"often", "loop", "tieA", "tieB", "param6"}
	if got := names(ints); !slices.Equal(got, want) {
		t.Errorf("ints = %v, want %v", got, want)
	}
	if got := names(floats); !slices.Equal(got, []string{"dbl"}) {
		t.Errorf("floats = %v, want [dbl]", got)
	}
	ints, floats = RegCandidates(m, rt.fn, exclude, 2, 0)
	if got := names(ints); !slices.Equal(got, []string{"often", "loop"}) || len(floats) != 0 {
		t.Errorf("maxInt 2, maxFloat 0: %v %v, want [often loop] []", got, names(floats))
	}
}

// Globale Variablen (Etappe 34): nur im Hauptprogramm und nur, wenn keine
// andere Routine zugreift (auch keine Exit-Prozedur); geschachtelte
// Schleifen zählen 8 je Tiefe.
func TestRegCandidatesGlobals(t *testing.T) {
	rt := newRegTest("main")
	// zweite Schleife im Rumpf der ersten: Tiefe 2
	innerHead, innerBody := rt.fn.NewBlock(), rt.fn.NewBlock()
	rt.body.Term = ir.Jump{To: innerHead}
	innerHead.Term = ir.Branch{Cond: ir.IntConst{V: 1}, Then: innerBody, Else: rt.head}
	innerBody.Term = ir.Jump{To: innerHead}

	glob := func(name string) *ir.Var {
		return &ir.Var{Name: name, Scalar: true, VT: ir.I32, Mem: ir.MemI32, Storage: ir.Global, Param: -1}
	}
	i, j, seen := glob("i"), glob("j"), glob("seen")
	use(rt.body, i, 2)      // 2 × 8 = 16
	use(innerBody, j, 1)    // 1 × 64 = 64
	use(innerBody, seen, 1) // liest auch die Exit-Prozedur
	exitProc := &ir.Func{Name: "exitproc"}
	exitProc.Entry = exitProc.NewBlock()
	exitProc.Entry.Term = ir.Return{}
	use(exitProc.Entry, seen, 1)

	m := &ir.Module{Funcs: []*ir.Func{rt.fn, exitProc}, Main: rt.fn, Globals: []*ir.Var{i, j, seen}}
	ints, _ := RegCandidates(m, rt.fn, nil, 3, 0)
	if got := names(ints); !slices.Equal(got, []string{"j", "i"}) {
		t.Errorf("Hauptprogramm: %v, want [j i]", got)
	}
	// in einer anderen Routine sind globale Variablen keine Kandidaten
	if ints, _ := RegCandidates(m, exitProc, nil, 3, 0); len(ints) != 0 {
		t.Errorf("Exit-Prozedur: %v, want []", names(ints))
	}
}

// Der Selektor eines Switch zählt als Lesezugriff (Etappe 45).
func TestRegCandidatesSwitch(t *testing.T) {
	rt := newRegTest("p")
	v := rt.local("v")
	rt.body.Term = ir.Switch{Sel: ir.Get{Var: v}, Targets: []*ir.Block{rt.head}, Default: rt.head}
	m := &ir.Module{Funcs: []*ir.Func{rt.fn}}
	ints, _ := RegCandidates(m, rt.fn, nil, 3, 0)
	if got := names(ints); !slices.Equal(got, []string{"v"}) {
		t.Errorf("Kandidaten %v, want [v]", got)
	}
	rt.body.Term = ir.Switch{Sel: ir.Load{Addr: ir.Addr{Var: v}, Mem: ir.MemI32}, Targets: []*ir.Block{rt.head}, Default: rt.head}
	if ints, _ := RegCandidates(m, rt.fn, nil, 3, 0); len(ints) != 0 {
		t.Errorf("Adresse genommen, trotzdem Kandidat: %v", names(ints))
	}
}
