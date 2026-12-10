package amd64

import (
	"fmt"
	"math"
	"math/bits"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Ausdrücke: eval liefert einen *val (vstack.go), den der Aufrufer
// verbraucht (release, storeTo, fix …).

func (g *gen) eval(e ir.Expr) *val {
	switch e := e.(type) {
	case ir.IntConst:
		return g.constVal(int64(e.V), ir.I32)
	case ir.Int64Const:
		return g.constVal(e.V, ir.I64)
	case ir.FuncRef:
		v := g.newVal(e.VT())
		v.loc, v.lab = lLabel, g.funcLabel(e.Index)
		return v
	case ir.FloatConst:
		return g.memVal(ir.F64, g.constF64(e.V), ir.MemF64)
	case ir.Get:
		return g.getVar(e.Var)
	case ir.Addr:
		return g.addrOf(e.Var)
	case ir.Load:
		m, base := g.addrMem(e.Addr, e.Off)
		if base == nil || base.loc == lRVar {
			// ohne eigenes Register (auch über Registervariablen, die sich
			// in einem Ausdruck nicht ändern): erst der Verbraucher lädt
			return g.memVal(e.VT(), m, e.Mem)
		}
		return g.loadVia(e.VT(), e.Mem, m, base)
	case ir.FrameBase:
		return g.frameBaseVal(e.F)
	case ir.Bin:
		if e.Op == ir.AddL && !g.opts.NoOptimize {
			if _, _, ok := scaledIndex(e.Y); ok {
				return g.leaVal(e)
			}
		}
		switch {
		case intOp(e.Op):
			return g.binInt(e.Op, g.eval(e.X), g.eval(e.Y))
		case e.Op >= ir.AddF && e.Op <= ir.GeF:
			return g.binF(e.Op, g.eval(e.X), g.eval(e.Y))
		}
	case ir.Un:
		return g.unary(e.Op, g.eval(e.X))
	case ir.SetCmp:
		return g.setCmp(e)
	}
	g.unsupported(fmt.Sprintf("expression %s", e))
	return nil
}

// intOp meldet, ob op ein zweistelliger Ganzzahloperator ist (32 oder 64 Bit).
func intOp(op ir.Op) bool {
	return op <= ir.GeI || op >= ir.AddL && op <= ir.GeL || op >= ir.LtU && op <= ir.RemUL
}

// wideOp meldet, ob ein Ganzzahloperator mit 64 Bit rechnet.
func wideOp(op ir.Op) bool {
	return op >= ir.AddL && op <= ir.GeL || op >= ir.LtUL && op <= ir.RemUL
}

// narrowOp liefert zum 64-Bit-Operator den mit 32 Bit (für gemeinsame
// Tabellen).
func narrowOp(op ir.Op) ir.Op {
	switch {
	case op >= ir.AddL && op <= ir.GeL:
		return op - ir.AddL + ir.AddI
	case op >= ir.LtUL && op <= ir.RemUL:
		return op - ir.LtUL + ir.LtU
	}
	return op
}

// addrOf liefert die Adresse einer Variable.
func (g *gen) addrOf(v *ir.Var) *val {
	if v.Storage == ir.Global {
		return g.constVal(v.Offset, ir.I64)
	}
	off := g.layouts[v.Owner].off[v]
	if v.Owner == g.fn {
		if v.Storage == ir.Indirect {
			return g.memVal(ir.I64, At(RBP, off), ir.MemI64)
		}
		r := g.regVal(g.alloc(maskAll), ir.I64)
		g.a.Lea(r.r, At(RBP, off))
		return r
	}
	base := g.frameBaseVal(v.Owner)
	if v.Storage == ir.Indirect {
		g.a.Load64(base.r, At(base.r, off))
	} else {
		g.a.Lea(base.r, At(base.r, off))
	}
	return base
}

func fits32(v int64) bool { return v == int64(int32(v)) }

// addrMem liefert den Speicheroperanden für die Adresse addr+off; Adressen
// in .data (RIP-relativ) und Variablen im eigenen Frame brauchen kein
// Register. Sonst gehört das Register dem gelieferten Wert. Mit Optimierung
// wird bei base + i*s (etwa ein Array-Element) der Index im Register mit s
// multipliziert (shl, lea) und Basis, Untergrenze und Versatz gehen in den
// Operanden [r+disp] (wie x86, Etappe 33).
func (g *gen) addrMem(addr ir.Expr, off int64) (Mem, *val) {
	switch e := addr.(type) {
	case ir.Int64Const:
		if m, ok := g.dataAddr(e.V + off); ok {
			return m, nil
		}
	case ir.Addr:
		v := e.Var
		if v.Storage == ir.Global {
			if fits32(v.Offset - g.m.DataBase + off) {
				return g.globalMem(v).Off(int32(off)), nil
			}
		} else if v.Owner == g.fn && v.Storage != ir.Indirect && fits32(int64(g.fr.off[v])+off) {
			return At(RBP, g.fr.off[v]+int32(off)), nil
		}
	case ir.Bin:
		if c, ok := e.Y.(ir.Int64Const); ok && e.Op == ir.AddL && fits32(off+c.V) {
			return g.addrMem(e.X, off+c.V)
		}
		if i, s, ok := scaledIndex(e.Y); ok && e.Op == ir.AddL && !g.opts.NoOptimize {
			ie, d := indexOffset(i)
			if fits32(off + d*int64(s)) {
				return g.scaledAddr(e.X, ie, s, off+d*int64(s))
			}
		}
	}
	v := g.evalNoLea(addr)
	r := g.readReg(v, maskAll)
	if !fits32(off) {
		v.src = nil
		r = g.toReg(v, maskAll)
		pin(v)
		t := g.alloc(maskAll)
		unpin(v)
		g.a.MovRI64(t, off)
		g.a.AluRR64(ADD, r, t)
		off = 0
	}
	return At(r, int32(off)), v
}

// evalNoLea wertet e aus, ohne base + i*s über addrMem zu zerlegen (das
// hat addrMem schon versucht).
func (g *gen) evalNoLea(e ir.Expr) *val {
	if b, ok := e.(ir.Bin); ok && intOp(b.Op) {
		return g.binInt(b.Op, g.eval(b.X), g.eval(b.Y))
	}
	return g.eval(e)
}

// scaledAddr liefert [base + ie*s + off]: Basis zuerst, wie bei der
// Auswertung von Bin; der Index wird im Register mit s multipliziert, dann
// die Basis addiert.
func (g *gen) scaledAddr(baseExpr, ie ir.Expr, s int32, off int64) (Mem, *val) {
	m, base := g.addrMem(baseExpr, off)
	if m.Scale != 0 || m.Abs {
		// die Basis hat selbst schon einen Index oder eine absolute Adresse
		// (etwa A + I*2 + J*3): erst ausrechnen
		m, base = g.flattenMem(m, base)
	}
	pin(base)
	iv := g.eval(ie)
	unpin(base)
	// Index mit Skala im Operanden (Etappe 40), wenn höchstens ein eigenes
	// Register übrig bleibt: [index*s+A] mit absoluter Adresse,
	// [rbp+index*s+d] oder [base+index*s+d] mit einer Registervariable
	if (s == 1 || s == 2 || s == 4 || s == 8) && iv.vt == ir.I64 && g.sibIndex {
		am, abs := g.absMem(m)
		switch {
		case base == nil && (abs || m.HasBase):
			if abs {
				m = am
			}
			ir := g.readReg(iv, maskAll)
			return m.WithIndex(ir, uint8(s)), iv
		case base != nil && (base.loc == lRVar || iv.loc == lRVar):
			pin(base)
			ir := g.readReg(iv, maskAll)
			unpin(base)
			m = m.WithIndex(ir, uint8(s))
			if iv.loc == lRVar {
				return m, base
			}
			return m, iv
		}
	}
	pin(base)
	r := g.toReg(iv, maskAll)
	unpin(base)
	wide := iv.vt == ir.I64
	if !g.mulConst(r, s, wide) {
		g.imulRRI(wide, r, r, s)
	}
	iv.vt = ir.I64
	switch {
	case base != nil:
		pin(iv)
		g.a.AluRR64(ADD, r, g.readReg(base, maskAll))
		unpin(iv)
		g.release(base)
		return At(r, m.Disp), iv
	case m.HasBase: // Variable im eigenen Frame
		g.a.AluRR64(ADD, r, m.Base)
		return At(r, m.Disp), iv
	}
	if am, ok := g.absMem(m); ok {
		// absolute Adresse im Operanden (Etappe 40)
		am.Base, am.HasBase = r, true
		return am, iv
	}
	// RIP-relativ (globale Variable): Adresse ohne Versatz mit lea holen
	pin(iv)
	t := g.alloc(maskAll)
	unpin(iv)
	disp := m.Disp
	m.Disp = 0
	g.a.Lea(t, m)
	g.a.AluRR64(ADD, r, t)
	return At(r, disp), iv
}

// flattenMem rechnet die Adresse von m mit lea in ein eigenes Register
// (das von base, wenn es eines hat) und liefert [r+0].
func (g *gen) flattenMem(m Mem, base *val) (Mem, *val) {
	if base != nil && base.loc == lReg {
		base.src = nil
		base.hi0, base.pos = false, false
		g.a.Lea(base.r, m)
		return At(base.r, 0), base
	}
	pin(base)
	t := g.regVal(g.alloc(maskAll), ir.I64)
	unpin(base)
	g.a.Lea(t.r, m)
	g.release(base)
	return At(t.r, 0), t
}

// scaledIndex erkennt i*s mit konstantem s ≠ 0 (32 Bit mit Vorzeichen) als
// Index.
func scaledIndex(e ir.Expr) (ir.Expr, int32, bool) {
	b, ok := e.(ir.Bin)
	if !ok {
		return nil, 0, false
	}
	switch c := b.Y.(type) {
	case ir.IntConst:
		if b.Op == ir.MulI && c.V != 0 {
			return b.X, c.V, true
		}
	case ir.Int64Const:
		if b.Op == ir.MulL && c.V != 0 && fits32(c.V) {
			return b.X, int32(c.V), true
		}
	}
	return nil, 0, false
}

// indexOffset zerlegt i ± c1 ± c2 … (etwa Index minus Untergrenze) in i und
// die Summe der Konstanten (64 Bit; Adressen rechnen modulo 2^64).
func indexOffset(e ir.Expr) (ir.Expr, int64) {
	d := int64(0)
	for {
		b, ok := e.(ir.Bin)
		if !ok {
			return e, d
		}
		c, ok := b.Y.(ir.Int64Const)
		if !ok || !fits32(c.V) {
			return e, d
		}
		switch b.Op {
		case ir.AddL:
			d += c.V
		case ir.SubL:
			d -= c.V
		default:
			return e, d
		}
		if !fits32(d) {
			return e, d - c.V // nicht weiter zerlegen
		}
		e = b.X
	}
}

// leaVal berechnet eine Adresse base + i*s wie addrMem (Etappe 33).
func (g *gen) leaVal(e ir.Expr) *val {
	m, v := g.addrMem(e, 0)
	if v != nil && v.loc == lReg {
		v.src = nil
		v.hi0, v.pos = false, false
		if m.Disp != 0 || m.Scale != 0 || m.Abs || !m.HasBase || m.Base != v.r {
			g.a.Lea(v.r, m)
		}
		return v
	}
	// kein eigenes Register (Registervariable, Adresse ohne Register)
	pin(v)
	t := g.regVal(g.alloc(maskAll), ir.I64)
	unpin(v)
	g.a.Lea(t.r, m)
	g.release(v)
	return t
}

// ---------------------------------------------------------------------------
// Ganzzahlen (32 und 64 Bit)

var aluOps = map[ir.Op]Alu{ir.AddI: ADD, ir.SubI: SUB, ir.AndI: AND, ir.OrI: OR, ir.XorI: XOR}

var cmpConds = map[ir.Op]Cond{
	ir.EqI: CondE, ir.NeI: CondNE, ir.LtI: CondL, ir.LeI: CondLE, ir.GtI: CondG, ir.GeI: CondGE,
	ir.LtU: CondB, ir.LeU: CondBE, ir.GtU: CondA, ir.GeU: CondAE,
}

// cmpCond liefert die Bedingung eines Ganzzahlvergleichs (32 oder 64 Bit).
func cmpCond(op ir.Op) (Cond, bool) {
	c, ok := cmpConds[narrowOp(op)]
	return c, ok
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
	switch narrowOp(op) {
	case ir.AddI, ir.MulI, ir.AndI, ir.OrI, ir.XorI:
		return true
	}
	return false
}

// Befehle in 32- oder 64-Bit-Form.

func (g *gen) aluRR(w bool, op Alu, d, s Reg) {
	if w {
		g.a.AluRR64(op, d, s)
	} else {
		g.a.AluRR32(op, d, s)
	}
}

func (g *gen) aluRI(w bool, op Alu, r Reg, v int32) {
	if w {
		g.a.AluRI64(op, r, v)
	} else {
		g.a.AluRI32(op, r, v)
	}
}

func (g *gen) aluRM(w bool, op Alu, r Reg, m Mem) {
	if w {
		g.a.AluRM64(op, r, m)
	} else {
		g.a.AluRM32(op, r, m)
	}
}

func (g *gen) imulRR(w bool, d, s Reg) {
	if w {
		g.a.Imul64(d, s)
	} else {
		g.a.Imul32(d, s)
	}
}

func (g *gen) imulRM(w bool, r Reg, m Mem) {
	if w {
		g.a.ImulRM64(r, m)
	} else {
		g.a.ImulRM32(r, m)
	}
}

func (g *gen) imulRRI(w bool, d, s Reg, v int32) {
	if w {
		g.a.ImulRRI64(d, s, v)
	} else {
		g.a.ImulRRI32(d, s, v)
	}
}

func (g *gen) shiftRI(w bool, op Shift, r Reg, n uint8) {
	if w {
		g.a.ShiftRI64(op, r, n)
	} else {
		g.a.ShiftRI32(op, r, n)
	}
}

func (g *gen) shiftCL(w bool, op Shift, r Reg) {
	if w {
		g.a.ShiftCL64(op, r)
	} else {
		g.a.ShiftCL32(op, r)
	}
}

func (g *gen) neg(w bool, r Reg) {
	if w {
		g.a.Neg64(r)
	} else {
		g.a.Neg32(r)
	}
}

func (g *gen) test(w bool, x, y Reg) {
	if w {
		g.a.Test64(x, y)
	} else {
		g.a.Test32(x, y)
	}
}

func (g *gen) movRR(w bool, d, s Reg) {
	if w {
		g.a.MovRR64(d, s)
	} else {
		g.a.MovRR32(d, s)
	}
}

func (g *gen) binInt(op ir.Op, x, y *val) *val {
	a := &g.a
	w := wideOp(op)
	if c, ok := cmpCond(op); ok {
		c, cmp := g.cmpI(x, y, c)
		return g.boolResult(c, cmp, x, y)
	}
	switch narrowOp(op) {
	case ir.DivI, ir.RemI:
		return g.divS(op, x, y)
	case ir.DivU, ir.RemU:
		return g.divU(op, x, y)
	case ir.ShlI, ir.ShrI:
		sh := SHL
		if narrowOp(op) == ir.ShrI {
			sh = SHR
		}
		if y.loc == lConst {
			r := g.toReg(x, maskAll)
			mask := int64(31)
			if w {
				mask = 63
			}
			if n := uint8(y.c & mask); n != 0 {
				g.shiftRI(w, sh, r, n)
			}
			g.release(y)
			return x
		}
		g.fix(y, RCX)
		pin(y)
		r := g.toReg(x, maskAll&^bit(RCX))
		unpin(y)
		g.shiftCL(w, sh, r)
		g.release(y)
		return x
	}
	if narrowOp(op) == ir.SubI && x.loc == lConst && x.c == 0 && !g.opts.NoOptimize {
		r := g.toReg(y, maskAll) // 0 - y
		g.neg(w, r)
		g.release(x)
		return y
	}
	if commutative(op) && x.loc == lConst && y.loc != lConst {
		x, y = y, x
	}
	if narrowOp(op) == ir.MulI && x.loc == lRVar && y.loc == lConst && (!w || fits32(y.c)) && !g.opts.NoOptimize {
		// imul r, x, imm statt Kopie und imul (Registervariable x)
		r := g.alloc(maskAll)
		g.mulConstFrom(r, x.r, int32(y.c), w)
		res := g.regVal(r, x.vt)
		g.release(x)
		g.release(y)
		return res
	}
	pin(y)
	r := g.toReg(x, maskAll)
	pin(x)
	imm, isImm, m, isMem, ry := g.operand(y, maskAll)
	unpin(x, y)
	if narrowOp(op) == ir.MulI {
		switch {
		case isImm && !g.opts.NoOptimize && g.mulConst(r, imm, w):
		case isImm:
			g.imulRRI(w, r, r, imm)
		case isMem:
			g.imulRM(w, r, m)
		default:
			g.imulRR(w, r, ry)
		}
	} else {
		alu, ok := aluOps[narrowOp(op)]
		if !ok {
			g.unsupported("operator " + op.String())
		}
		switch {
		case isImm:
			g.aluRI(w, alu, r, imm)
		case isMem:
			g.aluRM(w, alu, r, m)
		default:
			g.aluRR(w, alu, r, ry)
		}
	}
	_ = a
	g.release(y)
	return x
}

// mulConst multipliziert r mit der Konstante k ohne imul, wenn es kürzer
// geht (Etappe 33): 0, ±1, ±2^n, 3, 5, 9. Die unteren Bits sind dieselben
// wie bei imul, auch bei Überlauf.
func (g *gen) mulConst(r Reg, k int32, w bool) bool {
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
			g.aluRR(w, ADD, r, r)
		default:
			g.shiftRI(w, SHL, r, n)
		}
	}
	switch k {
	case 0:
		a.AluRR32(XOR, r, r)
		return true
	case 3, 5, 9:
		a.Lea(r, At(r, 0).WithIndex(r, uint8(k-1)))
		return true
	}
	if n, ok := pow(uint32(k)); ok && (k > 0 || !w) {
		shift(n)
		return true
	}
	if k == math.MinInt32 {
		return false
	}
	if n, ok := pow(uint32(-k)); ok {
		shift(n)
		g.neg(w, r)
		return true
	}
	return false
}

// mulConstFrom multipliziert src (bleibt unverändert) mit k nach r:
// lea bei 3, 5, 9, Kopie und mulConst bei 0 und ±2^n, sonst imul r, src, k.
func (g *gen) mulConstFrom(r, src Reg, k int32, w bool) {
	switch {
	case k == 3 || k == 5 || k == 9:
		g.a.Lea(r, At(src, 0).WithIndex(src, uint8(k-1)))
		return
	case k == 0:
		g.a.AluRR32(XOR, r, r)
		return
	}
	u := uint32(k)
	if k < 0 {
		u = uint32(-k)
	}
	if u&(u-1) == 0 {
		// ±2^n: Kopie und Schieben (mulConst lehnt Sonderfälle ab)
		g.movRR(w, r, src)
		if g.mulConst(r, k, w) {
			return
		}
		g.imulRRI(w, r, r, k)
		return
	}
	g.imulRRI(w, r, src, k)
}

// cmpI bereitet den Vergleich x ? y vor: Die Operanden stehen danach fest
// (festgehalten), cmp erzeugt den Befehl. Der Aufrufer gibt beide frei.
func (g *gen) cmpI(x, y *val, c Cond) (Cond, func()) {
	w := x.vt == ir.I64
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
			g.test(w, r, r)
		case isImm:
			g.aluRI(w, CMP, r, imm)
		case isMem:
			g.aluRM(w, CMP, r, m)
		default:
			g.aluRR(w, CMP, r, ry)
		}
	}
}

// cmpMemImm prüft, ob sich x c y als cmp [m],imm schreiben lässt (Etappe
// 34): x liegt im Speicher, y ist eine Konstante im Wertebereich des
// Speichertyps (wie x86, dazu Int64 mit imm32).
func (g *gen) cmpMemImm(x, y *val, c Cond) (size int, cc Cond, ok bool) {
	if g.opts.NoOptimize || x.loc != lMem || y.loc != lConst {
		return 0, c, false
	}
	k := y.c
	if x.vt == ir.I64 {
		return 8, c, x.mt == ir.MemI64 && fits32(k)
	}
	if x.vt != ir.I32 {
		return 0, c, false
	}
	k = int64(int32(k))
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
	res := g.regVal(g.alloc(maskAll), ir.I32)
	a.AluRR32(XOR, res.r, res.r)
	cmp()
	a.Setcc(c, res.r)
	for _, v := range ops {
		unpin(v)
		g.release(v)
	}
	return res
}

// divS: div und mod mit Vorzeichen (idiv, 32 oder 64 Bit). x div -1 ist -x
// (beim kleinsten Wert Laufzeitfehler 207 wie unter wasip1), x mod -1 ist 0;
// idiv würde dort eine Ausnahme auslösen. Divisor 0 prüft die IR vorher.
func (g *gen) divS(op ir.Op, x, y *val) *val {
	a := &g.a
	w := wideOp(op)
	rem := narrowOp(op) == ir.RemI
	if y.loc == lConst && (y.c == -1 || !w && int32(y.c) == -1) {
		g.release(y)
		if rem {
			g.release(x)
			return g.constVal(0, x.vt)
		}
		r := g.toReg(x, maskAll)
		g.neg(w, r)
		a.Jcc(CondO, g.trap(207))
		return x
	}
	if y.loc == lConst && y.c != 0 && !g.opts.NoOptimize && (!w || fits32(y.c)) {
		g.release(y)
		return g.divConstS(op, x, y.c)
	}
	isConst := y.loc == lConst
	g.fix(x, RAX)
	pin(x)
	g.evict(RDX)
	d := g.regVal(RDX, x.vt)
	pin(d)
	ry := g.toReg(y, maskAll&^(bit(RAX)|bit(RDX)))
	unpin(x, d)
	done := a.NewLabel()
	if !isConst {
		normal := a.NewLabel()
		g.aluRI(w, CMP, ry, -1)
		a.Jcc(CondNE, normal)
		if !rem {
			g.neg(w, RAX)
			a.Jcc(CondO, g.trap(207))
		} else {
			a.AluRR32(XOR, RDX, RDX)
		}
		a.Jmp(done)
		a.Bind(normal)
	}
	if w {
		a.Cqo()
		a.Idiv64(ry)
	} else {
		a.Cdq()
		a.Idiv32(ry)
	}
	a.Bind(done)
	g.release(y)
	if !rem {
		g.release(d)
		return x
	}
	g.release(x)
	return d
}

// divU: div und mod ohne Vorzeichen (LongWord, QWord): rdx = 0, div.
func (g *gen) divU(op ir.Op, x, y *val) *val {
	a := &g.a
	w := wideOp(op)
	rem := narrowOp(op) == ir.RemU
	if y.loc == lConst && y.c != 0 && !g.opts.NoOptimize && (!w || y.c > 0 && fits32(y.c) || y.c&(y.c-1) == 0) {
		g.release(y)
		return g.divConstU(op, x, y.c)
	}
	g.fix(x, RAX)
	pin(x)
	g.evict(RDX)
	d := g.regVal(RDX, x.vt)
	pin(d)
	ry := g.toReg(y, maskAll&^(bit(RAX)|bit(RDX)))
	unpin(x, d)
	a.AluRR32(XOR, RDX, RDX)
	if w {
		a.Div64(ry)
	} else {
		a.Div32(ry)
	}
	g.release(y)
	if !rem {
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
	case ir.EqzI, ir.EqzL:
		w := op == ir.EqzL
		r := g.toReg(x, maskAll)
		pin(x)
		return g.boolResult(CondE, func() { g.test(w, r, r) }, x)
	case ir.Ext8:
		r := g.toReg(x, maskAll)
		a.MovsxRR8(r, r)
		return x
	case ir.Ext16:
		r := g.toReg(x, maskAll)
		a.MovsxRR16(r, r)
		return x
	case ir.WrapL:
		switch x.loc {
		case lConst:
			x.c = int64(int32(x.c))
		case lMem:
			x.mt = ir.MemI32 // untere 4 Byte (Little Endian)
		}
		x.vt = ir.I32
		return x
	case ir.ExtS64, ir.ExtU64:
		if x.loc == lConst {
			c := int64(int32(x.c))
			if op == ir.ExtU64 {
				c = int64(uint32(x.c))
			}
			return g.constVal(c, ir.I64)
		}
		if x.loc == lMem && (op == ir.ExtU64 || x.mt == ir.MemU8 || x.mt == ir.MemU16) {
			// Laden in 32 Bit setzt die oberen Bits auf 0; nach Byte und
			// Word ohne Vorzeichen sind beide Erweiterungen gleich
			g.toReg(x, maskAll)
			x.vt = ir.I64
			return x
		}
		if x.loc == lMem && x.mt == ir.MemI32 {
			x.src = nil
			pin(x)
			r := g.alloc(maskAll)
			unpin(x)
			a.Movsxd(r, x.m)
			g.freeSlot(x)
			x.loc, x.r, x.vt = lReg, r, ir.I64
			g.own(r, x)
			return x
		}
		if x.loc == lRVar {
			// aus der Registervariable in ein eigenes Register erweitern
			r := g.alloc(maskAll)
			if op == ir.ExtS64 {
				a.MovsxdRR(r, x.r)
			} else {
				a.MovRR32(r, x.r)
			}
			x.loc, x.r, x.vt = lReg, r, ir.I64
			x.hi0, x.pos = false, false
			g.own(r, x)
			return x
		}
		if x.loc == lReg && !g.opts.NoOptimize && (x.pos || x.hi0 && op == ir.ExtU64) {
			x.src = nil
			x.hi0, x.pos = false, false
			x.vt = ir.I64
			return x
		}
		r := g.toReg(x, maskAll)
		if op == ir.ExtS64 {
			a.MovsxdRR(r, r)
		} else {
			a.MovRR32(r, r)
		}
		x.vt = ir.I64
		return x
	case ir.IntToF, ir.LToF:
		w := op == ir.LToF
		pin(x)
		xr := g.allocX()
		res := g.newX(xr, ir.F64)
		unpin(x)
		a.SseRR(XORPD, uint8(xr), uint8(xr)) // keine Abhängigkeit vom alten Inhalt
		if x.loc == lMem && (w && x.mt == ir.MemI64 || !w && x.mt == ir.MemI32) {
			if w {
				a.SseRM64(CVTSI2SD, uint8(xr), x.m)
			} else {
				a.SseRM(CVTSI2SD, uint8(xr), x.m)
			}
		} else {
			pin(res)
			r := g.readReg(x, maskAll)
			unpin(res)
			if w {
				a.SseRR64(CVTSI2SD, uint8(xr), uint8(r))
			} else {
				a.SseRR(CVTSI2SD, uint8(xr), uint8(r))
			}
		}
		g.release(x)
		return res
	case ir.ULToF:
		// QWord (Etappe 35): ohne oberstes Bit wie Int64; sonst halbieren
		// (das unterste Bit bleibt für die Rundung erhalten), umwandeln und
		// verdoppeln – genau eine Rundung wie f64.convert_i64_u.
		r := g.toReg(x, maskAll)
		pin(x)
		t := g.regVal(g.alloc(maskAll), ir.I64)
		xr := g.allocX()
		res := g.newX(xr, ir.F64)
		unpin(x)
		big, done := a.NewLabel(), a.NewLabel()
		a.SseRR(XORPD, uint8(xr), uint8(xr))
		a.Test64(r, r)
		a.Jcc(CondS, big)
		a.SseRR64(CVTSI2SD, uint8(xr), uint8(r))
		a.Jmp(done)
		a.Bind(big)
		a.MovRR64(t.r, r)
		a.ShiftRI64(SHR, t.r, 1)
		a.AluRI32(AND, r, 1)
		a.AluRR64(OR, t.r, r)
		a.SseRR64(CVTSI2SD, uint8(xr), uint8(t.r))
		a.SseRR(ADDSD, uint8(xr), uint8(xr))
		a.Bind(done)
		g.release(t)
		g.release(x)
		return res
	case ir.FToInt, ir.FToIntL:
		// cvttsd2si liefert außerhalb des Bereichs den kleinsten Wert; unter
		// wasip1 ist das ein Trap (Laufzeitfehler 207). cmp r,1 läuft genau
		// beim kleinsten Wert über.
		w := op == ir.FToIntL
		vt, lim := ir.I32, float64(math.MinInt32)
		if w {
			vt, lim = ir.I64, -9223372036854775808.0
		}
		xr := g.readX(x)
		pin(x)
		res := g.regVal(g.alloc(maskAll), vt)
		unpin(x)
		if w {
			a.SseRR64(CVTTSD2SI, uint8(res.r), uint8(xr))
		} else {
			a.SseRR(CVTTSD2SI, uint8(res.r), uint8(xr))
		}
		ok := a.NewLabel()
		g.aluRI(w, CMP, res.r, 1)
		a.Jcc(CondNO, ok)
		a.SseRM(UCOMISD, uint8(xr), g.constF64(lim))
		a.Jcc(CondP, g.trap(207))
		a.Jcc(CondNE, g.trap(207))
		a.Bind(ok)
		g.release(x)
		return res
	case ir.FToL:
		// wie Comp beim Speichern: gerundet (zur geraden), außerhalb des
		// Bereichs und für NaN $8000000000000000
		xr := g.readX(x)
		pin(x)
		res := g.regVal(g.alloc(maskAll), ir.I64)
		unpin(x)
		a.SseRR64(CVTSD2SI, uint8(res.r), uint8(xr))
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
		return g.truncF(x)
	}
	g.unsupported("operator " + op.String())
	return nil
}

// truncF schneidet zur Null hin ab (f64.trunc) mit SSE2: Ab 2^52 (und NaN)
// ist der Wert schon ganz; sonst über cvttsd2si/cvtsi2sd in 64 Bit, mit dem
// Vorzeichen von x (auch -0).
func (g *gen) truncF(x *val) *val {
	a := &g.a
	xr := g.toX(x)
	pin(x)
	t := g.newX(g.allocX(), ir.F64)
	pin(t)
	r := g.regVal(g.alloc(maskAll), ir.I64)
	unpin(x, t)
	done := a.NewLabel()
	a.SseRR(MOVAPD, uint8(t.x), uint8(xr))
	a.SseRM(ANDPD, uint8(t.x), g.mask128(1<<63-1))
	a.SseRM(UCOMISD, uint8(t.x), g.constF64(1<<52))
	a.Jcc(CondAE, done)
	a.Jcc(CondP, done) // NaN
	a.SseRR64(CVTTSD2SI, uint8(r.r), uint8(xr))
	a.SseRR64(CVTSI2SD, uint8(t.x), uint8(r.r))
	a.SseRM(ANDPD, uint8(xr), g.mask128(1<<63))
	a.SseRR(ORPD, uint8(xr), uint8(t.x))
	a.Bind(done)
	g.release(r)
	g.release(t)
	return x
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
	res := g.regVal(g.alloc(maskAll), ir.I32)
	unpin(x, y)
	r := res.r
	switch op {
	case ir.EqF, ir.NeF:
		done := a.NewLabel()
		if op == ir.EqF {
			a.AluRR32(XOR, r, r)
		} else {
			a.MovRI32(r, 1)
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
		a.AluRR32(XOR, r, r)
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
	res := g.regVal(g.alloc(maskAll), ir.I32)
	a.SseRR(PMOVMSKB, uint8(res.r), result)
	for _, v := range xs {
		g.release(v)
	}
	// alle 16 Bytes gleich → Maske $FFFF → 1, sonst 0
	a.AluRI32(XOR, res.r, 0xFFFF)
	a.AluRI32(CMP, res.r, 1)
	a.AluRR32(SBB, res.r, res.r)
	a.Neg32(res.r)
	return res
}
