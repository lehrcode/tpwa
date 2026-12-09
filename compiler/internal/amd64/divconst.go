package amd64

import (
	"math/bits"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Division durch Konstanten (wie x86, Etappe 34; hier auch mit 64 Bit):
// Zweierpotenzen über Schieben, sonst Multiplikation mit einer „magischen
// Zahl“ und Schieben (Hacker's Delight, Kap. 10; Granlund/Montgomery). Der
// Rest ist x - q*d. Divisor 0 prüft die IR, -1 behandelt divS.

// magicS liefert Faktor M und Schiebeweite s für die Division mit
// Vorzeichen durch d mit w Bit (32 oder 64; d ∉ {-1, 0, 1}):
// q = hi(M*x) (+x bei d > 0 und M < 0, -x bei d < 0 und M > 0) >> s, dann +1
// bei negativem Ergebnis (Rundung zur 0). Hacker's Delight, Abb. 10–1.
func magicS(d int64, w uint) (m int64, s uint8) {
	top := uint64(1) << (w - 1)
	mask := top<<1 - 1 // w Bit (bei 64: alle)
	ud := uint64(d) & mask
	ad := ud
	if d < 0 {
		ad = -ud & mask
	}
	t := top + ud>>(w-1)
	anc := t - 1 - t%ad
	p := int(w - 1)
	q1, r1 := top/anc, top-top/anc*anc
	q2, r2 := top/ad, top-top/ad*ad
	for {
		p++
		q1, r1 = 2*q1&mask, 2*r1&mask
		if r1 >= anc {
			q1++
			r1 -= anc
		}
		q2, r2 = 2*q2&mask, 2*r2&mask
		if r2 >= ad {
			q2++
			r2 -= ad
		}
		delta := ad - r2
		if !(q1 < delta || q1 == delta && r1 == 0) {
			break
		}
	}
	mu := (q2 + 1) & mask
	if d < 0 {
		mu = -mu & mask
	}
	// mit Vorzeichen auf 64 Bit erweitern
	m = int64(mu<<(64-w)) >> (64 - w)
	return m, uint8(p - int(w))
}

// magicU liefert Faktor M, Schiebeweite s und ob ein zusätzliches Bit nötig
// ist (add) für die Division ohne Vorzeichen durch d mit w Bit (d ≥ 2):
// ohne add q = hi(M*x) >> s, mit add q = ((x - hi) >> 1 + hi) >> (s-1).
// Hacker's Delight, Abb. 10–2.
func magicU(d uint64, w uint) (m uint64, s uint8, add bool) {
	top := uint64(1) << (w - 1)
	mask := top<<1 - 1
	p := int(w - 1)
	nc := mask - (-d&mask)%d
	q1, r1 := top/nc, top-top/nc*nc
	q2, r2 := (top-1)/d, (top-1)-(top-1)/d*d
	for {
		p++
		if r1 >= nc-r1 {
			q1, r1 = (2*q1+1)&mask, (2*r1-nc)&mask
		} else {
			q1, r1 = 2*q1&mask, 2*r1&mask
		}
		if r2+1 >= d-r2 {
			if q2 >= top-1 {
				add = true
			}
			q2, r2 = (2*q2+1)&mask, (2*r2+1-d)&mask
		} else {
			if q2 >= top {
				add = true
			}
			q2, r2 = 2*q2&mask, (2*r2+1)&mask
		}
		delta := d - 1 - r2
		if !(p < int(2*w) && (q1 < delta || q1 == delta && r1 == 0)) {
			break
		}
	}
	return (q2 + 1) & mask, uint8(p - int(w)), add
}

// log2 liefert k für u = 2^k (k ≥ 1).
func log2(u uint64) (uint8, bool) {
	if u < 2 || u&(u-1) != 0 {
		return 0, false
	}
	return uint8(bits.TrailingZeros64(u)), true
}

// mulHigh berechnet rdx = obere Hälfte von M * r (mit oder ohne
// Vorzeichen, w Bit); rax und rdx sind danach als Werte belegt, die der
// Aufrufer freigibt. r darf nicht rax oder rdx sein.
func (g *gen) mulHigh(r Reg, m int64, signed, w bool, vt ir.ValType) (raxV, rdxV *val) {
	a := &g.a
	g.evict(RAX)
	raxV = g.regVal(RAX, vt)
	g.evict(RDX)
	rdxV = g.regVal(RDX, vt)
	if w {
		g.movConst(RAX, m, ir.I64)
	} else {
		a.MovRI32(RAX, int32(m))
	}
	switch {
	case signed && w:
		a.ImulR64(r)
	case signed:
		a.ImulR32(r)
	case w:
		a.MulR64(r)
	default:
		a.MulR32(r)
	}
	return raxV, rdxV
}

// divConstS übersetzt x div d bzw. x mod d mit Vorzeichen für eine
// Konstante d ∉ {-1, 0} (32 Bit oder 64 Bit mit d aus 32 Bit) und
// verbraucht x.
func (g *gen) divConstS(op ir.Op, x *val, d int64) *val {
	a := &g.a
	w := wideOp(op)
	div := narrowOp(op) == ir.DivI
	width := uint8(32)
	if w {
		width = 64
	} else {
		d = int64(int32(d))
	}
	if d == 1 {
		if div {
			return x
		}
		g.release(x)
		return g.constVal(0, x.vt)
	}
	ad := uint64(d)
	if d < 0 {
		ad = -ad
	}
	if k, ok := log2(ad); ok {
		// t = x + (x < 0 ? 2^k - 1 : 0); q = t sar k (Rundung zur 0)
		r := g.toReg(x, maskAll)
		pin(x)
		t := g.regVal(g.alloc(maskAll), x.vt)
		unpin(x)
		g.movRR(w, t.r, r)
		if k > 1 {
			g.shiftRI(w, SAR, t.r, width-1)
		}
		g.shiftRI(w, SHR, t.r, width-k)
		g.aluRR(w, ADD, t.r, r)
		if div {
			g.shiftRI(w, SAR, t.r, k)
			if d < 0 {
				g.neg(w, t.r)
			}
			g.release(x)
			return t
		}
		// x mod ±2^k = x - (t and -2^k), Vorzeichen von x
		g.aluRI(w, AND, t.r, int32(-int64(ad)))
		g.aluRR(w, SUB, r, t.r)
		g.release(t)
		return x
	}
	m, s := magicS(d, uint(width))
	r := g.toReg(x, maskAll&^(bit(RAX)|bit(RDX)))
	pin(x)
	raxV, rdxV := g.mulHigh(r, m, true, w, x.vt)
	unpin(x)
	switch {
	case d > 0 && m < 0:
		g.aluRR(w, ADD, RDX, r)
	case d < 0 && m > 0:
		g.aluRR(w, SUB, RDX, r)
	}
	if s > 0 {
		g.shiftRI(w, SAR, RDX, s)
	}
	g.movRR(w, RAX, RDX)
	g.shiftRI(w, SHR, RAX, width-1)
	g.aluRR(w, ADD, RDX, RAX)
	g.release(raxV)
	if div {
		g.release(x)
		return rdxV
	}
	g.mulBy(RDX, int32(d), w)
	g.aluRR(w, SUB, r, RDX)
	g.release(rdxV)
	_ = a
	return x
}

// mulBy multipliziert r mit der Konstante k.
func (g *gen) mulBy(r Reg, k int32, w bool) {
	if !g.mulConst(r, k, w) {
		g.imulRRI(w, r, r, k)
	}
}

// aluConst rechnet r op c; eine 64-Bit-Konstante, die nicht in imm32
// passt, kommt erst in ein Register (and mit $FFFFFFFF als mov r32, r32).
func (g *gen) aluConst(w bool, op Alu, r Reg, c int64) {
	switch {
	case !w || fits32(c):
		g.aluRI(w, op, r, int32(c))
	case op == AND && c == math32:
		g.a.MovRR32(r, r)
	default:
		t := g.alloc(maskAll &^ bit(r))
		g.movConst(t, c, ir.I64)
		g.a.AluRR64(op, r, t)
	}
}

// divConstU übersetzt x div d bzw. x mod d ohne Vorzeichen für eine
// Konstante d ≠ 0 (32 Bit oder 64 Bit mit d < 2^31) und verbraucht x.
func (g *gen) divConstU(op ir.Op, x *val, c int64) *val {
	a := &g.a
	w := wideOp(op)
	div := narrowOp(op) == ir.DivU
	width := uint(32)
	d := uint64(uint32(c))
	if w {
		width, d = 64, uint64(c)
	}
	if d == 1 {
		if div {
			return x
		}
		g.release(x)
		return g.constVal(0, x.vt)
	}
	if k, ok := log2(d); ok {
		r := g.toReg(x, maskAll)
		if div {
			g.shiftRI(w, SHR, r, k)
		} else {
			pin(x)
			g.aluConst(w, AND, r, int64(d-1))
			unpin(x)
		}
		return x
	}
	if !w && d > 0x80000000 && div {
		// Quotient 0 oder 1: x >= d
		r := g.toReg(x, maskAll)
		pin(x)
		res := g.regVal(g.alloc(maskAll), ir.I32)
		unpin(x)
		a.AluRR32(XOR, res.r, res.r)
		a.AluRI32(CMP, r, int32(uint32(d)))
		a.Setcc(CondAE, res.r)
		g.release(x)
		return res
	}
	m, s, add := magicU(d, width)
	r := g.toReg(x, maskAll&^(bit(RAX)|bit(RDX)))
	pin(x)
	raxV, rdxV := g.mulHigh(r, int64(m), false, w, x.vt)
	unpin(x)
	q := RDX
	if add {
		g.movRR(w, RAX, r)
		g.aluRR(w, SUB, RAX, RDX)
		g.shiftRI(w, SHR, RAX, 1)
		g.aluRR(w, ADD, RAX, RDX)
		if s > 1 {
			g.shiftRI(w, SHR, RAX, s-1)
		}
		q = RAX
	} else if s > 0 {
		g.shiftRI(w, SHR, RDX, s)
	}
	if div {
		g.release(x)
		if q == RAX {
			g.release(rdxV)
			return raxV
		}
		g.release(raxV)
		return rdxV
	}
	g.mulBy(q, int32(d), w)
	g.aluRR(w, SUB, r, q)
	g.release(raxV)
	g.release(rdxV)
	return x
}
