package amd64

import (
	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Werte und Register (wie x86/vstack.go, Etappe 37): Ein Ausdruck liefert
// einen *val, der eine Konstante, eine Code-Adresse, ein Speicheroperand
// ohne eigenes Register (Variable, Konstante in .rdata, ausgelagerter Wert)
// oder ein Register ist (Ganzzahlen jeder Breite in einem Register,
// Gleitkomma in einem xmm-Register). Erst eine Operation, die den Wert in
// einem Register braucht, lädt ihn dorthin (toReg, toX). Sind alle
// passenden Register belegt, wird der älteste nicht festgehaltene Wert in
// einen Slot des Frames ausgelagert. Ein I32-Wert im Register gilt nur in
// den unteren 32 Bit; ExtS64/ExtU64 erweitern ausdrücklich.

type loc uint8

const (
	lConst loc = iota // Konstante c (Gleitkomma liegt in .rdata, also lMem)
	lLabel            // Code-Adresse einer Marke (prozeduraler Wert)
	lReg              // r bzw. x
	lMem              // Speicheroperand m mit Speichertyp mt, ohne Register
	// lRVar ist eine Registervariable in r bzw. x (Etappe 40): nur lesen;
	// wer den Wert verändern will, holt ihn mit toReg/toX in ein eigenes
	// Register.
	lRVar
)

type val struct {
	vt   ir.ValType
	loc  loc
	c    int64
	lab  Label
	r    Reg
	x    XReg
	m    Mem
	mt   ir.MemType
	slot int32   // ausgelagert: Offset des Slots (sonst 0)
	src  *ir.Var // das Register hält den Wert dieser Variable (cache.go)
	pin  bool    // darf gerade nicht ausgelagert werden
	// Nach dem Laden eines I32-Werts mit 32 Bit oder weniger (bis toReg):
	// hi0 = die oberen 32 Bit des Registers sind 0 (ExtU64 entfällt), pos =
	// der Wert ist nicht negativ (Byte, Word; auch ExtS64 entfällt).
	hi0, pos bool
	id       int // Alter (für die Wahl beim Auslagern)
}

// regMask ist eine Menge von Ganzzahlregistern.
type regMask uint16

// maskAll sind die flüchtigen Register des Wertestapels (Microsoft x64).
const maskAll regMask = 1<<RAX | 1<<RCX | 1<<RDX | 1<<R8 | 1<<R9 | 1<<R10 | 1<<R11

var allocOrder = [...]Reg{RAX, RCX, RDX, R8, R9, R10, R11}

// numX ist die Zahl der xmm-Register des Wertestapels (xmm0–xmm5, flüchtig).
const numX = 6

func bit(r Reg) regMask { return 1 << r }

// noReg, noX: kein bevorzugtes Register (gen.prefer, gen.xprefer).
const (
	noReg Reg  = 0xFF
	noX   XReg = 0xFF
)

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

// regVal macht r (frei) zum Register eines neuen Werts vom Typ vt.
func (g *gen) regVal(r Reg, vt ir.ValType) *val {
	v := g.newVal(vt)
	v.loc, v.r = lReg, r
	g.own(r, v)
	return v
}

func (g *gen) own(r Reg, v *val) {
	if g.regs[r] != nil && g.regs[r] != v {
		panic("amd64: Register " + r.String() + " doppelt belegt")
	}
	g.regs[r] = v
	g.cache.g[r] = nil
}

// release gibt Register und Slot eines verbrauchten Werts frei.
func (g *gen) release(v *val) {
	if v == nil {
		return
	}
	if v.loc == lRVar {
		v.loc = lConst // verbraucht; das Register gehört der Variable
		return
	}
	if v.loc == lReg {
		if isFloat(v.vt) {
			g.xregs[v.x] = nil
		} else {
			g.regs[v.r] = nil
		}
		g.remember(v)
	}
	g.freeSlot(v)
	v.loc = lConst // verbraucht
}

func (g *gen) freeSlot(v *val) {
	if v.slot != 0 {
		g.slots = append(g.slots, v.slot)
		v.slot = 0
	}
}

// newSlot liefert einen freien 8-Byte-Slot des Frames.
func (g *gen) newSlot() int32 {
	if n := len(g.slots); n > 0 {
		off := g.slots[n-1]
		g.slots = g.slots[:n-1]
		return off
	}
	g.fr.size += 8
	return -g.fr.size
}

// spill lagert einen Wert in einen Slot aus.
func (g *gen) spill(v *val) {
	a := &g.a
	off := g.newSlot()
	m := At(RBP, off)
	switch v.vt {
	case ir.F64:
		a.SseRM(MOVSDst, uint8(v.x), m)
		v.mt = ir.MemF64
	case ir.F32:
		a.SseRM(MOVSSst, uint8(v.x), m)
		v.mt = ir.MemF32
	case ir.I64:
		a.Store64(m, v.r)
		v.mt = ir.MemI64
	default:
		a.Store32(m, v.r)
		v.mt = ir.MemI32
	}
	g.release(v)
	v.loc, v.m, v.slot = lMem, m, off
}

// alloc liefert ein freies Register aus mask; nötigenfalls wird der älteste
// nicht festgehaltene Wert ausgelagert. Das Register gehört danach noch
// niemandem (own); der Aufrufer beschreibt es, ein gemerkter Wert darin
// gilt nicht mehr.
func (g *gen) alloc(mask regMask) Reg {
	mask &= maskAll
	if p := g.prefer; p != noReg && mask&bit(p) != 0 && g.regs[p] == nil {
		g.forgetReg(p)
		return p
	}
	for {
		for _, r := range allocOrder {
			if mask&bit(r) != 0 && g.regs[r] == nil {
				g.forgetReg(r)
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
			panic("amd64: keine Register frei")
		}
		g.spill(victim)
	}
}

// allocX liefert ein freies SSE-Register.
func (g *gen) allocX() XReg {
	if p := g.xprefer; p != noX && g.xregs[p] == nil {
		g.cache.x[p] = nil
		return p
	}
	for {
		for x := XReg(0); x < numX; x++ {
			if g.xregs[x] == nil {
				g.cache.x[x] = nil
				return x
			}
		}
		var victim *val
		for x := XReg(0); x < numX; x++ {
			if w := g.xregs[x]; w != nil && !w.pin && (victim == nil || w.id < victim.id) {
				victim = w
			}
		}
		if victim == nil {
			panic("amd64: keine SSE-Register frei")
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

// loadMem lädt einen Wert der Breite mt von m nach r (32-Bit-Formen setzen
// die oberen 32 Bit auf 0).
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
	case ir.MemI64, ir.MemComp:
		a.Load64(r, m)
	default:
		a.Load32(r, m)
	}
}

// movConst lädt die Konstante c (Breite nach vt) nach r: 0 mit xor (nur wo
// die Flags frei sind, also nie zwischen Vergleich und Sprung), Werte bis
// 32 Bit mit mov r32, Adressen in .data RIP-relativ mit lea, sonst mit
// Vorzeichen aus 32 Bit oder als 64-Bit-Konstante.
func (g *gen) movConst(r Reg, c int64, vt ir.ValType) {
	a := &g.a
	if vt != ir.I64 {
		c = int64(uint32(c))
	}
	switch {
	case c == 0 && !g.opts.NoOptimize:
		a.AluRR32(XOR, r, r)
	case c >= 0 && c <= math32:
		a.MovRI32(r, int32(uint32(c)))
	case c == int64(int32(c)):
		a.MovRI64Sign(r, int32(c))
	default:
		if m, ok := g.dataAddr(c); ok {
			a.Lea(r, m)
			return
		}
		a.MovRI64(r, c)
	}
}

const math32 = 1<<32 - 1

// toReg bringt einen Ganzzahlwert in ein Register aus mask, das der
// Aufrufer verändern darf.
func (g *gen) toReg(v *val, mask regMask) Reg {
	v.src = nil
	r := g.reg(v, mask)
	v.hi0, v.pos = false, false
	return r
}

// loaded merkt, was das Laden mit dem Speichertyp mt über die oberen Bits
// von v weiß.
func loaded(v *val, mt ir.MemType) {
	v.hi0 = v.vt == ir.I32 && mt != ir.MemI64 && mt != ir.MemComp
	v.pos = v.hi0 && (mt == ir.MemU8 || mt == ir.MemU16)
}

func (g *gen) reg(v *val, mask regMask) Reg {
	if v.loc == lReg && mask&bit(v.r) != 0 {
		return v.r
	}
	was := v.pin
	v.pin = true
	r := g.alloc(mask)
	v.pin = was
	g.loadInto(v, r)
	return r
}

// loadInto bringt den Ganzzahlwert v in das freie Register r.
func (g *gen) loadInto(v *val, r Reg) {
	a := &g.a
	switch v.loc {
	case lConst:
		g.movConst(r, v.c, v.vt)
	case lLabel:
		a.Lea(r, RipLabel(v.lab))
	case lReg:
		if v.r == r {
			return
		}
		a.MovRR64(r, v.r)
		g.regs[v.r] = nil
	case lRVar:
		a.MovRR64(r, v.r)
	case lMem:
		g.loadMem(r, v.mt, v.m)
		g.freeSlot(v)
		loaded(v, v.mt)
	}
	v.loc, v.r = lReg, r
	g.own(r, v)
}

// readReg liefert einen Ganzzahlwert in einem Register, das nur gelesen
// wird: eine Registervariable direkt, sonst ein Register aus mask.
func (g *gen) readReg(v *val, mask regMask) Reg {
	if v.loc == lRVar {
		return v.r
	}
	return g.reg(v, mask)
}

// fix bringt den Ganzzahlwert v genau in das Register r; ein anderer Wert
// dort zieht in ein anderes Register um (oder wird ausgelagert).
func (g *gen) fix(v *val, r Reg) {
	v.src = nil
	if v.loc == lReg && v.r == r {
		return
	}
	was := v.pin
	v.pin = true
	g.evict(r)
	v.pin = was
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
		if to == r || g.regs[to] != nil {
			continue
		}
		g.a.MovRR64(to, r)
		g.regs[r] = nil
		w.r = to
		g.own(to, w)
		return
	}
	g.spill(w)
}

// clobber macht die Register in mask frei (vor Hilfsroutinen, die sie
// verändern); SSE-Register mit xs ebenso.
func (g *gen) clobber(mask regMask, xs bool) {
	for _, r := range allocOrder {
		if mask&bit(r) != 0 && g.regs[r] != nil {
			g.spill(g.regs[r])
		}
		if mask&bit(r) != 0 {
			g.forgetReg(r)
		}
	}
	if xs {
		g.cache.x = [16]*ir.Var{}
		for x := XReg(0); x < numX; x++ {
			if w := g.xregs[x]; w != nil {
				g.spill(w)
			}
		}
	}
}

// toX bringt einen Gleitkommawert (F64 oder F32) in ein SSE-Register, das
// der Aufrufer verändern darf.
func (g *gen) toX(v *val) XReg {
	v.src = nil
	if v.loc == lRVar {
		x := g.allocX()
		g.a.SseRR(MOVAPD, uint8(x), uint8(v.x))
		v.loc, v.x = lReg, x
		g.ownX(x, v)
		return x
	}
	return g.readX(v)
}

// readX bringt einen Gleitkommawert in ein SSE-Register, das nur gelesen
// wird.
func (g *gen) readX(v *val) XReg {
	if v.loc == lReg || v.loc == lRVar {
		return v.x
	}
	was := v.pin
	v.pin = true
	x := g.allocX()
	v.pin = was
	g.loadX(v, x)
	return x
}

// loadX lädt einen Gleitkommawert aus dem Speicher in das freie x.
func (g *gen) loadX(v *val, x XReg) {
	a := &g.a
	if v.loc != lMem {
		panic("amd64: Gleitkommawert ohne Speicher")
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
		a.SseRM64(CVTSI2SD, uint8(x), v.m)
	default:
		panic("amd64: Speichertyp für Gleitkomma")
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

// fixX bringt den Gleitkommawert v genau nach x.
func (g *gen) fixX(v *val, x XReg) {
	a := &g.a
	v.src = nil
	if v.loc == lReg && v.x == x {
		return
	}
	g.cache.x[x] = nil
	if w := g.xregs[x]; w != nil {
		was := v.pin
		v.pin = true
		moved := false
		for to := XReg(0); to < numX; to++ {
			if to != x && g.xregs[to] == nil {
				a.SseRR(MOVAPD, uint8(to), uint8(x))
				g.xregs[x] = nil
				w.x = to
				g.ownX(to, w)
				moved = true
				break
			}
		}
		if !moved {
			g.spill(w)
		}
		v.pin = was
	}
	switch v.loc {
	case lReg:
		a.SseRR(MOVAPD, uint8(x), uint8(v.x))
		g.xregs[v.x] = nil
		v.x = x
		g.ownX(x, v)
		return
	case lRVar:
		a.SseRR(MOVAPD, uint8(x), uint8(v.x))
		v.loc, v.x = lReg, x
		g.ownX(x, v)
		return
	}
	g.loadX(v, x)
}

// operand liefert einen Ganzzahlwert als Operand einer Rechenoperation der
// Breite vt: als Konstante (passend für imm32 mit Vorzeichen), als
// Speicheroperand der vollen Breite oder im Register.
func (g *gen) operand(v *val, mask regMask) (imm int32, isImm bool, m Mem, isMem bool, r Reg) {
	wide := v.vt == ir.I64
	switch {
	case v.loc == lConst && (!wide || v.c == int64(int32(v.c))):
		return int32(v.c), true, Mem{}, false, 0
	case v.loc == lMem && (!wide && v.mt == ir.MemI32 || wide && v.mt == ir.MemI64):
		return 0, false, v.m, true, 0
	}
	return 0, false, Mem{}, false, g.readReg(v, mask)
}

// live meldet, ob noch ein Wert ein Register belegt (Prüfung am Ende jeder
// Anweisung); weitergereichte Aufrufergebnisse zählen nicht.
func (g *gen) live() bool {
	for _, w := range g.regs {
		if w != nil && !g.isPending(w) {
			return true
		}
	}
	for _, w := range g.xregs {
		if w != nil && !g.isPending(w) {
			return true
		}
	}
	return false
}

func (g *gen) isPending(w *val) bool {
	for _, p := range g.pending {
		if p == w {
			return true
		}
	}
	return false
}
