package x86

import (
	"fmt"
	"math"
	"math/bits"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Ausdrücke: eval liefert einen *val (vstack.go), den der Aufrufer
// verbraucht (release, storeTo, pushVal …).

func (g *gen) eval(e ir.Expr) *val {
	switch e := e.(type) {
	case ir.IntConst:
		return g.constVal(int64(e.V), ir.I32)
	case ir.FuncRef:
		v := g.newVal(ir.I32)
		v.loc, v.lab = lLabel, g.funcLabel(e.Index)
		return v
	case ir.Int64Const:
		return g.constVal(e.V, ir.I64)
	case ir.FloatConst:
		return g.memVal(ir.F64, g.constF64(e.V), ir.MemF64)
	case ir.Get:
		return g.getVar(e.Var)
	case ir.Addr:
		return g.addrOf(e.Var)
	case ir.Load:
		m, base := g.addrMem(e.Addr, e.Off)
		if base == nil {
			return g.memVal(e.VT(), m, e.Mem)
		}
		return g.loadVia(e.VT(), e.Mem, m, base)
	case ir.FrameBase:
		return g.frameBaseVal(e.F)
	case ir.Bin:
		if e.Op == ir.AddI && !g.opts.NoOptimize {
			if _, _, ok := scaledIndex(e.Y); ok {
				return g.leaVal(e)
			}
		}
		switch {
		case e.Op <= ir.GeI, e.Op >= ir.LtU && e.Op <= ir.RemU:
			return g.binI(e.Op, g.eval(e.X), g.eval(e.Y))
		case e.Op >= ir.AddF && e.Op <= ir.GeF:
			return g.binF(e.Op, g.eval(e.X), g.eval(e.Y))
		case (e.Op >= ir.AddL && e.Op <= ir.GeL) || (e.Op >= ir.LtUL && e.Op <= ir.RemUL):
			return g.binL(e.Op, g.eval(e.X), g.eval(e.Y))
		}
	case ir.Un:
		return g.unary(e.Op, g.eval(e.X))
	case ir.SetCmp:
		return g.setCmp(e)
	}
	g.unsupported(fmt.Sprintf("expression %s", e))
	return nil
}

// addrOf liefert die Adresse einer Variable.
func (g *gen) addrOf(v *ir.Var) *val {
	if v.Storage == ir.Global {
		return g.constVal(v.Offset, ir.I32)
	}
	off := g.layouts[v.Owner].off[v]
	if v.Owner == g.fn {
		if v.Storage == ir.Indirect {
			return g.memVal(ir.I32, At(EBP, off), ir.MemI32)
		}
		r := g.regVal(g.alloc(maskAll))
		g.a.Lea(r.r, At(EBP, off))
		return r
	}
	base := g.frameBaseVal(v.Owner)
	if v.Storage == ir.Indirect {
		g.a.Load(base.r, At(base.r, off))
	} else {
		g.a.Lea(base.r, At(base.r, off))
	}
	return base
}

// addrMem liefert den Speicheroperanden für die Adresse addr+off; feste
// Adressen und Variablen im eigenen Frame brauchen kein Register. Sonst
// gehört das Register dem gelieferten Wert. Mit Optimierung wird bei
// base + i*s (etwa ein Array-Element) der Index im Register mit s
// multipliziert (shl, lea) und Basis, Untergrenze und Versatz gehen in den
// Operanden [r+disp] (Etappe 33); der Versatz rechnet modulo 2^32 wie die
// Addition. Operanden mit skaliertem Index (SIB) waren in Messungen auf
// AMD Zen 2 langsamer als diese einfache Form.
func (g *gen) addrMem(addr ir.Expr, off int64) (Mem, *val) {
	switch e := addr.(type) {
	case ir.IntConst:
		return Abs(int32(int64(e.V) + off)), nil
	case ir.Addr:
		v := e.Var
		if v.Storage == ir.Global {
			return Abs(int32(v.Offset + off)), nil
		}
		if v.Owner == g.fn && v.Storage != ir.Indirect {
			return At(EBP, g.fr.off[v]+int32(off)), nil
		}
	case ir.Bin:
		if c, ok := e.Y.(ir.IntConst); ok && e.Op == ir.AddI {
			return g.addrMem(e.X, off+int64(c.V))
		}
		if i, s, ok := scaledIndex(e.Y); ok && e.Op == ir.AddI && !g.opts.NoOptimize {
			// Basis zuerst, wie bei der Auswertung von Bin
			ie, d := indexOffset(i)
			m, base := g.addrMem(e.X, off+d*int64(s))
			pin(base)
			iv := g.eval(ie)
			r := g.toReg(iv, maskAll)
			unpin(base)
			if !g.mulConst(r, s) {
				g.a.ImulRRI(r, r, s)
			}
			switch {
			case base != nil:
				// die Auswertung des Index kann die Basis verschoben haben
				pin(iv)
				g.a.AluRR(ADD, r, g.readReg(base, maskAll))
				unpin(iv)
				g.release(base)
			case m.HasBase: // Variable im eigenen Frame
				g.a.AluRR(ADD, r, m.Base)
			}
			return At(r, m.Disp), iv
		}
	}
	v := g.eval(addr)
	r := g.readReg(v, maskAll)
	return At(r, int32(off)), v
}

// scaledIndex erkennt i*s mit konstantem s ≠ 0 als Index.
func scaledIndex(e ir.Expr) (ir.Expr, int32, bool) {
	if b, ok := e.(ir.Bin); ok && b.Op == ir.MulI {
		if c, ok := b.Y.(ir.IntConst); ok && c.V != 0 {
			return b.X, c.V, true
		}
	}
	return nil, 0, false
}

// indexOffset zerlegt i ± c1 ± c2 … (etwa Index plus Konstante minus
// Untergrenze) in i und die Summe der Konstanten.
func indexOffset(e ir.Expr) (ir.Expr, int64) {
	d := int64(0)
	for {
		b, ok := e.(ir.Bin)
		if !ok {
			return e, d
		}
		c, ok := b.Y.(ir.IntConst)
		switch {
		case ok && b.Op == ir.AddI:
			d += int64(c.V)
		case ok && b.Op == ir.SubI:
			d -= int64(c.V)
		default:
			return e, d
		}
		e = b.X
	}
}

// leaVal berechnet eine Adresse base + i*s wie addrMem (Etappe 33).
func (g *gen) leaVal(e ir.Expr) *val {
	m, v := g.addrMem(e, 0)
	if v.loc != lReg {
		// Registervariable als Basis: in ein eigenes Register rechnen
		// (Etappe 34)
		pin(v)
		r := g.alloc(maskAll)
		unpin(v)
		g.a.Lea(r, m)
		g.release(v)
		return g.regVal(r)
	}
	v.src = nil
	if m.Disp != 0 {
		g.a.Lea(v.r, m)
	}
	return v
}

// ---------------------------------------------------------------------------
// 32 Bit

var aluOps = map[ir.Op]Alu{ir.AddI: ADD, ir.SubI: SUB, ir.AndI: AND, ir.OrI: OR, ir.XorI: XOR}

var cmpConds = map[ir.Op]Cond{
	ir.EqI: CondE, ir.NeI: CondNE, ir.LtI: CondL, ir.LeI: CondLE, ir.GtI: CondG, ir.GeI: CondGE,
	ir.LtU: CondB, ir.LeU: CondBE, ir.GtU: CondA, ir.GeU: CondAE,
}

// swapCond ist die Bedingung bei vertauschten Operanden.
func swapCond(c Cond) Cond {
	switch c {
	case CondL:
		return CondG
	case CondG:
		return CondL
	case CondLE:
		return CondGE
	case CondGE:
		return CondLE
	case CondB:
		return CondA
	case CondA:
		return CondB
	case CondBE:
		return CondAE
	case CondAE:
		return CondBE
	}
	return c
}

func commutative(op ir.Op) bool {
	switch op {
	case ir.AddI, ir.MulI, ir.AndI, ir.OrI, ir.XorI:
		return true
	}
	return false
}

func (g *gen) binI(op ir.Op, x, y *val) *val {
	a := &g.a
	if c, ok := cmpConds[op]; ok {
		c, cmp := g.cmpI(x, y, c)
		return g.boolResult(c, cmp, x, y)
	}
	switch op {
	case ir.DivI, ir.RemI:
		return g.divI(op, x, y)
	case ir.DivU, ir.RemU:
		return g.divU(op, x, y)
	case ir.ShlI, ir.ShrI:
		sh := SHL
		if op == ir.ShrI {
			sh = SHR
		}
		if y.loc == lConst {
			r := g.toReg(x, maskAll)
			if n := uint8(y.c & 31); n != 0 {
				a.ShiftRI(sh, r, n)
			}
			g.release(y)
			return x
		}
		g.fix(y, ECX)
		pin(y)
		r := g.toReg(x, maskAll&^bit(ECX))
		unpin(y)
		a.ShiftCL(sh, r)
		g.release(y)
		return x
	}
	if op == ir.SubI && x.loc == lConst && x.c == 0 && !g.opts.NoOptimize {
		r := g.toReg(y, maskAll) // 0 - y
		a.Neg(r)
		g.release(x)
		return y
	}
	if commutative(op) && x.loc == lConst && y.loc != lConst {
		x, y = y, x
	}
	pin(y)
	r := g.toReg(x, maskAll)
	pin(x)
	imm, isImm, m, isMem, ry := g.operand(y, maskAll)
	unpin(x, y)
	if op == ir.MulI {
		switch {
		case isImm && !g.opts.NoOptimize && g.mulConst(r, imm):
		case isImm:
			a.ImulRRI(r, r, imm)
		case isMem:
			a.ImulRM(r, m)
		default:
			a.Imul(r, ry)
		}
	} else {
		alu, ok := aluOps[op]
		if !ok {
			g.unsupported("operator " + op.String())
		}
		switch {
		case isImm:
			a.AluRI(alu, r, imm)
		case isMem:
			a.AluRM(alu, r, m)
		default:
			a.AluRR(alu, r, ry)
		}
	}
	g.release(y)
	return x
}

// mulConst multipliziert r mit der Konstante k ohne imul, wenn es kürzer
// geht (Etappe 33): 0, ±1, ±2^n, 3, 5, 9. Die unteren 32 Bit sind dieselben
// wie bei imul, auch bei Überlauf.
func (g *gen) mulConst(r Reg, k int32) bool {
	a := &g.a
	pow := func(u uint32) (uint8, bool) {
		if u == 0 || u&(u-1) != 0 {
			return 0, false
		}
		return uint8(bits.TrailingZeros32(u)), true
	}
	shift := func(n uint8) {
		switch n {
		case 0:
		case 1:
			a.AluRR(ADD, r, r)
		default:
			a.ShiftRI(SHL, r, n)
		}
	}
	switch k {
	case 0:
		a.AluRR(XOR, r, r)
		return true
	case 3, 5, 9:
		a.Lea(r, At(r, 0).WithIndex(r, uint8(k-1)))
		return true
	}
	if n, ok := pow(uint32(k)); ok {
		shift(n)
		return true
	}
	if n, ok := pow(uint32(-k)); ok {
		shift(n)
		a.Neg(r)
		return true
	}
	return false
}

// cmpI bereitet den Vergleich x ? y vor: Die Operanden stehen danach fest
// (festgehalten), cmp erzeugt den Befehl. Der Aufrufer gibt beide frei.
func (g *gen) cmpI(x, y *val, c Cond) (Cond, func()) {
	if x.loc == lConst && y.loc != lConst {
		x, y = y, x
		c = swapCond(c)
	}
	if size, cc, ok := g.cmpMemImm(x, y, c); ok {
		m, imm := x.m, int32(y.c)
		pin(x)
		pin(y)
		return cc, func() { g.a.AluMI(CMP, m, imm, size) }
	}
	pin(y)
	r := g.readReg(x, maskAll)
	pin(x)
	imm, isImm, m, isMem, ry := g.operand(y, maskAll)
	pin(y)
	return c, func() {
		switch {
		case isImm && imm == 0 && !g.opts.NoOptimize:
			// test setzt ZF und SF wie cmp r,0 und löscht CF und OF wie
			// dieses; jede Bedingung bleibt richtig (Etappe 33)
			g.a.Test(r, r)
		case isImm:
			g.a.AluRI(CMP, r, imm)
		case isMem:
			g.a.AluRM(CMP, r, m)
		default:
			g.a.AluRR(CMP, r, ry)
		}
	}
}

// cmpMemImm prüft, ob sich x c y als cmp [m],imm schreiben lässt (Etappe
// 34): x liegt im Speicher, y ist eine Konstante im Wertebereich des
// Speichertyps. Vorzeichenerweiterung erhält beide Ordnungen, Nullerweiterung
// nur die ohne Vorzeichen; bei Byte und Word ohne Vorzeichen werden die
// Bedingungen mit Vorzeichen daher zu solchen ohne (beide Seiten sind dort
// nicht negativ).
func (g *gen) cmpMemImm(x, y *val, c Cond) (size int, cc Cond, ok bool) {
	if g.opts.NoOptimize || x.loc != lMem || y.loc != lConst || x.vt != ir.I32 {
		return 0, c, false
	}
	k := y.c
	switch x.mt {
	case ir.MemI32:
		return 4, c, true
	case ir.MemI8:
		return 1, c, k >= -128 && k <= 127
	case ir.MemI16:
		return 2, c, k >= -32768 && k <= 32767
	case ir.MemU8:
		return 1, unsignedCond(c), k >= 0 && k <= 255
	case ir.MemU16:
		return 2, unsignedCond(c), k >= 0 && k <= 65535
	}
	return 0, c, false
}

// unsignedCond ersetzt eine Bedingung mit Vorzeichen durch die
// entsprechende ohne.
func unsignedCond(c Cond) Cond {
	switch c {
	case CondL:
		return CondB
	case CondGE:
		return CondAE
	case CondLE:
		return CondBE
	case CondG:
		return CondA
	}
	return c
}

// boolResult erzeugt 0/1 aus einer Bedingung: Zielregister löschen,
// Vergleich, setcc. Die festgehaltenen Operanden werden freigegeben.
func (g *gen) boolResult(c Cond, cmp func(), ops ...*val) *val {
	a := &g.a
	res := g.regVal(g.alloc(maskByte))
	a.AluRR(XOR, res.r, res.r)
	cmp()
	a.Setcc(c, res.r)
	for _, v := range ops {
		unpin(v)
		g.release(v)
	}
	return res
}

// divI: div und mod mit Vorzeichen (idiv). x div -1 ist -x (bei MinInt
// Laufzeitfehler 207 wie unter wasip1), x mod -1 ist 0; idiv würde dort
// eine Ausnahme auslösen.
func (g *gen) divI(op ir.Op, x, y *val) *val {
	a := &g.a
	if y.loc == lConst && y.c == -1 {
		g.release(y)
		if op == ir.RemI {
			g.release(x)
			return g.constVal(0, ir.I32)
		}
		r := g.toReg(x, maskAll)
		a.Neg(r)
		a.Jcc(CondO, g.trap(207))
		return x
	}
	if y.loc == lConst && y.c != 0 && !g.opts.NoOptimize {
		g.release(y)
		return g.divConstI(op, x, int32(y.c))
	}
	isConst := y.loc == lConst
	g.fix(x, EAX)
	pin(x)
	g.evict(EDX)
	d := g.regVal(EDX)
	pin(d)
	ry := g.toReg(y, maskAll&^(bit(EAX)|bit(EDX)))
	unpin(x, d)
	done := a.NewLabel()
	if !isConst {
		normal := a.NewLabel()
		a.AluRI(CMP, ry, -1)
		a.Jcc(CondNE, normal)
		if op == ir.DivI {
			a.Neg(EAX)
			a.Jcc(CondO, g.trap(207))
		} else {
			a.AluRR(XOR, EDX, EDX)
		}
		a.Jmp(done)
		a.Bind(normal)
	}
	a.Cdq()
	a.Idiv(ry)
	a.Bind(done)
	g.release(y)
	if op == ir.DivI {
		g.release(d)
		return x
	}
	g.release(x)
	return d
}

// divU: div und mod ohne Vorzeichen (LongWord, Etappe 27): edx = 0, div.
func (g *gen) divU(op ir.Op, x, y *val) *val {
	a := &g.a
	if y.loc == lConst && y.c != 0 && !g.opts.NoOptimize {
		g.release(y)
		return g.divConstU(op, x, uint32(y.c))
	}
	g.fix(x, EAX)
	pin(x)
	g.evict(EDX)
	d := g.regVal(EDX)
	pin(d)
	ry := g.toReg(y, maskAll&^(bit(EAX)|bit(EDX)))
	unpin(x, d)
	a.AluRR(XOR, EDX, EDX)
	a.Div(ry)
	g.release(y)
	if op == ir.DivU {
		g.release(d)
		return x
	}
	g.release(x)
	return d
}

// ---------------------------------------------------------------------------
// Einstellige Operatoren

func (g *gen) unary(op ir.Op, x *val) *val {
	a := &g.a
	switch op {
	case ir.EqzI:
		r := g.toReg(x, maskAll)
		pin(x)
		return g.boolResult(CondE, func() { a.Test(r, r) }, x)
	case ir.Ext8:
		r := g.toReg(x, maskByte)
		a.MovsxRR8(r, r)
		return x
	case ir.Ext16:
		r := g.toReg(x, maskAll)
		a.MovsxRR16(r, r)
		return x
	case ir.WrapL:
		return g.wrap(x)
	case ir.ExtS64, ir.ExtU64:
		if x.loc == lConst {
			c := int64(int32(x.c))
			if op == ir.ExtU64 {
				c = int64(uint32(x.c))
			}
			return g.constVal(c, ir.I64)
		}
		r := g.toReg(x, maskAll)
		pin(x)
		hi := g.alloc(maskAll &^ bit(r))
		unpin(x)
		if op == ir.ExtS64 {
			a.MovRR(hi, r)
			a.ShiftRI(SAR, hi, 31)
		} else {
			a.MovRI(hi, 0)
		}
		x.vt, x.hi = ir.I64, hi
		g.own(hi, x)
		return x
	case ir.EqzL:
		g.toReg64(x, maskAll)
		pin(x)
		return g.boolResult(CondE, func() { a.AluRR(OR, x.r, x.hi) }, x)
	case ir.IntToF:
		pin(x)
		xr := g.allocX()
		res := g.newX(xr, ir.F64)
		unpin(x)
		if x.loc == lMem && x.mt == ir.MemI32 {
			a.SseRM(CVTSI2SD, uint8(xr), x.m)
		} else {
			pin(res)
			r := g.toReg(x, maskAll)
			unpin(res)
			a.SseRR(CVTSI2SD, uint8(xr), uint8(r))
		}
		g.release(x)
		return res
	case ir.FToInt:
		// cvttsd2si liefert außerhalb des Bereichs $80000000; unter wasip1
		// ist das ein Trap (Laufzeitfehler 207)
		xr := g.toX(x)
		pin(x)
		res := g.regVal(g.alloc(maskAll))
		unpin(x)
		a.SseRR(CVTTSD2SI, uint8(res.r), uint8(xr))
		ok := a.NewLabel()
		a.AluRI(CMP, res.r, math.MinInt32)
		a.Jcc(CondNE, ok)
		a.SseRM(UCOMISD, uint8(xr), g.constF64(math.MinInt32))
		a.Jcc(CondP, g.trap(207))
		a.Jcc(CondNE, g.trap(207))
		a.Bind(ok)
		g.release(x)
		return res
	case ir.NegF:
		xr := g.toX(x)
		a.SseRM(XORPD, uint8(xr), g.mask128(1<<63))
		return x
	case ir.AbsF:
		xr := g.toX(x)
		a.SseRM(ANDPD, uint8(xr), g.mask128(1<<63-1))
		return x
	case ir.SqrtF:
		xr := g.toX(x)
		a.SseRR(SQRTSD, uint8(xr), uint8(xr))
		return x
	case ir.RoundF32:
		xr := g.toX(x)
		a.SseRR(CVTSD2SS, uint8(xr), uint8(xr))
		a.SseRR(CVTSS2SD, uint8(xr), uint8(xr))
		return x
	case ir.ToF32:
		xr := g.toX(x)
		a.SseRR(CVTSD2SS, uint8(xr), uint8(xr))
		x.vt = ir.F32
		return x
	case ir.TruncF:
		g.fixX0(x)
		g.callHelper("$ftrunc")
		return x
	case ir.LToF:
		xr := g.allocX()
		res := g.newX(xr, ir.F64)
		pin(res)
		g.pushVal(x)
		unpin(res)
		a.X87M(FILD64, At(ESP, 0))
		a.X87M(FSTP64, At(ESP, 0))
		a.SseRM(MOVSD, uint8(xr), At(ESP, 0))
		a.AluRI(ADD, ESP, 8)
		return res
	case ir.ULToF:
		// QWord (Etappe 35): fild lädt mit Vorzeichen; ist das oberste Bit
		// gesetzt, 2^64 dazu. Gerundet wird nur einmal (fadd bei 53 Bit
		// Genauigkeit oder fstp bei 64 Bit), also exakt wie f64.convert_i64_u.
		xr := g.allocX()
		res := g.newX(xr, ir.F64)
		pin(res)
		g.pushVal(x)
		unpin(res)
		a.X87M(FILD64, At(ESP, 0))
		pos := a.NewLabel()
		a.AluMI(CMP, At(ESP, 4), 0, 4)
		a.Jcc(CondGE, pos)
		a.PushI(0x5F800000) // 2^64 als Single
		a.X87M(FADD32, At(ESP, 0))
		a.AluRI(ADD, ESP, 4)
		a.Bind(pos)
		a.X87M(FSTP64, At(ESP, 0))
		a.SseRM(MOVSD, uint8(xr), At(ESP, 0))
		a.AluRI(ADD, ESP, 8)
		return res
	case ir.FToL:
		// wie Comp beim Speichern: fistp rundet zur geraden und liefert
		// außerhalb des Bereichs und für NaN $8000000000000000
		pin(x)
		lo := g.alloc(maskAll)
		res := g.regVal(lo)
		pin(res)
		hi := g.alloc(maskAll)
		unpin(x, res)
		res.vt, res.hi = ir.I64, hi
		g.own(hi, res)
		g.toST0(x)
		a.AluRI(SUB, ESP, 8)
		a.X87M(FISTP64, At(ESP, 0))
		a.PopR(lo)
		a.PopR(hi)
		return res
	}
	g.unsupported("operator " + op.String())
	return nil
}

// wrap liefert die unteren 32 Bit eines Int64-Werts.
func (g *gen) wrap(x *val) *val {
	switch x.loc {
	case lConst:
		return g.constVal(int64(int32(x.c)), ir.I32)
	case lMem:
		// ein 8-Byte-Slot landet beim Freigeben in der Liste der 4-Byte-Slots
		x.vt, x.mt = ir.I32, ir.MemI32
		return x
	}
	g.regs[x.hi] = nil
	x.vt = ir.I32
	return x
}

// fixX0 bringt den Gleitkommawert v nach xmm0 (für Hilfsroutinen).
func (g *gen) fixX0(v *val) {
	a := &g.a
	v.src = nil
	if v.loc == lReg && v.x == XMM0 {
		return
	}
	if w := g.xregs[XMM0]; w != nil {
		pin(v)
		g.spill(w)
		unpin(v)
	}
	if v.loc == lReg {
		a.SseRR(MOVSD, uint8(XMM0), uint8(v.x))
		g.xregs[v.x] = nil
		v.x = XMM0
		g.ownX(XMM0, v)
		return
	}
	g.loadX(v, XMM0)
}

// ---------------------------------------------------------------------------
// Gleitkomma (SSE2)

var sseOps = map[ir.Op]SSE{ir.AddF: ADDSD, ir.SubF: SUBSD, ir.MulF: MULSD, ir.DivF: DIVSD}

func (g *gen) binF(op ir.Op, x, y *val) *val {
	a := &g.a
	if sop, ok := sseOps[op]; ok {
		pin(y)
		xr := g.toX(x)
		pin(x)
		if y.loc == lMem && y.mt == ir.MemF64 {
			a.SseRM(sop, uint8(xr), y.m)
		} else {
			a.SseRR(sop, uint8(xr), uint8(g.readX(y)))
		}
		unpin(x, y)
		g.release(y)
		return x
	}
	// Vergleiche wie f64.eq … unter WASM: mit NaN nur <> wahr
	pin(y)
	xr := g.readX(x)
	pin(x)
	yr := g.readX(y)
	res := g.regVal(g.alloc(maskByte))
	unpin(x, y)
	r := res.r
	switch op {
	case ir.EqF, ir.NeF:
		done := a.NewLabel()
		if op == ir.EqF {
			a.AluRR(XOR, r, r)
		} else {
			a.MovRI(r, 1)
		}
		a.SseRR(UCOMISD, uint8(xr), uint8(yr))
		a.Jcc(CondP, done)
		if op == ir.EqF {
			a.Setcc(CondE, r)
		} else {
			a.Setcc(CondNE, r)
		}
		a.Bind(done)
	default:
		a.AluRR(XOR, r, r)
		c := CondA
		if op == ir.GeF || op == ir.LeF {
			c = CondAE
		}
		if op == ir.LtF || op == ir.LeF {
			xr, yr = yr, xr
		}
		a.SseRR(UCOMISD, uint8(xr), uint8(yr))
		a.Setcc(c, r)
	}
	g.release(x)
	g.release(y)
	return res
}

// ---------------------------------------------------------------------------
// 64 Bit (Int64)

var alu64 = map[ir.Op][2]Alu{
	ir.AddL: {ADD, ADC}, ir.SubL: {SUB, SBB}, ir.AndL: {AND, AND}, ir.OrL: {OR, OR}, ir.XorL: {XOR, XOR},
}

// half64 erzeugt op r, (untere/obere Hälfte von y).
func (g *gen) half64(op Alu, r Reg, y *val, high bool) {
	a := &g.a
	switch y.loc {
	case lConst:
		c := int32(y.c)
		if high {
			c = int32(y.c >> 32)
		}
		a.AluRI(op, r, c)
	case lMem:
		m := y.m
		if high {
			m = m.Off(4)
		}
		a.AluRM(op, r, m)
	default:
		yr := y.r
		if high {
			yr = y.hi
		}
		a.AluRR(op, r, yr)
	}
}

// operand64 bringt y in eine Form für half64 (Konstante, Speicher oder
// zwei Register).
func (g *gen) operand64(y *val) {
	if y.loc == lMem && y.mt != ir.MemI64 || y.loc == lLabel {
		g.toReg64(y, maskAll)
	}
}

func (g *gen) binL(op ir.Op, x, y *val) *val {
	a := &g.a
	if ops, ok := alu64[op]; ok {
		pin(y)
		g.toReg64(x, maskAll)
		pin(x)
		g.operand64(y)
		unpin(x, y)
		g.half64(ops[0], x.r, y, false)
		g.half64(ops[1], x.hi, y, true)
		g.release(y)
		return x
	}
	switch op {
	case ir.MulL, ir.DivL, ir.RemL, ir.DivUL, ir.RemUL:
		name := map[ir.Op]string{ir.MulL: "$mul64", ir.DivL: "$div64", ir.RemL: "$rem64",
			ir.DivUL: "$divu64", ir.RemUL: "$remu64"}[op]
		g.pushVal(y)
		g.pushVal(x)
		g.clobber(bit(EAX)|bit(ECX)|bit(EDX), false)
		g.callHelper(name)
		res := g.newVal(ir.I64)
		res.loc, res.r, res.hi = lReg, EAX, EDX
		g.own(EAX, res)
		g.own(EDX, res)
		return res
	case ir.ShlL, ir.ShrL:
		return g.shift64(op, x, y)
	}
	// Vergleiche
	pin(y)
	g.toReg64(x, maskAll)
	pin(x)
	g.operand64(y)
	pin(y)
	if g.opts.NoOptimize {
		return g.cmpL64Noopt(op, x, y)
	}
	// Ergebnis über Sprünge statt setcc in die untere Hälfte von x: x und
	// y belegen schon vier Register, mehr sind neben drei Registervariablen
	// nicht frei (Etappe 34)
	unpin(x, y)
	r := x.r
	yes, no, done := a.NewLabel(), a.NewLabel(), a.NewLabel()
	switch op {
	case ir.EqL:
		g.half64(CMP, x.r, y, false)
		a.Jcc(CondNE, no)
		g.half64(CMP, x.hi, y, true)
		a.Jcc(CondNE, no)
		a.Jmp(yes)
	case ir.NeL:
		g.half64(CMP, x.r, y, false)
		a.Jcc(CondNE, yes)
		g.half64(CMP, x.hi, y, true)
		a.Jcc(CondE, no)
		a.Jmp(yes)
	default:
		hiCond, loCond := cmpL64Conds(op)
		g.half64(CMP, x.hi, y, true)
		a.Jcc(hiCond, yes)
		a.Jcc(CondNE, no)
		g.half64(CMP, x.r, y, false)
		a.Jcc(loCond, yes)
	}
	a.Bind(no)
	a.MovRI(r, 0)
	a.Jmp(done)
	a.Bind(yes)
	a.MovRI(r, 1)
	a.Bind(done)
	g.release(y)
	res := g.newVal(ir.I32)
	res.loc, res.r = lReg, r
	g.regs[x.hi] = nil
	g.regs[r] = nil
	g.own(r, res)
	return res
}

// cmpL64Noopt ist der Int64-Vergleich ohne Optimierung (Stand Etappe 33):
// Ergebnis in einem fünften Register.
func (g *gen) cmpL64Noopt(op ir.Op, x, y *val) *val {
	a := &g.a
	res := g.regVal(g.alloc(maskAll))
	unpin(x, y)
	r := res.r
	a.AluRR(XOR, r, r)
	switch op {
	case ir.EqL:
		done := a.NewLabel()
		g.half64(CMP, x.r, y, false)
		a.Jcc(CondNE, done)
		g.half64(CMP, x.hi, y, true)
		a.Jcc(CondNE, done)
		a.MovRI(r, 1)
		a.Bind(done)
	case ir.NeL:
		yes, done := a.NewLabel(), a.NewLabel()
		g.half64(CMP, x.r, y, false)
		a.Jcc(CondNE, yes)
		g.half64(CMP, x.hi, y, true)
		a.Jcc(CondE, done)
		a.Bind(yes)
		a.MovRI(r, 1)
		a.Bind(done)
	default:
		hiCond, loCond := cmpL64Conds(op)
		yes, done := a.NewLabel(), a.NewLabel()
		g.half64(CMP, x.hi, y, true)
		a.Jcc(hiCond, yes)
		a.Jcc(CondNE, done)
		g.half64(CMP, x.r, y, false)
		a.Jcc(loCond, yes)
		a.Jmp(done)
		a.Bind(yes)
		a.MovRI(r, 1)
		a.Bind(done)
	}
	g.release(x)
	g.release(y)
	return res
}

// cmpL64Conds liefert die Bedingungen für die obere und die untere Hälfte.
func cmpL64Conds(op ir.Op) (hi, lo Cond) {
	c := map[ir.Op][2]Cond{
		ir.LtL: {CondL, CondB}, ir.LeL: {CondL, CondBE}, ir.GtL: {CondG, CondA}, ir.GeL: {CondG, CondAE},
		ir.LtUL: {CondB, CondB}, ir.LeUL: {CondB, CondBE}, ir.GtUL: {CondA, CondA}, ir.GeUL: {CondA, CondAE},
	}[op]
	return c[0], c[1]
}

// shift64: shl und shr (logisch) um y mod 64 wie unter WASM.
func (g *gen) shift64(op ir.Op, x, y *val) *val {
	a := &g.a
	if y.loc == lConst {
		n := uint8(y.c & 63)
		g.release(y)
		g.toReg64(x, maskAll)
		lo, hi := x.r, x.hi
		switch {
		case n == 0:
		case op == ir.ShlL && n >= 32:
			a.MovRR(hi, lo)
			if n > 32 {
				a.ShiftRI(SHL, hi, n-32)
			}
			a.MovRI(lo, 0)
		case op == ir.ShlL:
			a.ShldI(hi, lo, n)
			a.ShiftRI(SHL, lo, n)
		case n >= 32:
			a.MovRR(lo, hi)
			if n > 32 {
				a.ShiftRI(SHR, lo, n-32)
			}
			a.MovRI(hi, 0)
		default:
			a.ShrdI(lo, hi, n)
			a.ShiftRI(SHR, hi, n)
		}
		return x
	}
	cnt := g.wrap(y)
	g.fix(cnt, ECX)
	pin(cnt)
	g.toReg64(x, maskAll&^bit(ECX))
	unpin(cnt)
	lo, hi := x.r, x.hi
	done := a.NewLabel()
	if op == ir.ShlL {
		a.Shld(hi, lo)
		a.ShiftCL(SHL, lo)
		a.TestRI(ECX, 32)
		a.Jcc(CondE, done)
		a.MovRR(hi, lo)
		a.MovRI(lo, 0)
	} else {
		a.Shrd(lo, hi)
		a.ShiftCL(SHR, hi)
		a.TestRI(ECX, 32)
		a.Jcc(CondE, done)
		a.MovRR(lo, hi)
		a.MovRI(hi, 0)
	}
	a.Bind(done)
	g.release(cnt)
	return x
}

// ---------------------------------------------------------------------------
// Mengen (32 Byte, SSE2)

// setCmp: Gleichheit über pcmpeqb, Teilmenge über (A and not B) = 0.
func (g *gen) setCmp(e ir.SetCmp) *val {
	a := &g.a
	av, bv := g.eval(e.A), g.eval(e.B)
	pin(bv)
	ra := g.toReg(av, maskAll)
	pin(av)
	rb := g.toReg(bv, maskAll)
	var xs [4]*val
	for i := range xs {
		xs[i] = g.newX(g.allocX(), ir.F64)
	}
	x := func(i int) uint8 { return uint8(xs[i].x) }
	a.SseRM(MOVDQU, x(0), At(ra, 0))
	a.SseRM(MOVDQU, x(1), At(ra, 16))
	a.SseRM(MOVDQU, x(2), At(rb, 0))
	a.SseRM(MOVDQU, x(3), At(rb, 16))
	result := x(0)
	if e.Op == ir.SetEq {
		a.SseRR(PCMPEQB, x(0), x(2))
		a.SseRR(PCMPEQB, x(1), x(3))
		a.SseRR(PAND, x(0), x(1))
	} else {
		a.SseRR(PANDN, x(2), x(0)) // nicht B und A
		a.SseRR(PANDN, x(3), x(1))
		a.SseRR(POR, x(2), x(3))
		a.SseRR(PXOR, x(0), x(0))
		a.SseRR(PCMPEQB, x(2), x(0))
		result = x(2)
	}
	unpin(av, bv)
	g.release(av)
	g.release(bv)
	res := g.regVal(g.alloc(maskAll))
	a.SseRR(PMOVMSKB, uint8(res.r), result)
	for _, v := range xs {
		g.release(v)
	}
	// alle 16 Bytes gleich → Maske $FFFF → 1, sonst 0
	a.AluRI(XOR, res.r, 0xFFFF)
	a.AluRI(CMP, res.r, 1)
	a.AluRR(SBB, res.r, res.r)
	a.Neg(res.r)
	return res
}
