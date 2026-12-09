package x86

import (
	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Werte und Register (Etappe 24, nach dem Vorbild von TinyCC): Ein Ausdruck
// liefert einen *val, der eine Konstante, ein Speicheroperand ohne Register
// (Variable, Konstante in .rdata, ausgelagerter Wert) oder ein Register
// (Int64: zwei Register, Gleitkomma: ein SSE-Register) ist. Erst eine
// Operation, die den Wert in einem Register braucht, lädt ihn dorthin
// (toReg, toReg64, toX). Sind alle passenden Register belegt, wird der
// älteste nicht festgehaltene Wert in einen Slot des Frames ausgelagert
// (spill) und dort später als Speicheroperand benutzt. Über eine Anweisung
// hinweg bleibt nichts in Registern.

// loc ist der Ort eines Werts.
type loc uint8

const (
	lConst loc = iota // Konstante c (Gleitkomma liegt in .rdata, also lMem)
	lLabel            // Code-Adresse einer Marke (prozeduraler Wert)
	lReg              // r (Int64: r und hi; Gleitkomma: x)
	lMem              // Speicheroperand m mit Speichertyp mt, ohne Register
	// lRVar ist eine Registervariable in r (Etappe 34): nur lesen; wer den
	// Wert verändern will, holt ihn mit toReg in ein eigenes Register.
	lRVar
)

type val struct {
	vt   ir.ValType
	loc  loc
	c    int64
	lab  Label
	r    Reg
	hi   Reg
	x    XReg
	m    Mem
	mt   ir.MemType
	slot int32   // ausgelagert: Offset des Slots (sonst 0)
	src  *ir.Var // das Register hält den Wert dieser Variable (cache.go)
	pin  bool    // darf gerade nicht ausgelagert werden
	id   int     // Alter (für die Wahl beim Auslagern)
}

// Registermengen (Bitmasken über Reg).
const (
	maskAll  uint8 = 1<<EAX | 1<<ECX | 1<<EDX | 1<<EBX | 1<<ESI | 1<<EDI
	maskByte uint8 = 1<<EAX | 1<<ECX | 1<<EDX | 1<<EBX // mit 8-Bit-Teil
	// maskSaved sind die Register, die eine Routine nach stdcall erhalten
	// muss; der Prolog sichert die benutzten.
	maskSaved uint8 = 1<<EBX | 1<<ESI | 1<<EDI
)

var allocOrder = [...]Reg{EAX, ECX, EDX, EBX, ESI, EDI}

func bit(r Reg) uint8 { return 1 << r }

func (g *gen) newVal(vt ir.ValType) *val {
	g.nextID++
	return &val{vt: vt, id: g.nextID}
}

func (g *gen) constVal(c int64, vt ir.ValType) *val {
	v := g.newVal(vt)
	v.loc, v.c = lConst, c
	return v
}

func (g *gen) memVal(vt ir.ValType, m Mem, mt ir.MemType) *val {
	v := g.newVal(vt)
	v.loc, v.m, v.mt = lMem, m, mt
	return v
}

// regVal macht r (frei) zum Register eines neuen I32-Werts.
func (g *gen) regVal(r Reg) *val {
	v := g.newVal(ir.I32)
	v.loc, v.r = lReg, r
	g.own(r, v)
	return v
}

func (g *gen) own(r Reg, v *val) {
	if g.regs[r] != nil && g.regs[r] != v {
		panic("x86: Register " + r.String() + " doppelt belegt")
	}
	g.regs[r] = v
	g.cache.g[r] = nil
	if bit(r)&maskSaved != 0 {
		g.saved |= bit(r)
	}
}

// release gibt Register und Slot eines verbrauchten Werts frei.
func (g *gen) release(v *val) {
	if v == nil {
		return
	}
	if v.loc == lReg {
		switch v.vt {
		case ir.F64, ir.F32:
			g.xregs[v.x] = nil
		case ir.I64:
			g.regs[v.r], g.regs[v.hi] = nil, nil
		default:
			g.regs[v.r] = nil
		}
		g.remember(v)
	}
	g.freeSlot(v)
	v.loc = lConst // verbraucht
}

func (g *gen) freeSlot(v *val) {
	if v.slot != 0 {
		size := slotSize(v.vt)
		g.slots[size] = append(g.slots[size], v.slot)
		v.slot = 0
	}
}

func slotSize(vt ir.ValType) int32 {
	if vt == ir.I64 || vt == ir.F64 {
		return 8
	}
	return 4
}

// newSlot liefert einen freien Slot des Frames für einen ausgelagerten Wert.
func (g *gen) newSlot(size int32) int32 {
	if s := g.slots[size]; len(s) > 0 {
		off := s[len(s)-1]
		g.slots[size] = s[:len(s)-1]
		return off
	}
	g.fr.size = int32(alignUp(int64(g.fr.size)+int64(size), int64(size)))
	return -g.fr.size
}

// spill lagert einen Wert in einen Slot aus.
func (g *gen) spill(v *val) {
	a := &g.a
	off := g.newSlot(slotSize(v.vt))
	m := At(EBP, off)
	switch v.vt {
	case ir.F64:
		a.SseRM(MOVSDst, uint8(v.x), m)
		v.mt = ir.MemF64
	case ir.F32:
		a.SseRM(MOVSSst, uint8(v.x), m)
		v.mt = ir.MemF32
	case ir.I64:
		a.Store(m, v.r)
		a.Store(m.Off(4), v.hi)
		v.mt = ir.MemI64
	default:
		a.Store(m, v.r)
		v.mt = ir.MemI32
	}
	g.release(v)
	v.loc, v.m, v.slot = lMem, m, off
}

// alloc liefert ein freies Register aus mask; nötigenfalls wird der älteste
// nicht festgehaltene Wert ausgelagert. Das Register gehört danach noch
// niemandem (own).
func (g *gen) alloc(mask uint8) Reg {
	mask &= g.avail
	for {
		for _, r := range allocOrder {
			if mask&bit(r) != 0 && g.regs[r] == nil {
				return r
			}
		}
		var victim *val
		for _, r := range allocOrder {
			if w := g.regs[r]; mask&bit(r) != 0 && w != nil && !w.pin && (victim == nil || w.id < victim.id) {
				victim = w
			}
		}
		if victim == nil {
			panic("x86: keine Register frei")
		}
		g.spill(victim)
	}
}

// allocX liefert ein freies SSE-Register.
func (g *gen) allocX() XReg {
	for {
		for x := range g.xregs {
			if g.xregs[x] == nil {
				return XReg(x)
			}
		}
		var victim *val
		for _, w := range g.xregs {
			if w != nil && !w.pin && (victim == nil || w.id < victim.id) {
				victim = w
			}
		}
		if victim == nil {
			panic("x86: keine SSE-Register frei")
		}
		g.spill(victim)
	}
}

// pin hält Werte fest (sie werden nicht ausgelagert), bis unpin.
func pin(vs ...*val) {
	for _, v := range vs {
		if v != nil {
			v.pin = true
		}
	}
}

func unpin(vs ...*val) {
	for _, v := range vs {
		if v != nil {
			v.pin = false
		}
	}
}

// loadMem lädt einen Wert der Breite mt von m nach r.
func (g *gen) loadMem(r Reg, mt ir.MemType, m Mem) {
	a := &g.a
	switch mt {
	case ir.MemI8:
		a.Movsx8(r, m)
	case ir.MemU8:
		a.Movzx8(r, m)
	case ir.MemI16:
		a.Movsx16(r, m)
	case ir.MemU16:
		a.Movzx16(r, m)
	default:
		a.Load(r, m)
	}
}

// toReg bringt einen I32-Wert in ein Register aus mask, das der Aufrufer
// verändern darf.
func (g *gen) toReg(v *val, mask uint8) Reg {
	v.src = nil
	return g.reg(v, mask)
}

func (g *gen) reg(v *val, mask uint8) Reg {
	if v.loc == lReg && mask&bit(v.r) != 0 {
		return v.r
	}
	v.pin = true
	r := g.alloc(mask)
	v.pin = false
	g.loadInto(v, r)
	return r
}

// loadInto bringt den I32-Wert v in das freie Register r.
func (g *gen) loadInto(v *val, r Reg) {
	a := &g.a
	switch v.loc {
	case lConst:
		a.MovRI(r, int32(v.c))
	case lLabel:
		a.MovRLabel(r, v.lab)
	case lReg:
		if v.r == r {
			return
		}
		a.MovRR(r, v.r)
		g.regs[v.r] = nil
	case lRVar:
		if v.r != r {
			a.MovRR(r, v.r)
		}
	case lMem:
		g.loadMem(r, v.mt, v.m)
		g.freeSlot(v)
	}
	v.loc, v.r = lReg, r
	g.own(r, v)
}

// readReg liefert einen I32-Wert in einem Register aus mask, das nur
// gelesen wird: eine Registervariable direkt, sonst wie toReg.
func (g *gen) readReg(v *val, mask uint8) Reg {
	if v.loc == lRVar && mask&bit(v.r) != 0 {
		return v.r
	}
	return g.reg(v, mask)
}

// rvarVal ist das Lesen der Registervariable in r.
func (g *gen) rvarVal(r Reg) *val {
	v := g.newVal(ir.I32)
	v.loc, v.r = lRVar, r
	return v
}

// fix bringt den I32-Wert v genau in das Register r; ein anderer Wert dort
// zieht in ein anderes Register um (oder wird ausgelagert).
func (g *gen) fix(v *val, r Reg) {
	v.src = nil
	if v.loc == lReg && v.r == r {
		return
	}
	pin(v)
	g.evict(r)
	unpin(v)
	g.loadInto(v, r)
}

// evict macht r frei. Der Wert dort zieht in ein freies Register um oder
// wird ausgelagert; wer ihn festhält, muss danach seinen Ort neu lesen.
func (g *gen) evict(r Reg) {
	g.forgetReg(r) // der Aufrufer beschreibt r
	w := g.regs[r]
	if w == nil {
		return
	}
	for _, to := range allocOrder {
		if to == r || g.regs[to] != nil || g.avail&bit(to) == 0 {
			continue
		}
		g.a.MovRR(to, r)
		g.regs[r] = nil
		if w.vt == ir.I64 && w.hi == r {
			w.hi = to
		} else {
			w.r = to
		}
		g.own(to, w)
		return
	}
	g.spill(w)
}

// clobber macht die Register in mask frei (vor Hilfsroutinen, die sie
// verändern); SSE-Register mit xs ebenso.
func (g *gen) clobber(mask uint8, xs bool) {
	for _, r := range allocOrder {
		if mask&bit(r) != 0 && g.regs[r] != nil {
			g.spill(g.regs[r])
		}
		if mask&bit(r) != 0 {
			g.forgetReg(r)
		}
	}
	if xs {
		g.cache.x = [8]*ir.Var{}
		for _, w := range g.xregs {
			if w != nil {
				g.spill(w)
			}
		}
	}
}

// toReg64 bringt einen Int64-Wert in zwei Register (r: untere, hi: obere
// 32 Bit) aus mask.
func (g *gen) toReg64(v *val, mask uint8) {
	a := &g.a
	v.src = nil
	if v.loc == lReg && mask&bit(v.r) != 0 && mask&bit(v.hi) != 0 {
		return
	}
	v.pin = true
	lo := g.alloc(mask)
	g.regs[lo] = v // vorläufig belegt, damit alloc es nicht noch einmal liefert
	hi := g.alloc(mask &^ bit(lo))
	g.regs[lo] = nil
	v.pin = false
	switch v.loc {
	case lConst:
		a.MovRI(lo, int32(v.c))
		a.MovRI(hi, int32(v.c>>32))
	case lReg:
		// Reihenfolge so, dass kein Teil überschrieben wird
		if hi == v.r {
			a.MovRR(lo, v.r)
			a.MovRR(hi, v.hi)
		} else {
			a.MovRR(hi, v.hi)
			a.MovRR(lo, v.r)
		}
		g.regs[v.r], g.regs[v.hi] = nil, nil
	case lMem:
		a.Load(lo, v.m)
		a.Load(hi, v.m.Off(4))
		g.freeSlot(v)
	}
	v.loc, v.r, v.hi = lReg, lo, hi
	g.own(lo, v)
	g.own(hi, v)
}

// toX bringt einen Gleitkommawert (F64 oder F32) in ein SSE-Register, das
// der Aufrufer verändern darf.
func (g *gen) toX(v *val) XReg {
	v.src = nil
	return g.readX(v)
}

// readX bringt einen Gleitkommawert in ein SSE-Register, das nur gelesen
// wird.
func (g *gen) readX(v *val) XReg {
	if v.loc == lReg {
		return v.x
	}
	v.pin = true
	x := g.allocX()
	v.pin = false
	g.loadX(v, x)
	return x
}

// loadX lädt einen Gleitkommawert aus dem Speicher in das freie x.
func (g *gen) loadX(v *val, x XReg) {
	a := &g.a
	if v.loc != lMem {
		panic("x86: Gleitkommawert ohne Speicher")
	}
	switch v.mt {
	case ir.MemF64:
		a.SseRM(MOVSD, uint8(x), v.m)
	case ir.MemF32:
		a.SseRM(MOVSS, uint8(x), v.m)
		if v.vt == ir.F64 {
			a.SseRR(CVTSS2SD, uint8(x), uint8(x))
		}
	case ir.MemComp:
		// fild/fstp über den Stack
		a.X87M(FILD64, v.m)
		a.AluRI(SUB, ESP, 8)
		a.X87M(FSTP64, At(ESP, 0))
		a.SseRM(MOVSD, uint8(x), At(ESP, 0))
		a.AluRI(ADD, ESP, 8)
	default:
		panic("x86: Speichertyp für Gleitkomma")
	}
	g.freeSlot(v)
	v.loc, v.x = lReg, x
	g.ownX(x, v)
}

// ownX macht x zum Register von v.
func (g *gen) ownX(x XReg, v *val) {
	g.xregs[x] = v
	g.cache.x[x] = nil
}

// newX macht x (frei) zum Register eines neuen Gleitkommawerts.
func (g *gen) newX(x XReg, vt ir.ValType) *val {
	v := g.newVal(vt)
	v.loc, v.x = lReg, x
	g.ownX(x, v)
	return v
}

// operand liefert einen I32-Wert als Operand einer Rechenoperation: als
// Konstante (ok, imm), als 32-Bit-Speicheroperand oder im Register.
func (g *gen) operand(v *val, mask uint8) (imm int32, isImm bool, m Mem, isMem bool, r Reg) {
	switch {
	case v.loc == lConst:
		return int32(v.c), true, Mem{}, false, 0
	case v.loc == lMem && v.mt == ir.MemI32:
		return 0, false, v.m, true, 0
	}
	return 0, false, Mem{}, false, g.readReg(v, mask)
}

// live meldet, ob noch ein Wert ein Register belegt (Prüfung am Ende jeder
// Anweisung).
func (g *gen) live() bool {
	for _, w := range g.regs {
		if w != nil && !g.isPending(w) {
			return true
		}
	}
	for _, w := range g.xregs {
		if w != nil {
			return true
		}
	}
	return false
}

// isPending meldet, ob w ein weitergereichtes Aufrufergebnis ist, das der
// nächste Befehl liest (forward.go).
func (g *gen) isPending(w *val) bool {
	for _, p := range g.pending {
		if p == w {
			return true
		}
	}
	return false
}
