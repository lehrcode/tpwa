package amd64

import (
	"bytes"
	"fmt"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

func (g *gen) instr(in ir.Instr) {
	a := &g.a
	switch in.(type) {
	case ir.Store, ir.Copy, ir.Fill, ir.SetOp:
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
		if r, ok := g.fr.reg[in.Var]; ok && (g.rmwReg(in, r) || g.leaReg(in, r)) {
			return
		}
		if x, ok := g.fr.xreg[in.Var]; ok && g.rmwRegX(in, x) {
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
		if g.inlineCopy(in) {
			return
		}
		g.callHelper3("$memmove", in.Dst, in.Src, in.N)
	case ir.Fill:
		if g.inlineFill(in) {
			return
		}
		g.callHelper3("$memset", in.Dst, in.Val, in.N)
	case ir.StackCopy:
		g.stackCopy(in)
	case ir.Syscall:
		g.syscall(in)
	case ir.SetOp:
		g.setOp(in)
	case ir.Call:
		vals := g.args(in.Args)
		g.placeArgs(vals, false)
		a.Call(g.funcs[in.Fn])
		g.afterCall(vals)
		if vt, ok := in.Fn.ResultVT(); ok {
			if g.boundary(in.Fn) {
				switch in.Fn.Result.Mem {
				case ir.MemF32:
					vt = ir.F32
				case ir.MemComp:
					vt = ir.I64
				}
			}
			g.result(in.Dst, vt)
		}
	case ir.HostCall:
		vals := g.args(in.Args)
		g.placeArgs(vals, in.Fn.Cdecl)
		a.CallSym(g.importSym(in.Fn.Module, in.Fn.Name))
		g.afterCall(vals)
		if len(in.Fn.Result) == 1 {
			g.result(in.Dst, in.Fn.Result[0])
		}
	case ir.CallIndirect:
		t := g.eval(in.Index)
		pin(t)
		vals := g.args(in.Args)
		g.placeArgs(vals, in.Sig.Cdecl && g.opts.OS == Windows)
		if in.Sig.Cdecl && g.opts.OS == Linux {
			g.toSysV(vals)
		}
		unpin(t)
		if t.loc == lMem && t.mt == ir.MemI64 {
			a.CallM(t.m)
		} else {
			// kein Argumentregister: die sind festgehalten
			a.CallR(g.readReg(t, maskAll))
		}
		g.release(t)
		g.afterCall(vals)
		if len(in.Sig.Results) == 1 {
			g.result(in.Dst, in.Sig.Results[0])
		}
	default:
		g.unsupported(fmt.Sprintf("statement %T", in))
	}
}

// stackCopy legt die Kopie eines Wertparameters array of T auf den Stack
// (Etappe 46), oberhalb des Ausgabebereichs, der an rsp bleiben muss. Am
// Anfang des Rumpfs ist kein Register belegt; was der Prolog von den
// Parameterregistern gemerkt hat, gilt danach nicht mehr. Der Epilog rechnet
// rsp aus rbp zurück.
func (g *gen) stackCopy(in ir.StackCopy) {
	a := &g.a
	n := g.eval(in.N)
	g.fix(n, R8)
	g.release(n)
	g.forgetAll()
	limit := RipSym(dataSym, int32(g.stackLimitOff))
	// auf 16 Byte runden; mehr als der freie Rest?
	a.Lea(RAX, At(R8, 15))
	a.AluRI64(AND, RAX, -16)
	a.MovRR64(RCX, RSP)
	a.AluRM64(SUB, RCX, limit)
	a.AluRR64(CMP, RCX, RAX)
	a.Jcc(CondB, g.overflow)
	// jede Seite der Reihe nach berühren (Schutzseite des Stacks)
	a.MovRR64(RCX, RSP)
	a.AluRR64(SUB, RSP, RAX)
	probe := a.NewLabel()
	a.Bind(probe)
	a.TestMR32(At(RCX, 0), RCX)
	a.AluRI64(SUB, RCX, 4096)
	a.AluRR64(CMP, RCX, RSP)
	a.Jcc(CondAE, probe)
	m := At(RBP, g.fr.off[in.Var])
	a.Lea(RCX, At(RSP, g.fr.outBytes))
	a.Load64(RDX, m)
	a.Store64(m, RCX)
	a.Call(g.helper("$memmove"))
}

// args wertet die Argumente eines Aufrufs von links nach rechts aus: die
// ersten vier bleiben Werte (placeArgs bringt sie in ihre Register), die
// übrigen kommen sofort in den Ausgabebereich ab [rsp+32]. Ausdrücke rufen
// nichts auf, was diesen Bereich benutzt (Aufrufe sind Anweisungen;
// _ErrorTrap kehrt nicht zurück).
func (g *gen) args(args []ir.Expr) []*val {
	var vals []*val
	for i, e := range args {
		if i < 4 && !g.opts.NoOptimize {
			// gleich im Argumentregister berechnen
			if isFloat(e.VT()) {
				g.xprefer = XReg(i)
			} else {
				g.prefer = argRegs[i]
			}
		}
		v := g.eval(e)
		g.prefer, g.xprefer = noReg, noX
		if i < 4 {
			pin(v)
			vals = append(vals, v)
			continue
		}
		m := At(RSP, 8*int32(i))
		switch v.vt {
		case ir.F64:
			g.storeTo(ir.MemF64, m, v)
		case ir.F32:
			g.storeTo(ir.MemF32, m, v)
		case ir.I64:
			g.storeTo(ir.MemI64, m, v)
		default:
			g.storeTo(ir.MemI32, m, v)
		}
	}
	unpin(vals...)
	return vals
}

// placeArgs bringt die Registerargumente in rcx, rdx, r8, r9 bzw.
// xmm0–xmm3 (nach Position) und lagert alle übrigen Werte aus (der Aufruf
// verändert die flüchtigen Register). Bei cdecl (variable Argumentlisten
// in C) steht ein Gleitkommawert zusätzlich im Ganzzahlregister.
func (g *gen) placeArgs(vals []*val, cdecl bool) {
	a := &g.a
	pin(vals...)
	for i, v := range vals {
		if isFloat(v.vt) {
			g.fixX(v, XReg(i))
		} else {
			g.fix(v, argRegs[i])
		}
		pin(v) // fix hebt das Festhalten auf
	}
	for i, v := range vals {
		if isFloat(v.vt) && cdecl {
			g.evict(argRegs[i])
			a.SseRR64(MOVQfromX, uint8(XReg(i)), uint8(argRegs[i]))
		}
	}
	for _, r := range allocOrder {
		if w := g.regs[r]; w != nil && !w.pin {
			g.spill(w)
		}
	}
	for x := XReg(0); x < numX; x++ {
		if w := g.xregs[x]; w != nil && !w.pin {
			g.spill(w)
		}
	}
}

// afterCall gibt die Argumentregister frei; alle gemerkten Werte sind
// ungültig.
func (g *gen) afterCall(vals []*val) {
	for _, v := range vals {
		unpin(v)
		v.src = nil
		g.release(v)
	}
	if g.live() {
		panic("amd64: Register über einen Aufruf belegt")
	}
	g.forgetAll()
}

// result übernimmt das Ergebnis eines Aufrufs (rax bzw. xmm0, im Format
// wire: an der Grenze Single als F32, Comp als Int64) nach dst.
func (g *gen) result(dst *ir.Var, wire ir.ValType) {
	a := &g.a
	if dst == nil {
		return
	}
	var v *val
	switch {
	case wire == ir.F32:
		v = g.newX(XMM0, ir.F64)
		a.SseRR(CVTSS2SD, 0, 0)
	case wire == ir.F64:
		v = g.newX(XMM0, ir.F64)
	case wire == ir.I64 && dst.VT == ir.F64:
		// Comp an der Grenze
		v = g.regVal(RAX, ir.I64)
		if dst.Mem != ir.MemComp || g.fr.forward[dst] {
			pin(v)
			x := g.newX(g.allocX(), ir.F64)
			unpin(v)
			a.SseRR(XORPD, uint8(x.x), uint8(x.x))
			a.SseRR64(CVTSI2SD, uint8(x.x), uint8(RAX))
			g.release(v)
			v = x
		}
	default:
		v = g.regVal(RAX, wire)
	}
	g.storeResult(dst, v)
}

// storeResult speichert das Ergebnis eines Aufrufs oder lässt es für den
// nächsten Befehl im Register (native.ForwardTemps).
func (g *gen) storeResult(dst *ir.Var, v *val) {
	if g.fr.forward[dst] {
		g.pending[dst] = v
		return
	}
	g.storeVar(dst, v)
}

// callHelper3 ruft $memmove bzw. $memset mit rcx, rdx, r8; die Routinen
// verändern rax, rcx, rdx, r8, r10, r11 (rsi/rdi sichern sie in r10/r11).
func (g *gen) callHelper3(name string, a0, a1, a2 ir.Expr) {
	a := &g.a
	var vals []*val
	for i, e := range []ir.Expr{a0, a1, a2} {
		if !g.opts.NoOptimize {
			g.prefer = argRegs[i]
		}
		v := g.eval(e)
		g.prefer = noReg
		pin(v)
		vals = append(vals, v)
	}
	for i, v := range vals {
		g.fix(v, argRegs[i])
		pin(v)
	}
	if vals[2].vt == ir.I32 {
		a.MovRR32(R8, R8) // obere 32 Bit löschen
	}
	g.clobber(bit(RAX)|bit(R10)|bit(R11), false)
	a.Call(g.helper(name))
	for _, v := range vals {
		unpin(v)
		v.src = nil
		g.release(v)
	}
	for _, r := range allocOrder {
		g.forgetReg(r)
	}
}

// ---------------------------------------------------------------------------
// Kopieren und Füllen mit fester Länge bis 64 Byte (Etappe 37)

const inlineMax = 64

// chunk ist ein Teil eines Blocks: Versatz und Breite (1, 2, 4, 8, 16).
type chunk struct{ off, size int32 }

// chunks zerlegt n Bytes (1..64) in höchstens vier Teile, die sich
// überlappen dürfen: 16-Byte-Teile, der letzte bündig am Ende; unter 16
// Byte zwei gleich breite Teile am Anfang und am Ende.
func chunks(n int32) []chunk {
	var cs []chunk
	if n >= 16 {
		for off := int32(0); off+16 <= n; off += 16 {
			cs = append(cs, chunk{off, 16})
		}
		if n%16 != 0 {
			cs = append(cs, chunk{n - 16, 16})
		}
		return cs
	}
	for _, s := range []int32{8, 4, 2, 1} {
		if n >= s {
			cs = append(cs, chunk{0, s})
			if n > s {
				cs = append(cs, chunk{n - s, s})
			}
			return cs
		}
	}
	return nil
}

// constLen liefert die Länge eines Copy/Fill, wenn sie konstant und klein
// genug ist.
func (g *gen) constLen(n ir.Expr) (int32, bool) {
	if g.opts.NoOptimize {
		return 0, false
	}
	var c int64
	switch n := n.(type) {
	case ir.IntConst:
		c = int64(n.V)
	case ir.Int64Const:
		c = n.V
	default:
		return 0, false
	}
	return int32(c), c > 0 && c <= inlineMax
}

// inlineCopy kopiert eine feste Länge bis 64 Byte mit mov/movdqu: erst alle
// Teile laden, dann speichern (wie memory.copy auch bei Überlappung).
func (g *gen) inlineCopy(in ir.Copy) bool {
	n, ok := g.constLen(in.N)
	if !ok {
		return false
	}
	a := &g.a
	cs := chunks(n)
	dm, dv := g.addrMem(in.Dst, 0)
	pin(dv)
	sm, sv := g.addrMem(in.Src, 0)
	pin(sv)
	tmp := make([]*val, len(cs))
	for i, c := range cs {
		m := sm.Off(c.off)
		if c.size == 16 {
			tmp[i] = g.newX(g.allocX(), ir.F64)
			a.SseRM(MOVDQU, uint8(tmp[i].x), m)
		} else {
			tmp[i] = g.regVal(g.alloc(maskAll), ir.I64)
			g.loadMem(tmp[i].r, chunkMem(c.size), m)
		}
		pin(tmp[i])
	}
	g.release(sv)
	for i, c := range cs {
		m := dm.Off(c.off)
		if c.size == 16 {
			a.SseRM(MOVDQUst, uint8(tmp[i].x), m)
		} else {
			g.storeReg(c.size, m, tmp[i].r)
		}
		unpin(tmp[i])
		g.release(tmp[i])
	}
	unpin(dv)
	g.release(dv)
	return true
}

func chunkMem(size int32) ir.MemType {
	switch size {
	case 1:
		return ir.MemU8
	case 2:
		return ir.MemU16
	case 4:
		return ir.MemI32
	}
	return ir.MemI64
}

func (g *gen) storeReg(size int32, m Mem, r Reg) {
	switch size {
	case 1:
		g.a.Store8(m, r)
	case 2:
		g.a.Store16(m, r)
	case 4:
		g.a.Store32(m, r)
	default:
		g.a.Store64(m, r)
	}
}

// inlineFill füllt eine feste Länge bis 64 Byte mit einem konstanten Byte.
func (g *gen) inlineFill(in ir.Fill) bool {
	n, ok := g.constLen(in.N)
	c, isConst := in.Val.(ir.IntConst)
	if !ok || !isConst {
		return false
	}
	a := &g.a
	b := byte(c.V)
	pattern := int64(0x0101010101010101 * uint64(b))
	dm, dv := g.addrMem(in.Dst, 0)
	pin(dv)
	cs := chunks(n)
	if cs[0].size == 16 {
		x := g.newX(g.allocX(), ir.F64)
		if b == 0 {
			a.SseRR(PXOR, uint8(x.x), uint8(x.x))
		} else {
			a.SseRM(MOVDQU, uint8(x.x), g.constant(bytes.Repeat([]byte{b}, 16)))
		}
		for _, c := range cs {
			a.SseRM(MOVDQUst, uint8(x.x), dm.Off(c.off))
		}
		g.release(x)
	} else {
		for _, c := range cs {
			m := dm.Off(c.off)
			switch c.size {
			case 1:
				a.StoreI8(m, int8(b))
			case 2:
				a.StoreI16(m, int16(pattern))
			case 4:
				a.StoreI32(m, int32(pattern))
			default:
				if fits32(pattern) {
					a.StoreI64(m, int32(pattern))
				} else {
					r := g.regVal(g.alloc(maskAll), ir.I64)
					g.movConst(r.r, pattern, ir.I64)
					a.Store64(m, r.r)
					g.release(r)
				}
			}
		}
	}
	unpin(dv)
	g.release(dv)
	return true
}

// ---------------------------------------------------------------------------
// Verzweigungen

// branch springt nach then, wenn cond ungleich 0 ist, sonst nach els;
// thenNext/elseNext: das Ziel folgt direkt; preferElse: folgt keines, geht
// der bedingte Sprung nach els. Ganzzahlvergleiche werden direkt zu cmp
// und jcc.
func (g *gen) branch(cond ir.Expr, then, els Label, thenNext, elseNext, preferElse bool) {
	a := &g.a
	neg := false
	if u, ok := cond.(ir.Un); ok && (u.Op == ir.EqzI || u.Op == ir.EqzL) {
		cond, neg = u.X, true
	}
	var c Cond
	b, isBin := cond.(ir.Bin)
	c0, isCmp := cmpCond(b.Op)
	if isBin && isCmp && intOp(b.Op) {
		x, y := g.eval(b.X), g.eval(b.Y)
		var cmp func()
		c, cmp = g.cmpI(x, y, c0)
		cmp()
		unpin(x, y)
		g.release(x)
		g.release(y)
	} else {
		v := g.eval(cond)
		zero := &val{loc: lConst, vt: v.vt}
		if size, _, ok := g.cmpMemImm(v, zero, CondNE); ok {
			a.AluMI(CMP, v.m, 0, size) // cmp byte [m],0 (Etappe 34)
		} else {
			r := g.readReg(v, maskAll)
			g.test(v.vt == ir.I64, r, r)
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

// ---------------------------------------------------------------------------
// Mengen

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

// ---------------------------------------------------------------------------
// Rechnen im Speicher (Etappe 33)

// rmwOperand erkennt x op e (bzw. e op x bei vertauschbarem op) mit op aus
// + - and or xor, wobei isX den Ausdruck x erkennt; geliefert wird e.
func rmwOperand(v ir.Expr, isX func(ir.Expr) bool) (Alu, ir.Expr, bool) {
	b, ok := v.(ir.Bin)
	if !ok {
		return 0, nil, false
	}
	alu, ok := aluOps[narrowOp(b.Op)]
	if !ok || !intOp(b.Op) {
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

// memSize ist die Breite eines ganzzahligen Speichertyps (sonst 0).
func memSize(mt ir.MemType) int {
	switch mt {
	case ir.MemI8, ir.MemU8:
		return 1
	case ir.MemI16, ir.MemU16:
		return 2
	case ir.MemI32:
		return 4
	case ir.MemI64:
		return 8
	}
	return 0
}

// rmwStore übersetzt [a] := [a] op e (gleiche Adresse, gleiche Breite) als
// op [a], e; die Adresse wird nur einmal berechnet (wie x86, Etappe 33;
// hier auch mit 8 Byte). Für einfache Variablen (Set) gibt es das bewusst
// nicht (siehe x86/instr.go).
func (g *gen) rmwStore(in ir.Store) bool {
	size := memSize(in.Mem)
	vt := in.Val.VT()
	if g.opts.NoOptimize || size == 0 || (size == 8) != (vt == ir.I64) || vt != ir.I32 && vt != ir.I64 {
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
	case ir.Int64Const:
		y, ok := y.(ir.Int64Const)
		return ok && x == y
	case ir.Get:
		y, ok := y.(ir.Get)
		return ok && x.Var == y.Var
	case ir.Addr:
		y, ok := y.(ir.Addr)
		return ok && x == y
	case ir.Un:
		y, ok := y.(ir.Un)
		return ok && x.Op == y.Op && sameAddr(x.X, y.X)
	case ir.Bin:
		y, ok := y.(ir.Bin)
		return ok && x.Op == y.Op && sameAddr(x.X, y.X) && sameAddr(x.Y, y.Y)
	}
	return false
}

// aluMem rechnet op [m], y mit size Byte und verbraucht y; ±1 als inc/dec.
// Konstanten mit 8 Byte nur, wenn sie in imm32 passen.
func (g *gen) aluMem(alu Alu, m Mem, size int, y *val) {
	a := &g.a
	if y.loc == lConst && (size < 8 || fits32(y.c)) {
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
		a.AluMR(alu, m, g.toReg(y, maskAll), size)
	}
	g.release(y)
}
