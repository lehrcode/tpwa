// Package codegen übersetzt die IR in ein WebAssembly-Modul für das Ziel
// wasip1: Ablage der Variablen, Frames auf dem Schatten-Stack, Static Links,
// strukturierter Kontrollfluss, Speicheraufteilung und Laufzeitfehler.
package codegen

import (
	"math"
	"path"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/types"
	"github.com/lehrcode/tpwa/compiler/internal/wasm"
)

// Options steuert die Codegenerierung.
type Options struct {
	// ForceFrame legt alle Pascal-Variablen in den Frame statt in WASM-Locals.
	// Das prüft, dass jede Variable auslagerbar ist (Static Links, @x, var-
	// Parameter); bis Etappe 20 brauchte das auch der Scheduler.
	ForceFrame bool
	// NoLines lässt Name Section und tpwa.lines weg.
	NoLines bool
}

// Globale des Moduls. Die Laufzeitfehler-Globalen werden exportiert; der
// Runner liest sie nach einem Trap.
const (
	globalSP   = 0 // Schatten-Stack-Zeiger
	globalCode = 1 // Nummer des Laufzeitfehlers (0: echter WASM-Trap)
	globalFile = 2 // Datei der aktuellen Anweisung (Index in tpwa.lines)
	globalLine = 3 // Zeile der aktuellen Anweisung
	globalFunc = 4 // Funktionsindex der aktuellen Prozedur
)

// GlobalExports sind die Namen der exportierten Globalen.
var GlobalExports = [...]string{"", "__rt_code", "__rt_file", "__rt_line", "__rt_func"}

// Generate erzeugt das Binärmodul.
//
// Speicher (PLAN.md): Seite 0 bleibt frei, ab m.DataBase liegt das
// Datensegment (initialisierte Daten, im Modul), dahinter das BSS (nicht
// initialisierte globale Variablen, nicht im Modul), danach der
// Schatten-Stack, der von seinem Ende nach unten wächst, dahinter der Heap
// (rtl/system.pas, wächst mit memory.grow).
func Generate(m *ir.Module, opts Options) []byte {
	mod := &wasm.Module{}
	g := &generator{m: m, mod: mod, opts: opts, funcIndex: map[*ir.Func]uint32{}, hostIndex: map[*ir.Host]uint32{},
		spill: map[*ir.Var]int64{}, frameSize: map[*ir.Func]int64{}}

	// Importe in Reihenfolge der ersten Verwendung: Aufrufe, dann Einträge
	// der Funktionstabelle (external-Routinen, Etappe 17)
	addImport := func(h *ir.Host) {
		if _, seen := g.hostIndex[h]; !seen {
			g.hostIndex[h] = uint32(len(mod.Imports))
			mod.Imports = append(mod.Imports, wasm.Import{
				Module: h.Module, Name: h.Name,
				Type: mod.TypeIndex(wasm.FuncType{Params: valTypes(h.Params), Results: valTypes(h.Result)}),
			})
		}
	}
	for _, f := range m.Funcs {
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if hc, ok := in.(ir.HostCall); ok {
					addImport(hc.Fn)
				}
			}
		}
	}
	for _, f := range m.Table {
		if f.Host != nil {
			addImport(f.Host)
		}
	}
	for _, exp := range m.Exports {
		if exp.Host != nil {
			addImport(exp.Host)
		}
	}
	for i, f := range m.Funcs {
		g.funcIndex[f] = uint32(len(mod.Imports) + i)
	}
	for _, f := range m.Table {
		if f.Host != nil {
			mod.Table = append(mod.Table, g.hostIndex[f.Host])
		} else {
			mod.Table = append(mod.Table, g.funcIndex[f])
		}
	}
	mod.NeedTable = len(m.Sigs) > 0

	g.stackBase = types.AlignTo(max(m.DataBase+int64(len(m.Data)), m.BSSBase+m.BSSSize), 16)
	g.stackTop = g.stackBase + types.AlignTo(m.StackSize, 16)
	mod.MemMin = uint32((g.stackTop + 65535) / 65536)
	i32 := func(v int64) wasm.Global {
		return wasm.Global{Type: wasm.I32, Mutable: true, Init: wasm.AppendS32([]byte{wasm.OpI32Const}, int32(v))}
	}
	mod.Globals = []wasm.Global{i32(g.stackTop), i32(0), i32(0), i32(0), i32(0)}
	if len(m.Data) > 0 {
		mod.Data = []wasm.Data{{Offset: uint32(m.DataBase), Bytes: m.Data}}
	}

	// Erst alle Frames anlegen, dann Code erzeugen: Zugriffe über den Static
	// Link brauchen die Offsets fremder Frames.
	for _, f := range m.Funcs {
		g.layout(f)
	}
	for _, f := range m.Funcs {
		mod.Funcs = append(mod.Funcs, g.function(f))
	}
	mainExport := "_start"
	if m.Library {
		mainExport = "_initialize"
	}
	mod.Exports = []wasm.Export{
		{Name: "memory", Kind: wasm.ExportMemory, Index: 0},
		{Name: mainExport, Kind: wasm.ExportFunc, Index: g.funcIndex[m.Main]},
	}
	if m.ErrorExit != nil {
		mod.Exports = append(mod.Exports, wasm.Export{Name: "_exit", Kind: wasm.ExportFunc,
			Index: uint32(len(mod.Imports) + len(mod.Funcs))})
		mod.Funcs = append(mod.Funcs, g.exitFunc())
	}
	for i := globalCode; i <= globalFunc; i++ {
		mod.Exports = append(mod.Exports, wasm.Export{Name: GlobalExports[i], Kind: wasm.ExportGlobal, Index: uint32(i)})
	}
	// Exporte einer Bibliothek (Etappe 31): Pascal-Routinen über eine dünne
	// Export-Hülle (bei Mehrfachexport geteilt), external direkt als Import.
	wrapIdx := map[*ir.Func]uint32{}
	for _, exp := range m.Exports {
		if exp.Host != nil {
			mod.Exports = append(mod.Exports, wasm.Export{Name: exp.Name, Kind: wasm.ExportFunc, Index: g.hostIndex[exp.Host]})
			continue
		}
		idx, ok := wrapIdx[exp.Func]
		if !ok {
			idx = uint32(len(mod.Imports) + len(mod.Funcs))
			mod.Funcs = append(mod.Funcs, g.exportFunc(exp))
			wrapIdx[exp.Func] = idx
		}
		mod.Exports = append(mod.Exports, wasm.Export{Name: exp.Name, Kind: wasm.ExportFunc, Index: idx})
	}
	if !opts.NoLines {
		mod.Customs = append(mod.Customs, g.nameSection(), g.linesSection())
	}
	return mod.Encode()
}

// exportFunc erzeugt die dünne Export-Hülle für eine exportierte Pascal-
// Routine (Etappe 31): wandelt Single/Comp an der Grenze (f32/i64 ↔ f64),
// normalisiert eingehende Boolean-Parameter (lowByteBool), ruft die
// eigentliche Routine auf und leert Output (_Done) vor der Rückkehr.
func (g *generator) exportFunc(exp ir.Export) *wasm.Func {
	var c wasm.Code
	var locals []wasm.ValType
	next := uint32(len(exp.Params))
	newLocal := func(t wasm.ValType) uint32 {
		locals = append(locals, t)
		next++
		return next - 1
	}
	for i, pt := range exp.Params {
		c.Index(wasm.OpLocalGet, uint32(i))
		switch {
		case pt == ir.F32:
			c.Op(wasm.OpF64PromoteF32)
		case pt == ir.I64 && exp.Func.Params[i].VT == ir.F64:
			c.Op(wasm.OpF64ConvertI64S)
		case exp.BoolParams[i]:
			c.I32Const(255)
			c.Op(wasm.OpI32And)
			c.I32Const(0)
			c.Op(wasm.OpI32Ne)
		}
	}
	c.Index(wasm.OpCall, g.funcIndex[exp.Func])
	var resLocal uint32
	if len(exp.Result) == 1 {
		rt := exp.Result[0]
		switch {
		case rt == ir.F32:
			c.Op(wasm.OpF32DemoteF64)
		case rt == ir.I64 && exp.Func.Result != nil && exp.Func.Result.VT == ir.F64:
			emitCompBits(&c, newLocal(wasm.F64))
		}
		if g.m.Done != nil {
			resLocal = newLocal(valType(rt))
			c.Index(wasm.OpLocalSet, resLocal)
		}
	}
	if g.m.Done != nil {
		c.Index(wasm.OpCall, g.funcIndex[g.m.Done])
		if len(exp.Result) == 1 {
			c.Index(wasm.OpLocalGet, resLocal)
		}
	}
	c.Op(wasm.OpEnd)
	typ := g.mod.TypeIndex(wasm.FuncType{Params: valTypes(exp.Params), Results: valTypes(exp.Result)})
	return &wasm.Func{Type: typ, Locals: locals, Code: c.B}
}

// exitFunc erzeugt den Export _exit(code, line): Nach einem Laufzeitfehler
// (Trap) ruft der Host ihn auf. Er setzt den Schatten-Stack zurück und ruft
// die Laufzeit _ErrorExit (Exit-Prozeduren, Programmende über proc_exit).
func (g *generator) exitFunc() *wasm.Func {
	var c wasm.Code
	c.I32Const(int32(g.stackTop))
	c.Index(wasm.OpGlobalSet, globalSP)
	c.Index(wasm.OpLocalGet, 0)
	c.Index(wasm.OpLocalGet, 1)
	c.Index(wasm.OpCall, g.funcIndex[g.m.ErrorExit])
	c.Op(wasm.OpEnd)
	return &wasm.Func{Type: g.mod.TypeIndex(wasm.FuncType{Params: []wasm.ValType{wasm.I32, wasm.I32}}), Code: c.B}
}

type generator struct {
	m                   *ir.Module
	mod                 *wasm.Module
	opts                Options
	funcIndex           map[*ir.Func]uint32
	hostIndex           map[*ir.Host]uint32
	stackBase, stackTop int64
	frameSize           map[*ir.Func]int64
	// spill: Indirect-Variablen, auf die innere Prozeduren zugreifen; ihre
	// Adresse liegt zusätzlich an diesem Offset im Frame.
	spill map[*ir.Var]int64
}

func valType(t ir.ValType) wasm.ValType {
	switch t {
	case ir.F64:
		return wasm.F64
	case ir.I64:
		return wasm.I64
	case ir.F32:
		return wasm.F32
	}
	return wasm.I32
}

func valTypes(ts []ir.ValType) []wasm.ValType {
	out := make([]wasm.ValType, len(ts))
	for i, t := range ts {
		out[i] = valType(t)
	}
	return out
}

// layout entscheidet die Ablage der Variablen und legt den Frame an.
func (g *generator) layout(f *ir.Func) {
	size := int64(0)
	place := func(n, align int64) int64 {
		off := types.AlignTo(size, max(align, 1))
		size = off + n
		return off
	}
	for _, v := range f.Vars {
		switch v.Storage {
		case ir.Undecided:
			switch {
			case v.Temp && !v.Addressed:
				// Ein Hilfswert, dessen Adresse genommen wird (z. B. über
				// fnState.addressed), muss in den Frame. Bis Etappe 20 fiel
				// das nicht auf, weil fast alle Routinen anhaltefähig waren
				// und ohnehin alles im Frame ablegten.
				v.Storage = ir.Local
			case !v.Scalar || v.Addressed || g.opts.ForceFrame || v.Mem == ir.MemComp:
				// Comp-Variablen liegen im Speicher, damit Int64 ↔ Comp
				// exakt bleibt (Etappe 17)
				v.Storage = ir.Frame
			default:
				v.Storage = ir.Local
			}
			if v.Storage == ir.Frame {
				if v.Scalar {
					v.Offset = place(v.Mem.Size(), v.Mem.Size())
				} else {
					v.Offset = place(v.Type.Size(), v.Type.Align())
				}
			}
		case ir.Indirect:
			if v.Addressed {
				ps := g.m.PtrSize
				if ps == 0 {
					ps = 4
				}
				g.spill[v] = place(ps, ps)
			}
		}
	}
	if size == 0 && f.HasNested {
		size = 16 // innere Prozeduren brauchen eine Frame-Adresse
	}
	g.frameSize[f] = types.AlignTo(size, 16)
}

// funcGen erzeugt den Code einer Funktion.
type funcGen struct {
	g         *generator
	fn        *ir.Func
	code      wasm.Code
	locals    []wasm.ValType
	local     map[*ir.Var]uint32
	fp        uint32
	frameSize int64
	st        uint32 // Zustandsvariable der Dispatch-Schleife
	loopDepth uint32 // Tiefe des Schleifenkopfs im aktuellen Segment
	// compTmp ist ein f64-Hilfslocal für compBits (bei Bedarf angelegt).
	compTmp    uint32
	hasCompTmp bool
}

func (g *generator) function(f *ir.Func) *wasm.Func {
	fg := &funcGen{g: g, fn: f, local: map[*ir.Var]uint32{}, frameSize: g.frameSize[f]}
	nParams := uint32(len(f.Params))

	var params []wasm.ValType
	addrVT := valType(g.m.AddrVT)
	for _, p := range f.Params {
		if p.Storage == ir.Indirect {
			params = append(params, addrVT)
		} else {
			params = append(params, valType(p.VT))
		}
	}
	next := nParams
	newLocal := func(t wasm.ValType) uint32 {
		fg.locals = append(fg.locals, t)
		next++
		return next - 1
	}
	if fg.frameSize > 0 {
		fg.fp = newLocal(wasm.I32)
	}
	if isDispatch(f) {
		fg.st = newLocal(wasm.I32)
	}
	for _, v := range f.Vars {
		switch {
		case v.Param >= 0 && (v.Storage == ir.Local || v.Storage == ir.Indirect):
			fg.local[v] = uint32(v.Param)
		case v.Storage == ir.Local:
			fg.local[v] = newLocal(valType(v.VT))
		}
	}
	var results []wasm.ValType
	if vt, ok := f.ResultVT(); ok {
		results = []wasm.ValType{valType(vt)}
	}
	typ := g.mod.TypeIndex(wasm.FuncType{Params: params, Results: results})

	c := &fg.code
	if !g.opts.NoLines && !f.RTL {
		c.I32Const(int32(g.funcIndex[f]))
		c.Index(wasm.OpGlobalSet, globalFunc)
	}
	// Prolog: Frame reservieren (mit Prüfung auf Überlauf), Parameter ablegen
	if fg.frameSize > 0 {
		c.Index(wasm.OpGlobalGet, globalSP)
		c.I32Const(int32(fg.frameSize))
		c.Op(wasm.OpI32Sub)
		c.Index(wasm.OpLocalTee, fg.fp)
		c.I32Const(int32(g.stackBase))
		c.Op(wasm.OpI32LtU)
		c.Block(wasm.OpIf, wasm.BlockEmpty)
		fg.trap(ir.Trap{Code: ir.ErrStackOver, Pos: f.Pos, KeepPos: f.RTL})
		c.Op(wasm.OpEnd)
		c.Index(wasm.OpLocalGet, fg.fp)
		c.Index(wasm.OpGlobalSet, globalSP)
		for _, v := range f.Vars {
			switch {
			case v.Param >= 0 && v.Storage == ir.Frame:
				c.Index(wasm.OpLocalGet, fg.fp)
				c.Index(wasm.OpLocalGet, uint32(v.Param))
				fg.storeOp(v.Mem, v.Offset)
			case v.Storage == ir.Indirect && v.Addressed:
				c.Index(wasm.OpLocalGet, fg.fp)
				c.Index(wasm.OpLocalGet, uint32(v.Param))
				c.Mem(wasm.OpI32Store, 2, uint32(g.spill[v]))
			}
		}
	}

	if isDispatch(f) {
		fg.dispatch()
	} else {
		s := &structurer{g: analyze(f.Entry), code: c, fg: fg}
		s.doTree(f.Entry, nil)
	}
	c.Op(wasm.OpUnreachable, wasm.OpEnd)
	return &wasm.Func{Type: typ, Locals: fg.locals, Code: c.B}
}

// ret erzeugt den Rücksprung: Ergebnis laden, Frame freigeben.
func (fg *funcGen) ret() {
	c := &fg.code
	if _, ok := fg.fn.ResultVT(); ok {
		fg.expr(ir.Get{Var: fg.fn.Result})
	}
	if fg.frameSize > 0 {
		c.Index(wasm.OpLocalGet, fg.fp)
		c.I32Const(int32(fg.frameSize))
		c.Op(wasm.OpI32Add)
		c.Index(wasm.OpGlobalSet, globalSP)
	}
	c.Op(wasm.OpReturn)
}

// trap bricht mit einem geprüften Laufzeitfehler ab.
func (fg *funcGen) trap(t ir.Trap) {
	c := &fg.code
	if t.CodeVar != nil {
		fg.expr(ir.Get{Var: t.CodeVar})
	} else {
		c.I32Const(int32(t.Code))
	}
	c.Index(wasm.OpGlobalSet, globalCode)
	if !fg.g.opts.NoLines && !t.KeepPos {
		fg.setPos(t.Pos)
	}
	c.Op(wasm.OpUnreachable)
}

// setPos merkt Datei, Zeile und Funktion für Laufzeitfehler vor.
func (fg *funcGen) setPos(pos ir.Pos) {
	c := &fg.code
	c.I32Const(int32(pos.File))
	c.Index(wasm.OpGlobalSet, globalFile)
	c.I32Const(int32(pos.Line))
	c.Index(wasm.OpGlobalSet, globalLine)
	c.I32Const(int32(fg.g.funcIndex[fg.fn]))
	c.Index(wasm.OpGlobalSet, globalFunc)
}

// ---------------------------------------------------------------------------
// Speicherzugriffe

func (fg *funcGen) loadOp(m ir.MemType, off int64) {
	c := &fg.code
	switch m {
	case ir.MemI8:
		c.Mem(wasm.OpI32Load8S, 0, uint32(off))
	case ir.MemU8:
		c.Mem(wasm.OpI32Load8U, 0, uint32(off))
	case ir.MemI16:
		c.Mem(wasm.OpI32Load16S, 1, uint32(off))
	case ir.MemU16:
		c.Mem(wasm.OpI32Load16U, 1, uint32(off))
	case ir.MemI32:
		c.Mem(wasm.OpI32Load, 2, uint32(off))
	case ir.MemF32:
		c.Mem(wasm.OpF32Load, 2, uint32(off))
		c.Op(wasm.OpF64PromoteF32)
	case ir.MemF64:
		c.Mem(wasm.OpF64Load, 3, uint32(off))
	case ir.MemI64:
		c.Mem(wasm.OpI64Load, 3, uint32(off))
	case ir.MemComp:
		c.Mem(wasm.OpI64Load, 3, uint32(off))
		c.Op(wasm.OpF64ConvertI64S)
	}
}

func (fg *funcGen) storeOp(m ir.MemType, off int64) {
	c := &fg.code
	switch m {
	case ir.MemI8, ir.MemU8:
		c.Mem(wasm.OpI32Store8, 0, uint32(off))
	case ir.MemI16, ir.MemU16:
		c.Mem(wasm.OpI32Store16, 1, uint32(off))
	case ir.MemI32:
		c.Mem(wasm.OpI32Store, 2, uint32(off))
	case ir.MemF32:
		c.Op(wasm.OpF32DemoteF64)
		c.Mem(wasm.OpF32Store, 2, uint32(off))
	case ir.MemF64:
		c.Mem(wasm.OpF64Store, 3, uint32(off))
	case ir.MemI64:
		c.Mem(wasm.OpI64Store, 3, uint32(off))
	case ir.MemComp:
		fg.compBits()
		c.Mem(wasm.OpI64Store, 3, uint32(off))
	}
}

// compBits wandelt den f64-Wert oben auf dem Stack in die i64-Darstellung
// von Comp: zur nächsten Ganzzahl (Gleichstand zur geraden, f64.nearest),
// außerhalb von -2^63..2^63 und für NaN $8000000000000000 („indefinite“).
// i64.trunc_f64_s allein würde dort einen Trap auslösen.
func (fg *funcGen) compBits() {
	if !fg.hasCompTmp {
		fg.compTmp = uint32(len(fg.fn.Params)) + uint32(len(fg.locals))
		fg.locals = append(fg.locals, wasm.F64)
		fg.hasCompTmp = true
	}
	emitCompBits(&fg.code, fg.compTmp)
}

func emitCompBits(c *wasm.Code, tmp uint32) {
	c.Index(wasm.OpLocalTee, tmp)
	c.F64Const(0x1p63)
	c.Op(wasm.OpF64Lt)
	c.Index(wasm.OpLocalGet, tmp)
	c.F64Const(-0x1p63)
	c.Op(wasm.OpF64Ge, wasm.OpI32And)
	c.Block(wasm.OpIf, byte(wasm.I64))
	c.Index(wasm.OpLocalGet, tmp)
	c.Op(wasm.OpF64Nearest, wasm.OpI64TruncF64S)
	c.Op(wasm.OpElse)
	c.I64Const(math.MinInt64)
	c.Op(wasm.OpEnd)
}

// frameBase legt die Frame-Adresse der Funktion target auf den Stack: die
// eigene oder, über die Kette der Static Links, die einer umschließenden.
func (fg *funcGen) frameBase(target *ir.Func) {
	c := &fg.code
	if target == fg.fn {
		c.Index(wasm.OpLocalGet, fg.fp)
		return
	}
	sl := fg.fn.StaticLink
	c.Index(wasm.OpLocalGet, fg.fp)
	c.Mem(wasm.OpI32Load, 2, uint32(sl.Offset)) // Frame von Parent
	for p := fg.fn.Parent; p != target; p = p.Parent {
		c.Mem(wasm.OpI32Load, 2, uint32(p.StaticLink.Offset))
	}
}

// base legt die Basisadresse einer Speichervariable auf den Stack und liefert
// den Offset, der als Immediate dazukommt.
func (fg *funcGen) base(v *ir.Var) int64 {
	c := &fg.code
	if v.Owner != nil && v.Owner != fg.fn {
		fg.frameBase(v.Owner)
		switch v.Storage {
		case ir.Frame:
			return v.Offset
		case ir.Indirect:
			c.Mem(wasm.OpI32Load, 2, uint32(fg.g.spill[v]))
			return 0
		}
		panic("codegen: " + v.Name + " ist für innere Prozeduren nicht erreichbar")
	}
	switch v.Storage {
	case ir.Frame:
		c.Index(wasm.OpLocalGet, fg.fp)
		return v.Offset
	case ir.Global:
		c.I32Const(0)
		return v.Offset
	case ir.Indirect:
		c.Index(wasm.OpLocalGet, fg.local[v])
		return 0
	}
	panic("codegen: Variable " + v.Name + " liegt nicht im Speicher")
}

func (fg *funcGen) addrOf(v *ir.Var) {
	off := fg.base(v)
	if off != 0 {
		fg.code.I32Const(int32(off))
		fg.code.Op(wasm.OpI32Add)
	}
}

// ---------------------------------------------------------------------------
// Ausdrücke und Anweisungen

var binOps = map[ir.Op]byte{
	ir.AddI: wasm.OpI32Add, ir.SubI: wasm.OpI32Sub, ir.MulI: wasm.OpI32Mul, ir.DivI: wasm.OpI32DivS,
	ir.RemI: wasm.OpI32RemS, ir.AndI: wasm.OpI32And, ir.OrI: wasm.OpI32Or, ir.XorI: wasm.OpI32Xor,
	ir.ShlI: wasm.OpI32Shl, ir.ShrI: wasm.OpI32ShrU,
	ir.EqI: wasm.OpI32Eq, ir.NeI: wasm.OpI32Ne, ir.LtI: wasm.OpI32LtS, ir.LeI: wasm.OpI32LeS,
	ir.GtI: wasm.OpI32GtS, ir.GeI: wasm.OpI32GeS,
	ir.LtU: wasm.OpI32LtU, ir.LeU: wasm.OpI32LeU, ir.GtU: wasm.OpI32GtU, ir.GeU: wasm.OpI32GeU,
	ir.DivU: wasm.OpI32DivU, ir.RemU: wasm.OpI32RemU,
	ir.AddF: wasm.OpF64Add, ir.SubF: wasm.OpF64Sub, ir.MulF: wasm.OpF64Mul, ir.DivF: wasm.OpF64Div,
	ir.EqF: wasm.OpF64Eq, ir.NeF: wasm.OpF64Ne, ir.LtF: wasm.OpF64Lt, ir.LeF: wasm.OpF64Le,
	ir.GtF: wasm.OpF64Gt, ir.GeF: wasm.OpF64Ge,
	ir.AddL: wasm.OpI64Add, ir.SubL: wasm.OpI64Sub, ir.MulL: wasm.OpI64Mul, ir.DivL: wasm.OpI64DivS,
	ir.RemL: wasm.OpI64RemS, ir.AndL: wasm.OpI64And, ir.OrL: wasm.OpI64Or, ir.XorL: wasm.OpI64Xor,
	ir.ShlL: wasm.OpI64Shl, ir.ShrL: wasm.OpI64ShrU,
	ir.EqL: wasm.OpI64Eq, ir.NeL: wasm.OpI64Ne, ir.LtL: wasm.OpI64LtS, ir.LeL: wasm.OpI64LeS,
	ir.GtL: wasm.OpI64GtS, ir.GeL: wasm.OpI64GeS,
	ir.LtUL: wasm.OpI64LtU, ir.LeUL: wasm.OpI64LeU, ir.GtUL: wasm.OpI64GtU, ir.GeUL: wasm.OpI64GeU,
	ir.DivUL: wasm.OpI64DivU, ir.RemUL: wasm.OpI64RemU,
}

var unOps = map[ir.Op][]byte{
	ir.EqzI:     {wasm.OpI32Eqz},
	ir.NegF:     {wasm.OpF64Neg},
	ir.AbsF:     {wasm.OpF64Abs},
	ir.SqrtF:    {wasm.OpF64Sqrt},
	ir.TruncF:   {wasm.OpF64Trunc},
	ir.IntToF:   {wasm.OpF64ConvertI32S},
	ir.FToInt:   {wasm.OpI32TruncF64S},
	ir.Ext8:     {wasm.OpI32Extend8S},
	ir.Ext16:    {wasm.OpI32Extend16S},
	ir.RoundF32: {wasm.OpF32DemoteF64, wasm.OpF64PromoteF32},
	ir.ExtS64:   {wasm.OpI64ExtendI32S},
	ir.ExtU64:   {wasm.OpI64ExtendI32U},
	ir.EqzL:     {wasm.OpI64Eqz},
	ir.WrapL:    {wasm.OpI32WrapI64},
	ir.LToF:     {wasm.OpF64ConvertI64S},
	ir.ToF32:    {wasm.OpF32DemoteF64},
}

func (fg *funcGen) expr(e ir.Expr) {
	c := &fg.code
	switch e := e.(type) {
	case ir.IntConst:
		c.I32Const(e.V)
	case ir.FuncRef:
		c.I32Const(e.Index)
	case ir.Int64Const:
		c.I64Const(e.V)
	case ir.FloatConst:
		c.F64Const(e.V)
	case ir.Get:
		v := e.Var
		if v.Storage == ir.Local && (v.Owner == nil || v.Owner == fg.fn) {
			c.Index(wasm.OpLocalGet, fg.local[v])
			return
		}
		off := fg.base(v)
		fg.loadOp(v.Mem, off)
	case ir.Addr:
		fg.addrOf(e.Var)
	case ir.Load:
		fg.expr(e.Addr)
		fg.loadOp(e.Mem, e.Off)
	case ir.Bin:
		fg.expr(e.X)
		fg.expr(e.Y)
		c.Op(binOps[e.Op])
	case ir.Un:
		fg.expr(e.X)
		if e.Op == ir.FToL {
			fg.compBits()
			return
		}
		c.Op(unOps[e.Op]...)
	case ir.FrameBase:
		fg.frameBase(e.F)
	case ir.HeapBase:
		c.I32Const(int32(fg.g.stackTop))
	case ir.MemSize:
		c.Op(wasm.OpMemorySize, 0)
	case ir.SetCmp:
		// Gleichheit: (A xor B) == 0; Teilmenge: (A andnot B) == 0, je 2 × 16 Byte
		op := wasm.SimdV128Xor
		if e.Op == ir.SetSub {
			op = wasm.SimdV128AndNot
		}
		for half := uint32(0); half < 32; half += 16 {
			fg.expr(e.A)
			c.SIMDMem(wasm.SimdV128Load, 0, half)
			fg.expr(e.B)
			c.SIMDMem(wasm.SimdV128Load, 0, half)
			c.SIMD(op)
		}
		c.SIMD(wasm.SimdV128Or)
		c.SIMD(wasm.SimdV128AnyTrue)
		c.Op(wasm.OpI32Eqz)
	default:
		panic("codegen: unbekannter Ausdruck")
	}
}

// set weist einer Variable den Wert zu, den push auf den Stack legt.
func (fg *funcGen) set(v *ir.Var, push func()) {
	c := &fg.code
	if v.Storage == ir.Local && (v.Owner == nil || v.Owner == fg.fn) {
		push()
		switch v.Mem {
		case ir.MemF32:
			c.Op(unOps[ir.RoundF32]...)
		case ir.MemComp: // wie beim Speichern runden
			fg.compBits()
			c.Op(wasm.OpF64ConvertI64S)
		}
		c.Index(wasm.OpLocalSet, fg.local[v])
		return
	}
	off := fg.base(v)
	push()
	fg.storeOp(v.Mem, off)
}

func (fg *funcGen) instr(in ir.Instr) {
	c := &fg.code
	switch in := in.(type) {
	case ir.Set:
		fg.set(in.Var, func() { fg.expr(in.Val) })
	case ir.Store:
		fg.expr(in.Addr)
		fg.expr(in.Val)
		fg.storeOp(in.Mem, in.Off)
	case ir.Copy:
		fg.expr(in.Dst)
		fg.expr(in.Src)
		fg.expr(in.N)
		c.MemoryCopy()
	case ir.Fill:
		fg.expr(in.Dst)
		fg.expr(in.Val)
		fg.expr(in.N)
		c.MemoryFill()
	case ir.SetOp:
		op := map[ir.SetOpKind]uint32{ir.SetUnion: wasm.SimdV128Or, ir.SetInter: wasm.SimdV128And, ir.SetDiff: wasm.SimdV128AndNot}[in.Op]
		for half := uint32(0); half < 32; half += 16 {
			fg.expr(in.Dst)
			fg.expr(in.A)
			c.SIMDMem(wasm.SimdV128Load, 0, half)
			fg.expr(in.B)
			c.SIMDMem(wasm.SimdV128Load, 0, half)
			c.SIMD(op)
			c.SIMDMem(wasm.SimdV128Store, 0, half)
		}
	case ir.Grow:
		fg.set(in.Dst, func() {
			fg.expr(in.Pages)
			c.Op(wasm.OpMemoryGrow, 0)
		})
	case ir.Line:
		if !fg.g.opts.NoLines {
			c.I32Const(int32(in.Pos.File))
			c.Index(wasm.OpGlobalSet, globalFile)
			c.I32Const(int32(in.Pos.Line))
			c.Index(wasm.OpGlobalSet, globalLine)
		}
	case ir.Call:
		_, hasResult := in.Fn.ResultVT()
		fg.call(in.Args, in.Dst, func() { c.Index(wasm.OpCall, fg.g.funcIndex[in.Fn]) }, hasResult)
		if !fg.g.opts.NoLines && !fg.fn.RTL {
			fg.setPos(in.Pos) // nach der Rückkehr gilt wieder die eigene Stelle
		}
	case ir.CallIndirect:
		typ := fg.g.mod.TypeIndex(wasm.FuncType{Params: valTypes(in.Sig.Params), Results: valTypes(in.Sig.Results)})
		fg.call(in.Args, in.Dst, func() {
			fg.expr(in.Index)
			c.Index(wasm.OpCallIndirect, typ)
			c.B = append(c.B, 0) // Tabelle 0
		}, len(in.Sig.Results) > 0)
		if !fg.g.opts.NoLines && !fg.fn.RTL {
			fg.setPos(in.Pos)
		}
	case ir.HostCall:
		fg.call(in.Args, in.Dst, func() {
			c.Index(wasm.OpCall, fg.g.hostIndex[in.Fn])
			// Single (f32) und Comp (i64) kommen als f64 in Pascal an
			if len(in.Fn.Result) == 1 {
				switch {
				case in.Fn.Result[0] == ir.F32:
					c.Op(wasm.OpF64PromoteF32)
				case in.Fn.Result[0] == ir.I64 && in.Dst != nil && in.Dst.VT == ir.F64:
					c.Op(wasm.OpF64ConvertI64S)
				}
			}
		}, len(in.Fn.Result) > 0)
	default:
		panic("codegen: unbekannte Anweisung")
	}
}

func (fg *funcGen) call(args []ir.Expr, dst *ir.Var, emit func(), hasResult bool) {
	push := func() {
		for _, a := range args {
			fg.expr(a)
		}
		emit()
	}
	switch {
	case dst != nil && hasResult:
		if dst.Storage == ir.Local {
			fg.set(dst, push)
			return
		}
		// Ergebnis über einen Hilfslocal in den Speicher schreiben
		push()
		tmp := uint32(len(fg.fn.Params)) + uint32(len(fg.locals))
		fg.locals = append(fg.locals, valType(dst.VT))
		fg.code.Index(wasm.OpLocalSet, tmp)
		fg.set(dst, func() { fg.code.Index(wasm.OpLocalGet, tmp) })
	case hasResult:
		push()
		fg.code.Op(wasm.OpDrop)
	default:
		push()
	}
}

// ---------------------------------------------------------------------------
// Custom Sections

// nameSection erzeugt die standardisierte Name Section (Funktionsnamen).
func (g *generator) nameSection() wasm.Custom {
	var names []byte
	names = wasm.AppendU32(names, uint32(len(g.m.Funcs)))
	for _, f := range g.m.Funcs {
		names = wasm.AppendU32(names, g.funcIndex[f])
		names = appendName(names, f.Name)
	}
	b := []byte{1}
	b = wasm.AppendU32(b, uint32(len(names)))
	return wasm.Custom{Name: "name", Bytes: append(b, names...)}
}

// linesSection erzeugt tpwa.lines: Version, Dateinamen und je Funktion
// Index, Anzeigename, Datei und Zeile der Deklaration. Der Runner übersetzt
// damit die Laufzeitfehler-Globalen in eine Meldung. Eingebettet wird nur der
// Dateiname ohne Verzeichnis, damit das Modul keine Hostpfade enthält.
func (g *generator) linesSection() wasm.Custom {
	b := wasm.AppendU32(nil, 1)
	b = wasm.AppendU32(b, uint32(len(g.m.Files)))
	for _, f := range g.m.Files {
		b = appendName(b, path.Base(f))
	}
	b = wasm.AppendU32(b, uint32(len(g.m.Funcs)))
	for _, f := range g.m.Funcs {
		b = wasm.AppendU32(b, g.funcIndex[f])
		b = appendName(b, f.Display)
		b = wasm.AppendU32(b, uint32(f.Pos.File))
		b = wasm.AppendU32(b, uint32(f.Pos.Line))
	}
	return wasm.Custom{Name: "tpwa.lines", Bytes: b}
}

func appendName(b []byte, s string) []byte {
	b = wasm.AppendU32(b, uint32(len(s)))
	return append(b, s...)
}
