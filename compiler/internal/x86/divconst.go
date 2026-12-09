package x86

import (
	"math/bits"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Division durch Konstanten (Etappe 34): Zweierpotenzen über Schieben,
// sonst Multiplikation mit einer „magischen Zahl“ und Schieben (Hacker's
// Delight, Kap. 10; Granlund/Montgomery). Der Rest ist x - q*d. Divisor 0
// bleibt bei idiv/div (Ausnahme, Laufzeitfehler 200), -1 bei divI.

// magicS liefert Faktor M und Schiebeweite s für die Division mit
// Vorzeichen durch d (d ∉ {-1, 0, 1}, keine Zweierpotenz nötig):
// q = hi(M*x) (+x bei d > 0 und M < 0, -x bei d < 0 und M > 0) >> s, dann +1
// bei negativem Ergebnis (Rundung zur 0). Hacker's Delight, Abb. 10–1.
func magicS(d int32) (m int32, s uint8) {
	const two31 = uint32(1) << 31
	ad := uint32(d)
	if d < 0 {
		ad = -ad
	}
	t := two31 + uint32(d)>>31
	anc := t - 1 - t%ad
	p := 31
	q1, r1 := two31/anc, two31-two31/anc*anc
	q2, r2 := two31/ad, two31-two31/ad*ad
	for {
		p++
		q1, r1 = 2*q1, 2*r1
		if r1 >= anc {
			q1++
			r1 -= anc
		}
		q2, r2 = 2*q2, 2*r2
		if r2 >= ad {
			q2++
			r2 -= ad
		}
		delta := ad - r2
		if !(q1 < delta || q1 == delta && r1 == 0) {
			break
		}
	}
	m = int32(q2 + 1)
	if d < 0 {
		m = -m
	}
	return m, uint8(p - 32)
}

// magicU liefert Faktor M, Schiebeweite s und ob ein 33. Bit nötig ist
// (add) für die Division ohne Vorzeichen durch d (d ≥ 2, keine
// Zweierpotenz): ohne add q = hi(M*x) >> s, mit add
// q = ((x - hi) >> 1 + hi) >> (s-1). Hacker's Delight, Abb. 10–2.
func magicU(d uint32) (m uint32, s uint8, add bool) {
	p := 31
	nc := ^uint32(0) - (-d)%d
	q1, r1 := uint32(0x80000000)/nc, uint32(0x80000000)-uint32(0x80000000)/nc*nc
	q2, r2 := uint32(0x7FFFFFFF)/d, uint32(0x7FFFFFFF)-uint32(0x7FFFFFFF)/d*d
	for {
		p++
		if r1 >= nc-r1 {
			q1, r1 = 2*q1+1, 2*r1-nc
		} else {
			q1, r1 = 2*q1, 2*r1
		}
		if r2+1 >= d-r2 {
			if q2 >= 0x7FFFFFFF {
				add = true
			}
			q2, r2 = 2*q2+1, 2*r2+1-d
		} else {
			if q2 >= 0x80000000 {
				add = true
			}
			q2, r2 = 2*q2, 2*r2+1
		}
		delta := d - 1 - r2
		if !(p < 64 && (q1 < delta || q1 == delta && r1 == 0)) {
			break
		}
	}
	return q2 + 1, uint8(p - 32), add
}

// log2 liefert k für u = 2^k (k ≥ 1).
func log2(u uint32) (uint8, bool) {
	if u < 2 || u&(u-1) != 0 {
		return 0, false
	}
	return uint8(bits.TrailingZeros32(u)), true
}

// mulHigh berechnet edx = obere 32 Bit von M * r (mit oder ohne
// Vorzeichen); eax und edx sind danach als Werte belegt, die der Aufrufer
// freigibt. r darf nicht eax oder edx sein.
func (g *gen) mulHigh(r Reg, m int32, signed bool) (eaxV, edxV *val) {
	a := &g.a
	g.evict(EAX)
	eaxV = g.regVal(EAX)
	g.evict(EDX)
	edxV = g.regVal(EDX)
	a.MovRI(EAX, m)
	if signed {
		a.ImulR(r)
	} else {
		a.MulR(r)
	}
	return eaxV, edxV
}

// divConstI übersetzt x div d bzw. x mod d mit Vorzeichen für eine
// Konstante d ∉ {-1, 0} (Etappe 34) und verbraucht x.
func (g *gen) divConstI(op ir.Op, x *val, d int32) *val {
	a := &g.a
	if d == 1 {
		if op == ir.DivI {
			return x
		}
		g.release(x)
		return g.constVal(0, ir.I32)
	}
	ad := uint32(d)
	if d < 0 {
		ad = -ad
	}
	if k, ok := log2(ad); ok {
		// t = x + (x < 0 ? 2^k - 1 : 0); q = t sar k (Rundung zur 0)
		r := g.toReg(x, maskAll)
		pin(x)
		t := g.regVal(g.alloc(maskAll))
		unpin(x)
		a.MovRR(t.r, r)
		if k > 1 {
			a.ShiftRI(SAR, t.r, 31)
		}
		a.ShiftRI(SHR, t.r, 32-k)
		a.AluRR(ADD, t.r, r)
		if op == ir.DivI {
			a.ShiftRI(SAR, t.r, k)
			if d < 0 {
				a.Neg(t.r)
			}
			g.release(x)
			return t
		}
		// x mod ±2^k = x - (t and -2^k), Vorzeichen von x
		a.AluRI(AND, t.r, int32(-int64(ad)))
		a.AluRR(SUB, r, t.r)
		g.release(t)
		return x
	}
	m, s := magicS(d)
	r := g.toReg(x, maskAll&^(bit(EAX)|bit(EDX)))
	pin(x)
	eaxV, edxV := g.mulHigh(r, m, true)
	unpin(x)
	switch {
	case d > 0 && m < 0:
		a.AluRR(ADD, EDX, r)
	case d < 0 && m > 0:
		a.AluRR(SUB, EDX, r)
	}
	if s > 0 {
		a.ShiftRI(SAR, EDX, s)
	}
	a.MovRR(EAX, EDX)
	a.ShiftRI(SHR, EAX, 31)
	a.AluRR(ADD, EDX, EAX)
	g.release(eaxV)
	if op == ir.DivI {
		g.release(x)
		return edxV
	}
	g.mulBy(EDX, d)
	a.AluRR(SUB, r, EDX)
	g.release(edxV)
	return x
}

// mulBy multipliziert r mit der Konstante k.
func (g *gen) mulBy(r Reg, k int32) {
	if !g.mulConst(r, k) {
		g.a.ImulRRI(r, r, k)
	}
}

// divConstU übersetzt x div d bzw. x mod d ohne Vorzeichen für eine
// Konstante d ≠ 0 (Etappe 34) und verbraucht x.
func (g *gen) divConstU(op ir.Op, x *val, d uint32) *val {
	a := &g.a
	if d == 1 {
		if op == ir.DivU {
			return x
		}
		g.release(x)
		return g.constVal(0, ir.I32)
	}
	if k, ok := log2(d); ok {
		r := g.toReg(x, maskAll)
		if op == ir.DivU {
			a.ShiftRI(SHR, r, k)
		} else {
			a.AluRI(AND, r, int32(d-1))
		}
		return x
	}
	if d > 0x80000000 && op == ir.DivU {
		// Quotient 0 oder 1: x >= d
		r := g.toReg(x, maskAll)
		pin(x)
		res := g.regVal(g.alloc(maskByte))
		unpin(x)
		a.AluRR(XOR, res.r, res.r)
		a.AluRI(CMP, r, int32(d))
		a.Setcc(CondAE, res.r)
		g.release(x)
		return res
	}
	m, s, add := magicU(d)
	r := g.toReg(x, maskAll&^(bit(EAX)|bit(EDX)))
	pin(x)
	eaxV, edxV := g.mulHigh(r, int32(m), false)
	unpin(x)
	q := EDX
	if add {
		a.MovRR(EAX, r)
		a.AluRR(SUB, EAX, EDX)
		a.ShiftRI(SHR, EAX, 1)
		a.AluRR(ADD, EAX, EDX)
		if s > 1 {
			a.ShiftRI(SHR, EAX, s-1)
		}
		q = EAX
	} else if s > 0 {
		a.ShiftRI(SHR, EDX, s)
	}
	if op == ir.DivU {
		g.release(x)
		if q == EAX {
			g.release(edxV)
			return eaxV
		}
		g.release(eaxV)
		return edxV
	}
	g.mulBy(q, int32(d))
	a.AluRR(SUB, r, q)
	g.release(eaxV)
	g.release(edxV)
	return x
}
