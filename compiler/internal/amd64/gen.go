package amd64

import (
	"encoding/binary"
	"fmt"
	"path"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/native"
	"github.com/lehrcode/tpwa/compiler/internal/obj"
	"github.com/lehrcode/tpwa/compiler/internal/source"
)

// Codegenerator für win64 (Etappe 36: Teilmenge für das erste .exe; vollständiger
// Codegenerator mit Wertestapel und Optimierungen in Etappe 37).
//
// Aufbau:
//   - Aufrufkonvention durchweg Microsoft x64: erste 4 Argumente in rcx, rdx,
//     r8, r9, weitere ab [rsp+32], 32 Byte Schattenbereich [rsp+0..31], rsp
//     beim Aufruf auf 16 Byte ausgerichtet, Ergebnis in rax.
//   - Frame über rbp: Prolog "push rbp; mov rbp, rsp; sub rsp, N" (N Vielfaches
//     von 16), Epilog "lea rsp, [rbp+0]; pop rbp; ret". Alle Parameter landen
//     ab [rbp+16] (0..3 im Prolog aus rcx..r9 in den Schattenbereich des
//     Aufrufers gesichert, 4.. liegen dort bereits), lokale Variablen und
//     Spill-Plätze darunter ([rbp-off]). Static Links sind normale erste
//     Parameter; die Frame-Adresse ist rbp.
//   - Code und Daten werden RIP-relativ adressiert; absolute 64-Bit-Adressen
//     stehen nur in Daten (CodeRefs, VMTs, Funktionstabelle) als obj.Abs64.
//   - Jede Routine (samt Hilfsroutinen und Import-Sprungstellen) erhält
//     Unwind-Daten in .pdata/.rdata.

// Options steuert die Codegenerierung.
type Options struct {
	NoLines    bool
	NoOptimize bool
}

const (
	dataSym  = "$data"
	rdataSym = "$rdata"
)

// Generate übersetzt m (Teilmenge Etappe 36) in ein obj.File mit .data
// (erster Abschnitt ab m.DataBase), .text, .rdata und .pdata. Noch nicht
// umgesetzte IR-Befehle melden Error 902 („win64: … ab Etappe 37“).
func Generate(m *ir.Module, opts Options) (f *obj.File, err error) {
	g := &gen{
		m:       m,
		opts:    opts,
		file:    &obj.File{},
		a:       Asm{Buf: native.Buf{Relax: !opts.NoOptimize}},
		funcs:   map[*ir.Func]Label{},
		layouts: map[*ir.Func]*frame{},
		thunks:  map[*ir.Host]Label{},
		helpers: map[string]Label{},
		imports: map[string]*obj.Import{},
	}
	// Stackgrenze: 8 Byte hinter dem BSS im Abschnitt .data
	endData := max(m.BSSBase+m.BSSSize, m.DataBase+int64(len(m.Data)))
	g.stackLimitOff = alignUp(endData-m.DataBase, 8)
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*source.Error)
			if !ok {
				panic(r)
			}
			f, err = nil, e
		}
	}()
	for _, fn := range m.Funcs {
		g.funcs[fn] = g.a.NewLabel()
		g.layouts[fn] = g.layout(fn)
	}
	for _, fn := range m.Funcs {
		g.function(fn)
	}
	// Prozedurale Werte im Datensegment (8-Byte-Einträge unter Layout64)
	for _, addr := range m.CodeRefs {
		off := addr - m.DataBase
		if idx := int32(binary.LittleEndian.Uint64(m.Data[off:])); idx != 0 {
			g.dataRefs = append(g.dataRefs, dataRef{off: off, l: g.funcLabel(idx)})
		}
	}
	g.emitHelpers()
	for _, h := range g.thunkOrder {
		start := g.thunks[h]
		end := g.a.NewLabel()
		g.a.Bind(start)
		g.a.JmpSym(g.importSym(h.Module, h.Name))
		g.a.Bind(end)
		g.unwinds = append(g.unwinds, funcUnwind{start: start, end: end})
	}
	if err := g.a.Finish(); err != nil {
		return nil, err
	}
	return g.link(), nil
}

type dataRef struct {
	off int64
	l   Label
}

type gen struct {
	m             *ir.Module
	opts          Options
	stackLimitOff int64 // Offset der 8-Byte-Stackgrenze ab m.DataBase
	file          *obj.File
	a             Asm
	funcs         map[*ir.Func]Label
	layouts       map[*ir.Func]*frame
	thunks        map[*ir.Host]Label
	thunkOrder    []*ir.Host
	helpers       map[string]Label
	helperUse     []string
	imports       map[string]*obj.Import
	dataRefs      []dataRef
	unwinds       []funcUnwind

	// Funktion in Arbeit
	fn        *ir.Func
	fr        *frame
	ret       Label
	freeSlots []int32
	traps     map[int]Label
	trapOrder []int
}

type frame struct {
	off      map[*ir.Var]int32
	size     int32 // Bytes für lokale Variablen + Spill-Plätze unterhalb rbp
	outBytes int32 // fester Ausgabebereich ab [rsp+0] (mind. 32 Byte Schattenbereich)
}

func alignUp(v, a int64) int64 {
	if a <= 1 {
		return v
	}
	return (v + a - 1) / a * a
}

func stackMargin(size int64) int32 {
	return int32(min(size/4, 64<<10))
}

func (g *gen) unsupported(what string) {
	pos := source.Pos{Line: g.fn.Pos.Line, Col: 1}
	if g.fn.Pos.File < len(g.m.Files) {
		pos.File = g.m.Files[g.fn.Pos.File]
	}
	name := g.fn.Display
	if name == "" {
		name = path.Base(g.fn.Name)
	}
	panic(source.Errorf(pos, source.ErrNotSupported, "win64: %s in %s (ab Etappe 37)", what, name))
}

func (g *gen) importSym(dll, name string) string {
	key := "imp:" + dll + "!" + name
	if _, ok := g.imports[key]; !ok {
		g.imports[key] = g.file.Import(dll, name)
	}
	return key
}

func (g *gen) funcLabel(idx int32) Label {
	f := g.m.Table[idx-1]
	if f.Host == nil {
		return g.funcs[f]
	}
	l, ok := g.thunks[f.Host]
	if !ok {
		l = g.a.NewLabel()
		g.thunks[f.Host] = l
		g.thunkOrder = append(g.thunkOrder, f.Host)
	}
	return l
}

func (g *gen) helper(name string) Label {
	if l, ok := g.helpers[name]; ok {
		return l
	}
	l := g.a.NewLabel()
	g.helpers[name] = l
	g.helperUse = append(g.helperUse, name)
	return l
}

// layout legt Parameter (ab [rbp+16]), lokale Variablen (unterhalb rbp) und
// die Größe des Ausgabebereichs fest.
func (g *gen) layout(fn *ir.Func) *frame {
	fr := &frame{off: map[*ir.Var]int32{}}
	for i, p := range fn.Params {
		fr.off[p] = 16 + 8*int32(i)
	}
	size := int64(0)
	local := func(v *ir.Var) {
		n, al := int64(8), int64(8)
		if !v.Scalar {
			n, al = v.Type.Size(), max(v.Type.Align(), 8)
		}
		size = alignUp(size+n, al)
		fr.off[v] = int32(-size)
	}
	vars := fn.Vars
	if fn.Result != nil && fn.Result.Owner == nil && fn.Result.Storage != ir.Indirect {
		vars = append(vars[:len(vars):len(vars)], fn.Result)
	}
	for _, v := range vars {
		if v.Param >= 0 || v.Storage == ir.Global {
			continue
		}
		local(v)
	}
	fr.size = int32(alignUp(size, 8))
	// Ausgabebereich: immer mindestens 32 Byte Schattenbereich (für Aufrufe,
	// Traps und Stackprüfung), bei mehr als 4 Argumenten entsprechend größer.
	maxArgs := 4
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			switch in := in.(type) {
			case ir.Call:
				maxArgs = max(maxArgs, len(in.Args))
			case ir.HostCall:
				maxArgs = max(maxArgs, len(in.Args))
			case ir.CallIndirect:
				maxArgs = max(maxArgs, len(in.Args))
			}
		}
	}
	fr.outBytes = int32(alignUp(int64(maxArgs)*8, 16))
	return fr
}

// allocSlot reserviert einen 8-Byte-Spill-Platz unterhalb von rbp.
func (g *gen) allocSlot() int32 {
	if n := len(g.freeSlots); n > 0 {
		off := g.freeSlots[n-1]
		g.freeSlots = g.freeSlots[:n-1]
		return off
	}
	g.fr.size = int32(alignUp(int64(g.fr.size)+8, 8))
	return -g.fr.size
}

func (g *gen) freeSlot(off int32) {
	g.freeSlots = append(g.freeSlots, off)
}

var argRegs = [4]Reg{RCX, RDX, R8, R9}

// ---------------------------------------------------------------------------
// Funktionen

func (g *gen) function(fn *ir.Func) {
	if fn.Host != nil {
		return
	}
	g.fn, g.fr = fn, g.layouts[fn]
	g.freeSlots = nil
	g.traps = map[int]Label{}
	g.trapOrder = nil
	g.ret = g.a.NewLabel()
	a := &g.a

	// Prolog (kanonische Windows-x64-Form für .pdata/.xdata):
	//   push rbp            (1 Byte)
	//   mov rbp, rsp        (3 Byte)
	//   sub rsp, frameBytes (0, 4 oder 7 Byte; Größe steht erst am Ende fest)
	start := g.funcs[fn]
	p1, p2, p3 := a.NewLabel(), a.NewLabel(), a.NewLabel()
	a.Bind(start)
	a.PushR(RBP)
	a.Bind(p1)
	a.MovRR64(RBP, RSP)
	a.Bind(p2)
	subRes := a.Reserve(7) // sub rsp, frameBytes
	a.Bind(p3)

	// Stackprüfung nach sub rsp (vor dem ersten Schreibzugriff auf den Frame)
	var overflow Label
	if fn == g.m.Main {
		a.Lea(RAX, At(RBP, -int32(g.m.StackSize)+stackMargin(g.m.StackSize)))
		a.Store64(RipSym(dataSym, int32(g.stackLimitOff)), RAX)
	} else {
		a.AluRM64(CMP, RSP, RipSym(dataSym, int32(g.stackLimitOff)))
		overflow = a.NewLabel()
		a.Jcc(CondB, overflow)
	}
	// Stack-Proben ab 4 KB Framegröße (wird am Ende eingetragen)
	probeRes := a.Reserve(5)
	afterProbe := a.NewLabel()
	a.Bind(afterProbe)

	// Registerparameter 0..3 in den Schattenbereich des Aufrufers [rbp+16..40]
	// sichern; Ganzzahlen unter 64 Bit auf 64 Bit erweitern (obere Bits sind
	// nach der Windows-x64-Konvention undefiniert).
	for i := 0; i < len(fn.Params) && i < 4; i++ {
		p := fn.Params[i]
		if p.Storage != ir.Indirect && (p.VT == ir.F64 || p.VT == ir.F32) {
			g.unsupported("floating-point parameter")
		}
		r := argRegs[i]
		dst := At(RBP, g.fr.off[p])
		if p.Storage == ir.Indirect {
			a.Store64(dst, r)
			continue
		}
		switch p.Mem {
		case ir.MemI8:
			a.MovsxRR8_64(RAX, r)
			a.Store64(dst, RAX)
		case ir.MemU8:
			a.MovzxRR8(RAX, r)
			a.Store64(dst, RAX)
		case ir.MemI16:
			a.MovsxRR16_64(RAX, r)
			a.Store64(dst, RAX)
		case ir.MemU16:
			a.MovzxRR16(RAX, r)
			a.Store64(dst, RAX)
		case ir.MemI32:
			a.MovRR32(RAX, r) // obere 32 Bit auf 0
			a.Store64(dst, RAX)
		case ir.MemI64:
			a.Store64(dst, r)
		default:
			g.unsupported(fmt.Sprintf("parameter type %v", p.Mem))
		}
	}

	// Blöcke in Reihenfolge aus native.BlockOrder
	order := native.BlockOrder(fn, !g.opts.NoOptimize)
	labels := make(map[*ir.Block]Label, len(order))
	for _, b := range order {
		labels[b] = a.NewLabel()
	}
	for i, b := range order {
		a.Bind(labels[b])
		for _, in := range b.Instrs {
			g.instr(in)
		}
		var next *ir.Block
		if i+1 < len(order) {
			next = order[i+1]
		}
		g.term(b.Term, labels, next)
	}

	// Epilog (Windows-x64-erkennbar: lea rsp, [rbp+0]; pop rbp; ret)
	a.Bind(g.ret)
	a.Lea(RSP, At(RBP, 0))
	a.PopR(RBP)
	a.Ret()

	// Stacküberlauf außerhalb der Reihe
	if fn != g.m.Main {
		a.Bind(overflow)
		a.StoreI64(RipSym(dataSym, int32(g.stackLimitOff)), 0)
		a.Lea(RSP, At(RBP, -32)) // sicherer, 16-Byte-ausgerichteter Schattenbereich
		g.exitWith(202)
	}

	// Laufzeitfehler (vorläufig bis Etappe 39: ExitProcess(code))
	for _, code := range g.trapOrder {
		a.Bind(g.traps[code])
		g.exitWith(code)
	}

	// Prolog-Reserven eintragen (Framegröße jetzt fest, Vielfaches von 16)
	frameBytes := int32(alignUp(int64(g.fr.size)+int64(g.fr.outBytes), 16))
	longSub := binary.LittleEndian.AppendUint32([]byte{0x48, 0x81, 0xEC}, uint32(frameBytes))
	shortSub := longSub
	if frameBytes <= 120 {
		shortSub = []byte{0x48, 0x83, 0xEC, byte(frameBytes)}
	}
	a.FillReserve(subRes, longSub, shortSub)

	if frameBytes < 4096 {
		a.FillReserve(probeRes, []byte{0x90, 0x90, 0x90, 0x90, 0x90}, nil)
	} else {
		// Große Frames: jede 4-KB-Seite abwärts berühren, damit Windows die
		// Guard Page des Stacks nachführt; zuletzt [rsp] selbst.
		probe := a.NewLabel()
		a.PatchJmp(a.ReserveAt(probeRes), probe)
		a.Bind(probe)
		loop := a.NewLabel()
		done := a.NewLabel()
		a.MovRR64(RAX, RBP)
		a.Bind(loop)
		a.AluRI64(SUB, RAX, 4096)
		a.AluRR64(CMP, RAX, RSP)
		a.Jcc(CondB, done)
		a.TestMR32(At(RAX, 0), RAX)
		a.Jmp(loop)
		a.Bind(done)
		a.TestMR32(At(RSP, 0), RAX)
		a.Jmp(afterProbe)
	}

	end := a.NewLabel()
	a.Bind(end)
	g.unwinds = append(g.unwinds, funcUnwind{
		start:      start,
		end:        end,
		hasFrame:   true,
		p1:         p1,
		p2:         p2,
		p3:         p3,
		frameBytes: frameBytes,
	})
}

func (g *gen) trap(code int) Label {
	if l, ok := g.traps[code]; ok {
		return l
	}
	l := g.a.NewLabel()
	g.traps[code] = l
	g.trapOrder = append(g.trapOrder, code)
	return l
}

// exitWith beendet das Programm vorläufig bis Etappe 39 direkt über
// ExitProcess(code).
func (g *gen) exitWith(code int) {
	g.a.MovRI32(RCX, int32(code))
	g.a.CallSym(g.importSym("kernel32.dll", "ExitProcess"))
	g.a.Ud2()
}

// ---------------------------------------------------------------------------
// Anweisungen und Block-Enden

func (g *gen) instr(in ir.Instr) {
	switch in := in.(type) {
	case ir.Line, ir.SetPos:
		// Fehlerstellen folgen in Etappe 37/39
	case ir.Set:
		g.eval(in.Val)
		g.storeVar(in.Var)
	case ir.Store:
		g.eval(in.Addr)
		slot := g.allocSlot()
		g.a.Store64(At(RBP, slot), RAX)
		g.eval(in.Val)
		g.a.Load64(RCX, At(RBP, slot))
		g.freeSlot(slot)
		g.storeMem(in.Mem, At(RCX, int32(in.Off)), RAX)
	case ir.Copy:
		g.callHelper3("$memmove", in.Dst, in.Src, in.N)
	case ir.Fill:
		g.callHelper3("$memset", in.Dst, in.Val, in.N)
	case ir.Call:
		g.emitCall(in.Args, in.Dst, func() { g.a.Call(g.funcs[in.Fn]) })
	case ir.HostCall:
		g.emitCall(in.Args, in.Dst, func() { g.a.CallSym(g.importSym(in.Fn.Module, in.Fn.Name)) })
	case ir.CallIndirect:
		g.eval(in.Index)
		slot := g.allocSlot()
		g.a.Store64(At(RBP, slot), RAX)
		g.emitCall(in.Args, in.Dst, func() {
			g.a.Load64(R11, At(RBP, slot))
			g.a.CallR(R11)
		})
		g.freeSlot(slot)
	case ir.SetOp:
		g.unsupported("set operation")
	case ir.Grow:
		g.unsupported("memory grow")
	default:
		g.unsupported(fmt.Sprintf("instruction %T", in))
	}
}

func (g *gen) callHelper3(name string, a0, a1, a2 ir.Expr) {
	args := []ir.Expr{a0, a1, a2}
	g.emitCall(args, nil, func() { g.a.Call(g.helper(name)) })
}

func (g *gen) emitCall(args []ir.Expr, dst *ir.Var, emit func()) {
	a := &g.a
	for _, arg := range args {
		if arg.VT() == ir.F64 || arg.VT() == ir.F32 {
			g.unsupported("floating-point call argument")
		}
	}
	if dst != nil && (dst.VT == ir.F64 || dst.VT == ir.F32) {
		g.unsupported("floating-point call result")
	}
	// Alle Argumente im festen Ausgabebereich [rsp+8*i] ablegen (kein push,
	// keine Registerkonflikte zwischen den Ausdrücken), dann 0..3 nach
	// rcx, rdx, r8, r9 laden.
	for i, arg := range args {
		g.eval(arg)
		if arg.VT() == ir.I32 {
			a.MovRR32(RAX, RAX) // obere 32 Bit auf 0
		}
		a.Store64(At(RSP, int32(8*i)), RAX)
	}
	for i := 0; i < len(args) && i < 4; i++ {
		a.Load64(argRegs[i], At(RSP, int32(8*i)))
	}
	emit()
	if dst != nil {
		g.storeVar(dst)
	}
}

func (g *gen) term(t ir.Term, labels map[*ir.Block]Label, next *ir.Block) {
	a := &g.a
	switch t := t.(type) {
	case ir.Jump:
		if t.To != next {
			a.Jmp(labels[t.To])
		}
	case ir.Branch:
		g.eval(t.Cond)
		a.Test32(RAX, RAX)
		switch {
		case t.Else == next:
			a.Jcc(CondNE, labels[t.Then])
		case t.Then == next:
			a.Jcc(CondE, labels[t.Else])
		default:
			a.Jcc(CondNE, labels[t.Then])
			a.Jmp(labels[t.Else])
		}
	case ir.Return:
		if r := g.fn.Result; r != nil && r.Scalar {
			if r.VT == ir.F64 || r.VT == ir.F32 {
				g.unsupported("floating-point return")
			}
			g.loadVar(r)
		}
		if next != nil {
			a.Jmp(g.ret)
		}
	case ir.Trap:
		if t.CodeVar != nil {
			g.loadVar(t.CodeVar)
			a.AluRI32(AND, RAX, 0xFFFF)
			a.MovRR32(RCX, RAX)
			a.CallSym(g.importSym("kernel32.dll", "ExitProcess"))
			a.Ud2()
		} else {
			g.exitWith(t.Code)
		}
	case ir.Unreachable:
		a.Ud2()
	default:
		g.unsupported(fmt.Sprintf("block end %T", t))
	}
}

// ---------------------------------------------------------------------------
// Variablen und Ausdrücke (Ergebnis immer in RAX)

func (g *gen) frameBase(target *ir.Func, r Reg) {
	a := &g.a
	if target == g.fn {
		a.MovRR64(r, RBP)
		return
	}
	base := RBP
	for p := g.fn; p != target; p = p.Parent {
		if p.StaticLink == nil {
			panic("amd64: keine Verbindung zur umschließenden Funktion " + target.Name)
		}
		a.Load64(r, At(base, g.layouts[p].off[p.StaticLink]))
		base = r
	}
}

// varAddr lädt die Adresse der Variable v nach r.
func (g *gen) varAddr(v *ir.Var, r Reg) {
	a := &g.a
	if v.Storage == ir.Global {
		a.Lea(r, RipSym(dataSym, int32(v.Offset-g.m.DataBase)))
		return
	}
	off := g.layouts[v.Owner].off[v]
	base := RBP
	if v.Owner != g.fn {
		g.frameBase(v.Owner, r)
		base = r
	}
	if v.Storage == ir.Indirect {
		a.Load64(r, At(base, off))
		return
	}
	a.Lea(r, At(base, off))
}

func (g *gen) loadVar(v *ir.Var) {
	if v.Storage == ir.Global {
		g.loadMem(v.Mem, RipSym(dataSym, int32(v.Offset-g.m.DataBase)), RAX)
		return
	}
	if v.Owner == g.fn && v.Storage != ir.Indirect {
		g.loadMem(v.Mem, At(RBP, g.fr.off[v]), RAX)
		return
	}
	g.varAddr(v, RCX)
	g.loadMem(v.Mem, At(RCX, 0), RAX)
}

func (g *gen) storeVar(v *ir.Var) {
	if v.Storage == ir.Global {
		g.storeMem(v.Mem, RipSym(dataSym, int32(v.Offset-g.m.DataBase)), RAX)
		return
	}
	if v.Owner == g.fn && v.Storage != ir.Indirect {
		g.storeMem(v.Mem, At(RBP, g.fr.off[v]), RAX)
		return
	}
	g.varAddr(v, RCX)
	g.storeMem(v.Mem, At(RCX, 0), RAX)
}

func (g *gen) loadMem(mt ir.MemType, m Mem, r Reg) {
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
	case ir.MemI32:
		a.Load32(r, m)
	case ir.MemI64:
		a.Load64(r, m)
	default:
		g.unsupported(fmt.Sprintf("load %v", mt))
	}
}

func (g *gen) storeMem(mt ir.MemType, m Mem, r Reg) {
	a := &g.a
	switch mt {
	case ir.MemI8, ir.MemU8:
		a.Store8(m, r)
	case ir.MemI16, ir.MemU16:
		a.Store16(m, r)
	case ir.MemI32:
		a.Store32(m, r)
	case ir.MemI64:
		a.Store64(m, r)
	default:
		g.unsupported(fmt.Sprintf("store %v", mt))
	}
}

func (g *gen) eval(e ir.Expr) {
	a := &g.a
	switch e := e.(type) {
	case ir.IntConst:
		if e.V == 0 {
			a.AluRR32(XOR, RAX, RAX)
		} else {
			a.MovRI32(RAX, e.V)
		}
	case ir.Int64Const:
		switch {
		case e.V == 0:
			a.AluRR32(XOR, RAX, RAX)
		case e.V >= 0 && e.V <= 0xFFFFFFFF:
			a.MovRI32(RAX, int32(e.V))
		case e.V >= -0x80000000 && e.V < 0:
			a.MovRI64Sign(RAX, int32(e.V))
		default:
			a.MovRI64(RAX, e.V)
		}
	case ir.FloatConst:
		g.unsupported("floating-point constant")
	case ir.Get:
		g.loadVar(e.Var)
	case ir.Addr:
		g.varAddr(e.Var, RAX)
	case ir.FrameBase:
		g.frameBase(e.F, RAX)
	case ir.FuncRef:
		a.Lea(RAX, RipLabel(g.funcLabel(e.Index)))
	case ir.Load:
		g.eval(e.Addr)
		g.loadMem(e.Mem, At(RAX, int32(e.Off)), RAX)
	case ir.Un:
		g.evalUn(e)
	case ir.Bin:
		g.evalBin(e)
	case ir.SetCmp:
		g.unsupported("set comparison")
	case ir.HeapBase, ir.MemSize:
		g.unsupported(fmt.Sprintf("intrinsic %T", e))
	default:
		g.unsupported(fmt.Sprintf("expression %T", e))
	}
}

func (g *gen) evalUn(e ir.Un) {
	a := &g.a
	g.eval(e.X)
	switch e.Op {
	case ir.EqzI:
		a.Test32(RAX, RAX)
		a.Setcc(CondE, RAX)
		a.MovzxRR8(RAX, RAX)
	case ir.EqzL:
		a.Test64(RAX, RAX)
		a.Setcc(CondE, RAX)
		a.MovzxRR8(RAX, RAX)
	case ir.Ext8:
		a.MovsxRR8(RAX, RAX)
	case ir.Ext16:
		a.MovsxRR16(RAX, RAX)
	case ir.ExtS64:
		a.MovsxdRR(RAX, RAX)
	case ir.ExtU64, ir.WrapL:
		a.MovRR32(RAX, RAX)
	default:
		g.unsupported(fmt.Sprintf("unary op %v", e.Op))
	}
}

func (g *gen) evalBin(e ir.Bin) {
	a := &g.a
	g.eval(e.X)
	slot := g.allocSlot()
	a.Store64(At(RBP, slot), RAX)
	g.eval(e.Y)
	a.MovRR64(RCX, RAX) // RCX = rechts
	a.Load64(RAX, At(RBP, slot))
	g.freeSlot(slot) // RAX = links

	switch e.Op {
	case ir.AddI:
		a.AluRR32(ADD, RAX, RCX)
	case ir.SubI:
		a.AluRR32(SUB, RAX, RCX)
	case ir.MulI:
		a.Imul32(RAX, RCX)
	case ir.AndI:
		a.AluRR32(AND, RAX, RCX)
	case ir.OrI:
		a.AluRR32(OR, RAX, RCX)
	case ir.XorI:
		a.AluRR32(XOR, RAX, RCX)
	case ir.ShlI:
		a.ShiftCL32(SHL, RAX)
	case ir.ShrI:
		a.ShiftCL32(SHR, RAX)
	case ir.DivI, ir.RemI:
		a.Test32(RCX, RCX)
		a.Jcc(CondE, g.trap(200))
		ok := a.NewLabel()
		a.AluRI32(CMP, RAX, -1<<31)
		a.Jcc(CondNE, ok)
		a.AluRI32(CMP, RCX, -1)
		a.Jcc(CondE, g.trap(200))
		a.Bind(ok)
		a.Cdq()
		a.Idiv32(RCX)
		if e.Op == ir.RemI {
			a.MovRR32(RAX, RDX)
		}
	case ir.DivU, ir.RemU:
		a.Test32(RCX, RCX)
		a.Jcc(CondE, g.trap(200))
		a.AluRR32(XOR, RDX, RDX)
		a.Div32(RCX)
		if e.Op == ir.RemU {
			a.MovRR32(RAX, RDX)
		}
	case ir.EqI, ir.NeI, ir.LtI, ir.LeI, ir.GtI, ir.GeI, ir.LtU, ir.LeU, ir.GtU, ir.GeU:
		a.AluRR32(CMP, RAX, RCX)
		a.Setcc(cmpCond(e.Op), RAX)
		a.MovzxRR8(RAX, RAX)

	case ir.AddL:
		a.AluRR64(ADD, RAX, RCX)
	case ir.SubL:
		a.AluRR64(SUB, RAX, RCX)
	case ir.MulL:
		a.Imul64(RAX, RCX)
	case ir.AndL:
		a.AluRR64(AND, RAX, RCX)
	case ir.OrL:
		a.AluRR64(OR, RAX, RCX)
	case ir.XorL:
		a.AluRR64(XOR, RAX, RCX)
	case ir.ShlL:
		a.ShiftCL64(SHL, RAX)
	case ir.ShrL:
		a.ShiftCL64(SHR, RAX)
	case ir.DivL, ir.RemL:
		a.Test64(RCX, RCX)
		a.Jcc(CondE, g.trap(200))
		ok := a.NewLabel()
		a.MovRI64(R8, -1<<63)
		a.AluRR64(CMP, RAX, R8)
		a.Jcc(CondNE, ok)
		a.AluRI64(CMP, RCX, -1)
		a.Jcc(CondE, g.trap(200))
		a.Bind(ok)
		a.Cqo()
		a.Idiv64(RCX)
		if e.Op == ir.RemL {
			a.MovRR64(RAX, RDX)
		}
	case ir.DivUL, ir.RemUL:
		a.Test64(RCX, RCX)
		a.Jcc(CondE, g.trap(200))
		a.AluRR32(XOR, RDX, RDX)
		a.Div64(RCX)
		if e.Op == ir.RemUL {
			a.MovRR64(RAX, RDX)
		}
	case ir.EqL, ir.NeL, ir.LtL, ir.LeL, ir.GtL, ir.GeL, ir.LtUL, ir.LeUL, ir.GtUL, ir.GeUL:
		a.AluRR64(CMP, RAX, RCX)
		a.Setcc(cmpCond(e.Op), RAX)
		a.MovzxRR8(RAX, RAX)

	default:
		g.unsupported(fmt.Sprintf("binary op %v", e.Op))
	}
}

func cmpCond(op ir.Op) Cond {
	switch op {
	case ir.EqI, ir.EqL:
		return CondE
	case ir.NeI, ir.NeL:
		return CondNE
	case ir.LtI, ir.LtL:
		return CondL
	case ir.LeI, ir.LeL:
		return CondLE
	case ir.GtI, ir.GtL:
		return CondG
	case ir.GeI, ir.GeL:
		return CondGE
	case ir.LtU, ir.LtUL:
		return CondB
	case ir.LeU, ir.LeUL:
		return CondBE
	case ir.GtU, ir.GtUL:
		return CondA
	case ir.GeU, ir.GeUL:
		return CondAE
	default:
		panic("amd64: kein Vergleichsoperator")
	}
}

// ---------------------------------------------------------------------------
// Hilfsroutinen ($memmove, $memset) mit Unwind-Daten (rsi/rdi gesichert)

func (g *gen) emitHelpers() {
	a := &g.a
	for _, name := range g.helperUse {
		start := g.helpers[name]
		end := a.NewLabel()
		p1, p2 := a.NewLabel(), a.NewLabel()
		a.Bind(start)
		switch name {
		case "$memmove":
			// rcx = dst, rdx = src, r8 = n (überlappungssicher)
			a.PushR(RSI)
			a.Bind(p1)
			a.PushR(RDI)
			a.Bind(p2)
			done, fwd := a.NewLabel(), a.NewLabel()
			a.Test64(R8, R8)
			a.Jcc(CondLE, done)
			a.MovRR64(RDI, RCX)
			a.MovRR64(RSI, RDX)
			a.MovRR64(RCX, R8)
			a.AluRR64(CMP, RDI, RSI)
			a.Jcc(CondBE, fwd)
			// Überlappung: dst > src && dst < src + n → rückwärts kopieren
			a.Lea(RAX, At(RSI, 0).WithIndex(RCX, 1))
			a.AluRR64(CMP, RDI, RAX)
			a.Jcc(CondAE, fwd)
			a.Lea(RSI, At(RSI, -1).WithIndex(RCX, 1))
			a.Lea(RDI, At(RDI, -1).WithIndex(RCX, 1))
			a.Std()
			a.RepMovsb()
			a.Cld()
			a.Jmp(done)
			a.Bind(fwd)
			a.RepMovsb()
			a.Bind(done)
			a.PopR(RDI)
			a.PopR(RSI)
			a.Ret()
			a.Bind(end)
			g.unwinds = append(g.unwinds, funcUnwind{
				start: start, end: end,
				pushes: []pushMark{{after: p1, reg: RSI}, {after: p2, reg: RDI}},
			})
		case "$memset":
			// rcx = dst, rdx = val, r8 = n
			a.PushR(RDI)
			a.Bind(p1)
			done := a.NewLabel()
			a.Test64(R8, R8)
			a.Jcc(CondLE, done)
			a.MovRR64(RDI, RCX)
			a.MovRR32(RAX, RDX)
			a.MovRR64(RCX, R8)
			a.RepStosb()
			a.Bind(done)
			a.PopR(RDI)
			a.Ret()
			a.Bind(end)
			g.unwinds = append(g.unwinds, funcUnwind{
				start: start, end: end,
				pushes: []pushMark{{after: p1, reg: RDI}},
			})
		}
	}
}

// ---------------------------------------------------------------------------
// Zusammensetzen zum obj.File

func (g *gen) link() *obj.File {
	m := g.m
	f := g.file
	data := &obj.Section{Name: ".data", Data: append([]byte{}, m.Data...), Write: true}
	data.BSS = g.stackLimitOff + 8 - int64(len(m.Data))
	text := &obj.Section{Name: ".text", Data: g.a.B, Exec: true}
	rdata := &obj.Section{Name: ".rdata"}
	pdata := g.buildPData(text, rdata)

	for _, r := range g.dataRefs {
		binary.LittleEndian.PutUint64(data.Data[r.off:], uint64(g.a.Offset(r.l)))
		data.Relocs = append(data.Relocs, obj.Reloc{Off: r.off, Kind: obj.Abs64, Target: obj.Ref{Sec: text}})
	}
	for _, r := range g.a.Relocs {
		var target obj.Ref
		switch r.Sym {
		case TextSym:
			target = obj.Ref{Sec: text}
		case dataSym:
			target = obj.Ref{Sec: data}
		case rdataSym:
			target = obj.Ref{Sec: rdata}
		default:
			im, ok := g.imports[r.Sym]
			if !ok {
				panic("amd64: unbekanntes Symbol " + r.Sym)
			}
			target = obj.Ref{Import: im}
		}
		var kind obj.RelocKind
		switch r.Kind {
		case Abs32:
			kind = obj.Abs32
		case Rel32:
			kind = obj.Rel32
		case Abs64:
			kind = obj.Abs64
		}
		text.Relocs = append(text.Relocs, obj.Reloc{Off: int64(r.Off), Kind: kind, Target: target})
	}
	f.Sections = []*obj.Section{data, text}
	if len(rdata.Data) > 0 {
		f.Sections = append(f.Sections, rdata)
	}
	if len(pdata.Data) > 0 {
		f.Sections = append(f.Sections, pdata)
	}
	f.Entry = obj.Ref{Sec: text, Off: int64(g.a.Offset(g.funcs[m.Main]))}
	return f
}
