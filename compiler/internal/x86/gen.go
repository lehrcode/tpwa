package x86

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"math"
	"path"
	"slices"

	"github.com/lehrcode/tpwa/compiler/internal/analysis"
	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/obj"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Codegenerator (Etappe 23: Gerüst, Etappe 24: vollständig). Aufbau:
//
//   - Jede Variable hat einen festen Platz relativ zu ebp: Parameter ab
//     [ebp+8] (von rechts nach links gestapelt, Int64 und Double mit 8 Byte),
//     alle übrigen Variablen, Hilfswerte und ausgelagerten Zwischenwerte im
//     Frame darunter. Ausdrücke rechnen über einen Wertestapel mit
//     Registerzuteilung (vstack.go); über eine Anweisung hinweg bleibt
//     nichts in Registern.
//   - Aufrufkonvention intern wie stdcall (Routinen mit cdecl: der Aufrufer
//     räumt ab): Argumente von rechts nach links
//     auf dem Stack, der Aufgerufene räumt sie ab (ret n); Ergebnis in eax,
//     Int64 in edx:eax, Gleitkomma in ST0. ebx, esi, edi und ebp bleiben
//     erhalten (der Prolog sichert die benutzten). So passen Importe aus der
//     Windows-API ohne Hülle dazu, und eigene Routinen der obersten Ebene
//     taugen als Rückruf.
//   - Gleitkomma rechnet mit SSE2 (Double in xmm); x87 nur für Int64/Comp ↔
//     Double, für Trunc und für Ergebnisse in ST0.
//   - Prozedurale Werte sind Code-Adressen (ir.FuncRef, Module.CodeRefs);
//     Importe darin zeigen auf eine Sprungstelle jmp [IAT].
//   - Die Frame-Adresse einer Funktion (für Static Links und
//     ir.FrameBase) ist ihr ebp.
//   - Laufzeitfehler (Etappe 26, 33): ir.SetPos schreibt die Stellennummer
//     in die Variable _RtPos der Laufzeit (wie __rt_pos unter wasip1);
//     ir.Trap ruft _ErrorTrap(Fehlernummer), das wie _exit unter wasip1 die
//     Exit-Prozeduren ausführt und die Meldung ausgibt. Stellen- und
//     Namentabelle stehen in .rdata, ihre Adresse in _RtNames.

// Options steuert die Codegenerierung.
type Options struct {
	// NoLines lässt das Vormerken der Quelltextstellen und die Namentabelle
	// weg (-nolines); Laufzeitfehler melden dann nur die Nummer.
	NoLines bool
	// NoOptimize: keine kurzen Sprünge, keine besondere Befehlsauswahl
	// (Etappe 33, -noopt).
	NoOptimize bool
}

// Generate übersetzt das Modul in ein obj.File mit den Abschnitten .data
// (Daten und BSS ab m.DataBase, muss der erste Abschnitt sein), .text und
// .rdata (Konstanten). Was der Codegenerator nicht kann, ergibt Error 902
// an der betroffenen Routine.
func Generate(m *ir.Module, opts Options) (f *obj.File, err error) {
	g := &gen{a: Asm{Relax: !opts.NoOptimize}, m: m, opts: opts, file: &obj.File{}, funcs: map[*ir.Func]Label{}, layouts: map[*ir.Func]*frame{},
		thunks: map[*ir.Host]Label{}, helpers: map[string]Label{}, poolIdx: map[string]int32{},
		funcID: map[*ir.Func]int32{}}
	if m.RtPos == nil {
		g.opts.NoLines = true // ohne Laufzeit keine Stellen
	}
	// Grenze des Stacks (4 Byte hinter dem BSS, setzt das Hauptprogramm)
	g.stackLimit = int32(alignUp(max(m.BSSBase+m.BSSSize, m.DataBase+int64(len(m.Data))), 4))
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*source.Error)
			if !ok {
				panic(r)
			}
			f, err = nil, e
		}
	}()
	if !opts.NoOptimize {
		g.regs32 = analysis.NewRegs(m)
	}
	for i, fn := range m.Funcs {
		g.funcs[fn] = g.a.NewLabel()
		g.layouts[fn] = g.layout(fn)
		g.funcID[fn] = int32(i + 1)
	}
	for _, fn := range m.Funcs {
		g.function(fn)
	}
	// prozedurale Werte im Datensegment
	for _, addr := range m.CodeRefs {
		off := addr - m.DataBase
		if idx := int32(binary.LittleEndian.Uint32(m.Data[off:])); idx != 0 {
			g.dataRefs = append(g.dataRefs, dataRef{off: off, l: g.funcLabel(idx)})
		}
	}
	g.emitHelpers()
	if len(g.thunkOrder) > 0 {
		g.markPC(0)
	}
	for _, h := range g.thunkOrder {
		g.a.Bind(g.thunks[h])
		g.a.JmpSym(g.importSym(h.Module, h.Name))
	}
	if err := g.a.Finish(); err != nil {
		return nil, err
	}
	return g.link(), nil
}

type gen struct {
	m          *ir.Module
	opts       Options
	stackLimit int32              // Adresse der Stackgrenze
	funcID     map[*ir.Func]int32 // Nummer in der Namentabelle (ab 1)
	file       *obj.File
	a          Asm
	funcs      map[*ir.Func]Label
	layouts    map[*ir.Func]*frame
	thunks     map[*ir.Host]Label
	thunkOrder []*ir.Host
	helpers    map[string]Label // Hilfsroutinen ($mul64 …), bei Bedarf
	helperUse  []string
	regs32     *analysis.Regs // Auswahl der Registervariablen
	imports    map[string]*obj.Import
	pool       []byte // Konstanten in .rdata
	poolIdx    map[string]int32
	dataRefs   []dataRef
	pcMarks    []pcMark // Stellen über Code-Adressen (Etappe 34)

	// Funktion in Arbeit
	fn        *ir.Func
	fr        *frame
	regs      [8]*val
	xregs     [8]*val
	avail     uint8 // Register für den Wertestapel (ohne Registervariablen)
	saved     uint8 // benutzte Register aus maskSaved
	slots     map[int32][]int32
	traps     map[trapKey]Label
	trapOrder []trapKey
	// weitergereichte Aufrufergebnisse bis zum Lesen (forward.go)
	pending map[*ir.Var]*val
	ret     Label
	nextID  int
	curPos  int        // gewünschte Stelle (ir.Block.PosID, ir.Line.ID)
	cache   cacheState // gemerkte Werte (cache.go)
	depth   map[*ir.Block]int
}

// pcMark ist ein Eintrag der Tabelle von Code-Adressen zu Stellen: ab der
// Marke l gilt die Stelle id (0: die vorgemerkte, ir.PosCaller: die des
// Aufrufers über [ebp+4], pcCallerESP: die des Aufrufers über [esp]).
type pcMark struct {
	l  Label
	id int
}

// pcCallerESP steht in der Tabelle für Hilfsroutinen ohne eigenen Frame,
// deren Rücksprungadresse bei einem Abbruch an [esp] steht ($memmove).
const pcCallerESP = -2

// markPC trägt ab der aktuellen Stelle des Codes die Stelle id ein.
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

// dataRef ist ein prozeduraler Wert im Datensegment.
type dataRef struct {
	off int64
	l   Label
}

// frame ist die Lage der Variablen einer Funktion relativ zu ihrem ebp.
type frame struct {
	off      map[*ir.Var]int32
	argOff   map[*ir.Var]int32 // Parameter, die der Prolog umwandelt
	conv     []*ir.Var
	forward  map[*ir.Var]bool // Aufrufergebnisse im Register (forward.go)
	reg      map[*ir.Var]Reg  // Registervariablen (Etappe 34)
	size     int32            // Bytes unterhalb von ebp (wächst beim Auslagern)
	argBytes int32
}

func alignUp(v, a int64) int64 {
	if a <= 1 {
		return v
	}
	return (v + a - 1) / a * a
}

// argSize ist die Größe eines Parameters auf dem Stack; boundary: Routine
// mit stdcall/cdecl, Single kommt dann mit 4 Byte.
func argSize(v *ir.Var, boundary bool) int32 {
	switch {
	case v.Storage == ir.Indirect:
		return 4
	case boundary && v.Mem == ir.MemF32:
		return 4
	case v.VT == ir.I64 || v.VT == ir.F64:
		return 8
	}
	return 4
}

// layout legt die Plätze der Variablen fest.
func (g *gen) layout(fn *ir.Func) *frame {
	fr := &frame{off: map[*ir.Var]int32{}, argOff: map[*ir.Var]int32{}}
	boundary := fn.Conv != types.ConvDefault
	at := int32(8)
	for _, p := range fn.Params {
		fr.argOff[p] = at
		at += argSize(p, boundary)
	}
	fr.argBytes = at - 8
	size := int64(0)
	local := func(v *ir.Var) {
		n, al := int64(4), int64(4)
		switch {
		case !v.Scalar:
			n, al = v.Type.Size(), max(v.Type.Align(), 4)
		case v.Mem.Size() == 8:
			n, al = 8, 8
		}
		size = alignUp(size+n, al)
		fr.off[v] = int32(-size)
	}
	if !g.opts.NoOptimize && fn.Host == nil {
		fr.forward = forwardTemps(fn)
		fr.reg = g.regVars(fn, fr.forward)
	}
	vars := fn.Vars
	if fn.Result != nil && fn.Result.Owner == nil && fn.Result.Storage != ir.Indirect {
		vars = append(vars[:len(vars):len(vars)], fn.Result) // Ergebnis einer Hüllfunktion
	}
	for _, v := range vars {
		switch {
		case v.Param >= 0:
			// Single und Comp kommen als Double; der Prolog wandelt sie in
			// ihr Speicherformat in einem eigenen Platz um. An der Grenze
			// (stdcall/cdecl) kommen sie schon im Speicherformat.
			if v.Storage != ir.Indirect && (v.Mem == ir.MemF32 || v.Mem == ir.MemComp) && !boundary {
				local(v)
				fr.conv = append(fr.conv, v)
			} else {
				fr.off[v] = fr.argOff[v]
			}
		case v.Storage == ir.Global, fr.forward[v]:
		case fr.reg[v] != 0:
		default:
			local(v)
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
	panic(source.Errorf(pos, source.ErrNotSupported, "win32: %s in %s", what, name))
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

// funcLabel liefert die Marke der Routine mit dem Tabellenindex idx (ab 1);
// Importe bekommen eine Sprungstelle.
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

// rdataSym ist das Symbol der Konstanten in .rdata.
const rdataSym = "$rdata"

// constant legt b (8 oder 16 Byte, entsprechend ausgerichtet) in .rdata ab.
func (g *gen) constant(b []byte) Mem {
	key := string(b)
	if off, ok := g.poolIdx[key]; ok {
		return SymAt(rdataSym, off)
	}
	for len(g.pool)%len(b) != 0 {
		g.pool = append(g.pool, 0)
	}
	off := int32(len(g.pool))
	g.pool = append(g.pool, b...)
	g.poolIdx[key] = off
	return SymAt(rdataSym, off)
}

func (g *gen) constF64(f float64) Mem {
	return g.constant(binary.LittleEndian.AppendUint64(nil, math.Float64bits(f)))
}

// mask128 ist eine 16-Byte-Konstante aus zwei gleichen Hälften.
func (g *gen) mask128(v uint64) Mem {
	b := binary.LittleEndian.AppendUint64(nil, v)
	return g.constant(append(b, b...))
}

// ---------------------------------------------------------------------------
// Funktionen

func (g *gen) function(fn *ir.Func) {
	if fn.Host != nil {
		return // Import selbst (nur in der Funktionstabelle)
	}
	g.fn, g.fr = fn, g.layouts[fn]
	g.regs, g.xregs = [8]*val{}, [8]*val{}
	g.saved = 0
	g.avail = maskAll
	for _, r := range g.fr.reg {
		g.avail &^= bit(r)
		g.saved |= bit(r)
	}
	g.slots = map[int32][]int32{}
	g.traps = map[trapKey]Label{}
	g.pending = map[*ir.Var]*val{}
	g.trapOrder = nil
	g.ret = g.a.NewLabel()
	a := &g.a

	// Prolog; Größe des Frames, Prüfung der Stackseiten und gesicherte
	// Register stehen erst am Ende fest und werden eingetragen.
	a.Bind(g.funcs[fn])
	g.markPC(fn.PosID) // 0 in der Laufzeit
	a.PushR(EBP)
	a.MovRR(EBP, ESP)
	// Stapelüberlauf wie unter wasip1 vor dem Anlegen des Frames prüfen
	// (Fehler 202 an der Deklaration); das Hauptprogramm setzt die Grenze.
	// Die reservierten Bereiche füllt das Ende von function(); mit
	// Optimierung bleibt davon nur das Nötige (Etappe 33).
	var overflow Label
	checkRes := -1
	if fn == g.m.Main {
		a.Lea(EAX, At(EBP, -int32(g.m.StackSize)+stackMargin(g.m.StackSize)))
		a.Store(Abs(g.stackLimit), EAX)
	} else {
		checkRes = a.Reserve(7) // lea eax, [esp-Frame]
		a.AluRM(CMP, EAX, Abs(g.stackLimit))
		overflow = a.NewLabel()
		a.Jcc(CondB, overflow)
	}
	subRes := a.Reserve(6)   // sub esp, Frame
	probeRes := a.Reserve(5) // jmp zur Prüfung der Stackseiten
	afterProbe := a.NewLabel()
	a.Bind(afterProbe)
	saveRes := a.Reserve(3) // push ebx/esi/edi
	for _, v := range g.fr.conv {
		x := g.memVal(ir.F64, At(EBP, g.fr.argOff[v]), ir.MemF64)
		g.storeTo(v.Mem, At(EBP, g.fr.off[v]), x)
	}
	g.loadRegVars()

	// Blöcke, nur erreichbare; mit Optimierung gehen Abbrüche ohne eigenen
	// Code an gemeinsame Stellen am Ende (sharedTrap)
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
	for _, b := range blockOrder(fn, !g.opts.NoOptimize) {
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
		for _, in := range b.Instrs {
			g.instr(in)
			g.checkFree(in)
		}
		var next *ir.Block
		if i+1 < len(order) {
			next = order[i+1]
		}
		g.term(b.Term, labels, next)
		ends[b] = g.cache
		if len(g.pending) > 0 {
			panic(fmt.Sprintf("x86: weitergereichtes Ergebnis in %s nicht gelesen", fn.Name))
		}
		g.checkFree(b.Term)
	}

	// Epilog
	size := int32(alignUp(int64(g.fr.size), 4))
	var pushes []Reg
	for _, r := range []Reg{EBX, ESI, EDI} {
		if g.saved&bit(r) != 0 {
			pushes = append(pushes, r)
		}
	}
	a.Bind(g.ret)
	if len(pushes) > 0 {
		a.Lea(ESP, At(EBP, -size-4*int32(len(pushes))))
		for i := len(pushes) - 1; i >= 0; i-- {
			a.PopR(pushes[i])
		}
	}
	a.MovRR(ESP, EBP)
	a.PopR(EBP)
	if fn.Conv == types.ConvCdecl {
		a.Ret(0) // cdecl: der Aufrufer räumt ab
	} else {
		a.Ret(uint16(g.fr.argBytes))
	}

	if checkRes >= 0 {
		d := -(size + 4*int32(len(pushes)))
		long := binary.LittleEndian.AppendUint32([]byte{0x8D, 0x84, 0x24}, uint32(d))
		short := long
		if d >= -128 {
			short = []byte{0x8D, 0x44, 0x24, byte(int8(d))}
		}
		g.fillReserve(checkRes, long, short)
		a.Bind(overflow)
		// Exit-Prozeduren und Meldung laufen im Rest des Stacks ohne
		// weitere Prüfung (unter wasip1 wird der Schatten-Stack frei)
		a.StoreI(Abs(g.stackLimit), 0)
		if !fn.RTL {
			g.setPos(fn.PosID)
		}
		g.exitWith(202)
	}

	// Laufzeitfehler außerhalb der Reihe
	// nach Fehlernummer und Stelle, wie bis Etappe 32 nach Nummer
	slices.SortFunc(g.trapOrder, func(x, y trapKey) int {
		return cmp.Or(cmp.Compare(x.code, y.code), cmp.Compare(x.pos, y.pos))
	})
	for _, k := range g.trapOrder {
		a.Bind(g.traps[k])
		g.setPos(k.pos)
		g.exitWith(k.code)
	}

	// Prolog eintragen
	long := binary.LittleEndian.AppendUint32([]byte{0x81, 0xEC}, uint32(size))
	short := long
	switch {
	case size == 0:
		short = nil
	case size <= 127:
		short = []byte{0x83, 0xEC, byte(size)}
	}
	g.fillReserve(subRes, long, short)
	if size < 4096 {
		g.fillReserve(probeRes, []byte{0x0F, 0x1F, 0x44, 0x00, 0x00}, nil) // nop
	} else {
		// große Frames: jede Seite der Reihe nach berühren, damit die
		// Schutzseite des Stacks mitwächst
		probe := a.NewLabel()
		a.PatchJmp(a.ReserveAt(probeRes), probe)
		a.Bind(probe)
		loop := a.NewLabel()
		a.MovRR(EAX, EBP)
		a.Bind(loop)
		a.AluRI(SUB, EAX, 4096)
		a.AluRR(CMP, EAX, ESP)
		a.Jcc(CondB, afterProbe)
		a.TestMR(At(EAX, 0), EAX)
		a.Jmp(loop)
	}
	save := []byte{0x90, 0x90, 0x90}
	for i, r := range pushes {
		save[i] = 0x50 + byte(r)
	}
	g.fillReserve(saveRes, save, save[:len(pushes)])
}

// fillReserve schreibt in den reservierten Bereich r die lange Form (ohne
// Optimierung, wie bis Etappe 32) oder die kurze, von der Finish den Rest
// entfernt.
func (g *gen) fillReserve(r int, long, short []byte) {
	at := g.a.ReserveAt(r)
	if g.a.Relax {
		copy(g.a.B[at:], short)
		g.a.Keep(r, len(short))
		return
	}
	copy(g.a.B[at:], long)
}

// checkFree prüft, dass nach einer Anweisung kein Wert mehr ein Register
// belegt.
func (g *gen) checkFree(what any) {
	if g.live() {
		panic(fmt.Sprintf("x86: Register nach %v in %s noch belegt", what, g.fn.Name))
	}
}

// stackMargin ist der Rest des Stacks, der bei Fehler 202 bleibt: genug
// für Exit-Prozeduren und die Meldung (bei kleinen Stacks ein Viertel).
func stackMargin(size int64) int32 {
	return int32(min(size/4, 64<<10))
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

// trap liefert die Marke einer Stelle, die mit dem Laufzeitfehler code
// abbricht (am Ende der Funktion).
func (g *gen) trap(code int) Label {
	k := trapKey{code: code}
	if !g.opts.NoOptimize && !g.opts.NoLines && g.curPos > 0 {
		// mit Stellen über Code-Adressen ist die vorgemerkte Stelle hier
		// nicht unbedingt gesetzt (ir.PosOptions.HardwarePC)
		k.pos = g.curPos
	}
	return g.trapAt(k)
}

// trapKey ist ein Abbruch am Ende der Funktion: Stelle (0: keine setzen)
// und Laufzeitfehler.
type trapKey struct{ pos, code int }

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
	if g.opts.NoOptimize || !ok || t.CodeVar != nil || !onlyMarks(b) {
		return 0, false
	}
	k := trapKey{code: t.Code}
	if !t.KeepPos && !g.opts.NoLines {
		k.pos = t.PosID
	}
	return g.trapAt(k), true
}

// rotateLoops dreht Schleifen in der Reihenfolge order so, dass ein
// Durchlauf nur einen Sprung kostet (Etappe 34): Liegt eine Schleife ab
// ihrem Kopf zusammenhängend und endet sie mit dem Sprung zurück zum Kopf,
// kommt der Block mit der Abbruchbedingung (bei while der Kopf, bei for der
// Endvergleich) ans Ende; sein bedingter Sprung führt zurück an den Anfang,
// der Sprung zum Kopf fällt weg. Hinein geht es einmal mit einem Sprung.
// Innere Schleifen zuerst.
func rotateLoops(order []*ir.Block, loops map[*ir.Block]map[*ir.Block]bool, cold func(*ir.Block) bool) {
	heads := make([]*ir.Block, 0, len(loops))
	for h := range loops {
		heads = append(heads, h)
	}
	slices.SortFunc(heads, func(x, y *ir.Block) int { // innere (kleinere) zuerst
		return cmp.Or(cmp.Compare(len(loops[x]), len(loops[y])), cmp.Compare(x.ID, y.ID))
	})
	for _, h := range heads {
		body := loops[h]
		i := slices.Index(order, h)
		if i < 0 {
			continue
		}
		j := i
		for j+1 < len(order) && body[order[j+1]] {
			j++
		}
		if t, ok := order[j].Term.(ir.Jump); !ok || t.To != h || j == i {
			continue
		}
		// Block mit Ausgang aus der Schleife, dessen anderer Nachfolger
		// direkt folgt: der Kopf, sonst der letzte
		k := -1
		for x := i; x < j; x++ {
			br, ok := order[x].Term.(ir.Branch)
			if !ok {
				continue
			}
			next := order[x+1]
			exitsTo := func(out, in *ir.Block) bool { return in == next && !body[out] && !cold(out) }
			if exitsTo(br.Then, br.Else) || exitsTo(br.Else, br.Then) {
				k = x
				if x == i {
					break
				}
			}
		}
		if k < 0 {
			continue
		}
		seg := slices.Concat(order[k+1:j+1], order[i:k+1])
		copy(order[i:], seg)
	}
}

// onlyMarks meldet, ob b außer Markierungen (Line) keine Befehle hat.
func onlyMarks(b *ir.Block) bool {
	for _, in := range b.Instrs {
		if _, ok := in.(ir.Line); !ok {
			return false
		}
	}
	return true
}

// blockOrder legt die Reihenfolge der erreichbaren Blöcke fest. Ohne
// Optimierung ist es die der IR; mit Optimierung folgt auf jeden Block
// möglichst ein noch nicht platzierter Nachfolger, damit der Sprung dorthin
// entfällt (Etappe 33). Bei Branch zuerst einer, der in der Schleife bleibt
// (größere Schleifentiefe: das Weiterzählen von for vor dem Ausgang), dann
// einer, der nicht abbricht, dann Then. Blöcke, die nur abbrechen, kommen
// ans Ende.
func blockOrder(fn *ir.Func, optimize bool) []*ir.Block {
	reach := reachable(fn)
	var order []*ir.Block
	if !optimize {
		for _, b := range fn.Blocks {
			if reach[b] {
				order = append(order, b)
			}
		}
		return order
	}
	cold := func(b *ir.Block) bool {
		switch b.Term.(type) {
		case ir.Trap, ir.Unreachable:
			return onlyMarks(b)
		}
		return false
	}
	depth := analysis.LoopDepth(fn)
	placed := map[*ir.Block]bool{}
	free := func(b *ir.Block) bool { return reach[b] && !placed[b] }
	next := 0 // nächster Kandidat in IR-Reihenfolge
	for b := fn.Entry; b != nil; {
		placed[b] = true
		order = append(order, b)
		var succ *ir.Block
		switch t := b.Term.(type) {
		case ir.Jump:
			if free(t.To) {
				succ = t.To
			}
		case ir.Branch:
			for _, c := range []*ir.Block{t.Then, t.Else} {
				if free(c) && !cold(c) && (succ == nil || depth[c] > depth[succ]) {
					succ = c
				}
			}
		}
		if succ == nil {
			for ; next < len(fn.Blocks); next++ {
				if c := fn.Blocks[next]; free(c) && !cold(c) {
					succ = c
					break
				}
			}
		}
		b = succ
	}
	for _, b := range fn.Blocks {
		if free(b) {
			order = append(order, b)
		}
	}
	rotateLoops(order, analysis.NaturalLoops(fn), cold)
	return order
}

// exitWith meldet den Laufzeitfehler code an der vorgemerkten Stelle über
// _ErrorTrap (ohne Laufzeit: ExitProcess).
func (g *gen) exitWith(code int) {
	g.a.PushI(int32(code))
	g.callTrap()
}

// callTrap ruft _ErrorTrap mit der Fehlernummer auf dem Stack; es kehrt nie
// zurück.
func (g *gen) callTrap() {
	if g.m.ErrorTrap != nil {
		g.a.Call(g.funcs[g.m.ErrorTrap])
	} else {
		g.a.CallSym(g.importSym("kernel32.dll", "ExitProcess"))
	}
	g.a.Ud2()
}

// setPos merkt die Stelle Nummer id (Module.Positions) vor.
func (g *gen) setPos(id int) {
	if g.opts.NoLines || id == 0 {
		return
	}
	g.a.StoreI(Abs(int32(g.m.RtPos.Offset)), int32(id))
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
			r := g.toReg(v, maskAll)
			a.AluRI(AND, r, 0xFFFF)
			a.PushR(r)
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

// returnValue lädt das Ergebnis nach eax, edx:eax oder ST0.
func (g *gen) returnValue(r *ir.Var) {
	a := &g.a
	v := g.getVar(r)
	switch r.VT {
	case ir.I64:
		switch v.loc {
		case lConst:
			a.MovRI(EAX, int32(v.c))
			a.MovRI(EDX, int32(v.c>>32))
		case lMem:
			a.Load(EAX, v.m)
			a.Load(EDX, v.m.Off(4))
		default:
			a.PushR(v.hi)
			a.PushR(v.r)
			a.PopR(EAX)
			a.PopR(EDX)
		}
		g.release(v)
	case ir.F64:
		g.toST0(v)
	default:
		g.fix(v, EAX)
		g.release(v)
	}
}

// toST0 lädt einen Gleitkommawert auf den x87-Stack und verbraucht ihn.
func (g *gen) toST0(v *val) {
	a := &g.a
	if v.loc == lMem {
		switch v.mt {
		case ir.MemF64:
			a.X87M(FLD64, v.m)
		case ir.MemF32:
			a.X87M(FLD32, v.m)
		case ir.MemComp:
			a.X87M(FILD64, v.m)
		}
		g.release(v)
		return
	}
	x := g.readX(v)
	a.AluRI(SUB, ESP, 8)
	a.SseRM(MOVSDst, uint8(x), At(ESP, 0))
	a.X87M(FLD64, At(ESP, 0))
	a.AluRI(ADD, ESP, 8)
	g.release(v)
}

// ---------------------------------------------------------------------------
// Variablen

// varRef liefert den Speicheroperanden einer Variable (bei var-Parametern
// das Ziel ihrer Adresse) und den Wert, der dafür ein Register belegt (oder
// nil); der Aufrufer gibt ihn nach dem Zugriff frei.
func (g *gen) varRef(v *ir.Var) (Mem, *val) {
	if g.layouts[v.Owner] != nil && g.layouts[v.Owner].reg[v] != 0 || v.Storage == ir.Global && g.fr.reg[v] != 0 {
		panic("x86: Registervariable " + v.Name + " im Speicher")
	}
	if v.Storage == ir.Global {
		return Abs(int32(v.Offset)), nil
	}
	off := g.layouts[v.Owner].off[v]
	var base *val
	b := EBP
	if v.Owner != g.fn {
		base = g.frameBaseVal(v.Owner)
		b = base.r
	}
	if v.Storage == ir.Indirect {
		if base == nil {
			base = g.regVal(g.alloc(maskAll))
		}
		g.a.Load(base.r, At(b, off))
		return At(base.r, 0), base
	}
	return At(b, off), base
}

// frameBaseVal lädt die Frame-Adresse einer umschließenden Funktion in ein
// Register.
func (g *gen) frameBaseVal(target *ir.Func) *val {
	v := g.regVal(g.alloc(maskAll))
	g.frameBase(target, v.r)
	return v
}

// frameBase lädt die Frame-Adresse (ebp) der Funktion target über die Kette
// der Static Links nach r.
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

// getVar liest eine skalare Variable.
func (g *gen) getVar(v *ir.Var) *val {
	if r := g.fr.reg[v]; r != 0 {
		return g.rvarVal(r)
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
			panic("x86: weitergereichtes Ergebnis " + v.Name + " fehlt")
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
	a := &g.a
	base.src = nil // das Register bekommt den geladenen Wert
	switch vt {
	case ir.I32:
		if base.loc == lRVar {
			r := g.regVal(g.alloc(maskAll))
			g.loadMem(r.r, mt, m)
			return r
		}
		g.loadMem(base.r, mt, m)
		return base
	case ir.I64:
		if base.loc == lRVar {
			pin(base)
			v := g.newVal(ir.I64)
			v.loc, v.r = lReg, g.alloc(maskAll)
			g.own(v.r, v)
			v.hi = g.alloc(maskAll)
			g.own(v.hi, v)
			unpin(base)
			a.Load(v.r, m)
			a.Load(v.hi, m.Off(4))
			return v
		}
		pin(base)
		lo := g.alloc(maskAll)
		unpin(base)
		a.Load(lo, m)
		a.Load(base.r, m.Off(4))
		v := g.newVal(ir.I64)
		v.loc, v.r, v.hi = lReg, lo, base.r
		g.regs[base.r] = nil
		g.own(lo, v)
		g.own(v.hi, v)
		return v
	default:
		v := g.memVal(vt, m, mt)
		pin(base)
		g.toX(v)
		unpin(base)
		g.release(base)
		return v
	}
}

// storeVar weist der Variable den Wert v zu und verbraucht ihn.
func (g *gen) storeVar(dst *ir.Var, v *val) {
	if r := g.fr.reg[dst]; r != 0 {
		g.moveTo(r, v)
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
			a.Store8(m, g.readReg(v, maskByte))
		}
	case ir.MemI16, ir.MemU16:
		if v.loc == lConst {
			a.StoreI16(m, int16(v.c))
		} else {
			a.Store16(m, g.readReg(v, maskAll))
		}
	case ir.MemI32:
		if v.loc == lConst {
			a.StoreI(m, int32(v.c))
		} else {
			a.Store(m, g.readReg(v, maskAll))
		}
	case ir.MemI64:
		g.store64(m, v)
	case ir.MemF64:
		a.SseRM(MOVSDst, uint8(g.readX(v)), m)
	case ir.MemF32:
		x := g.toX(v)
		if v.vt == ir.F64 {
			a.SseRR(CVTSD2SS, uint8(x), uint8(x))
		}
		a.SseRM(MOVSSst, uint8(x), m)
	case ir.MemComp:
		if v.vt == ir.I64 { // Comp-Ergebnis eines Imports
			g.store64(m, v)
			return
		}
		// wie FToL: gerundet, außerhalb $8000000000000000 (fistp)
		g.toST0(v)
		a.X87M(FISTP64, m)
		return
	}
	g.release(v)
}

func (g *gen) store64(m Mem, v *val) {
	a := &g.a
	if v.loc == lConst {
		a.StoreI(m, int32(v.c))
		a.StoreI(m.Off(4), int32(v.c>>32))
	} else {
		g.toReg64(v, maskAll)
		a.Store(m, v.r)
		a.Store(m.Off(4), v.hi)
	}
	g.release(v)
}

// ---------------------------------------------------------------------------
// Zusammensetzen

// names legt die Namen- und Stellentabelle für Laufzeitfehlermeldungen in
// .rdata an. Kopf (je 4 Byte): Anzahl der Dateien, Anzahl der Routinen,
// Anzahl der Stellen, Zeiger auf die Stellen, Zeiger auf die Tabelle der
// Code-Adressen, deren Anzahl Einträge, Anfang und Länge von .text; dann je
// ein Zeiger auf den Namen als ShortString (Dateien ohne Verzeichnis,
// Routinen mit ihrem Anzeigenamen in der Reihenfolge von funcID). Die
// Stellen (Module.Positions, Etappe 33) sind je drei LongInt: Datei-Index,
// funcID und Zeile. Die Tabelle der Code-Adressen (Etappe 34) hat je
// Eintrag den Versatz in .text, ab dem er gilt, und die Stelle (pcMark),
// aufsteigend nach Versatz. Die Adresse des Kopfs kommt in die Variable
// _RtNames.
func (g *gen) names(data, text, rdata *obj.Section) {
	var names []string
	for _, f := range g.m.Files {
		names = append(names, path.Base(f))
	}
	for _, fn := range g.m.Funcs {
		names = append(names, fn.Display)
	}
	pcs := g.pcTable()
	for len(rdata.Data)%4 != 0 {
		rdata.Data = append(rdata.Data, 0)
	}
	u32 := func(v uint32) { rdata.Data = binary.LittleEndian.AppendUint32(rdata.Data, v) }
	ptr := func(at int64, target obj.Ref) {
		rdata.Relocs = append(rdata.Relocs, obj.Reloc{Off: at, Kind: obj.Abs32, Target: target})
	}
	table := int64(len(rdata.Data))
	u32(uint32(len(g.m.Files)))
	u32(uint32(len(g.m.Funcs)))
	u32(uint32(len(g.m.Positions)))
	posPtr := int64(len(rdata.Data))
	u32(0)
	pcPtr := int64(len(rdata.Data))
	u32(0)
	u32(uint32(len(pcs) / 2))
	ptr(int64(len(rdata.Data)), obj.Ref{Sec: text})
	u32(0)
	u32(uint32(len(text.Data)))
	ptrs := int64(len(rdata.Data))
	rdata.Data = append(rdata.Data, make([]byte, 4*len(names))...)
	for i, n := range names {
		if len(n) > 255 {
			n = n[:255]
		}
		at := ptrs + 4*int64(i)
		binary.LittleEndian.PutUint32(rdata.Data[at:], uint32(len(rdata.Data)))
		ptr(at, obj.Ref{Sec: rdata})
		rdata.Data = append(append(rdata.Data, byte(len(n))), n...)
	}
	for len(rdata.Data)%4 != 0 {
		rdata.Data = append(rdata.Data, 0)
	}
	binary.LittleEndian.PutUint32(rdata.Data[posPtr:], uint32(len(rdata.Data)))
	ptr(posPtr, obj.Ref{Sec: rdata})
	for _, p := range g.m.Positions {
		u32(uint32(p.Pos.File))
		u32(uint32(g.funcID[p.Func]))
		u32(uint32(p.Pos.Line))
	}
	binary.LittleEndian.PutUint32(rdata.Data[pcPtr:], uint32(len(rdata.Data)))
	ptr(pcPtr, obj.Ref{Sec: rdata})
	for _, v := range pcs {
		u32(uint32(v))
	}
	off := g.m.RtNames.Offset - g.m.DataBase
	binary.LittleEndian.PutUint32(data.Data[off:], uint32(table))
	data.Relocs = append(data.Relocs, obj.Reloc{Off: off, Kind: obj.Abs32, Target: obj.Ref{Sec: rdata}})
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
			out = out[:n-2] // spätere Markierung an derselben Stelle gilt
			n -= 2
		}
		if n > 0 && out[n-1] == id {
			continue
		}
		if n > 0 && out[n-2] > at {
			panic("x86: Tabelle der Code-Adressen nicht aufsteigend")
		}
		out = append(out, at, id)
	}
	return out
}

// link legt die Abschnitte an und übersetzt die Relocations des Codes.
func (g *gen) link() *obj.File {
	m := g.m
	f := g.file
	data := &obj.Section{Name: ".data", Data: append([]byte{}, m.Data...), Write: true}
	data.BSS = int64(g.stackLimit) + 4 - m.DataBase - int64(len(m.Data))
	text := &obj.Section{Name: ".text", Data: g.a.B, Exec: true}
	rdata := &obj.Section{Name: ".rdata", Data: g.pool}
	if !g.opts.NoLines {
		g.names(data, text, rdata)
	}
	for _, r := range g.dataRefs {
		binary.LittleEndian.PutUint32(data.Data[r.off:], uint32(g.a.Offset(r.l)))
		data.Relocs = append(data.Relocs, obj.Reloc{Off: r.off, Kind: obj.Abs32, Target: obj.Ref{Sec: text}})
	}
	for _, r := range g.a.Relocs {
		var target obj.Ref
		switch r.Sym {
		case TextSym:
			target = obj.Ref{Sec: text}
		case rdataSym:
			target = obj.Ref{Sec: rdata}
		default:
			im, ok := g.imports[r.Sym]
			if !ok {
				panic("x86: unbekanntes Symbol " + r.Sym)
			}
			target = obj.Ref{Import: im}
		}
		kind := obj.Abs32
		if r.Kind == Rel32 {
			kind = obj.Rel32
		}
		text.Relocs = append(text.Relocs, obj.Reloc{Off: int64(r.Off), Kind: kind, Target: target})
	}
	f.Sections = []*obj.Section{data, text}
	if len(rdata.Data) > 0 {
		f.Sections = append(f.Sections, rdata)
	}
	f.Entry = obj.Ref{Sec: text, Off: int64(g.a.Offset(g.funcs[m.Main]))}
	return f
}
