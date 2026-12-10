package amd64

import (
	"math"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Registervariablen (Etappe 40, Verfahren aus Etappe 34): Bis zu sieben
// skalare Ganzzahl- oder Adressvariablen einer Routine liegen für ihre ganze
// Lebensdauer in rbx, rsi, rdi, r12–r15, bis zu zehn Double-Variablen in
// xmm6–xmm15 (Auswahl analysis.Regs.CandidatesAll). Diese Register bleiben
// nach der Konvention von Windows x64 über Aufrufe, Rückrufe und Importe
// erhalten; der Wertestapel benutzt sie nie. Der Prolog sichert die
// benutzten per mov in eigene Plätze oben im Frame (Unwind-Codes
// UWOP_SAVE_NONVOL, UWOP_SAVE_XMM128), lädt Werteparameter und (im
// Hauptprogramm) globale Variablen hinein; der Epilog lädt die gesicherten
// Werte zurück. Zurückgeschrieben wird nichts: Keine andere Routine greift
// auf die Variablen zu.
//
// Ganzzahlen mit 8 oder 16 Bit stehen erweitert im Register (Byte, Word,
// Boolean mit Nullen, ShortInt, SmallInt mit Vorzeichen auf 32 Bit), jede
// Zuweisung erweitert erneut (movzx/movsx); 32-Bit-Werte stehen mit Nullen
// in den oberen 32 Bit. Ein Lesen liefert einen Wert lRVar, den niemand
// verändert (readReg/readX lesen ihn direkt, toReg/toX kopieren).

// intRegOrder ist die Reihenfolge der Register für Registervariablen (nach
// Gewicht): erst die ohne REX-Präfix bei 32 Bit.
var intRegOrder = [...]Reg{RBX, RSI, RDI, R12, R13, R14, R15}

// firstXRegVar ist das erste xmm-Register für Registervariablen.
const firstXRegVar = XMM6

// maxXRegVars ist die Zahl der xmm-Register für Registervariablen.
const maxXRegVars = 10

// savedReg ist ein gesichertes Register und sein Platz im Frame
// ([rbp+off]); after ist die Marke hinter dem Befehl, der es sichert
// (Unwind-Code).
type savedReg struct {
	r     Reg
	x     XReg
	isX   bool
	off   int32
	after Label
}

// regVars legt die Registervariablen von fn fest.
func (g *gen) regVars(fn *ir.Func, forward map[*ir.Var]bool) (map[*ir.Var]Reg, map[*ir.Var]XReg) {
	ints, floats := g.ana.CandidatesAll(fn, func(v *ir.Var) bool { return forward[v] }, len(intRegOrder), maxXRegVars)
	if len(ints) == 0 && len(floats) == 0 {
		return nil, nil
	}
	regs, xregs := map[*ir.Var]Reg{}, map[*ir.Var]XReg{}
	for i, v := range ints {
		regs[v] = intRegOrder[i]
	}
	for i, v := range floats {
		xregs[v] = firstXRegVar + XReg(i)
	}
	return regs, xregs
}

// isRegVar meldet, ob v in dieser Routine in einem Register liegt.
func (g *gen) isRegVar(v *ir.Var) bool {
	if _, ok := g.fr.reg[v]; ok {
		return true
	}
	_, ok := g.fr.xreg[v]
	return ok
}

// saveRegs sichert die benutzten Register im Prolog.
func (g *gen) saveRegs() {
	a := &g.a
	for i := range g.fr.saves {
		s := &g.fr.saves[i]
		if s.isX {
			a.SseRM(MOVAPDst, uint8(s.x), At(RBP, s.off))
		} else {
			a.Store64(At(RBP, s.off), s.r)
		}
		s.after = a.NewLabel()
		a.Bind(s.after)
	}
}

// restoreRegs lädt die gesicherten Register im Epilog zurück.
func (g *gen) restoreRegs() {
	a := &g.a
	for _, s := range g.fr.saves {
		if s.isX {
			a.SseRM(MOVAPD, uint8(s.x), At(RBP, s.off))
		} else {
			a.Load64(s.r, At(RBP, s.off))
		}
	}
}

// loadRegVars lädt im Prolog die Werteparameter (aus ihren Registern bzw.
// ihrem Platz auf dem Stapel) und die globalen Variablen, die in Registern
// liegen.
func (g *gen) loadRegVars() {
	a := &g.a
	for i, v := range g.fn.Params {
		if x, ok := g.fr.xreg[v]; ok {
			if i < 4 {
				a.SseRR(MOVAPD, uint8(x), uint8(i))
			} else {
				a.SseRM(MOVSD, uint8(x), At(RBP, g.fr.argOff[v]))
			}
		}
		if r, ok := g.fr.reg[v]; ok {
			if i < 4 {
				g.extendRR(v.Mem, r, argRegs[i])
			} else {
				g.loadMem(r, v.Mem, At(RBP, g.fr.argOff[v]))
			}
		}
	}
	if g.fn != g.m.Main {
		return
	}
	for _, v := range g.m.Globals {
		if x, ok := g.fr.xreg[v]; ok {
			a.SseRM(MOVSD, uint8(x), g.globalMem(v))
		}
		if r, ok := g.fr.reg[v]; ok {
			g.loadMem(r, v.Mem, g.globalMem(v))
		}
	}
}

// extendRR bringt den Wert in src als Wert des Speichertyps mt nach dst:
// gekürzt und erweitert (8 und 16 Bit), mit Nullen in den oberen 32 Bit (32
// Bit) oder ganz (64 Bit).
func (g *gen) extendRR(mt ir.MemType, dst, src Reg) {
	a := &g.a
	switch mt {
	case ir.MemU8:
		a.MovzxRR8(dst, src)
	case ir.MemI8:
		a.MovsxRR8(dst, src)
	case ir.MemU16:
		a.MovzxRR16(dst, src)
	case ir.MemI16:
		a.MovsxRR16(dst, src)
	case ir.MemI64:
		if dst != src {
			a.MovRR64(dst, src)
		}
	default:
		if dst != src {
			a.MovRR32(dst, src)
		}
	}
}

// narrowConst liefert die Konstante c so, wie sie in einer Variable mit dem
// Speichertyp mt im Register steht.
func narrowConst(mt ir.MemType, c int64) int64 {
	switch mt {
	case ir.MemU8:
		return int64(uint8(c))
	case ir.MemI8:
		return int64(uint32(int32(int8(c))))
	case ir.MemU16:
		return int64(uint16(c))
	case ir.MemI16:
		return int64(uint32(int32(int16(c))))
	case ir.MemI32:
		return int64(uint32(c))
	}
	return c
}

// rvarVal ist das Lesen der Registervariable v.
func (g *gen) rvarVal(v *ir.Var) *val {
	w := g.newVal(v.VT)
	w.loc = lRVar
	if x, ok := g.fr.xreg[v]; ok {
		w.x = x
	} else {
		w.r = g.fr.reg[v]
	}
	return w
}

// moveTo weist der Registervariable v den Wert w zu und verbraucht ihn.
func (g *gen) moveTo(v *ir.Var, w *val) {
	a := &g.a
	if x, ok := g.fr.xreg[v]; ok {
		switch {
		case w.loc == lMem && w.mt == ir.MemF64:
			a.SseRM(MOVSD, uint8(x), w.m)
		case w.loc == lRVar && w.x == x:
		default:
			a.SseRR(MOVAPD, uint8(x), uint8(g.readX(w)))
		}
		g.release(w)
		return
	}
	r := g.fr.reg[v]
	switch {
	case w.loc == lConst:
		g.movConst(r, narrowConst(v.Mem, w.c), v.VT)
	case w.loc == lLabel:
		a.Lea(r, RipLabel(w.lab))
	case w.loc == lMem && memSize(w.mt) >= memSize(v.Mem) && memSize(v.Mem) > 0:
		// die unteren Bytes (Little Endian) im Speichertyp der Variable
		g.loadMem(r, v.Mem, w.m)
	default:
		g.extendRR(v.Mem, r, g.readReg(w, maskAll))
	}
	g.release(w)
}

// rmwReg übersetzt x := x op e für eine ganzzahlige Registervariable x in r
// als op r, e (±1 als inc/dec); 8 und 16 Bit werden danach erweitert.
func (g *gen) rmwReg(in ir.Set, r Reg) bool {
	size := memSize(in.Var.Mem)
	alu, e, ok := rmwOperand(stripNarrow(in.Val, size), func(x ir.Expr) bool {
		get, ok := x.(ir.Get)
		return ok && get.Var == in.Var
	})
	if !ok {
		return false
	}
	w := in.Var.VT == ir.I64
	y := g.eval(e)
	imm, isImm, m, isMem, ry := g.operand(y, maskAll)
	switch {
	case isImm && (alu == ADD && imm == 1 || alu == SUB && imm == -1):
		g.incR(w, r, false)
	case isImm && (alu == ADD && imm == -1 || alu == SUB && imm == 1):
		g.incR(w, r, true)
	case isImm:
		g.aluRI(w, alu, r, imm)
	case isMem:
		g.aluRM(w, alu, r, m)
	default:
		g.aluRR(w, alu, r, ry)
	}
	g.release(y)
	if size < 4 {
		g.extendRR(in.Var.Mem, r, r)
	}
	return true
}

// leaReg übersetzt x := y ± c für 64-Bit-Registervariablen x und y als
// lea x, [y+c] (etwa J := I - 1).
func (g *gen) leaReg(in ir.Set, r Reg) bool {
	b, ok := in.Val.(ir.Bin)
	if !ok || in.Var.Mem != ir.MemI64 || b.Op != ir.AddL && b.Op != ir.SubL {
		return false
	}
	c, ok := b.Y.(ir.Int64Const)
	get, isGet := b.X.(ir.Get)
	if !ok || !isGet || !fits32(c.V) || c.V == math.MinInt32 {
		return false
	}
	ry, ok := g.fr.reg[get.Var]
	if !ok || get.Var.Mem != ir.MemI64 {
		return false
	}
	d := int32(c.V)
	if b.Op == ir.SubL {
		d = -d
	}
	g.a.Lea(r, At(ry, d))
	return true
}

func (g *gen) incR(w bool, r Reg, dec bool) {
	if w {
		g.a.IncR64(r, dec)
	} else {
		g.a.IncR32(r, dec)
	}
}

// rmwRegX übersetzt x := x op e (op aus + - * /, bei + und * auch e op x)
// für eine Double-Registervariable x als op xmm, e.
func (g *gen) rmwRegX(in ir.Set, x XReg) bool {
	b, ok := in.Val.(ir.Bin)
	if !ok {
		return false
	}
	sop, ok := sseOps[b.Op]
	if !ok {
		return false
	}
	isX := func(e ir.Expr) bool {
		get, ok := e.(ir.Get)
		return ok && get.Var == in.Var
	}
	var e ir.Expr
	switch {
	case isX(b.X):
		e = b.Y
	case (b.Op == ir.AddF || b.Op == ir.MulF) && isX(b.Y):
		e = b.X
	default:
		return false
	}
	a := &g.a
	y := g.eval(e)
	if y.loc == lMem && y.mt == ir.MemF64 {
		a.SseRM(sop, uint8(x), y.m)
	} else {
		a.SseRR(sop, uint8(x), uint8(g.readX(y)))
	}
	g.release(y)
	return true
}
