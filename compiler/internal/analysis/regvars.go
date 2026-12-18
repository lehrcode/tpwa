package analysis

import (
	"cmp"
	"slices"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Registervariablen (Etappe 34): Welche skalaren Variablen einer Routine
// lohnen ein Register für ihre ganze Lebensdauer? Zielunabhängig; der
// Codegenerator sagt, wie viele Register er hat.

// Regs wählt Registervariablen (Etappe 34); die Zugriffe aus anderen
// Routinen bestimmt NewRegs einmal für das ganze Modul.
type Regs struct {
	m       *ir.Module
	foreign map[*ir.Var]bool // Zugriff aus einer anderen Routine als der eigenen
	addr    map[*ir.Var]bool // Adresse genommen (irgendwo im Modul)
}

// AddrTaken meldet, ob irgendwo im Modul die Adresse von v genommen wird.
func (r *Regs) AddrTaken(v *ir.Var) bool { return r.addr[v] }

// NewRegs bereitet die Auswahl für m vor: Auf welche Variablen greift eine
// andere Routine zu als die, in deren Frame sie liegen (verschachtelte
// Routinen über den Static Link), bzw. bei globalen Variablen eine andere
// als das Hauptprogramm?
func NewRegs(m *ir.Module) *Regs {
	r := &Regs{m: m, foreign: map[*ir.Var]bool{}, addr: map[*ir.Var]bool{}}
	for _, f := range m.Funcs {
		for _, b := range f.Blocks {
			visitVars(b, func(v *ir.Var, addr bool) {
				if addr {
					r.addr[v] = true
				}
				if v.Storage == ir.Global && f != m.Main || v.Owner != nil && v.Owner != f {
					r.foreign[v] = true
				}
			})
		}
	}
	return r
}

// RegCandidates ist NewRegs(m).Candidates(fn, exclude, maxInt, maxFloat).
func RegCandidates(m *ir.Module, fn *ir.Func, exclude func(*ir.Var) bool, maxInt, maxFloat int) (ints, floats []*ir.Var) {
	return NewRegs(m).Candidates(fn, exclude, maxInt, maxFloat)
}

// Candidates wählt für fn höchstens maxInt ganzzahlige (32 Bit, voller
// Speichertyp: Integer, LongWord, Zeiger, prozedurale Werte) und höchstens
// maxFloat Gleitkomma-Variablen (Double) für Register aus, nach Gewicht
// absteigend. In Frage kommen lokale Variablen, Werteparameter,
// Hilfswerte und das Funktionsergebnis im Frame von fn sowie im
// Hauptprogramm dessen globale Variablen, auf die keine andere Routine
// zugreift. Ausgeschlossen sind Variablen, deren Adresse genommen wird
// (Addr, var-Argument), auf die eine andere (verschachtelte) Routine
// zugreift, der Static Link und alles, was exclude meldet (etwa
// weitergereichte Aufrufergebnisse).
//
// Gewicht: Lese- und Schreibzugriffe, je mal 8 hoch Schleifentiefe; bei
// Gleichstand zählt die Reihenfolge der Deklaration (erst fn.Vars, dann
// Module.Globals). Nur Variablen mit einem Zugriff in einer Schleife oder
// mindestens vier Zugriffen (Werteparameter sechs, minCount).
func (r *Regs) Candidates(fn *ir.Func, exclude func(*ir.Var) bool, maxInt, maxFloat int) (ints, floats []*ir.Var) {
	return r.candidates(fn, exclude, maxInt, maxFloat, false)
}

// CandidatesAll ist Candidates mit allen skalaren Ganzzahltypen (Speicher
// mit 1, 2, 4 oder 8 Byte, Werte mit 32 oder 64 Bit; Zeiger, prozedurale
// Werte) statt nur der mit 32 Bit (win64, Etappe 40). Single und Comp
// bleiben ausgeschlossen.
func (r *Regs) CandidatesAll(fn *ir.Func, exclude func(*ir.Var) bool, maxInt, maxFloat int) (ints, floats []*ir.Var) {
	return r.candidates(fn, exclude, maxInt, maxFloat, true)
}

func (r *Regs) candidates(fn *ir.Func, exclude func(*ir.Var) bool, maxInt, maxFloat int, all bool) (ints, floats []*ir.Var) {
	m := r.m
	depth := LoopDepth(fn)
	weight := map[*ir.Var]int{}
	inLoop := map[*ir.Var]bool{}
	count := map[*ir.Var]int{}
	bad := map[*ir.Var]bool{}
	for _, b := range fn.Blocks {
		w := 1
		for range depth[b] {
			if w < 1<<24 {
				w *= 8
			}
		}
		visitVars(b, func(v *ir.Var, addr bool) {
			if addr {
				bad[v] = true
				return
			}
			weight[v] += w
			count[v]++
			if depth[b] > 0 {
				inLoop[v] = true
			}
		})
	}
	order := map[*ir.Var]int{}
	var cands []*ir.Var
	consider := func(v *ir.Var) {
		if _, seen := order[v]; seen {
			return
		}
		order[v] = len(order)
		switch {
		case bad[v], r.foreign[v], v.Addressed, !v.Scalar, v.Storage == ir.Indirect, v == fn.StaticLink,
			exclude != nil && exclude(v), !inLoop[v] && count[v] < minCount(v):
			return
		case v.Storage == ir.Global && (fn != m.Main || v.Owner != nil):
			return
		case v.Storage != ir.Global && v.Owner != fn:
			return
		}
		cands = append(cands, v)
	}
	for _, v := range fn.Vars {
		consider(v)
	}
	if r := fn.Result; r != nil && r.Owner == fn {
		consider(r)
	}
	if fn == m.Main {
		for _, v := range m.Globals {
			consider(v)
		}
	}
	slices.SortStableFunc(cands, func(x, y *ir.Var) int {
		return cmp.Or(cmp.Compare(weight[y], weight[x]), cmp.Compare(order[x], order[y]))
	})
	for _, v := range cands {
		switch {
		case all && intMem(v) && len(ints) < maxInt:
			ints = append(ints, v)
		case v.VT == ir.I32 && v.Mem == ir.MemI32 && len(ints) < maxInt:
			ints = append(ints, v)
		case v.VT == ir.F64 && v.Mem == ir.MemF64 && len(floats) < maxFloat:
			floats = append(floats, v)
		}
	}
	return ints, floats
}

// intMem meldet, ob v ein ganzzahliger Wert in einem ganzzahligen
// Speichertyp ist (CandidatesAll).
func intMem(v *ir.Var) bool {
	switch v.VT {
	case ir.I32:
		switch v.Mem {
		case ir.MemI8, ir.MemU8, ir.MemI16, ir.MemU16, ir.MemI32:
			return true
		}
	case ir.I64:
		return v.Mem == ir.MemI64
	}
	return false
}

// minCount ist die Zahl der Zugriffe, ab der sich ein Register für eine
// Variable ohne Zugriff in einer Schleife lohnt: vier, bei Werteparametern
// sechs (sie werden zusätzlich im Prolog geladen).
func minCount(v *ir.Var) int {
	if v.Param >= 0 {
		return 6
	}
	return 4
}

// visitVars ruft f für jede Variable auf, die ein Befehl oder der Abschluss
// von b liest oder schreibt (addr: ihre Adresse wird genommen).
func visitVars(b *ir.Block, f func(v *ir.Var, addr bool)) {
	var expr func(e ir.Expr)
	expr = func(e ir.Expr) {
		switch e := e.(type) {
		case ir.Get:
			f(e.Var, false)
		case ir.Addr:
			f(e.Var, true)
		case ir.Load:
			expr(e.Addr)
		case ir.Bin:
			expr(e.X)
			expr(e.Y)
		case ir.Un:
			expr(e.X)
		case ir.SetCmp:
			expr(e.A)
			expr(e.B)
		}
	}
	exprs := func(es ...ir.Expr) {
		for _, e := range es {
			expr(e)
		}
	}
	write := func(v *ir.Var) {
		if v != nil {
			f(v, false)
		}
	}
	for _, in := range b.Instrs {
		switch in := in.(type) {
		case ir.Set:
			write(in.Var)
			expr(in.Val)
		case ir.Store:
			exprs(in.Addr, in.Val)
		case ir.Copy:
			exprs(in.Dst, in.Src, in.N)
		case ir.Fill:
			exprs(in.Dst, in.Val, in.N)
		case ir.StackCopy:
			f(in.Var, true)
			expr(in.N)
		case ir.SetOp:
			exprs(in.Dst, in.A, in.B)
		case ir.RestorePos:
			expr(in.Val)
		case ir.Grow:
			expr(in.Pages)
			write(in.Dst)
		case ir.Syscall:
			expr(in.Nr)
			exprs(in.Args...)
			write(in.Dst)
		case ir.Call:
			exprs(in.Args...)
			write(in.Dst)
		case ir.HostCall:
			exprs(in.Args...)
			write(in.Dst)
		case ir.CallIndirect:
			expr(in.Index)
			exprs(in.Args...)
			write(in.Dst)
		}
	}
	switch t := b.Term.(type) {
	case ir.Branch:
		expr(t.Cond)
	case ir.Switch:
		expr(t.Sel)
	case ir.Trap:
		write(t.CodeVar)
	}
}

// LoopDepth zählt je Block die (natürlichen) Schleifen, in denen er liegt.
func LoopDepth(fn *ir.Func) map[*ir.Block]int {
	depth := map[*ir.Block]int{}
	for _, body := range NaturalLoops(fn) {
		for b := range body {
			depth[b]++
		}
	}
	return depth
}

// NaturalLoops liefert je Schleifenkopf die Blöcke seiner natürlichen
// Schleife: Rückwärtskanten aus einer Tiefensuche, je Kante die Blöcke, die
// den Ursprung erreichen, ohne über den Kopf zu gehen (Kanten mit gleichem
// Kopf zusammen).
func NaturalLoops(fn *ir.Func) map[*ir.Block]map[*ir.Block]bool {
	loops := map[*ir.Block]map[*ir.Block]bool{}
	if fn.Entry == nil {
		return loops
	}
	const onStack, done = 1, 2
	state := map[*ir.Block]int{}
	preds := map[*ir.Block][]*ir.Block{}
	type edge struct{ latch, head *ir.Block }
	var back []edge
	var visit func(b *ir.Block)
	visit = func(b *ir.Block) {
		state[b] = onStack
		for _, s := range b.Succs() {
			preds[s] = append(preds[s], b)
			switch state[s] {
			case onStack:
				back = append(back, edge{b, s})
			case 0:
				visit(s)
			}
		}
		state[b] = done
	}
	visit(fn.Entry)
	for _, e := range back {
		body := loops[e.head]
		if body == nil {
			body = map[*ir.Block]bool{e.head: true}
			loops[e.head] = body
		}
		work := []*ir.Block{e.latch}
		for len(work) > 0 {
			b := work[len(work)-1]
			work = work[:len(work)-1]
			if body[b] {
				continue
			}
			body[b] = true
			work = append(work, preds[b]...)
		}
	}
	return loops
}
