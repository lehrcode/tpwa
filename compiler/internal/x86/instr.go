package x86

import (
	"fmt"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

func (g *gen) instr(in ir.Instr) {
	a := &g.a
	switch in.(type) {
	case ir.Store, ir.Copy, ir.Fill, ir.SetOp, ir.Grow:
		// Schreiben über eine Adresse (cache.go)
		defer g.forgetAliased()
	}
	switch in := in.(type) {
	case ir.Line:
		// nur Markierung (Etappe 33), Eintrag der Tabelle (Etappe 34)
		g.curPos = in.ID
		g.markPC(in.ID)
	case ir.SetPos:
		g.setPos(in.ID)
	case ir.Set:
		if r := g.fr.reg[in.Var]; r != 0 && g.rmwReg(in, r) {
			return
		}
		g.storeVar(in.Var, g.eval(in.Val))
	case ir.Store:
		if g.rmwStore(in) {
			return
		}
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
		if g.avail&(bit(ESI)|bit(EDI)) != bit(ESI)|bit(EDI) {
			g.copyAround(n, src, dst)
			return
		}
		g.fix(n, ECX)
		pin(n)
		g.fix(src, ESI)
		pin(src)
		g.fix(dst, EDI)
		pin(dst)
		g.clobber(bit(EAX), false)
		g.callHelper("$memmove")
		for _, v := range []*val{n, src, dst} {
			unpin(v)
			g.release(v)
		}
	case ir.Fill:
		n, v, dst := g.eval(in.N), g.eval(in.Val), g.eval(in.Dst)
		g.fix(n, ECX)
		pin(n)
		if v.loc == lConst && v.c == 0 && !g.opts.NoOptimize {
			// xor statt mov eax,0; die Flags sind hier frei (Etappe 33)
			g.evict(EAX)
			a.AluRR(XOR, EAX, EAX)
			v.loc, v.r = lReg, EAX
			g.own(EAX, v)
		} else {
			g.fix(v, EAX)
		}
		pin(v)
		// edi als Registervariable sichern (Etappe 34)
		keep := g.avail&bit(EDI) == 0
		if keep {
			a.PushR(EDI)
		}
		g.fix(dst, EDI)
		a.RepStosb()
		for _, w := range []*val{n, v, dst} {
			unpin(w)
			g.release(w)
		}
		if keep {
			a.PopR(EDI)
		}
	case ir.StackCopy:
		g.stackCopy(in)
	case ir.Syscall:
		g.syscall(in)
	case ir.SetOp:
		g.setOp(in)
	case ir.Call:
		n := g.pushArgs(in.Args)
		a.Call(g.funcs[in.Fn])
		g.forgetAll()
		g.cleanup(in.Fn.Conv == types.ConvCdecl, n)
		vt, ok := in.Fn.ResultVT()
		g.result(in.Dst, vt, ok)
	case ir.HostCall:
		n := g.pushArgs(in.Args)
		a.CallSym(g.importSym(in.Fn.Module, in.Fn.Name))
		g.forgetAll()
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
			a.CallR(g.readReg(t, maskAll))
		}
		g.release(t)
		g.forgetAll()
		g.cleanup(in.Sig.Cdecl, n)
		var vt ir.ValType
		if len(in.Sig.Results) == 1 {
			vt = in.Sig.Results[0]
		}
		g.result(in.Dst, vt, len(in.Sig.Results) == 1)
	default:
		g.unsupported(fmt.Sprintf("statement %T", in))
	}
}

// stackCopy legt die Kopie eines Wertparameters array of T auf den Stack
// (Etappe 46), unter den Frame und die gesicherten Register. Am Anfang des
// Rumpfs ist außer Registervariablen kein Register belegt. Der Epilog
// rechnet esp aus ebp zurück.
func (g *gen) stackCopy(in ir.StackCopy) {
	a := &g.a
	n := g.eval(in.N)
	g.fix(n, ECX)
	g.release(n)
	g.forgetAll()
	// auf 4 Byte runden; mehr als der freie Rest?
	a.Lea(EAX, At(ECX, 3))
	a.AluRI(AND, EAX, -4)
	a.MovRR(EDX, ESP)
	a.AluRM(SUB, EDX, Abs(g.stackLimit))
	a.AluRR(CMP, EDX, EAX)
	a.Jcc(CondB, g.overflow)
	// jede Seite der Reihe nach berühren (Schutzseite des Stacks)
	a.MovRR(EDX, ESP)
	a.AluRR(SUB, ESP, EAX)
	probe := a.NewLabel()
	a.Bind(probe)
	a.TestMR(At(EDX, 0), EDX)
	a.AluRI(SUB, EDX, 4096)
	a.AluRR(CMP, EDX, ESP)
	a.Jcc(CondAE, probe)
	m := At(EBP, g.fr.off[in.Var])
	a.MovRR(EDX, ESP)
	a.PushR(ESI)
	a.PushR(EDI)
	a.MovRR(EDI, EDX)
	a.Load(ESI, m)
	a.Call(g.helper("$memmove"))
	a.PopR(EDI)
	a.PopR(ESI)
	a.Store(m, ESP)
}

// copyAround kopiert wie Copy, wenn esi oder edi Registervariablen sind:
// Diese werden gesichert, Quelle und Ziel gehen über den Stack in ihre
// Register (Etappe 34).
func (g *gen) copyAround(n, src, dst *val) {
	a := &g.a
	var keep []Reg
	for _, r := range []Reg{ESI, EDI} {
		if g.avail&bit(r) == 0 {
			keep = append(keep, r)
			a.PushR(r)
		}
	}
	pin(n)
	g.pushVal(dst)
	g.pushVal(src)
	unpin(n)
	g.fix(n, ECX)
	pin(n)
	g.clobber(bit(EAX)|bit(ESI)|bit(EDI), false)
	g.saved |= bit(ESI) | bit(EDI) // $memmove verändert beide
	a.PopR(ESI)
	a.PopR(EDI)
	g.callHelper("$memmove")
	unpin(n)
	g.release(n)
	for i := len(keep) - 1; i >= 0; i-- {
		a.PopR(keep[i])
	}
}

// branch springt nach then, wenn cond ungleich 0 ist, sonst nach els;
// thenNext/elseNext: das Ziel folgt direkt; preferElse: folgt keines, geht
// der bedingte Sprung nach els. Ganzzahlvergleiche werden
// direkt zu cmp und jcc.
func (g *gen) branch(cond ir.Expr, then, els Label, thenNext, elseNext, preferElse bool) {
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
		zero := &val{loc: lConst}
		if size, _, ok := g.cmpMemImm(v, zero, CondNE); ok {
			a.AluMI(CMP, v.m, 0, size) // cmp byte [m],0 (Etappe 34)
		} else {
			r := g.readReg(v, maskAll)
			a.Test(r, r)
		}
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
	case preferElse:
		a.Jcc(c^1, els)
		a.Jmp(then)
	default:
		a.Jcc(c, then)
		a.Jmp(els)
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
			a.PushR(g.readReg(v, maskAll))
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
		x := g.readX(v)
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
			g.forget(dst)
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
		g.storeResult(dst, v)
	default:
		g.storeResult(dst, g.regVal(EAX))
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

// storeResult speichert das Ergebnis eines Aufrufs oder lässt es für den
// nächsten Befehl im Register (forward.go).
func (g *gen) storeResult(dst *ir.Var, v *val) {
	if g.fr.forward[dst] {
		g.pending[dst] = v
		return
	}
	g.storeVar(dst, v)
}

// ---------------------------------------------------------------------------
// Rechnen im Speicher (Etappe 33)

// rmwOperand erkennt x op e (bzw. e op x bei vertauschbarem op) mit op aus
// + - and or xor, wobei isX den Ausdruck x erkennt; geliefert wird e.
func rmwOperand(val ir.Expr, isX func(ir.Expr) bool) (Alu, ir.Expr, bool) {
	b, ok := val.(ir.Bin)
	if !ok {
		return 0, nil, false
	}
	alu, ok := aluOps[b.Op]
	if !ok {
		return 0, nil, false
	}
	switch {
	case isX(b.X):
		return alu, b.Y, true
	case commutative(b.Op) && isX(b.Y):
		return alu, b.X, true
	}
	return 0, nil, false
}

// stripNarrow entfernt das Kürzen auf die Speicherbreite size (and 255,
// Ext8 bzw. and $FFFF, Ext16): Das Speichern behält ohnehin nur diese Bits.
func stripNarrow(e ir.Expr, size int) ir.Expr {
	switch e := e.(type) {
	case ir.Bin:
		if c, ok := e.Y.(ir.IntConst); ok && e.Op == ir.AndI &&
			(size == 1 && c.V == 0xFF || size == 2 && c.V == 0xFFFF) {
			return e.X
		}
	case ir.Un:
		if size == 1 && e.Op == ir.Ext8 || size == 2 && e.Op == ir.Ext16 {
			return e.X
		}
	}
	return e
}

// memSize ist die Breite eines ganzzahligen Speichertyps bis 32 Bit (sonst 0).
func memSize(mt ir.MemType) int {
	switch mt {
	case ir.MemI8, ir.MemU8:
		return 1
	case ir.MemI16, ir.MemU16:
		return 2
	case ir.MemI32:
		return 4
	}
	return 0
}

// rmwStore übersetzt [a] := [a] op e (gleiche Adresse, gleiche Breite) als
// op [a], e; die Adresse wird nur einmal berechnet. Die unteren Bits sind
// dieselben wie beim Speichern des 32-Bit-Ergebnisses; [a] wird wie bisher
// erst nach e gelesen.
//
// Für einfache Variablen (Set, etwa Schleifenzähler) gibt es das bewusst
// nicht: Sie werden meist gleich wieder geladen, und CPUs mit Memory
// Renaming (AMD Zen 2) reichen mov [x],r → mov r,[x] ohne Wartezeit weiter,
// add [x],r aber nicht; eine Zählschleife wurde damit um 10 % langsamer
// (Etappe 33, testdata/bench).
func (g *gen) rmwStore(in ir.Store) bool {
	size := memSize(in.Mem)
	if g.opts.NoOptimize || size == 0 || in.Val.VT() != ir.I32 {
		return false
	}
	alu, e, ok := rmwOperand(stripNarrow(in.Val, size), func(x ir.Expr) bool {
		ld, ok := x.(ir.Load)
		return ok && ld.Off == in.Off && memSize(ld.Mem) == size && sameAddr(ld.Addr, in.Addr)
	})
	if !ok {
		return false
	}
	y := g.eval(e)
	pin(y)
	m, base := g.addrMem(in.Addr, in.Off)
	unpin(y)
	pin(base)
	g.aluMem(alu, m, size, y)
	unpin(base)
	g.release(base)
	return true
}

// sameAddr meldet, ob zwei Adressausdrücke ohne Speicherzugriff denselben
// Wert haben (Konstanten, Variablen, Adressen, Rechnung daraus).
func sameAddr(x, y ir.Expr) bool {
	switch x := x.(type) {
	case ir.IntConst:
		y, ok := y.(ir.IntConst)
		return ok && x == y
	case ir.Get:
		y, ok := y.(ir.Get)
		return ok && x.Var == y.Var
	case ir.Addr:
		y, ok := y.(ir.Addr)
		return ok && x == y
	case ir.Bin:
		y, ok := y.(ir.Bin)
		return ok && x.Op == y.Op && sameAddr(x.X, y.X) && sameAddr(x.Y, y.Y)
	}
	return false
}

// aluMem rechnet op [m], y mit size Byte und verbraucht y; ±1 als inc/dec.
func (g *gen) aluMem(alu Alu, m Mem, size int, y *val) {
	a := &g.a
	if y.loc == lConst {
		c := int32(y.c)
		switch {
		case alu == ADD && c == 1, alu == SUB && c == -1:
			a.IncM(m, size, false)
		case alu == ADD && c == -1, alu == SUB && c == 1:
			a.IncM(m, size, true)
		default:
			a.AluMI(alu, m, c, size)
		}
	} else {
		mask := maskAll
		if size == 1 {
			mask = maskByte
		}
		a.AluMR(alu, m, g.toReg(y, mask), size)
	}
	g.release(y)
}
