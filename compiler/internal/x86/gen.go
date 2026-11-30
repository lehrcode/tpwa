package x86

import (
	"encoding/binary"
	"fmt"
	"path"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/obj"
	"github.com/lehrcode/tpwa/compiler/internal/source"
)

// Codegenerator (Etappe 23: Teilmenge mit i32). Aufbau:
//
//   - Jede Variable hat einen festen Platz relativ zu ebp: Parameter bei
//     [ebp+8+4*i] (Argumente von rechts nach links gestapelt), alle übrigen
//     Variablen und Hilfswerte im Frame darunter. Ausdrücke rechnen in eax,
//     ecx und edx; nichts bleibt über eine Anweisung hinweg in Registern.
//   - Aufrufkonvention intern wie stdcall: Argumente von rechts nach links
//     auf dem Stack, der Aufgerufene räumt sie ab (ret 4n), Ergebnis in eax.
//     esi und edi werden nur in Copy/Fill benutzt und dort gesichert; so
//     passen Importe aus der Windows-API (stdcall) ohne Hülle dazu.
//   - Die Frame-Adresse einer Funktion (für Static Links und
//     ir.FrameBase) ist ihr ebp.
//   - Prozedurale Werte bleiben wie unter wasip1 Indizes in die
//     Funktionstabelle; die Tabelle liegt in .rdata und enthält die
//     Code-Adressen (Einträge für Importe zeigen auf eine Sprungstelle
//     jmp [IAT]).
//   - Laufzeitfehler (ir.Trap) beenden das Programm vorerst nur mit
//     ExitProcess(Fehlernummer); Meldung und Exit-Prozeduren folgen in
//     Etappe 26. ir.Line wird noch nicht ausgewertet.

// Generate übersetzt das Modul in ein obj.File mit den Abschnitten .data
// (Daten und BSS ab m.DataBase, muss der erste Abschnitt sein), .text und
// .rdata. Was die Teilmenge noch nicht kann, ergibt Error 902 an der
// betroffenen Routine.
func Generate(m *ir.Module) (f *obj.File, err error) {
	g := &gen{m: m, file: &obj.File{}, funcs: map[*ir.Func]Label{}, layouts: map[*ir.Func]*frame{},
		thunks: map[*ir.Host]Label{}}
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
	g.memmove = g.a.NewLabel()
	for _, fn := range m.Funcs {
		g.function(fn)
	}
	g.emitMemmove()
	// Sprungstellen für Importe in der Funktionstabelle
	for _, t := range m.Table {
		if t.Host != nil {
			if _, ok := g.thunks[t.Host]; !ok {
				l := g.a.NewLabel()
				g.thunks[t.Host] = l
				g.a.Bind(l)
				g.a.JmpSym(g.importSym(t.Host.Module, t.Host.Name))
			}
		}
	}
	if err := g.a.Finish(); err != nil {
		return nil, err
	}
	return g.link(), nil
}

type gen struct {
	m       *ir.Module
	file    *obj.File
	a       Asm
	funcs   map[*ir.Func]Label
	layouts map[*ir.Func]*frame
	thunks  map[*ir.Host]Label
	memmove Label
	imports map[string]*obj.Import
	fn      *ir.Func // Funktion in Arbeit
}

// frame ist die Lage der Variablen einer Funktion relativ zu ihrem ebp.
type frame struct {
	off     map[*ir.Var]int32
	size    int32 // Bytes unterhalb von ebp
	nparams int
}

func alignUp(v, a int64) int64 {
	if a <= 1 {
		return v
	}
	return (v + a - 1) / a * a
}

// layout legt die Plätze der Variablen fest.
func (g *gen) layout(fn *ir.Func) *frame {
	fr := &frame{off: map[*ir.Var]int32{}, nparams: len(fn.Params)}
	size := int64(0)
	for _, v := range fn.Vars {
		switch {
		case v.Param >= 0:
			if v.Storage != ir.Indirect && v.VT != ir.I32 {
				g.unsupportedAt(fn, "parameters other than 32 bit")
			}
			fr.off[v] = int32(8 + 4*v.Param)
		case v.Storage == ir.Global:
		default:
			n, al := int64(4), int64(4)
			if !v.Scalar {
				n, al = v.Type.Size(), max(v.Type.Align(), 4)
			} else if v.VT != ir.I32 {
				g.unsupportedAt(fn, "Int64 and real types")
			}
			size = alignUp(size+n, al)
			fr.off[v] = int32(-size)
		}
	}
	fr.size = int32(alignUp(size, 4))
	return fr
}

// unsupportedAt meldet Error 902 an der Deklaration der Routine.
func (g *gen) unsupportedAt(fn *ir.Func, what string) {
	pos := source.Pos{Line: fn.Pos.Line, Col: 1}
	if fn.Pos.File < len(g.m.Files) {
		pos.File = g.m.Files[fn.Pos.File]
	}
	name := fn.Display
	if name == "" {
		name = path.Base(fn.Name)
	}
	panic(source.Errorf(pos, source.ErrNotSupported, "win32: %s in %s, ab Etappe 24", what, name))
}

func (g *gen) unsupported(what string) { g.unsupportedAt(g.fn, what) }

// importSym liefert den Namen der Relocation für einen Import.
func (g *gen) importSym(dll, name string) string {
	if g.imports == nil {
		g.imports = map[string]*obj.Import{}
	}
	key := "imp:" + dll + "!" + name
	if _, ok := g.imports[key]; !ok {
		g.imports[key] = g.file.Import(dll, name)
	}
	return key
}

// ---------------------------------------------------------------------------
// Funktionen

func (g *gen) function(fn *ir.Func) {
	if fn.Host != nil {
		return // Import selbst (nur in der Funktionstabelle)
	}
	g.fn = fn
	a := &g.a
	fr := g.layouts[fn]
	a.Bind(g.funcs[fn])
	a.PushR(EBP)
	a.MovRR(EBP, ESP)
	g.reserve(fr.size)
	// Blöcke in der Reihenfolge der IR, nur erreichbare
	reach := reachable(fn)
	labels := map[*ir.Block]Label{}
	var order []*ir.Block
	for _, b := range fn.Blocks {
		if reach[b] {
			labels[b] = a.NewLabel()
			order = append(order, b)
		}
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
}

// reserve legt den Frame an; große Frames berühren jede Seite der Reihe
// nach, damit die Schutzseite des Stacks mitwächst.
func (g *gen) reserve(size int32) {
	a := &g.a
	const page = 4096
	if size >= page {
		loop := a.NewLabel()
		a.MovRI(ECX, size/page)
		a.Bind(loop)
		a.AluRI(SUB, ESP, page)
		a.Store(At(ESP, 0), EAX)
		a.AluRI(SUB, ECX, 1)
		a.Jcc(CondNE, loop)
		size %= page
	}
	if size > 0 {
		a.AluRI(SUB, ESP, size)
	}
}

func reachable(fn *ir.Func) map[*ir.Block]bool {
	seen := map[*ir.Block]bool{}
	var visit func(b *ir.Block)
	visit = func(b *ir.Block) {
		if b == nil || seen[b] {
			return
		}
		seen[b] = true
		for _, s := range b.Succs() {
			visit(s)
		}
	}
	visit(fn.Entry)
	return seen
}

func (g *gen) epilog() {
	a := &g.a
	a.MovRR(ESP, EBP)
	a.PopR(EBP)
	a.Ret(uint16(4 * g.layouts[g.fn].nparams))
}

func (g *gen) term(t ir.Term, labels map[*ir.Block]Label, next *ir.Block) {
	a := &g.a
	switch t := t.(type) {
	case ir.Jump:
		if t.To != next {
			a.Jmp(labels[t.To])
		}
	case ir.Branch:
		g.expr(t.Cond)
		a.Test(EAX, EAX)
		a.Jcc(CondNE, labels[t.Then])
		if t.Else != next {
			a.Jmp(labels[t.Else])
		}
	case ir.Return:
		if r := g.fn.Result; r != nil && r.Scalar {
			g.loadVar(r)
		}
		g.epilog()
	case ir.Trap:
		// vorläufig (Etappe 26: Meldung, Exit-Prozeduren): ExitProcess(Nummer)
		if t.CodeVar != nil {
			g.loadVar(t.CodeVar)
			a.AluRI(AND, EAX, 0xFFFF)
			a.PushR(EAX)
		} else {
			a.PushI(int32(t.Code))
		}
		a.CallSym(g.importSym("kernel32.dll", "ExitProcess"))
	case ir.Unreachable:
		a.Ud2()
	default:
		g.unsupported(fmt.Sprintf("block end %T", t))
	}
}

// ---------------------------------------------------------------------------
// Variablen

// varMem liefert den Speicheroperanden einer Variable (bei var-Parametern
// das Ziel ihrer Adresse). Es benutzt höchstens ecx.
func (g *gen) varMem(v *ir.Var) Mem {
	a := &g.a
	if v.Storage == ir.Global {
		return Abs(int32(v.Offset))
	}
	base := EBP
	if v.Owner != nil && v.Owner != g.fn {
		g.frameBase(v.Owner, ECX)
		base = ECX
	}
	off := g.layouts[v.Owner].off[v]
	if v.Storage == ir.Indirect {
		a.Load(ECX, At(base, off))
		return At(ECX, 0)
	}
	return At(base, off)
}

// frameBase lädt die Frame-Adresse (ebp) der umschließenden Funktion target
// über die Kette der Static Links nach r.
func (g *gen) frameBase(target *ir.Func, r Reg) {
	a := &g.a
	if target == g.fn {
		a.MovRR(r, EBP)
		return
	}
	base := EBP
	for p := g.fn; p != target; p = p.Parent {
		if p.StaticLink == nil {
			panic("x86: keine Verbindung zur umschließenden Funktion " + target.Name)
		}
		a.Load(r, At(base, g.layouts[p].off[p.StaticLink]))
		base = r
	}
}

// load lädt einen Wert der Breite mem von m nach eax.
func (g *gen) load(mem ir.MemType, m Mem) {
	a := &g.a
	switch mem {
	case ir.MemI8:
		a.Movsx8(EAX, m)
	case ir.MemU8:
		a.Movzx8(EAX, m)
	case ir.MemI16:
		a.Movsx16(EAX, m)
	case ir.MemU16:
		a.Movzx16(EAX, m)
	case ir.MemI32:
		a.Load(EAX, m)
	default:
		g.unsupported("Int64 and real types")
	}
}

// store schreibt eax mit der Breite mem nach m.
func (g *gen) store(mem ir.MemType, m Mem) {
	a := &g.a
	switch mem {
	case ir.MemI8, ir.MemU8:
		a.Store8(m, EAX)
	case ir.MemI16, ir.MemU16:
		a.Store16(m, EAX)
	case ir.MemI32:
		a.Store(m, EAX)
	default:
		g.unsupported("Int64 and real types")
	}
}

func (g *gen) loadVar(v *ir.Var) { g.load(v.Mem, g.varMem(v)) }

// storeVar schreibt eax in die Variable (ecx wird dabei benutzt).
func (g *gen) storeVar(v *ir.Var) { g.store(v.Mem, g.varMem(v)) }

// ---------------------------------------------------------------------------
// Ausdrücke (Ergebnis in eax)

var cmpConds = map[ir.Op]Cond{
	ir.EqI: CondE, ir.NeI: CondNE, ir.LtI: CondL, ir.LeI: CondLE, ir.GtI: CondG, ir.GeI: CondGE,
}

var aluOps = map[ir.Op]Alu{ir.AddI: ADD, ir.SubI: SUB, ir.AndI: AND, ir.OrI: OR, ir.XorI: XOR}

func (g *gen) expr(e ir.Expr) {
	a := &g.a
	if e.VT() != ir.I32 {
		g.unsupported("Int64 and real types")
	}
	switch e := e.(type) {
	case ir.IntConst:
		a.MovRI(EAX, e.V)
	case ir.Get:
		g.loadVar(e.Var)
	case ir.Addr:
		v := e.Var
		switch {
		case v.Storage == ir.Global:
			a.MovRI(EAX, int32(v.Offset))
		case v.Storage == ir.Indirect:
			base := EBP
			if v.Owner != g.fn {
				g.frameBase(v.Owner, ECX)
				base = ECX
			}
			a.Load(EAX, At(base, g.layouts[v.Owner].off[v]))
		default:
			base := EBP
			if v.Owner != g.fn {
				g.frameBase(v.Owner, ECX)
				base = ECX
			}
			a.Lea(EAX, At(base, g.layouts[v.Owner].off[v]))
		}
	case ir.Load:
		g.expr(e.Addr)
		g.load(e.Mem, At(EAX, int32(e.Off)))
	case ir.FrameBase:
		g.frameBase(e.F, EAX)
	case ir.Bin:
		g.binary(e)
	case ir.Un:
		g.expr(e.X)
		switch e.Op {
		case ir.EqzI:
			a.Test(EAX, EAX)
			a.Setcc(CondE, EAX)
			a.MovzxRR8(EAX, EAX)
		case ir.Ext8:
			a.MovsxRR8(EAX, EAX)
		case ir.Ext16:
			a.MovsxRR16(EAX, EAX)
		default:
			g.unsupported("operator " + e.Op.String())
		}
	default:
		g.unsupported(fmt.Sprintf("expression %T", e))
	}
}

func (g *gen) binary(e ir.Bin) {
	a := &g.a
	if c, ok := e.Y.(ir.IntConst); ok {
		if op, ok := aluOps[e.Op]; ok {
			g.expr(e.X)
			a.AluRI(op, EAX, c.V)
			return
		}
	}
	g.expr(e.Y)
	a.PushR(EAX)
	g.expr(e.X)
	a.PopR(ECX)
	if op, ok := aluOps[e.Op]; ok {
		a.AluRR(op, EAX, ECX)
		return
	}
	if c, ok := cmpConds[e.Op]; ok {
		a.AluRR(CMP, EAX, ECX)
		a.Setcc(c, EAX)
		a.MovzxRR8(EAX, EAX)
		return
	}
	switch e.Op {
	case ir.MulI:
		a.Imul(EAX, ECX)
	case ir.DivI, ir.RemI:
		a.Cdq()
		a.Idiv(ECX)
		if e.Op == ir.RemI {
			a.MovRR(EAX, EDX)
		}
	case ir.ShlI:
		a.ShiftCL(SHL, EAX)
	case ir.ShrI:
		a.ShiftCL(SHR, EAX)
	default:
		g.unsupported("operator " + e.Op.String())
	}
}

// ---------------------------------------------------------------------------
// Anweisungen

func (g *gen) instr(in ir.Instr) {
	a := &g.a
	switch in := in.(type) {
	case ir.Line:
		// Etappe 26 (Zeilen für Laufzeitfehlermeldungen)
	case ir.Set:
		g.expr(in.Val)
		g.storeVar(in.Var)
	case ir.Store:
		if in.Val.VT() != ir.I32 {
			g.unsupported("Int64 and real types")
		}
		g.expr(in.Val)
		a.PushR(EAX)
		g.expr(in.Addr)
		a.MovRR(ECX, EAX)
		a.PopR(EAX)
		g.store(in.Mem, At(ECX, int32(in.Off)))
	case ir.Copy:
		g.expr(in.N)
		a.PushR(EAX)
		g.expr(in.Src)
		a.PushR(EAX)
		g.expr(in.Dst)
		a.MovRR(EDX, EAX)
		a.PopR(EAX)
		a.PopR(ECX)
		a.PushR(ESI)
		a.PushR(EDI)
		a.MovRR(EDI, EDX)
		a.MovRR(ESI, EAX)
		a.Call(g.memmove)
		a.PopR(EDI)
		a.PopR(ESI)
	case ir.Fill:
		g.expr(in.N)
		a.PushR(EAX)
		g.expr(in.Val)
		a.PushR(EAX)
		g.expr(in.Dst)
		a.MovRR(EDX, EAX)
		a.PopR(EAX)
		a.PopR(ECX)
		a.PushR(EDI)
		a.MovRR(EDI, EDX)
		a.RepStosb()
		a.PopR(EDI)
	case ir.Call:
		g.pushArgs(in.Args)
		a.Call(g.funcs[in.Fn])
		g.result(in.Dst)
	case ir.HostCall:
		for _, vt := range append(append([]ir.ValType{}, in.Fn.Params...), in.Fn.Result...) {
			if vt != ir.I32 {
				g.unsupported("external with types other than 32 bit")
			}
		}
		g.pushArgs(in.Args)
		a.CallSym(g.importSym(in.Fn.Module, in.Fn.Name))
		g.result(in.Dst)
	case ir.CallIndirect:
		g.pushArgs(in.Args)
		g.expr(in.Index)
		a.LoadSym(EAX, EAX, "$table", -4) // Tabelle[Index-1]
		a.CallR(EAX)
		g.result(in.Dst)
	default:
		g.unsupported(fmt.Sprintf("statement %T", in))
	}
}

// pushArgs legt die Argumente von rechts nach links auf den Stack.
func (g *gen) pushArgs(args []ir.Expr) {
	for i := len(args) - 1; i >= 0; i-- {
		g.expr(args[i])
		g.a.PushR(EAX)
	}
}

// result speichert das Ergebnis eines Aufrufs (eax) in dst.
func (g *gen) result(dst *ir.Var) {
	if dst != nil {
		g.storeVar(dst)
	}
}

// emitMemmove erzeugt die Hilfsroutine für ir.Copy: kopiert ecx Bytes von
// esi nach edi, auch bei Überlappung (wie memory.copy).
func (g *gen) emitMemmove() {
	a := &g.a
	a.Bind(g.memmove)
	fwd := a.NewLabel()
	a.AluRR(CMP, EDI, ESI)
	a.Jcc(CondBE, fwd) // Ziel vor der Quelle: vorwärts
	a.MovRR(EAX, ESI)
	a.AluRR(ADD, EAX, ECX)
	a.AluRR(CMP, EDI, EAX)
	a.Jcc(CondAE, fwd) // Ziel hinter dem Ende der Quelle: vorwärts
	a.AluRR(ADD, ESI, ECX)
	a.AluRI(SUB, ESI, 1)
	a.AluRR(ADD, EDI, ECX)
	a.AluRI(SUB, EDI, 1)
	a.Std()
	a.RepMovsb()
	a.Cld()
	a.Ret(0)
	a.Bind(fwd)
	a.RepMovsb()
	a.Ret(0)
}

// ---------------------------------------------------------------------------
// Zusammensetzen

// link legt die Abschnitte an und übersetzt die Relocations des Codes.
func (g *gen) link() *obj.File {
	m := g.m
	f := g.file
	data := &obj.Section{Name: ".data", Data: m.Data, Write: true}
	if end := m.BSSBase + m.BSSSize; end > m.DataBase+int64(len(m.Data)) {
		data.BSS = end - m.DataBase - int64(len(m.Data))
	}
	text := &obj.Section{Name: ".text", Data: g.a.B, Exec: true}
	rdata := &obj.Section{Name: ".rdata", Data: make([]byte, 4*max(len(m.Table), 1))}
	for i, t := range m.Table {
		at := g.funcs[t]
		if t.Host != nil {
			at = g.thunks[t.Host]
		}
		binary.LittleEndian.PutUint32(rdata.Data[4*i:], uint32(g.a.Offset(at)))
		rdata.Relocs = append(rdata.Relocs, obj.Reloc{Off: int64(4 * i), Kind: obj.Abs32, Target: obj.Ref{Sec: text}})
	}
	for _, r := range g.a.Relocs {
		target := obj.Ref{Sec: rdata}
		if im, ok := g.imports[r.Sym]; ok {
			target = obj.Ref{Import: im}
		}
		kind := obj.Abs32
		if r.Kind == Rel32 {
			kind = obj.Rel32
		}
		text.Relocs = append(text.Relocs, obj.Reloc{Off: int64(r.Off), Kind: kind, Target: target})
	}
	f.Sections = []*obj.Section{data, text, rdata}
	f.Entry = obj.Ref{Sec: text, Off: int64(g.a.Offset(g.funcs[m.Main]))}
	return f
}
