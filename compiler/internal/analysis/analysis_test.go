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

// KeepsPos (Etappe 33): Laufzeitroutinen, die nur Laufzeitroutinen und
// ruhige Importe aufrufen, lassen die Stelle unverändert, auch transitiv
// und rekursiv; indirekte Aufrufe, Importe außerhalb der System-Unit und
// Einträge der Funktionstabelle für Importe nicht.
func TestKeepsPos(t *testing.T) {
	mk := func(name string, rtl bool) *ir.Func {
		f := &ir.Func{Name: name, RTL: rtl}
		f.Entry = f.NewBlock()
		f.Entry.Term = ir.Return{}
		return f
	}
	call := func(from *ir.Func, in ir.Instr) { from.Entry.Instrs = append(from.Entry.Instrs, in) }
	leaf, quiet, loud, indirect, viaLoud, viaLeaf, rec, user, stub :=
		mk("leaf", true), mk("quiet", true), mk("loud", true), mk("indirect", true),
		mk("viaLoud", true), mk("viaLeaf", true), mk("rec", true), mk("user", false), mk("stub", true)
	call(quiet, ir.HostCall{Fn: &ir.Host{Name: "fd_write", Quiet: true}})
	call(loud, ir.HostCall{Fn: &ir.Host{Name: "DispatchMessageW"}})
	call(indirect, ir.CallIndirect{Index: ir.IntConst{V: 1}})
	call(viaLoud, ir.Call{Fn: loud})
	call(viaLeaf, ir.Call{Fn: leaf})
	call(viaLeaf, ir.Call{Fn: quiet})
	call(rec, ir.Call{Fn: rec})
	call(rec, ir.Call{Fn: leaf})
	stub.Host = &ir.Host{Name: "GetTickCount", Quiet: true}
	m := &ir.Module{Funcs: []*ir.Func{leaf, quiet, loud, indirect, viaLoud, viaLeaf, rec, user, stub}}
	keeps := KeepsPos(m)
	want := map[*ir.Func]bool{leaf: true, quiet: true, loud: false, indirect: false, viaLoud: false,
		viaLeaf: true, rec: true, user: false, stub: false}
	for f, w := range want {
		if got := keeps(f); got != w {
			t.Errorf("KeepsPos(%s) = %v, want %v", f.Name, got, w)
		}
	}
}
