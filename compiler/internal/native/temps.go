package native

import "github.com/lehrcode/tpwa/compiler/internal/ir"

// TempCounts zählt Lese- und Schreibzugriffe sowie Adressbildungen auf
// Variablen in einer IR-Funktion.
type TempCounts struct {
	Reads, Writes map[*ir.Var]int
	Addr          map[*ir.Var]bool
}

// NewTempCounts legt einen leeren Zähler an.
func NewTempCounts() *TempCounts {
	return &TempCounts{
		Reads:  map[*ir.Var]int{},
		Writes: map[*ir.Var]int{},
		Addr:   map[*ir.Var]bool{},
	}
}

// CountTemps zählt alle Zugriffe in fn.
func CountTemps(fn *ir.Func) *TempCounts {
	c := NewTempCounts()
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			c.Instr(in)
		}
		c.Term(b.Term)
	}
	return c
}

// Instr zählt die Zugriffe einer einzelnen IR-Anweisung.
func (c *TempCounts) Instr(in ir.Instr) {
	switch in := in.(type) {
	case ir.Set:
		c.Writes[in.Var]++
		c.Expr(in.Val)
	case ir.Store:
		c.Expr(in.Addr)
		c.Expr(in.Val)
	case ir.Copy:
		c.Expr(in.Dst, in.Src, in.N)
	case ir.Fill:
		c.Expr(in.Dst, in.Val, in.N)
	case ir.StackCopy:
		c.Addr[in.Var] = true
		c.Expr(in.N)
	case ir.SetOp:
		c.Expr(in.Dst, in.A, in.B)
	case ir.Grow:
		c.Expr(in.Pages)
		c.write(in.Dst)
	case ir.Syscall:
		c.Expr(in.Nr)
		c.Expr(in.Args...)
		c.write(in.Dst)
	case ir.Call:
		c.Expr(in.Args...)
		c.write(in.Dst)
	case ir.HostCall:
		c.Expr(in.Args...)
		c.write(in.Dst)
	case ir.CallIndirect:
		c.Expr(in.Index)
		c.Expr(in.Args...)
		c.write(in.Dst)
	}
}

func (c *TempCounts) write(v *ir.Var) {
	if v != nil {
		c.Writes[v]++
	}
}

// Term zählt die Zugriffe eines Block-Endes.
func (c *TempCounts) Term(t ir.Term) {
	switch t := t.(type) {
	case ir.Branch:
		c.Expr(t.Cond)
	case ir.Switch:
		c.Expr(t.Sel)
	case ir.Trap:
		if t.CodeVar != nil {
			c.Reads[t.CodeVar]++
		}
	}
}

// Expr zählt die Zugriffe in Ausdrücken.
func (c *TempCounts) Expr(es ...ir.Expr) {
	for _, e := range es {
		switch e := e.(type) {
		case ir.Get:
			c.Reads[e.Var]++
		case ir.Addr:
			c.Addr[e.Var] = true
		case ir.Load:
			c.Expr(e.Addr)
		case ir.Bin:
			c.Expr(e.X, e.Y)
		case ir.Un:
			c.Expr(e.X)
		case ir.SetCmp:
			c.Expr(e.A, e.B)
		}
	}
}

// ForwardTemps liefert die Hilfsvariablen von fn, deren Aufrufergebnis
// direkt im Register an den nächsten Befehl weitergereicht werden kann
// (Etappe 33): Temp im eigenen Frame, voller Speichertyp (keine Kürzung
// beim Speichern), nie adressiert, genau einmal als Ziel eines Aufrufs
// geschrieben und genau einmal gelesen – im unmittelbar nächsten Befehl
// nach dem Aufruf (Line und SetPos zählen nicht) oder im Block-Ende.
// Mit allowF64 auch Double-Ergebnisse (amd64: xmm0; x86 nutzt ST0).
func ForwardTemps(fn *ir.Func, allowF64 bool) map[*ir.Var]bool {
	c := NewTempCounts()
	cand := map[*ir.Var]bool{}
	for _, b := range fn.Blocks {
		for i, in := range b.Instrs {
			c.Instr(in)
			dst := callDst(in)
			if dst == nil || dst == fn.Result || !dst.Temp || !dst.Scalar || dst.Param >= 0 || dst.Owner != fn ||
				dst.Storage == ir.Global || dst.Storage == ir.Indirect {
				continue
			}
			okType := dst.VT == ir.I32 && dst.Mem == ir.MemI32 ||
				dst.VT == ir.I64 && dst.Mem == ir.MemI64 ||
				allowF64 && dst.VT == ir.F64 && dst.Mem == ir.MemF64
			if !okType {
				continue
			}
			next := NewTempCounts()
			j := i + 1
			for j < len(b.Instrs) && isMark(b.Instrs[j]) {
				j++
			}
			if j < len(b.Instrs) {
				next.Instr(b.Instrs[j])
			} else {
				next.Term(b.Term)
			}
			if next.Reads[dst] == 1 {
				cand[dst] = true
			}
		}
		c.Term(b.Term)
	}
	out := map[*ir.Var]bool{}
	for v := range cand {
		if c.Reads[v] == 1 && c.Writes[v] == 1 && !c.Addr[v] {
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
