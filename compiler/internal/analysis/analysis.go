// Package analysis untersucht die IR des ganzen Programms: Erreichbarkeit
// der Funktionen (docs/etappen.md, Etappe 18).
package analysis

import "github.com/lehrcode/tpwa/compiler/internal/ir"

// Reachable bestimmt die von den Wurzeln aus über ir.Call erreichbaren
// Funktionen (docs/etappen.md, Etappe 18). Wurzeln sind das Hauptprogramm,
// die vom Codegenerator selbst aufgerufenen Laufzeitroutinen ErrorExit und
// ErrorTrap (win32) und jede Routine der Funktionstabelle (ihre Adresse wird genommen; indirekte
// Aufrufe brauchen deshalb keine eigene Behandlung). Verschachtelte Routinen
// sind nur über ihre umschließende Routine erreichbar und fallen mit ihr weg;
// steht nur ihre Adresse in der Tabelle (@Innen, Etappe 49), bleibt die
// umschließende Routine mit im Modul, weil sie den Frame festlegt.
func Reachable(m *ir.Module) map[*ir.Func]bool {
	seen := map[*ir.Func]bool{}
	var work []*ir.Func
	add := func(f *ir.Func) {
		if f != nil && !seen[f] {
			seen[f] = true
			work = append(work, f)
		}
	}
	add(m.Main)
	add(m.ErrorExit)
	add(m.ErrorTrap)
	for _, f := range m.Table {
		add(f)
	}
	for len(work) > 0 {
		f := work[len(work)-1]
		work = work[:len(work)-1]
		add(f.Parent)
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if c, ok := in.(ir.Call); ok {
					add(c.Fn)
				}
			}
		}
	}
	return seen
}

// Prune kürzt Module.Funcs auf die erreichbaren Funktionen; die Reihenfolge
// der Deklaration bleibt. Nicht erreichbare Routinen landen nicht im Modul
// (docs/etappen.md, Etappe 18). Die Typprüfung ist davon nicht betroffen: Sie lief
// vor dem Lowering und meldet Fehler auch in ungenutzten Routinen.
func Prune(m *ir.Module) {
	reach := Reachable(m)
	out := make([]*ir.Func, 0, len(m.Funcs))
	for _, f := range m.Funcs {
		if reach[f] {
			out = append(out, f)
		}
	}
	m.Funcs = out
}

// KeepsPos bestimmt die Laufzeitroutinen, deren Aufruf die vorgemerkte
// Quelltextstelle unverändert lässt (Etappe 33): Laufzeitroutinen
// (Func.RTL, alle eingebetteten Units), die selbst keine Stelle setzen und
// auch über das, was sie aufrufen, nie in Pascal-Code außerhalb der
// Laufzeit gelangen. Ausgeschlossen
// sind Routinen mit indirekten Aufrufen (prozedurale Werte, virtuelle
// Methoden, Exit-Prozeduren), mit external-Routinen außerhalb der
// System-Unit (Host.Quiet ist false, etwa Rückrufe über DispatchMessageW)
// und die Einträge der Funktionstabelle für external-Routinen. Danach muss
// der Aufrufer seine Stelle nicht neu setzen.
func KeepsPos(m *ir.Module) func(*ir.Func) bool {
	keeps := map[*ir.Func]bool{}
	for _, f := range m.Funcs {
		if f.RTL && f.Host == nil {
			keeps[f] = true
		}
	}
	// größter Fixpunkt: so lange streichen, bis sich nichts mehr ändert
	for changed := true; changed; {
		changed = false
		for _, f := range m.Funcs {
			if keeps[f] && !bodyKeepsPos(f, keeps) {
				keeps[f] = false
				changed = true
			}
		}
	}
	return func(f *ir.Func) bool { return keeps[f] }
}

func bodyKeepsPos(f *ir.Func, keeps map[*ir.Func]bool) bool {
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			switch in := in.(type) {
			case ir.Call:
				if !keeps[in.Fn] {
					return false
				}
			case ir.CallIndirect:
				return false
			case ir.HostCall:
				if !in.Fn.Quiet {
					return false
				}
			}
		}
	}
	return true
}
