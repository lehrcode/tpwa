package analysis

import (
	"testing"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Erreichbarkeit (Etappe 18): Wurzeln sind Hauptprogramm, die Laufzeitroutinen
// des Codegenerators und die Funktionstabelle; Kanten sind direkte Aufrufe.
func TestReachablePrune(t *testing.T) {
	mk := func(name string) *ir.Func {
		f := &ir.Func{Name: name}
		f.Entry = f.NewBlock()
		f.Entry.Term = ir.Return{}
		return f
	}
	main, a, b, tot, tab, exit := mk("main"), mk("a"), mk("b"), mk("tot"), mk("tab"), mk("exit")
	call := func(from, to *ir.Func) { from.Entry.Instrs = append(from.Entry.Instrs, ir.Call{Fn: to}) }
	call(main, a)
	call(a, b)
	call(tot, a) // toter Rumpf ruft a auf, zählt aber nicht
	m := &ir.Module{
		Funcs:     []*ir.Func{main, a, b, tot, tab},
		Main:      main,
		ErrorExit: exit,
		Table:     []*ir.Func{tab},
	}
	reach := Reachable(m)
	for f, want := range map[*ir.Func]bool{main: true, a: true, b: true, tot: false, tab: true, exit: true} {
		if reach[f] != want {
			t.Errorf("Reachable(%s) = %v, want %v", f.Name, reach[f], want)
		}
	}
	Prune(m)
	want := []*ir.Func{main, a, b, tab}
	if len(m.Funcs) != len(want) {
		t.Fatalf("Prune: %d Funktionen, want %d", len(m.Funcs), len(want))
	}
	for i, f := range want {
		if m.Funcs[i] != f {
			t.Errorf("Prune: Funcs[%d] = %s, want %s (Reihenfolge der Deklaration)", i, m.Funcs[i].Name, f.Name)
		}
	}
}
