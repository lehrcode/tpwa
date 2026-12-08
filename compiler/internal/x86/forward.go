package x86

import "github.com/lehrcode/tpwa/compiler/internal/ir"

// Weiterreichen von Aufrufergebnissen (Etappe 33): Das Lowering legt das
// Ergebnis eines Aufrufs oft in einer Hilfsvariable ab, die gleich danach
// genau einmal gelesen wird. Statt mov [t],eax / mov eax,[t] bleibt der Wert
// dann als gewöhnlicher Registerwert (eax bzw. edx:eax) stehen, bis der
// nächste Befehl ihn liest; die Hilfsvariable bekommt keinen Platz im
// Frame. Gleitkomma nicht (das Ergebnis kommt in ST0).

// forwardTemps liefert die Hilfsvariablen von fn, die so weitergereicht
// werden: Temp, 32 oder 64 Bit ganzzahlig im vollen Speichertyp (keine
// Kürzung beim Speichern), im eigenen Frame, nie adressiert, genau einmal
// geschrieben (als Ziel eines Aufrufs) und genau einmal gelesen, und zwar
// im nächsten Befehl nach dem Aufruf (Line und SetPos zählen nicht) oder
// im Abschluss des Blocks.
func forwardTemps(fn *ir.Func) map[*ir.Var]bool {
	c := &tempCounter{reads: map[*ir.Var]int{}, writes: map[*ir.Var]int{}, addr: map[*ir.Var]bool{}}
	cand := map[*ir.Var]bool{}
	for _, b := range fn.Blocks {
		for i, in := range b.Instrs {
			c.instr(in)
			dst := callDst(in)
			if dst == nil || dst == fn.Result || !dst.Temp || !dst.Scalar || dst.Param >= 0 || dst.Owner != fn ||
				dst.Storage == ir.Global || dst.Storage == ir.Indirect ||
				!(dst.VT == ir.I32 && dst.Mem == ir.MemI32 || dst.VT == ir.I64 && dst.Mem == ir.MemI64) {
				continue
			}
			next := &tempCounter{reads: map[*ir.Var]int{}, writes: map[*ir.Var]int{}, addr: map[*ir.Var]bool{}}
			j := i + 1
			for j < len(b.Instrs) && isMark(b.Instrs[j]) {
				j++
			}
			if j < len(b.Instrs) {
				next.instr(b.Instrs[j])
			} else {
				next.term(b.Term)
			}
			if next.reads[dst] == 1 {
				cand[dst] = true
			}
		}
		c.term(b.Term)
	}
	out := map[*ir.Var]bool{}
	for v := range cand {
		if c.reads[v] == 1 && c.writes[v] == 1 && !c.addr[v] {
			out[v] = true
		}
	}
	return out
}

func isMark(in ir.Instr) bool {
	switch in.(type) {
	case ir.Line, ir.SetPos:
		return true
	}
	return false
}

func callDst(in ir.Instr) *ir.Var {
	switch in := in.(type) {
	case ir.Call:
		return in.Dst
	case ir.HostCall:
		return in.Dst
	case ir.CallIndirect:
		return in.Dst
	}
	return nil
}

// tempCounter zählt Lese- und Schreibzugriffe auf Variablen.
type tempCounter struct {
	reads, writes map[*ir.Var]int
	addr          map[*ir.Var]bool
}

func (c *tempCounter) instr(in ir.Instr) {
	switch in := in.(type) {
	case ir.Set:
		c.writes[in.Var]++
		c.expr(in.Val)
	case ir.Store:
		c.expr(in.Addr)
		c.expr(in.Val)
	case ir.Copy:
		c.expr(in.Dst, in.Src, in.N)
	case ir.Fill:
		c.expr(in.Dst, in.Val, in.N)
	case ir.SetOp:
		c.expr(in.Dst, in.A, in.B)
	case ir.Grow:
		c.expr(in.Pages)
		c.write(in.Dst)
	case ir.Call:
		c.expr(in.Args...)
		c.write(in.Dst)
	case ir.HostCall:
		c.expr(in.Args...)
		c.write(in.Dst)
	case ir.CallIndirect:
		c.expr(in.Index)
		c.expr(in.Args...)
		c.write(in.Dst)
	}
}

func (c *tempCounter) write(v *ir.Var) {
	if v != nil {
		c.writes[v]++
	}
}

func (c *tempCounter) term(t ir.Term) {
	switch t := t.(type) {
	case ir.Branch:
		c.expr(t.Cond)
	case ir.Trap:
		if t.CodeVar != nil {
			c.reads[t.CodeVar]++
		}
	}
}

func (c *tempCounter) expr(es ...ir.Expr) {
	for _, e := range es {
		switch e := e.(type) {
		case ir.Get:
			c.reads[e.Var]++
		case ir.Addr:
			c.addr[e.Var] = true
		case ir.Load:
			c.expr(e.Addr)
		case ir.Bin:
			c.expr(e.X, e.Y)
		case ir.Un:
			c.expr(e.X)
		case ir.SetCmp:
			c.expr(e.A, e.B)
		}
	}
}
