package x86

import (
	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Registervariablen (Etappe 34): Bis zu drei skalare 32-Bit-Variablen einer
// Routine liegen für ihre ganze Lebensdauer in ebx, esi und edi (die
// Auswahl trifft analysis.RegCandidates). Diese Register bleiben über
// Aufrufe, Rückrufe und Importe erhalten; der Prolog sichert sie, lädt
// Werteparameter und (im Hauptprogramm) globale Variablen hinein.
// Zurückgeschrieben wird nichts: Keine andere Routine greift auf die
// Variablen zu. Der Wertestapel benutzt die Register dann nicht (gen.avail);
// ein Lesen liefert einen Wert lRVar, der nicht verändert werden darf.

// regOrder ist die Reihenfolge der Register für Registervariablen (nach
// Gewicht): edi zuletzt, weil rep stosb es braucht.
var regOrder = [...]Reg{EBX, ESI, EDI}

// regVars legt die Registervariablen von fn fest.
func (g *gen) regVars(fn *ir.Func, forward map[*ir.Var]bool) map[*ir.Var]Reg {
	n := len(regOrder)
	if usesI64(fn) {
		// Int64-Ausdrücke brauchen bis zu vier Register gleichzeitig
		n = 2
	}
	ints, _ := g.regs32.Candidates(fn, func(v *ir.Var) bool { return forward[v] }, n, 0)
	if len(ints) == 0 {
		return nil
	}
	out := map[*ir.Var]Reg{}
	for i, v := range ints {
		out[v] = regOrder[i]
	}
	return out
}

// usesI64 meldet, ob in fn ein Int64-Wert vorkommt.
func usesI64(fn *ir.Func) bool {
	for _, v := range fn.Vars {
		if v.Scalar && v.VT == ir.I64 {
			return true
		}
	}
	found := false
	var expr func(e ir.Expr)
	expr = func(e ir.Expr) {
		if found || e == nil {
			return
		}
		if e.VT() == ir.I64 {
			found = true
			return
		}
		switch e := e.(type) {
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
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			switch in := in.(type) {
			case ir.Set:
				expr(in.Val)
			case ir.Store:
				expr(in.Addr)
				expr(in.Val)
			case ir.Copy:
				expr(in.Dst)
				expr(in.Src)
				expr(in.N)
			case ir.Fill:
				expr(in.Dst)
				expr(in.Val)
				expr(in.N)
			case ir.StackCopy:
				expr(in.N)
			case ir.SetOp:
				expr(in.Dst)
				expr(in.A)
				expr(in.B)
			case ir.Call:
				for _, a := range in.Args {
					expr(a)
				}
				if in.Dst != nil && in.Dst.VT == ir.I64 {
					found = true
				}
			case ir.HostCall:
				for _, a := range in.Args {
					expr(a)
				}
				if in.Dst != nil && in.Dst.VT == ir.I64 {
					found = true
				}
			case ir.CallIndirect:
				expr(in.Index)
				for _, a := range in.Args {
					expr(a)
				}
				if in.Dst != nil && in.Dst.VT == ir.I64 {
					found = true
				}
			}
		}
		switch t := b.Term.(type) {
		case ir.Branch:
			expr(t.Cond)
		case ir.Switch:
			expr(t.Sel)
		}
	}
	return found
}

// loadRegVars lädt im Prolog die Werteparameter und globalen Variablen,
// die in Registern liegen.
func (g *gen) loadRegVars() {
	for _, v := range g.fn.Params {
		if r := g.fr.reg[v]; r != 0 {
			g.a.Load(r, At(EBP, g.fr.argOff[v]))
		}
	}
	for _, v := range g.m.Globals {
		if r := g.fr.reg[v]; r != 0 {
			g.a.Load(r, Abs(int32(v.Offset)))
		}
	}
}

// moveTo weist der Registervariable in r den Wert v zu und verbraucht ihn.
func (g *gen) moveTo(r Reg, v *val) {
	a := &g.a
	switch v.loc {
	case lConst:
		a.MovRI(r, int32(v.c))
	case lLabel:
		a.MovRLabel(r, v.lab)
	case lReg, lRVar:
		if v.r != r {
			a.MovRR(r, v.r)
		}
	case lMem:
		g.loadMem(r, v.mt, v.m)
	}
	g.release(v)
}

// rmwReg übersetzt x := x op e für eine Registervariable x als op r, e;
// ±1 als inc/dec.
func (g *gen) rmwReg(in ir.Set, r Reg) bool {
	alu, e, ok := rmwOperand(in.Val, func(x ir.Expr) bool {
		get, ok := x.(ir.Get)
		return ok && get.Var == in.Var
	})
	if !ok {
		return false
	}
	a := &g.a
	y := g.eval(e)
	imm, isImm, m, isMem, ry := g.operand(y, maskAll)
	switch {
	case isImm && (alu == ADD && imm == 1 || alu == SUB && imm == -1):
		a.IncR(r, false)
	case isImm && (alu == ADD && imm == -1 || alu == SUB && imm == 1):
		a.IncR(r, true)
	case isImm:
		a.AluRI(alu, r, imm)
	case isMem:
		a.AluRM(alu, r, m)
	default:
		a.AluRR(alu, r, ry)
	}
	g.release(y)
	return true
}
