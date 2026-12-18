package amd64

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"math"
	"path"
	"slices"

	"github.com/lehrcode/tpwa/compiler/internal/analysis"
	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/native"
	"github.com/lehrcode/tpwa/compiler/internal/obj"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Codegenerator für win64 (Etappe 36: Gerüst, Etappe 37: vollständig mit den
// Optimierungen der Etappen 33 und 34 außer Registervariablen). Aufbau:
//
//   - Aufrufkonvention durchweg Microsoft x64, auch intern: die ersten vier
//     Argumente in rcx, rdx, r8, r9 bzw. xmm0–xmm3 nach Position, weitere ab
//     [rsp+32], 32 Byte Schattenbereich, rsp beim Aufruf auf 16 Byte
//     ausgerichtet, Ergebnis in rax bzw. xmm0. stdcall/cdecl ändern nichts,
//     außer dass Single und Comp an der Grenze in ihrem Speicherformat kommen
//     (Single in xmm, Comp als Int64 in einem Ganzzahlregister).
//   - Frame über rbp: Prolog "push rbp; mov rbp, rsp; sub rsp, N" (N
//     Vielfaches von 16), Epilog "lea rsp, [rbp]; pop rbp; ret". Parameter
//     liegen ab [rbp+16] (0..3 sichert der Prolog aus den Registern in den
//     Schattenbereich des Aufrufers), alle übrigen Variablen, Hilfswerte und
//     ausgelagerten Zwischenwerte darunter ([rbp-off]); ab [rsp] der feste
//     Ausgabebereich für Argumente.
//   - Ausdrücke rechnen über einen Wertestapel mit Registerzuteilung
//     (vstack.go) auf den flüchtigen Registern rax, rcx, rdx, r8–r11 und
//     xmm0–xmm5; über eine Anweisung hinweg bleibt nichts in Registern (bis
//     auf Aufrufergebnisse, die der nächste Befehl liest, und gemerkte Werte
//     im Block, cache.go). Die gesicherten Register (rbx, rsi, rdi, r12–r15,
//     xmm6–xmm15) bleiben unberührt (Registervariablen erst in Etappe 40).
//   - Code und Daten werden RIP-relativ angesprochen; absolute Adressen
//     stehen nur in Daten (obj.Abs64).
//   - Laufzeitfehler wie unter win32 (Etappen 26, 33, 34): ir.SetPos schreibt
//     die Stellennummer nach _RtPos, sonst gilt die Tabelle der
//     Code-Adressen; ir.Trap ruft _ErrorTrap(Fehlernummer). Ausnahmen der
//     CPU fängt bis Etappe 39 nur der Filter aus der Laufzeit.
//   - Jede Routine (samt Hilfsroutinen und Import-Sprungstellen) erhält
//     Unwind-Daten in .pdata/.rdata (unwind.go).

// OS ist das Zielsystem des Codes (Etappe 55).
type OS int

// Zielsysteme.
const (
	// Windows: PE32+ mit Importen und Unwind-Daten (win64).
	Windows OS = iota
	// Linux: statisches ELF ohne Importe und ohne Unwind-Daten (linux64),
	// Systemaufrufe über ir.Syscall, Einsprung _start (start.go).
	Linux
)

// Options steuert die Codegenerierung.
type Options struct {
	// OS ist das Zielsystem; die Aufrufkonvention im eigenen Code bleibt
	// auch unter Linux die von Windows x64.
	OS OS
	// NoLines lässt das Vormerken der Quelltextstellen und die Namentabelle
	// weg (-nolines); Laufzeitfehler melden dann nur die Nummer.
	NoLines bool
	// NoOptimize: nur die direkte Übersetzung (Etappe 37, -noopt).
	NoOptimize bool
}

const (
	dataSym  = "$data"
	rdataSym = "$rdata"
)

// Generate übersetzt m in ein obj.File mit .data (erster Abschnitt ab
// m.DataBase), .text, .rdata und .pdata. Was der Codegenerator nicht kann,
// ergibt Error 902 an der betroffenen Routine.
func Generate(m *ir.Module, opts Options) (f *obj.File, err error) {
	g := &gen{
		m:       m,
		opts:    opts,
		file:    &obj.File{},
		a:       Asm{Buf: native.Buf{Relax: !opts.NoOptimize}},
		funcs:   map[*ir.Func]Label{},
		layouts: map[*ir.Func]*frame{},
		thunks:  map[*ir.Host]Label{},
		sysv:    map[*ir.Func]Label{},
		helpers: map[string]Label{},
		imports: map[string]*obj.Import{},
		poolIdx: map[string]int32{},
		funcID:  map[*ir.Func]int32{},
	}
	if m.RtPos == nil {
		g.opts.NoLines = true // ohne Laufzeit keine Stellen
	}
	// Stackgrenze: 8 Byte hinter dem BSS im Abschnitt .data
	endData := max(m.BSSBase+m.BSSSize, m.DataBase+int64(len(m.Data)))
	g.stackLimitOff = alignUp(endData-m.DataBase, 8)
	g.dataEnd = m.DataBase + g.stackLimitOff + 8
	g.abs32 = !opts.NoOptimize && m.DataBase > 0 && g.dataEnd <= math.MaxInt32
	g.absTables = g.abs32 && g.dataEnd <= math.MaxInt32-tableReserve
	g.sibIndex = !opts.NoOptimize
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*source.Error)
			if !ok {
				panic(r)
			}
			f, err = nil, e
		}
	}()
	g.ana = analysis.NewRegs(m)
	for i, fn := range m.Funcs {
		g.funcs[fn] = g.a.NewLabel()
		g.layouts[fn] = g.layout(fn)
		g.funcID[fn] = int32(i + 1)
	}
	for _, fn := range m.Funcs {
		g.function(fn)
	}
	if opts.OS == Linux {
		g.entry = g.emitStart()
	}
	// Prozedurale Werte im Datensegment (8-Byte-Einträge)
	for _, addr := range m.CodeRefs {
		off := addr - m.DataBase
		if idx := int32(binary.LittleEndian.Uint64(m.Data[off:])); idx != 0 {
			g.dataRefs = append(g.dataRefs, dataRef{off: off, l: g.funcLabel(idx)})
		}
	}
	g.emitHelpers()
	g.emitSysV()
	if len(g.thunkOrder) > 0 {
		g.markPC(0)
	}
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

// symRange ist eine Routine im Code für obj.File.Symbols.
type symRange struct {
	name       string
	start, end Label
}

type gen struct {
	m             *ir.Module
	opts          Options
	stackLimitOff int64 // Offset der 8-Byte-Stackgrenze ab m.DataBase
	dataEnd       int64 // Ende von .data samt BSS (absolute Adresse)
	// abs32: Adressen in .data passen in 32 Bit mit Vorzeichen (Basis
	// 0x400000, Etappe 40) und dürfen absolut im Code stehen
	abs32 bool
	// absTables: auch .rdata hinter .data liegt sicher unter 2 GB, die
	// Sprungtabellen dürfen absolut angesprochen werden (Etappe 45)
	absTables bool
	// sibIndex: Index mit Skala im Operanden (Etappe 40)
	sibIndex   bool
	funcID     map[*ir.Func]int32
	file       *obj.File
	a          Asm
	funcs      map[*ir.Func]Label
	layouts    map[*ir.Func]*frame
	thunks     map[*ir.Host]Label
	thunkOrder []*ir.Host
	// sysv: Einsprünge mit System-V-Konvention für cdecl-Routinen als
	// prozeduraler Wert unter Linux (Etappe 56)
	sysv       map[*ir.Func]Label
	sysvOrder  []*ir.Func
	helpers    map[string]Label
	helperUse  []string
	imports    map[string]*obj.Import
	pool       []byte // Konstanten in .rdata
	poolIdx    map[string]int32
	dataRefs   []dataRef
	unwinds    []funcUnwind
	pcMarks    []pcMark
	jumpTables []jumpTable
	ana        *analysis.Regs
	// syms: Routinen für die Symboltabelle (Name, Anfang, Ende)
	syms []symRange
	// entry: Einsprung _start unter Linux (sonst das Hauptprogramm)
	entry Label

	// Funktion in Arbeit
	fn         *ir.Func
	fr         *frame
	regs       [16]*val
	xregs      [16]*val
	slots      []int32
	traps      map[trapKey]Label
	trapOrder  []trapKey
	pending    map[*ir.Var]*val // weitergereichte Aufrufergebnisse
	entryCache cacheState       // Parameterregister nach dem Prolog
	ret        Label
	nextID     int
	curPos     int
	// overflow: Stelle am Ende der Funktion, die Fehler 202 meldet
	overflow Label
	cache    cacheState
	depth    map[*ir.Block]int
	// prefer ist das Register, das alloc zuerst nimmt, wenn es frei ist:
	// beim Auswerten eines Arguments sein Argumentregister (Etappe 37)
	prefer  Reg
	xprefer XReg
}

// pcMark ist ein Eintrag der Tabelle von Code-Adressen zu Stellen (wie
// x86, Etappe 34): ab der Marke l gilt die Stelle id (0: die vorgemerkte,
// ir.PosCaller: die des Aufrufers über [rbp+8], pcCallerRSP: die des
// Aufrufers über [rsp]).
type pcMark struct {
	l  Label
	id int
}

// pcCallerRSP steht in der Tabelle für Hilfsroutinen ohne eigenen Frame,
// deren Rücksprungadresse bei einem Abbruch an [rsp] steht ($memmove).
const pcCallerRSP = -2

func (g *gen) markPC(id int) {
	if g.opts.NoLines {
		return
	}
	if n := len(g.pcMarks); n > 0 && g.pcMarks[n-1].id == id {
		return
	}
	l := g.a.NewLabel()
	g.a.Bind(l)
	g.pcMarks = append(g.pcMarks, pcMark{l: l, id: id})
}

// frame ist die Lage der Variablen einer Funktion relativ zu ihrem rbp.
type frame struct {
	off      map[*ir.Var]int32
	argOff   map[*ir.Var]int32 // Parameter (Heimplätze ab [rbp+16])
	conv     []*ir.Var         // Single/Comp als Double übergeben: Prolog wandelt um
	forward  map[*ir.Var]bool  // Aufrufergebnisse im Register
	reg      map[*ir.Var]Reg   // Registervariablen (Etappe 40)
	xreg     map[*ir.Var]XReg  // Double-Registervariablen (Etappe 40)
	saves    []savedReg        // gesicherte Register, oben im Frame
	size     int32             // Bytes unterhalb von rbp (wächst beim Auslagern)
	outBytes int32             // fester Ausgabebereich ab [rsp+0]
	leaf     bool              // Blatt ohne Ausgabebereich (Etappe 40)
}

// isReg meldet, ob v eine Registervariable ist.
func (fr *frame) isReg(v *ir.Var) bool {
	if _, ok := fr.reg[v]; ok {
		return true
	}
	_, ok := fr.xreg[v]
	return ok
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

// boundary meldet, ob fn an der Grenze zu fremdem Code liegt (stdcall/
// cdecl unter Windows): Single und Comp kommen dann im Speicherformat.
// Unter Linux gibt es keinen fremden Code; cdecl heißt dort nur System V
// beim Einsprung (sysvEntry).
func (g *gen) boundary(fn *ir.Func) bool {
	return g.opts.OS == Windows && fn.Conv != types.ConvDefault
}

// wireVT ist die Darstellung eines Parameters bei der Übergabe: Adressen
// und Ganzzahlen in Ganzzahlregistern, Double in xmm; an der Grenze
// (stdcall/cdecl) Single als F32 in xmm und Comp als Int64.
func (g *gen) wireVT(fn *ir.Func, p *ir.Var) ir.ValType {
	if p.Storage == ir.Indirect {
		return ir.I64
	}
	if g.boundary(fn) {
		switch p.Mem {
		case ir.MemF32:
			return ir.F32
		case ir.MemComp:
			return ir.I64
		}
	}
	return p.VT
}

func isFloat(vt ir.ValType) bool { return vt == ir.F64 || vt == ir.F32 }

// layout legt die Plätze der Variablen fest.
func (g *gen) layout(fn *ir.Func) *frame {
	fr := &frame{off: map[*ir.Var]int32{}, argOff: map[*ir.Var]int32{}}
	for i, p := range fn.Params {
		fr.argOff[p] = 16 + 8*int32(i)
	}
	size := int64(0)
	local := func(v *ir.Var) {
		n, al := int64(8), int64(8)
		if !v.Scalar {
			n, al = v.Type.Size(), max(v.Type.Align(), 8)
		}
		n, al = max(n, v.MinSize), max(al, v.MinAlign)
		size = alignUp(size+n, al)
		fr.off[v] = int32(-size)
	}
	// Systemaufrufe (Etappe 55) brauchen rdi und rsi für Argumente: keine
	// Registervariablen, der Prolog sichert beide.
	sys := g.opts.OS == Linux && hasSyscall(fn)
	if !g.opts.NoOptimize && fn.Host == nil {
		fr.forward = native.ForwardTemps(fn, true)
		// Mit Kopien auf dem Stack (StackCopy, Etappe 46) liegt rsp nicht
		// fest: Die Unwind-Daten brauchen rbp als Frame-Register, und das geht
		// nur ohne gesicherte Register.
		if !fn.HasStackCopy && !sys {
			fr.reg, fr.xreg = g.regVars(fn, fr.forward)
		}
	}
	// Plätze für die gesicherten Register oben im Frame (xmm auf 16 Byte
	// ausgerichtet; rbp ist es)
	for _, r := range intRegOrder {
		save := sys && (r == RSI || r == RDI)
		for _, used := range fr.reg {
			if used == r {
				save = true
				break
			}
		}
		if save {
			size += 8
			fr.saves = append(fr.saves, savedReg{r: r, off: int32(-size)})
		}
	}
	for x := firstXRegVar; x < firstXRegVar+maxXRegVars; x++ {
		for _, used := range fr.xreg {
			if used == x {
				size = alignUp(size+16, 16)
				fr.saves = append(fr.saves, savedReg{x: x, isX: true, off: int32(-size)})
				break
			}
		}
	}
	vars := fn.Vars
	if fn.Result != nil && fn.Result.Owner == nil && fn.Result.Storage != ir.Indirect {
		vars = append(vars[:len(vars):len(vars)], fn.Result)
	}
	for _, v := range vars {
		switch {
		case v.Param >= 0:
			// Single und Comp kommen als Double; der Prolog wandelt sie in
			// ihr Speicherformat in einem eigenen Platz um. An der Grenze
			// kommen sie schon im Speicherformat.
			if v.Storage != ir.Indirect && (v.Mem == ir.MemF32 || v.Mem == ir.MemComp) && !g.boundary(fn) {
				local(v)
				fr.conv = append(fr.conv, v)
			} else {
				fr.off[v] = fr.argOff[v]
			}
		case v.Storage == ir.Global, fr.forward[v]:
		case fr.isReg(v):
		default:
			local(v)
		}
	}
	fr.size = int32(alignUp(size, 8))
	// Ausgabebereich: mindestens 32 Byte Schattenbereich (für Aufrufe,
	// _ErrorTrap und die Hilfsroutinen), bei mehr als 4 Argumenten größer.
	maxArgs, calls := 4, false
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			switch in := in.(type) {
			case ir.Call:
				maxArgs, calls = max(maxArgs, len(in.Args)), true
			case ir.HostCall:
				maxArgs, calls = max(maxArgs, len(in.Args)), true
			case ir.CallIndirect:
				maxArgs, calls = max(maxArgs, len(in.Args)), true
			}
		}
	}
	fr.outBytes = int32(alignUp(int64(maxArgs)*8, 16))
	// Blätter (Etappe 40) brauchen keinen Ausgabebereich: $memmove/$memset
	// benutzen den Stack nicht, und vor _ErrorTrap holt sich callTrap den
	// Schattenbereich mit sub rsp,32 (kehrt nie zurück). Das geht nur mit
	// rbp als Frame-Register, also ohne gesicherte Register (Option D).
	if !g.opts.NoOptimize && !calls && len(fr.saves) == 0 && fn != g.m.Main {
		fr.outBytes, fr.leaf = 0, true
	}
	return fr
}

func (g *gen) unsupportedAt(fn *ir.Func, what string) {
	pos := source.Pos{Line: fn.Pos.Line, Col: 1}
	if fn.Pos.File < len(g.m.Files) {
		pos.File = g.m.Files[fn.Pos.File]
	}
	name := fn.Display
	if name == "" {
		name = path.Base(fn.Name)
	}
	target := "win64"
	if g.opts.OS == Linux {
		target = "linux64"
	}
	panic(source.Errorf(pos, source.ErrNotSupported, "%s: %s in %s", target, what, name))
}

func (g *gen) unsupported(what string) { g.unsupportedAt(g.fn, what) }

func (g *gen) importSym(dll, name string) string {
	key := "imp:" + dll + "!" + name
	if _, ok := g.imports[key]; !ok {
		g.imports[key] = g.file.Import(dll, name)
	}
	return key
}

// funcLabel liefert die Marke der Routine mit dem Tabellenindex idx (ab 1);
// Importe bekommen eine Sprungstelle.
func (g *gen) funcLabel(idx int32) Label {
	f := g.m.Table[idx-1]
	if f.Host == nil {
		if g.opts.OS == Linux && f.Conv == types.ConvCdecl {
			return g.sysvEntry(f)
		}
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

// constant legt b (8 oder 16 Byte, entsprechend ausgerichtet) in .rdata ab.
func (g *gen) constant(b []byte) Mem {
	key := string(b)
	if off, ok := g.poolIdx[key]; ok {
		return RipSym(rdataSym, off)
	}
	for len(g.pool)%len(b) != 0 {
		g.pool = append(g.pool, 0)
	}
	off := int32(len(g.pool))
	g.pool = append(g.pool, b...)
	g.poolIdx[key] = off
	return RipSym(rdataSym, off)
}

func (g *gen) constF64(f float64) Mem {
	return g.constant(binary.LittleEndian.AppendUint64(nil, math.Float64bits(f)))
}

// mask128 ist eine 16-Byte-Konstante aus zwei gleichen Hälften.
func (g *gen) mask128(v uint64) Mem {
	b := binary.LittleEndian.AppendUint64(nil, v)
	return g.constant(append(b, b...))
}

// dataAddr meldet, ob die Konstante c eine Adresse in .data (samt BSS) ist,
// und liefert den Operanden dafür (RIP-relativ).
func (g *gen) dataAddr(c int64) (Mem, bool) {
	if c < g.m.DataBase || c >= g.dataEnd {
		return Mem{}, false
	}
	return RipSym(dataSym, int32(c-g.m.DataBase)), true
}

func (g *gen) globalMem(v *ir.Var) Mem { return RipSym(dataSym, int32(v.Offset-g.m.DataBase)) }

// absMem liefert zu einem RIP-relativen Operanden in .data denselben
// Operanden mit absoluter 32-Bit-Adresse (Etappe 40), wenn das Programm
// unter 2 GB liegt (gen.abs32) und die Adresse dorthin passt.
func (g *gen) absMem(m Mem) (Mem, bool) {
	if !g.abs32 || m.HasBase || m.HasLabel || m.Scale != 0 || m.Abs || m.Sym != dataSym {
		return m, false
	}
	if a := g.m.DataBase + int64(m.Disp); a < 0 || a > math.MaxInt32 {
		return m, false
	}
	m.Abs = true
	return m, true
}

var argRegs = [4]Reg{RCX, RDX, R8, R9}

// ---------------------------------------------------------------------------
// Funktionen

func (g *gen) function(fn *ir.Func) {
	if fn.Host != nil {
		return // Import selbst (nur in der Funktionstabelle)
	}
	g.fn, g.fr = fn, g.layouts[fn]
	g.regs, g.xregs = [16]*val{}, [16]*val{}
	g.slots = nil
	g.traps = map[trapKey]Label{}
	g.trapOrder = nil
	g.pending = map[*ir.Var]*val{}
	g.prefer, g.xprefer = noReg, noX
	g.ret = g.a.NewLabel()
	a := &g.a

	// Prolog (kanonische Windows-x64-Form für .pdata/.xdata):
	//   push rbp            (1 Byte)
	//   mov rbp, rsp        (3 Byte)
	//   sub rsp, frameBytes (4 oder 7 Byte; Größe steht erst am Ende fest)
	start := g.funcs[fn]
	p1, p2, p3 := a.NewLabel(), a.NewLabel(), a.NewLabel()
	a.Bind(start)
	g.markPC(fn.PosID) // 0 in der Laufzeit
	a.PushR(RBP)
	a.Bind(p1)
	a.MovRR64(RBP, RSP)
	a.Bind(p2)
	subRes := a.Reserve(7)
	a.Bind(p3)
	g.saveRegs()

	// Stackprüfung nach sub rsp (der Frame ist noch unbenutzt); das
	// Hauptprogramm setzt die Grenze.
	if fn == g.m.Main {
		a.Lea(RAX, At(RBP, -int32(g.m.StackSize)+stackMargin(g.m.StackSize)))
		a.Store64(RipSym(dataSym, int32(g.stackLimitOff)), RAX)
	} else {
		a.AluRM64(CMP, RSP, RipSym(dataSym, int32(g.stackLimitOff)))
		g.overflow = a.NewLabel()
		a.Jcc(CondB, g.overflow)
	}
	// Stack-Proben ab 4 KB Framegröße (wird am Ende eingetragen)
	probeRes := a.Reserve(5)
	afterProbe := a.NewLabel()
	a.Bind(afterProbe)

	// Registerparameter 0..3 in ihre Heimplätze [rbp+16..40]; die Breite
	// liest jeder Zugriff aus dem Speichertyp (obere Bits sind nach der
	// Windows-x64-Konvention undefiniert und werden nie gelesen).
	// Mit Optimierung weiß der Eintrittsblock danach, dass das Register
	// noch den Wert des Parameters hält (Werte im Block, Etappe 40).
	g.entryCache = cacheState{}
	for i := 0; i < len(fn.Params) && i < 4; i++ {
		p := fn.Params[i]
		if g.fr.isReg(p) {
			continue // loadRegVars
		}
		dst := At(RBP, g.fr.argOff[p])
		if g.cacheable(p) && g.wireVT(fn, p) == p.VT {
			if p.VT == ir.F64 {
				g.entryCache.x[i] = p
			} else {
				g.entryCache.g[argRegs[i]] = p
			}
		}
		switch g.wireVT(fn, p) {
		case ir.F64:
			a.SseRM(MOVSDst, uint8(i), dst)
		case ir.F32:
			a.SseRM(MOVSSst, uint8(i), dst)
		default:
			a.Store64(dst, argRegs[i])
		}
	}
	g.loadRegVars()
	if len(g.fr.conv) > 0 {
		g.entryCache = cacheState{} // die Umwandlung braucht Register
	}
	for _, v := range g.fr.conv {
		x := g.memVal(ir.F64, At(RBP, g.fr.argOff[v]), ir.MemF64)
		g.storeTo(v.Mem, At(RBP, g.fr.off[v]), x)
	}

	// Blöcke; mit Optimierung gehen Abbrüche ohne eigenen Code an gemeinsame
	// Stellen am Ende (sharedTrap)
	labels := map[*ir.Block]Label{}
	var order []*ir.Block
	ends := map[*ir.Block]cacheState{}
	preds := map[*ir.Block]int{}
	for _, b := range fn.Blocks {
		for _, s := range b.Succs() {
			preds[s]++
		}
	}
	g.cache = cacheState{}
	g.depth = nil
	if !g.opts.NoOptimize {
		g.depth = analysis.LoopDepth(fn)
	}
	// Return-Blöcke, zu denen jeder Vorgänger direkt zurückkehrt
	// (returnSet), entfallen
	direct := map[*ir.Block]int{}
	for _, b := range fn.Blocks {
		if j, ok := b.Term.(ir.Jump); ok {
			if _, d := g.returnSet(b, preds); d {
				direct[j.To]++
			}
		}
	}
	for _, b := range native.BlockOrder(fn, !g.opts.NoOptimize) {
		if direct[b] == preds[b] && b != fn.Entry {
			continue
		}
		if l, ok := g.sharedTrap(b); ok {
			labels[b] = l
			continue
		}
		labels[b] = a.NewLabel()
		order = append(order, b)
	}
	for i, b := range order {
		a.Bind(labels[b])
		g.startCache(b, ends, preds)
		g.curPos = b.PosID
		g.markPC(b.PosID)
		instrs := b.Instrs
		ret, direct := g.returnSet(b, preds)
		if direct {
			instrs = instrs[:len(instrs)-1]
		}
		for _, in := range instrs {
			g.instr(in)
			g.checkFree(in)
		}
		var next *ir.Block
		if i+1 < len(order) {
			next = order[i+1]
		}
		if direct {
			g.setReturn(ret)
			if next != nil {
				a.Jmp(g.ret)
			}
		} else {
			g.term(b.Term, labels, next)
		}
		ends[b] = g.cache
		if len(g.pending) > 0 {
			panic(fmt.Sprintf("amd64: weitergereichtes Ergebnis in %s nicht gelesen", fn.Name))
		}
		g.checkFree(b.Term)
	}

	// Epilog (Windows-x64-erkennbar: lea rsp, [rbp+0]; pop rbp; ret)
	a.Bind(g.ret)
	g.restoreRegs()
	a.Lea(RSP, At(RBP, 0))
	a.PopR(RBP)
	a.Ret()

	// Stapelüberlauf außerhalb der Reihe: Exit-Prozeduren und Meldung laufen
	// im Rest des Stacks ohne weitere Prüfung
	if fn != g.m.Main {
		a.Bind(g.overflow)
		a.StoreI64(RipSym(dataSym, int32(g.stackLimitOff)), 0)
		if !fn.RTL {
			g.setPos(fn.PosID)
		}
		g.exitWith(202)
	}

	// Laufzeitfehler außerhalb der Reihe, nach Fehlernummer und Stelle
	slices.SortFunc(g.trapOrder, func(x, y trapKey) int {
		return cmp.Or(cmp.Compare(x.code, y.code), cmp.Compare(x.pos, y.pos))
	})
	for _, k := range g.trapOrder {
		a.Bind(g.traps[k])
		g.setPos(k.pos)
		g.exitWith(k.code)
	}

	// Prolog eintragen (Framegröße jetzt fest, Vielfaches von 16)
	frameBytes := int32(alignUp(int64(g.fr.size)+int64(g.fr.outBytes), 16))
	longSub := binary.LittleEndian.AppendUint32([]byte{0x48, 0x81, 0xEC}, uint32(frameBytes))
	shortSub := longSub
	switch {
	case frameBytes == 0:
		shortSub = []byte{} // Blatt ohne Locals: kein sub rsp
	case frameBytes <= 127:
		shortSub = []byte{0x48, 0x83, 0xEC, byte(frameBytes)}
	}
	a.FillReserve(subRes, longSub, shortSub)
	if frameBytes < 4096 {
		a.FillReserve(probeRes, []byte{0x0F, 0x1F, 0x44, 0x00, 0x00}, nil) // nop
	} else {
		// große Frames: jede 4-KB-Seite abwärts berühren, damit Windows die
		// Schutzseite des Stacks nachführt
		probe := a.NewLabel()
		a.PatchJmp(a.ReserveAt(probeRes), probe)
		a.Bind(probe)
		loop := a.NewLabel()
		a.MovRR64(RAX, RBP)
		a.Bind(loop)
		a.AluRI64(SUB, RAX, 4096)
		a.AluRR64(CMP, RAX, RSP)
		a.Jcc(CondB, afterProbe)
		a.TestMR32(At(RAX, 0), RAX)
		a.Jmp(loop)
	}

	end := a.NewLabel()
	a.Bind(end)
	g.syms = append(g.syms, symRange{name: fn.Name, start: start, end: end})
	g.unwinds = append(g.unwinds, funcUnwind{
		start:      start,
		end:        end,
		hasFrame:   true,
		p1:         p1,
		p2:         p2,
		p3:         p3,
		frameBytes: frameBytes,
		saves:      g.fr.saves,
	})
}

// checkFree prüft, dass nach einer Anweisung kein Wert mehr ein Register
// belegt (außer weitergereichten Aufrufergebnissen).
func (g *gen) checkFree(what any) {
	if g.live() {
		panic(fmt.Sprintf("amd64: Register nach %v in %s noch belegt", what, g.fn.Name))
	}
}

// trapKey ist ein Abbruch am Ende der Funktion: Stelle (0: keine setzen)
// und Laufzeitfehler.
type trapKey struct{ pos, code int }

// trap liefert die Marke einer Stelle, die mit dem Laufzeitfehler code
// abbricht (am Ende der Funktion).
func (g *gen) trap(code int) Label {
	k := trapKey{code: code}
	if !g.opts.NoLines && g.curPos > 0 {
		// mit Stellen über Code-Adressen ist die vorgemerkte Stelle hier
		// nicht unbedingt gesetzt (ir.PosOptions.HardwarePC)
		k.pos = g.curPos
	}
	return g.trapAt(k)
}

func (g *gen) trapAt(k trapKey) Label {
	l, ok := g.traps[k]
	if !ok {
		l = g.a.NewLabel()
		g.traps[k] = l
		g.trapOrder = append(g.trapOrder, k)
	}
	return l
}

// sharedTrap liefert für einen Block, der nur mit einem festen
// Laufzeitfehler abbricht, die gemeinsame Stelle am Ende der Funktion (nur
// mit Optimierung, Etappe 33).
func (g *gen) sharedTrap(b *ir.Block) (Label, bool) {
	t, ok := b.Term.(ir.Trap)
	if g.opts.NoOptimize || !ok || t.CodeVar != nil || !native.OnlyMarks(b) {
		return 0, false
	}
	k := trapKey{code: t.Code}
	if !t.KeepPos && !g.opts.NoLines {
		k.pos = t.PosID
	}
	return g.trapAt(k), true
}

// exitWith meldet den Laufzeitfehler code an der vorgemerkten Stelle über
// _ErrorTrap (ohne Laufzeit: ExitProcess). rsp ist im Rumpf ausgerichtet.
func (g *gen) exitWith(code int) {
	g.a.MovRI32(RCX, int32(code))
	g.callTrap()
}

// callTrap ruft _ErrorTrap mit der Fehlernummer in ecx; es kehrt nie zurück.
func (g *gen) callTrap() {
	if g.fr.leaf {
		g.a.AluRI64(SUB, RSP, 32) // Schattenbereich für _ErrorTrap
	}
	switch {
	case g.m.ErrorTrap != nil:
		g.a.Call(g.funcs[g.m.ErrorTrap])
	case g.opts.OS == Linux:
		g.a.MovRR32(RDI, RCX)
		g.a.MovRI32(RAX, sysExitGroup)
		g.a.Syscall()
	default:
		g.a.CallSym(g.importSym("kernel32.dll", "ExitProcess"))
	}
	g.a.Ud2()
}

// setPos merkt die Stelle Nummer id (Module.Positions) vor.
func (g *gen) setPos(id int) {
	if g.opts.NoLines || id == 0 {
		return
	}
	g.a.StoreI32(g.globalMem(g.m.RtPos), int32(id))
}

func (g *gen) term(t ir.Term, labels map[*ir.Block]Label, next *ir.Block) {
	a := &g.a
	switch t := t.(type) {
	case ir.Jump:
		if t.To != next {
			a.Jmp(labels[t.To])
		}
	case ir.Branch:
		// folgt keines der Ziele, springt der bedingte Sprung in die
		// Schleife (Etappe 34), der unbedingte hinaus
		g.branch(t.Cond, labels[t.Then], labels[t.Else], t.Then == next, t.Else == next, g.depth[t.Else] > g.depth[t.Then])
	case ir.Switch:
		g.switchTo(t, labels)
	case ir.Return:
		if r := g.fn.Result; r != nil && r.Scalar {
			g.returnValue(r)
		}
		if next != nil {
			a.Jmp(g.ret)
		}
	case ir.Trap:
		if !t.KeepPos {
			g.setPos(t.PosID)
		}
		if t.CodeVar != nil {
			v := g.getVar(t.CodeVar)
			g.fix(v, RCX)
			a.AluRI32(AND, RCX, 0xFFFF)
			g.release(v)
			g.callTrap()
		} else {
			g.exitWith(t.Code)
		}
	case ir.Unreachable:
		a.Ud2()
	default:
		g.unsupported(fmt.Sprintf("block end %T", t))
	}
}

// returnValue lädt das Ergebnis nach rax bzw. xmm0; an der Grenze Single
// als F32 und Comp als Int64.
// returnSet erkennt einen Block, der mit Ergebnis := Wert endet und danach
// nur noch zurückkehrt (Return oder Sprung zu einem Block, der nur Return
// enthält und mehrere Vorgänger hat; Etappe 40). Dann rechnet setReturn den
// Wert direkt in rax bzw. xmm0, ohne ihn zu speichern und wieder zu laden:
// Nach dem Rücksprung liest niemand mehr den Platz des Ergebnisses.
func (g *gen) returnSet(b *ir.Block, preds map[*ir.Block]int) (ir.Set, bool) {
	r := g.fn.Result
	if g.opts.NoOptimize || r == nil || len(b.Instrs) == 0 || !r.Scalar || r.Storage == ir.Indirect ||
		g.fr.isReg(r) || g.fr.forward[r] {
		return ir.Set{}, false
	}
	switch {
	case r.VT == ir.I64 && r.Mem == ir.MemI64, r.VT == ir.I32 && r.Mem == ir.MemI32, r.VT == ir.F64 && r.Mem == ir.MemF64:
	default:
		return ir.Set{}, false // kürzen bzw. umwandeln wie beim Speichern
	}
	set, ok := b.Instrs[len(b.Instrs)-1].(ir.Set)
	if !ok || set.Var != r {
		return ir.Set{}, false
	}
	switch t := b.Term.(type) {
	case ir.Return:
		return set, true
	case ir.Jump:
		_, isRet := t.To.Term.(ir.Return)
		return set, isRet && preds[t.To] > 1 && native.OnlyMarks(t.To)
	}
	return ir.Set{}, false
}

// setReturn rechnet den Wert von set als Ergebnis in rax bzw. xmm0.
func (g *gen) setReturn(set ir.Set) {
	v := g.eval(set.Val)
	if isFloat(v.vt) {
		g.fixX(v, XMM0)
	} else {
		g.fix(v, RAX)
	}
	g.release(v)
	g.checkFree(set)
}

func (g *gen) returnValue(r *ir.Var) {
	a := &g.a
	if g.boundary(g.fn) && r.Mem == ir.MemComp {
		m, base := g.varRef(r)
		v := g.memVal(ir.I64, m, ir.MemI64)
		if base != nil {
			v = g.loadVia(ir.I64, ir.MemI64, m, base)
		}
		g.fix(v, RAX)
		g.release(v)
		return
	}
	v := g.getVar(r)
	switch {
	case isFloat(r.VT):
		g.fixX(v, XMM0)
		if g.boundary(g.fn) && r.Mem == ir.MemF32 && v.vt == ir.F64 {
			a.SseRR(CVTSD2SS, 0, 0)
		}
	default:
		g.fix(v, RAX)
	}
	g.release(v)
}

// ---------------------------------------------------------------------------
// Variablen

// varRef liefert den Speicheroperanden einer Variable (bei var-Parametern
// das Ziel ihrer Adresse) und den Wert, der dafür ein Register belegt (oder
// nil); der Aufrufer gibt ihn nach dem Zugriff frei.
func (g *gen) varRef(v *ir.Var) (Mem, *val) {
	if v.Storage == ir.Global && g.fr.isReg(v) || v.Owner != nil && g.layouts[v.Owner].isReg(v) {
		panic("amd64: Registervariable " + v.Name + " im Speicher")
	}
	if v.Storage == ir.Global {
		return g.globalMem(v), nil
	}
	off := g.layouts[v.Owner].off[v]
	var base *val
	b := RBP
	if v.Owner != g.fn {
		base = g.frameBaseVal(v.Owner)
		b = base.r
	}
	if v.Storage == ir.Indirect {
		if base == nil {
			base = g.regVal(g.alloc(maskAll), ir.I64)
		}
		g.a.Load64(base.r, At(b, off))
		return At(base.r, 0), base
	}
	return At(b, off), base
}

// frameBaseVal lädt die Frame-Adresse einer umschließenden Funktion in ein
// Register.
func (g *gen) frameBaseVal(target *ir.Func) *val {
	v := g.regVal(g.alloc(maskAll), ir.I64)
	g.frameBase(target, v.r)
	return v
}

// frameBase lädt die Frame-Adresse (rbp) der Funktion target über die Kette
// der Static Links nach r.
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

// getVar liest eine skalare Variable.
func (g *gen) getVar(v *ir.Var) *val {
	if g.fr.isReg(v) {
		return g.rvarVal(v)
	}
	if g.cacheable(v) {
		if c := g.cached(v); c != nil {
			return c
		}
		m, _ := g.varRef(v)
		res := g.memVal(v.VT, m, v.Mem)
		res.src = v
		return res
	}
	if g.fr.forward[v] {
		p := g.pending[v]
		if p == nil {
			panic("amd64: weitergereichtes Ergebnis " + v.Name + " fehlt")
		}
		delete(g.pending, v)
		return p
	}
	m, base := g.varRef(v)
	if base == nil {
		return g.memVal(v.VT, m, v.Mem)
	}
	return g.loadVia(v.VT, v.Mem, m, base)
}

// loadVia lädt einen Wert von m, das das Register von base benutzt; base
// wird verbraucht.
func (g *gen) loadVia(vt ir.ValType, mt ir.MemType, m Mem, base *val) *val {
	base.src = nil
	if isFloat(vt) || base.loc == lRVar {
		// über eine Registervariable: in ein eigenes Register laden
		v := g.memVal(vt, m, mt)
		pin(base)
		if isFloat(vt) {
			g.toX(v)
		} else {
			g.toReg(v, maskAll)
			loaded(v, mt)
		}
		unpin(base)
		g.release(base)
		return v
	}
	g.loadMem(base.r, mt, m)
	base.vt = vt
	loaded(base, mt)
	return base
}

// storeVar weist der Variable den Wert v zu und verbraucht ihn.
func (g *gen) storeVar(dst *ir.Var, v *val) {
	if g.fr.isReg(dst) {
		g.moveTo(dst, v)
		return
	}
	g.forget(dst)
	if dst.Storage == ir.Indirect {
		g.forgetAliased() // Schreiben über die Adresse eines var-Parameters
	}
	if g.cacheable(dst) {
		v.src = dst // nach dem Speichern hält das Register den Wert von dst
	}
	pin(v)
	m, base := g.varRef(dst)
	unpin(v)
	pin(base)
	g.storeTo(dst.Mem, m, v)
	unpin(base)
	g.release(base)
}

// storeTo schreibt v im Speichertyp mt nach m und verbraucht v.
func (g *gen) storeTo(mt ir.MemType, m Mem, v *val) {
	a := &g.a
	switch mt {
	case ir.MemI8, ir.MemU8:
		if v.loc == lConst {
			a.StoreI8(m, int8(v.c))
		} else {
			a.Store8(m, g.readReg(v, maskAll))
		}
	case ir.MemI16, ir.MemU16:
		if v.loc == lConst {
			a.StoreI16(m, int16(v.c))
		} else {
			a.Store16(m, g.readReg(v, maskAll))
		}
	case ir.MemI32:
		if v.loc == lConst {
			a.StoreI32(m, int32(v.c))
		} else {
			a.Store32(m, g.readReg(v, maskAll))
		}
	case ir.MemI64:
		if v.loc == lConst && v.c == int64(int32(v.c)) {
			a.StoreI64(m, int32(v.c))
		} else {
			a.Store64(m, g.readReg(v, maskAll))
		}
	case ir.MemF64:
		a.SseRM(MOVSDst, uint8(g.readX(v)), m)
	case ir.MemF32:
		x := g.toX(v)
		if v.vt == ir.F64 {
			a.SseRR(CVTSD2SS, uint8(x), uint8(x))
		}
		a.SseRM(MOVSSst, uint8(x), m)
	case ir.MemComp:
		if v.vt == ir.I64 { // Comp im Format der Grenze
			a.Store64(m, g.readReg(v, maskAll))
			break
		}
		// wie FToL: gerundet, außerhalb $8000000000000000 (cvtsd2si)
		x := g.readX(v)
		pin(v)
		r := g.alloc(maskAll)
		unpin(v)
		a.SseRR64(CVTSD2SI, uint8(r), uint8(x))
		a.Store64(m, r)
	}
	g.release(v)
}

// ---------------------------------------------------------------------------
// Zusammensetzen

// names legt die Namen- und Stellentabelle für Laufzeitfehlermeldungen in
// .rdata an (wie x86, mit 8-Byte-Zeigern; rtl/windows/pcpos.inc). Kopf:
// Anzahl der Dateien, Routinen und Stellen (je 4 Byte, dann 4 frei),
// Zeiger auf die Stellen, Zeiger auf die Tabelle der Code-Adressen, deren
// Anzahl (4 Byte, 4 frei), Anfang von .text, Länge von .text (4 Byte, 4
// frei), dann je ein Zeiger auf den Namen als ShortString. Die Adresse
// des Kopfs kommt in die Variable _RtNames.
func (g *gen) names(data, text, rdata *obj.Section) {
	var names []string
	for _, f := range g.m.Files {
		names = append(names, path.Base(f))
	}
	for _, fn := range g.m.Funcs {
		names = append(names, fn.Display)
	}
	pcs := g.pcTable()
	for len(rdata.Data)%8 != 0 {
		rdata.Data = append(rdata.Data, 0)
	}
	u32 := func(v uint32) { rdata.Data = binary.LittleEndian.AppendUint32(rdata.Data, v) }
	u64 := func(v uint64) { rdata.Data = binary.LittleEndian.AppendUint64(rdata.Data, v) }
	ptr := func(at int64, target obj.Ref) {
		rdata.Relocs = append(rdata.Relocs, obj.Reloc{Off: at, Kind: obj.Abs64, Target: target})
	}
	table := int64(len(rdata.Data))
	u32(uint32(len(g.m.Files)))
	u32(uint32(len(g.m.Funcs)))
	u32(uint32(len(g.m.Positions)))
	u32(0)
	posPtr := int64(len(rdata.Data))
	u64(0)
	pcPtr := int64(len(rdata.Data))
	u64(0)
	u32(uint32(len(pcs) / 2))
	u32(0)
	ptr(int64(len(rdata.Data)), obj.Ref{Sec: text})
	u64(0)
	u32(uint32(len(text.Data)))
	u32(0)
	ptrs := int64(len(rdata.Data))
	rdata.Data = append(rdata.Data, make([]byte, 8*len(names))...)
	for i, n := range names {
		if len(n) > 255 {
			n = n[:255]
		}
		at := ptrs + 8*int64(i)
		binary.LittleEndian.PutUint64(rdata.Data[at:], uint64(len(rdata.Data)))
		ptr(at, obj.Ref{Sec: rdata})
		rdata.Data = append(append(rdata.Data, byte(len(n))), n...)
	}
	for len(rdata.Data)%4 != 0 {
		rdata.Data = append(rdata.Data, 0)
	}
	binary.LittleEndian.PutUint64(rdata.Data[posPtr:], uint64(len(rdata.Data)))
	ptr(posPtr, obj.Ref{Sec: rdata})
	for _, p := range g.m.Positions {
		u32(uint32(p.Pos.File))
		u32(uint32(g.funcID[p.Func]))
		u32(uint32(p.Pos.Line))
	}
	binary.LittleEndian.PutUint64(rdata.Data[pcPtr:], uint64(len(rdata.Data)))
	ptr(pcPtr, obj.Ref{Sec: rdata})
	for _, v := range pcs {
		u32(uint32(v))
	}
	off := g.m.RtNames.Offset - g.m.DataBase
	binary.LittleEndian.PutUint64(data.Data[off:], uint64(table))
	data.Relocs = append(data.Relocs, obj.Reloc{Off: off, Kind: obj.Abs64, Target: obj.Ref{Sec: rdata}})
}

// pcTable liefert die Tabelle der Code-Adressen als Paare (Versatz, Stelle)
// nach der Relaxation: aufsteigend, je Versatz der letzte Eintrag, gleiche
// Stellen hintereinander zusammengefasst.
func (g *gen) pcTable() []int32 {
	var out []int32
	for _, pm := range g.pcMarks {
		at, id := int32(g.a.Offset(pm.l)), int32(pm.id)
		n := len(out)
		if n > 0 && out[n-2] == at {
			out = out[:n-2]
			n -= 2
		}
		if n > 0 && out[n-1] == id {
			continue
		}
		if n > 0 && out[n-2] > at {
			panic("amd64: Tabelle der Code-Adressen nicht aufsteigend")
		}
		out = append(out, at, id)
	}
	return out
}

func (g *gen) link() *obj.File {
	m := g.m
	f := g.file
	data := &obj.Section{Name: ".data", Data: append([]byte{}, m.Data...), Write: true}
	data.BSS = g.stackLimitOff + 8 - int64(len(m.Data))
	text := &obj.Section{Name: ".text", Data: g.a.B, Exec: true}
	rdata := &obj.Section{Name: ".rdata", Data: g.pool}
	g.fillTables(text, rdata)
	if !g.opts.NoLines {
		g.names(data, text, rdata)
	}
	pdata := &obj.Section{Name: ".pdata"}
	if g.opts.OS == Windows {
		pdata = g.buildPData(text, rdata)
	}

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
	entry := g.funcs[m.Main]
	if g.opts.OS == Linux {
		entry = g.entry
	}
	f.Entry = obj.Ref{Sec: text, Off: int64(g.a.Offset(entry))}
	for _, s := range g.syms {
		start, end := int64(g.a.Offset(s.start)), int64(g.a.Offset(s.end))
		f.Symbols = append(f.Symbols, obj.Symbol{Name: s.name, Sec: text, Off: start, Size: end - start})
	}
	return f
}
