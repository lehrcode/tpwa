package x86

import (
	"fmt"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

func (g *gen) instr(in ir.Instr) {
	a := &g.a
	switch in := in.(type) {
	case ir.Line:
		if !g.opts.NoLines {
			g.setLine(in.Pos)
		}
	case ir.Set:
		g.storeVar(in.Var, g.eval(in.Val))
	case ir.Store:
		v := g.eval(in.Val)
		pin(v)
		m, base := g.addrMem(in.Addr, in.Off)
		unpin(v)
		pin(base)
		g.storeTo(in.Mem, m, v)
		unpin(base)
		g.release(base)
	case ir.Copy:
		n, src, dst := g.eval(in.N), g.eval(in.Src), g.eval(in.Dst)
		g.fix(n, ECX)
		pin(n)
		g.fix(src, ESI)
		pin(src)
		g.fix(dst, EDI)
		pin(dst)
		g.clobber(bit(EAX), false)
		a.Call(g.helper("$memmove"))
		for _, v := range []*val{n, src, dst} {
			unpin(v)
			g.release(v)
		}
	case ir.Fill:
		n, v, dst := g.eval(in.N), g.eval(in.Val), g.eval(in.Dst)
		g.fix(n, ECX)
		pin(n)
		g.fix(v, EAX)
		pin(v)
		g.fix(dst, EDI)
		a.RepStosb()
		for _, w := range []*val{n, v, dst} {
			unpin(w)
			g.release(w)
		}
	case ir.SetOp:
		g.setOp(in)
	case ir.Call:
		n := g.pushArgs(in.Args)
		a.Call(g.funcs[in.Fn])
		g.cleanup(in.Fn.Conv == types.ConvCdecl, n)
		g.afterCall(in.Pos)
		vt, ok := in.Fn.ResultVT()
		g.result(in.Dst, vt, ok)
	case ir.HostCall:
		n := g.pushArgs(in.Args)
		a.CallSym(g.importSym(in.Fn.Module, in.Fn.Name))
		g.cleanup(in.Fn.Cdecl, n)
		var vt ir.ValType
		if len(in.Fn.Result) == 1 {
			vt = in.Fn.Result[0]
		}
		g.result(in.Dst, vt, len(in.Fn.Result) == 1)
	case ir.CallIndirect:
		n := g.pushArgs(in.Args)
		t := g.eval(in.Index)
		if t.loc == lMem && t.mt == ir.MemI32 {
			a.CallM(t.m)
		} else {
			a.CallR(g.toReg(t, maskAll))
		}
		g.release(t)
		g.cleanup(in.Sig.Cdecl, n)
		g.afterCall(in.Pos)
		var vt ir.ValType
		if len(in.Sig.Results) == 1 {
			vt = in.Sig.Results[0]
		}
		g.result(in.Dst, vt, len(in.Sig.Results) == 1)
	default:
		g.unsupported(fmt.Sprintf("statement %T", in))
	}
}

// branch springt nach then, wenn cond ungleich 0 ist, sonst nach els;
// thenNext/elseNext: das Ziel folgt direkt. Ganzzahlvergleiche werden
// direkt zu cmp und jcc.
func (g *gen) branch(cond ir.Expr, then, els Label, thenNext, elseNext bool) {
	a := &g.a
	neg := false
	if u, ok := cond.(ir.Un); ok && u.Op == ir.EqzI {
		cond, neg = u.X, true
	}
	var c Cond
	b, isBin := cond.(ir.Bin)
	if c0, isCmp := cmpConds[b.Op]; isBin && isCmp {
		x, y := g.eval(b.X), g.eval(b.Y)
		var cmp func()
		c, cmp = g.cmpI(x, y, c0)
		cmp()
		unpin(x, y)
		g.release(x)
		g.release(y)
	} else {
		v := g.eval(cond)
		r := g.toReg(v, maskAll)
		a.Test(r, r)
		g.release(v)
		c = CondNE
	}
	if neg {
		c ^= 1
	}
	switch {
	case thenNext:
		a.Jcc(c^1, els)
	case elseNext:
		a.Jcc(c, then)
	default:
		a.Jcc(c, then)
		a.Jmp(els)
	}
}

// afterCall merkt nach der Rückkehr wieder die eigene Stelle vor (nicht in
// Routinen der Laufzeit, wie unter wasip1). Das Ergebnis in eax/edx/ST0
// bleibt dabei unberührt.
func (g *gen) afterCall(pos ir.Pos) {
	if !g.fn.RTL {
		g.setPos(pos)
	}
}

// pushArgs legt die Argumente von rechts nach links auf den Stack und
// liefert ihre Größe in Byte.
func (g *gen) pushArgs(args []ir.Expr) int32 {
	n := int32(0)
	for i := len(args) - 1; i >= 0; i-- {
		switch args[i].VT() {
		case ir.I64, ir.F64:
			n += 8
		default:
			n += 4
		}
		g.pushVal(g.eval(args[i]))
	}
	return n
}

// cleanup räumt nach einem Aufruf mit cdecl n Byte Argumente ab.
func (g *gen) cleanup(cdecl bool, n int32) {
	if cdecl && n > 0 {
		g.a.AluRI(ADD, ESP, n)
	}
}

// pushVal legt einen Wert auf den Stack (Int64 und Double mit 8 Byte, die
// untere Hälfte an der kleineren Adresse) und verbraucht ihn.
func (g *gen) pushVal(v *val) {
	a := &g.a
	switch v.vt {
	case ir.I32:
		switch {
		case v.loc == lConst:
			a.PushI(int32(v.c))
		case v.loc == lLabel:
			a.PushLabel(v.lab)
		case v.loc == lMem && v.mt == ir.MemI32:
			a.PushM(v.m)
		default:
			a.PushR(g.toReg(v, maskAll))
		}
	case ir.I64:
		switch {
		case v.loc == lConst:
			a.PushI(int32(v.c >> 32))
			a.PushI(int32(v.c))
		case v.loc == lMem:
			a.PushM(v.m.Off(4))
			a.PushM(v.m)
		default:
			a.PushR(v.hi)
			a.PushR(v.r)
		}
	case ir.F64:
		if v.loc == lMem && v.mt == ir.MemF64 {
			a.PushM(v.m.Off(4))
			a.PushM(v.m)
			break
		}
		x := g.toX(v)
		a.AluRI(SUB, ESP, 8)
		a.SseRM(MOVSDst, uint8(x), At(ESP, 0))
	case ir.F32:
		if v.loc == lMem && v.mt == ir.MemF32 {
			a.PushM(v.m)
			break
		}
		x := g.toX(v)
		a.AluRI(SUB, ESP, 4)
		a.SseRM(MOVSSst, uint8(x), At(ESP, 0))
	}
	g.release(v)
}

// result übernimmt das Ergebnis eines Aufrufs (eax, edx:eax oder ST0) nach
// dst; ohne dst wird ein Gleitkommaergebnis vom x87-Stack genommen.
func (g *gen) result(dst *ir.Var, vt ir.ValType, ok bool) {
	a := &g.a
	if !ok {
		return
	}
	float := vt == ir.F64 || vt == ir.F32
	if dst == nil {
		if float {
			a.FstpST0()
		}
		return
	}
	switch {
	case float:
		if dst.Storage == ir.Global || dst.Owner == g.fn && dst.Storage != ir.Indirect {
			m, _ := g.varRef(dst)
			switch dst.Mem {
			case ir.MemF32:
				a.X87M(FSTP32, m)
			case ir.MemComp:
				a.X87M(FISTP64, m)
			default:
				a.X87M(FSTP64, m)
			}
			return
		}
		x := g.newX(g.allocX(), ir.F64)
		a.AluRI(SUB, ESP, 8)
		a.X87M(FSTP64, At(ESP, 0))
		a.SseRM(MOVSD, uint8(x.x), At(ESP, 0))
		a.AluRI(ADD, ESP, 8)
		g.storeVar(dst, x)
	case vt == ir.I64:
		v := g.newVal(ir.I64)
		v.loc, v.r, v.hi = lReg, EAX, EDX
		g.own(EAX, v)
		g.own(EDX, v)
		g.storeVar(dst, v)
	default:
		g.storeVar(dst, g.regVal(EAX))
	}
}

// setOp: Vereinigung, Schnitt und Differenz zweier Mengen nach Dst.
func (g *gen) setOp(in ir.SetOp) {
	a := &g.a
	dv, av, bv := g.eval(in.Dst), g.eval(in.A), g.eval(in.B)
	pin(av, bv)
	rd := g.toReg(dv, maskAll)
	pin(dv)
	ra := g.toReg(av, maskAll)
	rb := g.toReg(bv, maskAll)
	x0 := g.newX(g.allocX(), ir.F64)
	x1 := g.newX(g.allocX(), ir.F64)
	for half := int32(0); half < 32; half += 16 {
		a.SseRM(MOVDQU, uint8(x0.x), At(ra, half))
		a.SseRM(MOVDQU, uint8(x1.x), At(rb, half))
		out := x0.x
		switch in.Op {
		case ir.SetUnion:
			a.SseRR(POR, uint8(x0.x), uint8(x1.x))
		case ir.SetInter:
			a.SseRR(PAND, uint8(x0.x), uint8(x1.x))
		default: // A und nicht B
			a.SseRR(PANDN, uint8(x1.x), uint8(x0.x))
			out = x1.x
		}
		a.SseRM(MOVDQUst, uint8(out), At(rd, half))
	}
	for _, v := range []*val{dv, av, bv, x0, x1} {
		unpin(v)
		g.release(v)
	}
}
