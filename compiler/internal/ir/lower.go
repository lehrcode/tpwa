package ir

import (
	"encoding/binary"
	"math"
	"strings"
	"unicode/utf16"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/check"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Options steuert das Lowering.
type Options struct {
	StackSize int64
	// HeapMax ist heapmax aus {$M} in Byte, falls HasHeapMax, HeapMin
	// heapmin (sonst 0); die IR trägt sie in die Variablen _HeapMax und
	// _HeapMin der Laufzeit ein (Etappe 32).
	HeapMin    uint64
	HeapMax    uint64
	HasHeapMax bool
	// DataBase ist die Adresse des Datensegments; 0 heißt DefaultDataBase.
	DataBase int64
	// NoLines lässt die Vormerkung der Quelltextstellen weg (-nolines).
	NoLines bool
	// NoOptimize: keine Optimierungen im Lowering (Etappe 33, -noopt).
	NoOptimize bool
	// RangeChecks: Bereichsprüfung wie {$R+} (Etappe 41, -rangechecks) im
	// Programm und seinen Units, nicht in der Laufzeit.
	RangeChecks bool
	// Windows: Ziel win32 oder win64 (Etappen 25, 36). Importe kommen aus
	// DLLs (ohne Endung wird .dll angehängt, wasi_snapshot_preview1 ist
	// Error 902), und Aufrufe von Routinen mit stdcall/cdecl übergeben
	// Single und Comp im Format der Grenze (4 Byte Single, Comp als Int64).
	Windows bool
	// Linux: Ziel linux64 (Etappe 55). Wie Windows meldet die Laufzeit
	// Laufzeitfehler selbst (_ErrorTrap); _Syscall gibt es nur hier.
	Linux bool
	// Layout ist das Ziel-Layout (Zeigergröße, Integer, Cardinal …); nil übernimmt
	// info.Layout (oder types.Layout32).
	Layout *types.Layout
}

// Laufzeitfehler (TP-Nummern).
const (
	ErrDivByZero    = 200
	ErrStackOver    = 202
	ErrInvalidPtr   = 204
	ErrNilPointer   = 216 // TPWA prüft jede Dereferenzierung (PLAN.md)
	ErrInvalidFloat = 207
	ErrObjNotInit   = 210 // virtueller Aufruf ohne Konstruktor (Etappe 22)
)

type bailout struct{ err error }

// Lower übersetzt ein geprüftes Programm samt System-Unit in die IR.
// Sprachmittel, die die Codegenerierung noch nicht beherrscht, ergeben
// Error 902 mit Angabe der Etappe.
func Lower(prog *ast.Program, system *ast.Unit, info *check.Info, opts Options) (m *Module, err error) {
	layout := opts.Layout
	if layout == nil && info != nil {
		layout = info.Layout
	}
	if layout == nil {
		layout = types.Layout32
	}
	addrMem := MemI32
	if layout.PtrSize == 8 {
		addrMem = MemI64
	}
	l := &lowerer{
		info: info,
		opts: opts,
		m: &Module{
			Layout:    layout,
			PtrSize:   layout.PtrSize,
			AddrVT:    addrVT(layout.PtrSize == 8),
			AddrMem:   addrMem,
			StackSize: opts.StackSize,
			Sigs:      map[string]*FuncSig{},
			DataBase:  opts.DataBase,
		},
		funcs:   map[*types.Proc]*Func{},
		vars:    map[*types.Var]*Var{},
		strs:    map[string]int64{},
		sets:    map[[4]uint64]int64{},
		files:   map[string]int{},
		copyIns: map[*Func][]copyIn{},
		highs:   map[*types.Var]*Var{},
		hosts:   map[string]*Host{},
		externs: map[*types.Proc]*Host{},
		table:   map[*types.Proc]int32{},
		pending: map[*Func]bodyJob{},
		pchars:  map[string]int64{},
		pwides:  map[string]int64{},
		done:    map[*Func]bool{},
		queued:  map[*Func]bool{},
		vmts:    map[*types.Object]int64{},
		vmtDone: map[*types.Object]bool{},
		ctorVMT: map[*Func]*Var{},
	}
	if l.m.DataBase == 0 {
		l.m.DataBase = DefaultDataBase
	}
	defer func() {
		if r := recover(); r != nil {
			b, ok := r.(bailout)
			if !ok {
				panic(r)
			}
			m, err = nil, b.err
		}
	}()
	// PChar-Literale zuerst, damit ihr schreibgeschützter Bereich
	// [DataBase, RoEnd) feststeht, bevor Rümpfe übersetzt werden (Etappe 19)
	for _, lit := range info.PCharOrder {
		l.pchars[lit] = l.alloc(int64(len(lit))+1, 1, []byte(lit+"\x00"))
	}
	// PWideChar-Literale als UTF-16 mit #0, ebenfalls schreibgeschützt (Etappe 27)
	for _, lit := range info.PWideOrder {
		units := append(utf16.Encode([]rune(lit)), 0)
		b := make([]byte, 2*len(units))
		for i, u := range units {
			binary.LittleEndian.PutUint16(b[2*i:], u)
		}
		l.pwides[lit] = l.alloc(int64(len(b)), 2, b)
	}
	// VMTs ebenfalls schreibgeschützt (Etappe 22): Größe, negierte Größe,
	// je virtueller Methode ein Tabellenindex (bzw. Code-Adresse). Die
	// Indizes trägt vmtAddr erst ein, wenn ein Konstruktor die VMT benutzt;
	// bis dahin bleiben die Methoden unerreichbar (Etappe 18).
	ps := l.m.PtrSize
	for _, o := range info.Objects {
		if o.HasVMT() {
			head := make([]byte, 2*ps)
			l.putAddr(head, o.Size())
			l.putAddr(head[ps:], -o.Size())
			l.vmts[o] = l.alloc(2*ps+ps*int64(len(o.Virtuals)), ps, head)
		}
	}
	l.roEnd = l.m.DataBase + int64(len(l.m.Data))
	name := "main"
	if prog.Name != nil {
		name = prog.Name.Text
	}
	main := &Func{Name: "main", Display: name, Pos: l.pos(prog.Pos())}
	l.m.Main = main
	l.m.Funcs = append(l.m.Funcs, main)
	// Units in der Reihenfolge ihrer Initialisierung, System zuerst
	units := info.Units
	if system != nil {
		units = append([]*check.UnitInfo{{Name: "System", AST: system, Intf: info.SystemIntf, Impl: info.SystemImpl, RTL: true}}, units...)
	}
	var bodies []*ast.ProcDecl
	var inits []*Func
	for i, u := range units {
		l.rtlMode = u.RTL
		l.systemMode = system != nil && i == 0
		l.declare(u.Intf, nil, u.Name)
		l.declare(u.Impl, nil, u.Name)
		bodies = append(bodies, procDecls(u.AST.Impl)...)
		if u.AST.Init != nil {
			f := &Func{Name: u.Name + ".init", Display: u.Name, Pos: l.pos(u.AST.Init.Pos()), RTL: u.RTL}
			l.m.Funcs = append(l.m.Funcs, f)
			l.pending[f] = bodyJob{f: f, stmts: u.AST.Init.Stmts}
			inits = append(inits, f)
		}
	}
	l.rtlMode, l.systemMode = false, false
	l.declare(info.Root, nil, "")
	bodies = append(bodies, procDecls(prog.Block.Decls)...)
	l.pending[main] = bodyJob{f: main, stmts: prog.Block.Body.Stmts}
	for _, d := range bodies {
		p := info.Procs[d]
		l.pending[l.funcs[p]] = bodyJob{f: l.funcs[p], p: p, stmts: d.Block.Body.Stmts}
	}

	if system != nil {
		l.m.ErrorExit = l.rtl("_ErrorExit")
		if l.opts.Windows || l.opts.Linux {
			// Laufzeitfehler unter Windows (Etappe 26, 36) und Linux (Etappe 55)
			l.m.ErrorTrap = l.rtl("_ErrorTrap")
			l.m.RtPos = l.rtlVar("_RtPos")
			l.m.RtNames = l.rtlVar("_RtNames")
		}
		if l.opts.Linux {
			l.m.StartSP = l.rtlVar("_StartSP")
			l.m.StackGuard = l.rtlVar("_StackGuard")
		}
	}
	// Hauptprogramm: erst die Initialisierungen, am Ende _Halt(0) (im exit-Block)
	l.mainInits = inits
	// Rümpfe erst übersetzen, wenn sie erreicht werden (docs/etappen.md, Etappe 18):
	// Wurzeln sind das Hauptprogramm, die Laufzeitroutinen des Codegenerators
	// und jede Routine der Funktionstabelle (auch aus typisierten
	// Konstanten in der Deklarationsphase).
	l.enqueue(main)
	l.enqueue(l.m.ErrorExit)
	if l.m.ErrorTrap != nil {
		l.enqueue(l.m.ErrorTrap)
	}
	for _, p := range l.tableProcs {
		l.enqueue(l.funcs[p])
	}
	l.drain()
	// Funktionstabelle in der Reihenfolge der ersten Verwendung
	for _, p := range l.tableProcs {
		l.m.Table = append(l.m.Table, l.tableFunc(p))
	}
	// heapmin und heapmax aus {$M} in die initialisierten Variablen
	// _HeapMin und _HeapMax der Laufzeit
	if system != nil && l.opts.HasHeapMax {
		l.putCardinal(l.rtlVar("_HeapMax"), l.opts.HeapMax)
		if l.opts.HeapMin > 0 {
			l.putCardinal(l.rtlVar("_HeapMin"), l.opts.HeapMin)
		}
		if hv := l.rtlVarOpt("_HasHeapMax"); hv != nil {
			l.m.Data[hv.Offset-l.m.DataBase] = 1
		}
	}
	// Erst jetzt steht das Datensegment fest: BSS-Adressen nachtragen.
	l.m.BSSBase = types.AlignTo(l.m.DataBase+int64(len(l.m.Data)), 16)
	for _, v := range l.bss {
		v.Offset += l.m.BSSBase
	}
	if rp := l.m.RtPos; rp != nil {
		// _RtPos (win32) bekommt eine eigene Cache-Zeile am Ende des BSS:
		// Speicherbefehle auf die erste Seite der Daten neben dem Programm
		// waren messbar langsam (Etappe 33/34); der alte Platz bleibt frei.
		end := l.m.BSSBase + l.m.BSSSize
		rp.Offset = types.AlignTo(end, 64)
		l.m.BSSSize = rp.Offset + 64 - l.m.BSSBase
	}
	for _, r := range l.addrRefs {
		l.putAddr(l.m.Data[r.slot-l.m.DataBase:], l.vars[r.val.Var].Offset+r.val.Int)
	}
	return l.m, nil
}

type lowerer struct {
	bss     []*Var // globale Variablen im BSS, Offset zunächst relativ zu BSSBase
	info    *check.Info
	opts    Options
	m       *Module
	funcs   map[*types.Proc]*Func
	vars    map[*types.Var]*Var
	strs    map[string]int64
	sets    map[[4]uint64]int64
	files   map[string]int
	copyIns map[*Func][]copyIn
	highs   map[*types.Var]*Var   // High offener Array-Parameter (Etappe 46)
	hosts   map[string]*Host      // Importe nach Modul + "\x00" + Name
	externs map[*types.Proc]*Host // external-Routinen
	rtlMode bool                  // es werden Routinen einer Laufzeit-Unit angelegt
	// systemMode: es werden Routinen der System-Unit angelegt (Etappe 33)
	systemMode bool
	// table: Index der Routinen in der Funktionstabelle (ab 1);
	// tableProcs in Reihenfolge der Indizes.
	table      map[*types.Proc]int32
	tableProcs []*types.Proc
	// mainInits sind die Initialisierungen der Units, die das Hauptprogramm
	// zu Beginn aufruft.
	mainInits []*Func
	// pending sind die noch nicht übersetzten Rümpfe; queue/done/queued
	// steuern die Arbeitsliste von drain (Etappe 18: nur erreichbare Rümpfe
	// werden übersetzt, damit tote Routinen nicht ins Modul gelangen).
	// pchars sind die Adressen der PChar-Literale; roEnd ist das Ende ihres
	// schreibgeschützten Bereichs ab DataBase (Etappe 19).
	pchars  map[string]int64
	pwides  map[string]int64 // PWideChar-Literale (Etappe 27)
	roEnd   int64
	pending map[*Func]bodyJob
	queue   []*Func
	done    map[*Func]bool
	queued  map[*Func]bool
	// vmts sind die Adressen der VMTs, vmtDone die schon gefüllten
	// (Etappe 22); ctorVMT ist der versteckte VMT-Parameter der Konstruktoren.
	vmts    map[*types.Object]int64
	vmtDone map[*types.Object]bool
	// encRefs sind die Stellen prozeduraler Werte im Wert, den allocValue
	// gerade ablegt.
	encRefs []int64
	// encAddrs sind ebenso die Adressen globaler Variablen im Wert (Slot
	// zunächst relativ zu ihm), addrRefs alle im Datensegment: Sie stehen erst
	// fest, wenn das BSS angelegt ist (Etappe 54).
	encAddrs, addrRefs []addrRef
	ctorVMT            map[*Func]*Var
}

// addrRef ist ein Zeiger im Datensegment an Adresse slot auf val (VAddr).
type addrRef struct {
	slot int64
	val  *types.Value
}

// vmtAddr liefert die Adresse der VMT von o und trägt beim ersten Mal die
// Tabellenindizes der virtuellen Methoden ein; sie werden damit erreichbar.
func (l *lowerer) vmtAddr(o *types.Object) int64 {
	a := l.vmts[o]
	if !l.vmtDone[o] {
		l.vmtDone[o] = true
		ps := l.m.PtrSize
		for i, m := range o.Virtuals {
			slot := a + 2*ps + ps*int64(i)
			l.putAddr(l.m.Data[slot-l.m.DataBase:], int64(l.tableIndex(m.Proc)))
			l.m.CodeRefs = append(l.m.CodeRefs, slot)
		}
	}
	return a
}

// ---------------------------------------------------------------------------
// Zielabhängige Adress-Hilfsfunktionen (32 Bit / 64 Bit)

func (l *lowerer) wide() bool { return l.m.PtrSize == 8 }

func (l *lowerer) addrConst(v int64) Expr {
	if l.wide() {
		return Int64Const{V: v}
	}
	return IntConst{V: int32(v)}
}

func (l *lowerer) addrOf(v *Var) Addr { return Addr{Var: v, Wide: l.wide()} }

func (l *lowerer) frameBase(f *Func) FrameBase { return FrameBase{F: f, Wide: l.wide()} }

func (l *lowerer) funcRef(p *types.Proc) FuncRef {
	return FuncRef{Index: l.tableIndex(p), Wide: l.wide()}
}

func (l *lowerer) putAddr(b []byte, v int64) {
	if l.wide() {
		binary.LittleEndian.PutUint64(b, uint64(v))
		return
	}
	binary.LittleEndian.PutUint32(b, uint32(v))
}

func (l *lowerer) addrBin(op32 Op, x, y Expr) Expr {
	if l.wide() {
		return Bin{Op: Long(op32), X: x, Y: y}
	}
	return Bin{Op: op32, X: x, Y: y}
}

func (l *lowerer) addrAdd(a, off Expr) Expr { return l.addrBin(AddI, a, off) }

func (l *lowerer) addrSub(a, b Expr) Expr { return l.addrBin(SubI, a, b) }

func (l *lowerer) addrMulConst(a Expr, k int64) Expr {
	return l.addrBin(MulI, a, l.addrConst(k))
}

func (l *lowerer) addrAddConst(a Expr, off int64) Expr {
	if off == 0 {
		return a
	}
	if l.wide() {
		if c, ok := a.(Int64Const); ok {
			return Int64Const{V: c.V + off}
		}
		return Bin{Op: AddL, X: a, Y: Int64Const{V: off}}
	}
	if c, ok := a.(IntConst); ok {
		return IntConst{V: c.V + int32(off)}
	}
	return Bin{Op: AddI, X: a, Y: IntConst{V: int32(off)}}
}

func (l *lowerer) addrEqz(x Expr) Expr {
	if l.wide() {
		return Un{Op: EqzL, X: x}
	}
	return Un{Op: EqzI, X: x}
}

func (l *lowerer) addrNeZero(x Expr) Expr {
	if l.wide() {
		return Bin{Op: NeL, X: x, Y: Int64Const{V: 0}}
	}
	return Bin{Op: NeI, X: x, Y: IntConst{V: 0}}
}

func (l *lowerer) addrLtU(x, y Expr) Expr {
	if l.wide() {
		return Bin{Op: LtUL, X: x, Y: y}
	}
	return Bin{Op: LtU, X: x, Y: y}
}

func (l *lowerer) addrGeU(x, y Expr) Expr {
	if l.wide() {
		return Bin{Op: GeUL, X: x, Y: y}
	}
	return Bin{Op: GeU, X: x, Y: y}
}

// addrOffset wandelt einen 32-Bit-Offset (z. B. Mengen-Byte-Index) in die
// Adressbreite des Ziels (vorzeichenlos erweitert bei 64 Bit).
func (l *lowerer) addrOffset(x Expr) Expr {
	if l.wide() && x.VT() == I32 {
		return Un{Op: ExtU64, X: x}
	}
	return x
}

// bodyJob ist ein noch nicht übersetzter Rumpf.
type bodyJob struct {
	f     *Func
	p     *types.Proc
	stmts []ast.Stmt
}

// enqueue reiht den Rumpf von f in die Arbeitsliste ein, falls es einen gibt.
func (l *lowerer) enqueue(f *Func) {
	if f == nil || f.Host != nil || l.done[f] || l.queued[f] {
		return
	}
	if _, ok := l.pending[f]; !ok {
		return // kein Rumpf (z. B. Hüllfunktion mit festem Code)
	}
	l.queued[f] = true
	l.queue = append(l.queue, f)
	// Die umschließende Routine legt den Frame fest, auf den f zugreift; sie
	// fehlt sonst, wenn nur @f in einer Konstante steht (Etappe 49).
	l.enqueue(f.Parent)
}

// drain übersetzt alle in die Arbeitsliste eingetragenen Rümpfe.
func (l *lowerer) drain() {
	for len(l.queue) > 0 {
		f := l.queue[0]
		l.queue = l.queue[1:]
		if l.done[f] {
			continue
		}
		l.done[f] = true
		job := l.pending[f]
		l.body(job.f, job.p, job.stmts)
	}
}

// copyIn ist ein Wertparameter vom Aggregattyp: Der Aufgerufene kopiert ihn
// beim Eintritt von der übergebenen Adresse in seinen Frame.
type copyIn struct {
	dst, src *Var
}

func unsupported(pos source.Pos, what string) {
	panic(bailout{source.Errorf(pos, source.ErrNotSupported, "%s", what)})
}

func (l *lowerer) pos(p source.Pos) Pos {
	i, ok := l.files[p.File]
	if !ok {
		i = len(l.m.Files)
		l.files[p.File] = i
		l.m.Files = append(l.m.Files, p.File)
	}
	return Pos{File: i, Line: p.Line}
}

// procDecls sammelt alle Prozedurdeklarationen mit Rumpf, auch verschachtelte.
func procDecls(ds []ast.Decl) []*ast.ProcDecl {
	var out []*ast.ProcDecl
	for _, d := range ds {
		if pd, ok := d.(*ast.ProcDecl); ok && pd.Block != nil {
			out = append(out, pd)
			out = append(out, procDecls(pd.Block.Decls)...)
		}
	}
	return out
}

// rtl liefert eine Routine der System-Unit.
func (l *lowerer) rtl(name string) *Func {
	for _, s := range []*types.Scope{l.info.SystemImpl, l.info.SystemIntf} {
		if s == nil {
			continue
		}
		if p, ok := s.Syms[strings.ToLower(name)].(*types.Proc); ok {
			return l.funcs[p]
		}
	}
	panic("ir: Laufzeitroutine " + name + " fehlt in rtl/system.pas")
}

// rtlVarOpt liefert eine globale Variable der System-Unit oder nil.
func (l *lowerer) rtlVarOpt(name string) *Var {
	for _, s := range []*types.Scope{l.info.SystemImpl, l.info.SystemIntf} {
		if s == nil {
			continue
		}
		if v, ok := s.Syms[strings.ToLower(name)].(*types.Var); ok && l.vars[v] != nil {
			return l.vars[v]
		}
	}
	return nil
}

// putCardinal schreibt v in die initialisierte Variable vom Typ Cardinal (4 oder
// 8 Byte) im Datensegment.
func (l *lowerer) putCardinal(v *Var, x uint64) {
	b := l.m.Data[v.Offset-l.m.DataBase:]
	if v.Size() == 8 {
		binary.LittleEndian.PutUint64(b, x)
	} else {
		binary.LittleEndian.PutUint32(b, uint32(x))
	}
}

// rtlVar liefert eine globale Variable der System-Unit (Etappe 26).
func (l *lowerer) rtlVar(name string) *Var {
	if v := l.rtlVarOpt(name); v != nil {
		return v
	}
	panic("ir: Variable " + name + " fehlt in rtl/system.pas")
}

// ---------------------------------------------------------------------------
// Typen und Daten

// scalar liefert Wert- und Speicherdarstellung eines skalaren Typs.
func (l *lowerer) scalar(t types.Type) (vt ValType, mem MemType, ok bool) {
	switch t.(type) {
	case *types.Pointer, types.NilType, *types.ProcType:
		return l.m.AddrVT, l.m.AddrMem, true
	}
	switch {
	case types.IsReal(t):
		switch {
		case types.Is(t, types.Single):
			return F64, MemF32, true
		case types.Is(t, types.Comp):
			return F64, MemComp, true
		}
		return F64, MemF64, true
	case types.IsOrdinal(t):
		lo, _ := types.Bounds(t)
		switch t.Size() {
		case 8:
			return I64, MemI64, true
		case 1:
			if lo < 0 {
				return I32, MemI8, true
			}
			return I32, MemU8, true
		case 2:
			if lo < 0 {
				return I32, MemI16, true
			}
			return I32, MemU16, true
		}
		return I32, MemI32, true
	}
	return 0, 0, false
}

// checkSupported meldet Typen, die erst in späteren Etappen übersetzt werden.
func checkSupported(t types.Type, pos source.Pos) {
	switch t := t.(type) {
	case *types.Array:
		checkSupported(t.Elem, pos)
	case *types.OpenArray:
		checkSupported(t.Elem, pos)
	case *types.Record:
		for _, f := range t.Fields {
			checkSupported(f.Type, pos)
		}
	}
}

func (l *lowerer) newVar(name string, t types.Type) *Var {
	v := &Var{Name: name, Type: t, Param: -1}
	if t != nil {
		v.VT, v.Mem, v.Scalar = l.scalar(t)
	}
	return v
}

// pascalVar legt die Variable zu v an, mit dem Platz für Überlagerungen.
func (l *lowerer) pascalVar(v *types.Var) *Var {
	iv := l.newVar(v.Text(), v.Type)
	iv.MinSize, iv.MinAlign = v.OverlaySize, v.OverlayAlign
	return iv
}

// addrVar ist ein Hilfswert, der eine Adresse hält.
func (l *lowerer) addrVar(name string) *Var {
	return &Var{Name: name, Type: l.m.Layout.Cardinal, Scalar: true, VT: l.m.AddrVT, Mem: l.m.AddrMem, Param: -1}
}

// allocBSS reserviert Platz für eine nicht initialisierte globale Variable
// und liefert den Offset relativ zum Beginn des BSS (Lower trägt die Basis
// am Ende nach).
func (l *lowerer) allocBSS(size, align int64) int64 {
	off := types.AlignTo(l.m.BSSSize, max(align, 1))
	l.m.BSSSize = off + size
	return off
}

// alloc reserviert Platz im Datensegment und liefert die absolute Adresse.
func (l *lowerer) alloc(size, align int64, init []byte) int64 {
	off := types.AlignTo(int64(len(l.m.Data)), max(align, 1))
	if need := off + size; need > int64(len(l.m.Data)) {
		l.m.Data = append(l.m.Data, make([]byte, need-int64(len(l.m.Data)))...)
	}
	copy(l.m.Data[off:], init)
	return l.m.DataBase + off
}

// stringAddr legt eine Stringkonstante als ShortString (Längenbyte + Bytes)
// im Datensegment ab.
func (l *lowerer) stringAddr(s string) int64 {
	if a, ok := l.strs[s]; ok {
		return a
	}
	a := l.alloc(int64(len(s))+1, 1, append([]byte{byte(len(s))}, s...))
	l.strs[s] = a
	return a
}

// setAddr legt eine konstante Menge im Datensegment ab.
func (l *lowerer) setConstAddr(v [4]uint64) int64 {
	if a, ok := l.sets[v]; ok {
		return a
	}
	b := make([]byte, 32)
	for i, w := range v {
		binary.LittleEndian.PutUint64(b[i*8:], w)
	}
	a := l.alloc(32, 4, b)
	l.sets[v] = a
	return a
}

// tableIndex liefert den Index einer Routine in der Funktionstabelle und
// trägt sie bei der ersten Verwendung ein. Weil der Index hier schon
// feststeht, kann er direkt in Code (FuncRef) und Datensegment
// (Module.CodeRefs) stehen.
func (l *lowerer) tableIndex(p *types.Proc) int32 {
	if i, ok := l.table[p]; ok {
		return i
	}
	l.tableProcs = append(l.tableProcs, p)
	i := int32(len(l.tableProcs))
	l.table[p] = i
	l.enqueue(l.funcs[p]) // Tabelleneintrag: der Rumpf ist eine Wurzel (Etappe 18)
	return i
}

// funcSig liefert die WASM-Signatur eines prozeduralen Typs, nach denselben
// Regeln wie newFunc für Routinen der obersten Ebene.
func (l *lowerer) funcSig(sig *types.Signature) *FuncSig {
	var params, results []ValType
	if l.opts.Windows && sig.Conv != types.ConvDefault {
		// Grenze zu fremdem Code (Etappe 25): wie bei external
		for _, p := range sig.Params {
			params = append(params, l.boundaryVT(p.Type, p.Mode))
		}
		if sig.Result != nil {
			results = []ValType{l.boundaryVT(sig.Result, types.ByValue)}
		}
		key := SigKey(params, results) + map[types.CallConv]string{types.ConvStdcall: "s", types.ConvCdecl: "c"}[sig.Conv]
		fs, ok := l.m.Sigs[key]
		if !ok {
			fs = &FuncSig{Params: params, Results: results, Cdecl: sig.Conv == types.ConvCdecl}
			l.m.Sigs[key] = fs
		}
		return fs
	}
	if sig.Result != nil {
		if vt, _, ok := l.scalar(sig.Result); ok {
			results = []ValType{vt}
		} else {
			params = append(params, l.m.AddrVT) // Adresse des Ergebnisses
		}
	}
	for _, p := range sig.Params {
		if p.HasHigh() { // Adresse und High
			high, _, _ := l.scalar(l.m.Layout.Integer)
			params = append(params, l.m.AddrVT, high)
			continue
		}
		vt, _, ok := l.scalar(p.Type)
		if p.Mode == types.ByVar || p.Type == nil || !ok {
			vt = l.m.AddrVT
		}
		params = append(params, vt)
	}
	if l.opts.Linux && sig.Conv == types.ConvCdecl {
		// System V wie der Einsprung der cdecl-Routinen (Etappe 56)
		key := SigKey(params, results) + "c"
		fs, ok := l.m.Sigs[key]
		if !ok {
			fs = &FuncSig{Params: params, Results: results, Cdecl: true}
			l.m.Sigs[key] = fs
		}
		return fs
	}
	return l.sig(params, results)
}

// sig liefert das gemeinsame FuncSig-Objekt zu einer WASM-Signatur.
func (l *lowerer) sig(params, results []ValType) *FuncSig {
	key := SigKey(params, results)
	fs, ok := l.m.Sigs[key]
	if !ok {
		fs = &FuncSig{Params: params, Results: results}
		l.m.Sigs[key] = fs
	}
	return fs
}

// allocValue legt einen Konstantenwert des Typs t im Datensegment ab und
// liefert seine Adresse. Prozedurale Werte darin stehen als Tabellenindex
// in den Daten und in Module.CodeRefs (Etappe 24).
func (l *lowerer) allocValue(t types.Type, v *types.Value) int64 {
	return l.allocValueIn(t, v, t.Size(), t.Align())
}

// allocValueIn ist allocValue mit einem größeren Platz (Var.Space).
func (l *lowerer) allocValueIn(t types.Type, v *types.Value, size, align int64) int64 {
	l.encRefs, l.encAddrs = l.encRefs[:0], l.encAddrs[:0]
	b := make([]byte, t.Size())
	l.put(b, 0, t, v)
	a := l.alloc(size, align, b)
	for _, off := range l.encRefs {
		l.m.CodeRefs = append(l.m.CodeRefs, a+off)
	}
	for _, r := range l.encAddrs {
		l.addrRefs = append(l.addrRefs, addrRef{slot: a + r.slot, val: r.val})
	}
	return a
}

// put schreibt v im Speicherformat von t nach b; at ist die Lage von b im
// ganzen Wert (für encRefs).
func (l *lowerer) put(b []byte, at int64, t types.Type, v *types.Value) {
	if v == nil {
		return
	}
	if v.Kind == types.VProc {
		l.putAddr(b, int64(l.tableIndex(v.Proc)))
		l.encRefs = append(l.encRefs, at)
		return
	}
	if v.Kind == types.VAddr { // trägt Lower am Ende ein
		l.encAddrs = append(l.encAddrs, addrRef{slot: at, val: v})
		return
	}
	if _, ptr := t.(*types.Pointer); ptr && v.Kind == types.VString {
		if types.IsPWideChar(t) {
			l.putAddr(b, l.pwides[v.Str]) // PWideChar-Literal
			return
		}
		l.putAddr(b, l.pchars[v.Str]) // PChar-Literal
		return
	}
	switch t := t.(type) {
	case *types.Array:
		es := t.Elem.Size()
		if v.Kind == types.VString { // packed array of Char aus einem String
			copy(b, v.Str)
			return
		}
		for i, e := range v.Elems {
			l.put(b[int64(i)*es:], at+int64(i)*es, t.Elem, e)
		}
		return
	case *types.Record:
		for i, e := range v.Elems {
			f := t.Fields[i]
			l.put(b[f.Offset:], at+f.Offset, f.Type, e)
		}
		return
	case *types.Object:
		// Felder wie Records, das VMT-Feld setzt der Compiler (TP 5.5)
		for i, e := range v.Elems {
			f := t.Fields[i]
			l.put(b[f.Offset:], at+f.Offset, f.Type, e)
		}
		if t.HasVMT() {
			l.putAddr(b[t.VMTOffset:], l.vmtAddr(t))
		}
		return
	case *types.String:
		s := v.Str
		if v.Kind == types.VInt {
			s = string([]byte{byte(v.Int)})
		}
		b[0] = byte(len(s))
		copy(b[1:], s)
		return
	case *types.Set:
		for i, w := range v.Set {
			binary.LittleEndian.PutUint64(b[i*8:], w)
		}
		return
	}
	_, mem, _ := l.scalar(t)
	switch mem {
	case MemI8, MemU8:
		b[0] = byte(v.Int)
	case MemI16, MemU16:
		binary.LittleEndian.PutUint16(b, uint16(v.Int))
	case MemI32:
		binary.LittleEndian.PutUint32(b, uint32(v.Int))
	case MemI64:
		binary.LittleEndian.PutUint64(b, uint64(v.Int))
	case MemComp:
		binary.LittleEndian.PutUint64(b, uint64(CompBits(v.AsReal())))
	case MemF32:
		binary.LittleEndian.PutUint32(b, math.Float32bits(float32(v.AsReal())))
	case MemF64:
		binary.LittleEndian.PutUint64(b, math.Float64bits(v.AsReal()))
	}
}

// ---------------------------------------------------------------------------
// Deklarationen

// declare legt globale Variablen und typisierte Konstanten an und erzeugt für
// jede Prozedur eine Func. parent ist die umschließende Funktion.
func (l *lowerer) declare(s *types.Scope, parent *Func, prefix string) {
	for _, sym := range s.Order {
		switch sym := sym.(type) {
		case *types.Var:
			if sym.Absolute != nil {
				continue // liegt auf einer anderen Variable (Etappe 46)
			}
			switch sym.Kind {
			case types.GlobalVar:
				checkSupported(sym.Type, sym.Pos())
				v := l.pascalVar(sym)
				v.Storage = Global
				size, align := v.Space()
				if sym.Val != nil {
					// mit Anfangswert im Datensegment, beschreibbar (Etappe 19)
					v.Offset = l.allocValueIn(sym.Type, sym.Val, size, align)
				} else {
					v.Offset = l.allocBSS(size, align)
					l.bss = append(l.bss, v)
				}
				l.vars[sym] = v
				l.m.Globals = append(l.m.Globals, v)
			case types.TypedConst:
				checkSupported(sym.Type, sym.Pos())
				v := l.pascalVar(sym)
				v.Storage = Global
				size, align := v.Space()
				v.Offset = l.allocValueIn(sym.Type, sym.Val, size, align)
				l.vars[sym] = v
				l.m.Globals = append(l.m.Globals, v)
			}
		case *types.TypeName:
			// Methoden eines hier deklarierten Objekttyps (Etappe 22)
			if o, ok := sym.Type.(*types.Object); ok {
				for _, m := range o.Methods {
					if _, done := l.funcs[m.Proc]; done {
						continue // Alias oder Interface
					}
					name := o.String() + "." + m.Text
					if prefix != "" {
						name = prefix + "." + name
					}
					l.newFunc(m.Proc, parent, name)
					l.funcs[m.Proc].Display = o.String() + "." + m.Text
				}
			}
		case *types.Proc:
			if _, done := l.funcs[sym]; done {
				continue // Interface-Kopf, bereits angelegt
			}
			if sym.External != nil {
				l.externHost(sym)
				continue
			}
			name := sym.Text()
			if prefix != "" {
				name = prefix + "." + name
			}
			l.newFunc(sym, parent, name)
		}
	}
}

// newFunc legt die Func einer Prozedur mit Parametern und Locals an.
func (l *lowerer) newFunc(p *types.Proc, parent *Func, name string) *Func {
	f := &Func{Name: name, Display: p.Text(), Proc: p, Parent: parent, Pos: l.pos(p.Pos()), RTL: l.rtlMode,
		Conv: p.Sig.Conv}
	l.funcs[p] = f
	l.m.Funcs = append(l.m.Funcs, f)
	param := func(v *Var) *Var {
		v.Param = len(f.Params)
		f.Params = append(f.Params, v)
		return f.NewVar(v)
	}
	if parent != nil {
		parent.HasNested = true
		sl := l.addrVar("$link")
		sl.Addressed = true // liegt immer im Frame
		f.StaticLink = param(sl)
	}
	if p.IsFunc {
		checkSupported(p.Sig.Result, p.Pos())
		r := l.pascalVar(p.Result)
		if r.Scalar {
			f.NewVar(r)
		} else {
			r.Storage = Indirect
			param(r)
		}
		f.Result = r
		l.vars[p.Result] = r
	}
	if m := p.Method; m != nil {
		// Methoden (Etappe 22): Self als Adresse, bei Konstruktoren danach
		// die VMT (0: VMT-Feld unverändert) und ein Boolean-Ergebnis
		self := l.newVar("Self", m.Owner)
		self.Storage = Indirect
		l.vars[p.Self] = param(self)
		if m.Kind == types.MConstructor {
			l.ctorVMT[f] = param(l.addrVar("$vmt"))
			f.Result = f.NewVar(l.newVar("Result", types.Boolean))
		}
	}
	for _, prm := range p.Sig.Params {
		if prm.Type != nil {
			checkSupported(prm.Type, p.Pos())
		}
		v := l.pascalVar(prm.Var)
		if prm.HasHigh() {
			// offenes Array (Etappe 46) oder offener String (Etappe 47):
			// Adresse des ersten Elements und High; bei Wertparametern kopiert
			// der Rumpf (openCopies)
			v.Storage = Indirect
			param(v)
			l.highs[prm.Var] = param(l.newVar("$high"+prm.Name, l.m.Layout.Integer))
			l.vars[prm.Var] = v
			continue
		}
		switch {
		case prm.Mode == types.ByVar || prm.Type == nil || (!v.Scalar && prm.Mode == types.ByConst):
			v.Storage = Indirect
			param(v)
		case !v.Scalar:
			// Wertparameter vom Aggregattyp: Adresse kommt herein, Kopie im Frame
			src := param(l.addrVar("$" + prm.Name))
			f.NewVar(v)
			l.copyIns[f] = append(l.copyIns[f], copyIn{dst: v, src: src})
		case v.MinSize > v.Size():
			// Der Platz des Parameters reicht für eine Überlagerung nicht
			// (absolute, Etappe 46): eigene Variable, der Prolog kopiert
			src := param(l.newVar("$"+prm.Name, prm.Type))
			f.NewVar(v)
			l.copyIns[f] = append(l.copyIns[f], copyIn{dst: v, src: src})
		default:
			param(v)
		}
		l.vars[prm.Var] = v
	}
	if p.Scope != nil {
		for _, sym := range p.Scope.Order {
			v, ok := sym.(*types.Var)
			if !ok || v.Kind != types.LocalVar {
				continue
			}
			if v.Absolute != nil {
				// Überlagerung (Etappe 46): Ihr Ziel liegt im Speicher, nie in
				// einem Register oder WASM-Local
				if root := l.vars[v.Absolute]; root.Scalar && root.Storage != Global && root.Storage != Indirect {
					root.Addressed = true
				}
				continue
			}
			checkSupported(v.Type, v.Pos())
			l.vars[v] = f.NewVar(l.pascalVar(v))
		}
		l.declare(p.Scope, f, name)
	}
	return f
}

// ---------------------------------------------------------------------------
// Rümpfe

// fnState ist der Zustand beim Übersetzen eines Rumpfs.
type fnState struct {
	l         *lowerer
	fn        *Func
	proc      *types.Proc
	cur       *Block
	exit      *Block
	breaks    []*Block
	continues []*Block
	withs     map[ast.Expr]*Var // with-Record → Hilfswert mit seiner Adresse
	at        Pos               // aktuelle Quelltextstelle
	io        bool              // {$I+} gilt für die aktuelle Anweisung
	rtl       bool              // Code der System-Unit (ohne Positionspflege)
	labels    map[*types.Label]*Block
	tmp       int
}

// body übersetzt einen Rumpf.
func (l *lowerer) body(f *Func, p *types.Proc, stmts []ast.Stmt) {
	s := &fnState{l: l, fn: f, proc: p, withs: map[ast.Expr]*Var{}, at: f.Pos, rtl: f.RTL, labels: map[*types.Label]*Block{}}
	f.Entry = f.NewBlock()
	s.cur = f.Entry
	s.exit = f.NewBlock()
	if f == l.m.Main && l.info.SystemImpl != nil {
		saved := s.cur
		s.cur = s.exit
		// Programmende wie Halt(0): Exit-Prozeduren, Ausgabe leeren, beenden.
		// TP-ANNAHME: Wie in TP endet das Programm mit Halt(0); ein im
		// Hauptprogramm gesetzter ExitCode zählt also nicht, nur einer aus
		// einer Exit-Prozedur.
		s.callRtl("_Halt", nil, IntConst{V: 0})
		s.cur = saved
	}
	s.exit.Term = Return{}
	if f == l.m.Main {
		for _, init := range l.mainInits {
			s.emit(Call{Fn: init, Pos: f.Pos})
		}
	}
	s.openCopies(p)
	for _, ci := range l.copyIns[f] {
		if ci.dst.Scalar {
			s.emit(Set{Var: ci.dst, Val: Get{Var: ci.src}})
		} else if st, ok := ci.dst.Type.(*types.String); ok {
			s.callRtl("_StrAssign", nil, l.addrOf(ci.dst), Get{Var: ci.src}, IntConst{V: int32(st.Max)})
		} else if obj := vmtObject(ci.dst.Type); obj != nil {
			s.newInstance(obj, l.addrOf(ci.dst), Get{Var: ci.src})
		} else {
			s.emit(Copy{Dst: l.addrOf(ci.dst), Src: Get{Var: ci.src}, N: l.addrConst(ci.dst.Type.Size())})
		}
	}
	s.zeroLocals(p)
	if p != nil && p.Method != nil && p.Method.Kind == types.MConstructor {
		s.ctorPrologue(p)
	}
	if p != nil && p.Sig.Conv != types.ConvDefault {
		// Boolean-Parameter eines Rückrufs: fremder Code übergibt beliebige
		// obere Bits; nur das unterste Byte zählt (Etappe 29)
		for _, prm := range p.Sig.Params {
			if prm.Mode != types.ByVar && types.Is(prm.Type, types.Boolean) {
				v := s.l.vars[prm.Var]
				s.emit(Set{Var: v, Val: lowByteBool(Get{Var: v})})
			}
		}
	}
	s.localInits(p)
	for _, st := range stmts {
		s.stmt(st)
	}
	s.jump(s.exit)
}

// localInits setzt die Anfangswerte lokaler Variablen (eigene Erweiterung,
// Etappe 19) bei jedem Aufruf, vor dem ersten Befehl, in der Reihenfolge der
// Deklaration: aus einer Vorlage im Datensegment, einfache Typen geladen,
// strukturierte kopiert.
func (s *fnState) localInits(p *types.Proc) {
	if p == nil || p.Scope == nil {
		return
	}
	for _, sym := range p.Scope.Order {
		tv, ok := sym.(*types.Var)
		if !ok || tv.Kind != types.LocalVar || tv.Val == nil {
			continue
		}
		v := s.l.vars[tv]
		tmpl := s.l.addrConst(s.l.allocValue(tv.Type, tv.Val))
		if v.Scalar {
			s.emit(Set{Var: v, Val: Load{Addr: tmpl, Mem: v.Mem}})
		} else {
			s.emit(Copy{Dst: s.l.addrOf(v), Src: tmpl, N: s.l.addrConst(tv.Type.Size())})
		}
	}
}

func (s *fnState) emit(in Instr) {
	if c, ok := in.(Call); ok {
		s.l.enqueue(c.Fn) // der Rumpf des Ziels wird gebraucht (Etappe 18)
	}
	s.cur.Instrs = append(s.cur.Instrs, in)
}

// terminate schließt den aktuellen Block ab und beginnt einen neuen, der nur
// erreichbar ist, wenn jemand dorthin springt (sonst entfällt er).
func (s *fnState) terminate(t Term) {
	s.cur.Term = t
	s.cur = s.fn.NewBlock()
}

func (s *fnState) jump(to *Block) { s.terminate(Jump{To: to}) }

func (s *fnState) branch(c Expr, then, els *Block) {
	s.terminate(Branch{Cond: c, Then: then, Else: els})
}

// check bricht mit Laufzeitfehler code ab, wenn fail ungleich 0 ist.
func (s *fnState) check(fail Expr, code int) {
	trap, ok := s.fn.NewBlock(), s.fn.NewBlock()
	trap.Term = Trap{Code: code, Pos: s.at, KeepPos: s.rtl}
	s.branch(fail, trap, ok)
	s.cur = ok
}

func (s *fnState) temp(t types.Type) *Var {
	s.tmp++
	v := s.l.newVar("t"+itoa(s.tmp), t)
	if v.Scalar {
		v.Temp = true
	}
	return s.fn.NewVar(v)
}

// tempAddr ist ein Hilfswert für eine Adresse.
func (s *fnState) tempAddr() *Var {
	s.tmp++
	v := s.l.addrVar("a" + itoa(s.tmp))
	v.Temp = true
	return s.fn.NewVar(v)
}

// keep legt einen Ausdruck in einem Hilfswert ab, damit er nur einmal
// ausgewertet wird.
func (s *fnState) keep(e Expr) Expr {
	switch e.(type) {
	case IntConst, FuncRef, Int64Const, FloatConst, Get, HeapBase:
		return e
	}
	t := types.Type(types.LongInt)
	switch e.VT() {
	case F64:
		t = types.Real
	case I64:
		t = types.Int64
	}
	v := s.temp(t)
	s.emit(Set{Var: v, Val: e})
	return Get{Var: v}
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}

// variable liefert die IR-Variable zu einer Pascal-Variable. Gehört sie einer
// umschließenden Prozedur, muss sie im Frame liegen (Zugriff über Static Link).
func (s *fnState) variable(v *types.Var, pos source.Pos) *Var {
	if v.Absolute != nil {
		v = v.Absolute // der Speicher einer Überlagerung (Etappe 46)
	}
	iv, ok := s.l.vars[v]
	if !ok {
		panic("ir: Variable " + v.Name() + " nicht angelegt")
	}
	if iv.Owner != nil && iv.Owner != s.fn {
		iv.Addressed = true
	}
	return iv
}

// ---------------------------------------------------------------------------
// Anweisungen

func (s *fnState) stmt(st ast.Stmt) {
	if _, isCompound := st.(*ast.CompoundStmt); !isCompound {
		s.at = s.l.pos(st.Pos())
		s.io = ioChecks(st)
		s.mark()
	}
	switch st := st.(type) {
	case *ast.EmptyStmt:
	case *ast.CompoundStmt:
		for _, b := range st.Stmts {
			s.stmt(b)
		}
	case *ast.LabeledStmt:
		b := s.labelBlock(st.Label)
		s.jump(b)
		s.cur = b
		s.stmt(st.Stmt)
	case *ast.AssignStmt:
		s.assign(st)
	case *ast.CallStmt:
		s.callStmt(st.Call)
	case *ast.IfStmt:
		then, join := s.fn.NewBlock(), s.fn.NewBlock()
		els := join
		if st.Else != nil {
			els = s.fn.NewBlock()
		}
		s.cond(st.Cond, then, els)
		s.cur = then
		s.stmt(st.Then)
		s.jump(join)
		if st.Else != nil {
			s.cur = els
			s.stmt(st.Else)
			s.jump(join)
		}
		s.cur = join
	case *ast.WhileStmt:
		head, body, exit := s.fn.NewBlock(), s.fn.NewBlock(), s.fn.NewBlock()
		at := s.at
		s.jump(head)
		s.cur = head
		s.at = at
		s.mark() // Fehler in der Bedingung: Zeile des while (Etappe 33)
		s.cond(st.Cond, body, exit)
		s.cur = body
		s.loop(exit, head, func() { s.stmt(st.Body) })
		s.jump(head)
		s.cur = exit
	case *ast.RepeatStmt:
		body, test, exit := s.fn.NewBlock(), s.fn.NewBlock(), s.fn.NewBlock()
		s.jump(body)
		s.cur = body
		s.loop(exit, test, func() {
			for _, b := range st.Body {
				s.stmt(b)
			}
		})
		s.jump(test)
		s.cur = test
		// Fehler in der Bedingung: ihre Zeile (Etappe 33), wie TP
		s.at = s.l.pos(st.Cond.Pos())
		s.mark()
		s.cond(st.Cond, exit, body)
		s.cur = exit
	case *ast.ForStmt:
		s.forStmt(st)
	case *ast.ForInStmt:
		s.forIn(st)
	case *ast.CaseStmt:
		s.caseStmt(st)
	case *ast.WithStmt:
		for _, r := range st.Records {
			a := s.tempAddr()
			s.emit(Set{Var: a, Val: s.designator(r)})
			s.withs[r] = a
		}
		s.stmt(st.Body)
	case *ast.GotoStmt:
		s.fn.HasGoto = true
		s.jump(s.labelBlock(st.Label))
	default:
		panic("ir: unbekannte Anweisung")
	}
}

// mark markiert den Anfang einer Anweisung oder Schleifenbedingung an der
// Stelle s.at (ir.Line; außer in der Laufzeit und mit -nolines).
func (s *fnState) mark() {
	if !s.l.opts.NoLines && !s.rtl {
		s.emit(Line{Pos: s.at})
	}
}

// ioChecks liefert den Zustand von {$I+}/{$I-} am Beginn einer Anweisung.
func ioChecks(st ast.Stmt) bool {
	if b, ok := ast.StmtBaseOf(st); ok {
		return b.IOChecks
	}
	return true
}

// labelBlock liefert den Block, an dem eine Marke beginnt.
func (s *fnState) labelBlock(id *ast.Ident) *Block {
	l := s.l.info.Uses[id].(*types.Label)
	b, ok := s.labels[l]
	if !ok {
		b = s.fn.NewBlock()
		s.labels[l] = b
	}
	return b
}

func (s *fnState) loop(brk, cont *Block, body func()) {
	s.breaks = append(s.breaks, brk)
	s.continues = append(s.continues, cont)
	body()
	s.breaks = s.breaks[:len(s.breaks)-1]
	s.continues = s.continues[:len(s.continues)-1]
}

func (s *fnState) typeOf(e ast.Expr) types.Type { return s.l.info.Types[e].Type }

func (s *fnState) assign(st *ast.AssignStmt) {
	// Zuweisung an den Funktionsnamen (auch einer umschließenden Funktion)
	if id, ok := st.Lhs.(*ast.Ident); ok {
		if p, ok := s.l.info.Uses[id].(*types.Proc); ok {
			r := s.variable(p.Result, id.Pos())
			if obj := vmtObject(r.Type); obj != nil {
				s.newInstance(obj, s.l.addrOf(r), s.addr(st.Rhs))
				return
			}
			s.assignTo(r.Type, s.l.addrOf(r), r, st.Rhs)
			return
		}
	}
	t := s.typeOf(st.Lhs)
	if types.Is(t, types.Comp) && types.IsInt64(s.typeOf(st.Rhs)) {
		// Int64 → Comp ohne Umweg über f64 (exakt, Etappe 17)
		s.emit(Store{Addr: s.target(st.Lhs), Mem: MemI64, Val: s.value(st.Rhs, types.Int64)})
		return
	}
	if v, ok := s.directVar(st.Lhs); ok && v.Scalar {
		s.emit(Set{Var: v, Val: s.checkedValue(st.Rhs, t)})
		return
	}
	if _, mem, ok := s.l.scalar(t); ok {
		val := s.checkedValue(st.Rhs, t)
		s.emit(Store{Addr: s.target(st.Lhs), Mem: mem, Val: val})
		return
	}
	if types.IsString(t) {
		s.callRtl("_StrAssign", nil, s.target(st.Lhs), s.strAddr(st.Rhs), s.strLimit(st.Lhs))
		return
	}
	if obj := vmtObject(t); obj != nil && s.isResult(st.Lhs) {
		s.newInstance(obj, s.target(st.Lhs), s.addr(st.Rhs))
		return
	}
	s.assignTo(t, s.target(st.Lhs), nil, st.Rhs)
}

// assignTo weist rhs an ein Ziel vom Typ t zu: skalar über v (falls gesetzt)
// oder an die Adresse dst.
func (s *fnState) assignTo(t types.Type, dst Expr, v *Var, rhs ast.Expr) {
	if _, mem, ok := s.l.scalar(t); ok {
		if v != nil && v.Scalar {
			s.emit(Set{Var: v, Val: s.checkedValue(rhs, t)})
		} else {
			s.emit(Store{Addr: dst, Mem: mem, Val: s.checkedValue(rhs, t)})
		}
		return
	}
	if obj := vmtObject(t); obj != nil {
		s.assignObject(obj, dst, rhs)
		return
	}
	switch tt := t.(type) {
	case *types.String:
		s.callRtl("_StrAssign", nil, dst, s.strAddr(rhs), IntConst{V: int32(tt.Max)})
	case *types.Set:
		s.emit(Copy{Dst: dst, Src: s.setAddr(rhs), N: s.l.addrConst(32)})
	case *types.Array:
		if tv := s.l.info.Types[rhs]; tv.Mode == check.Constant && tv.Val.Kind == types.VString {
			a := s.l.stringAddr(tv.Val.Str)
			s.emit(Copy{Dst: dst, Src: s.l.addrConst(a + 1), N: s.l.addrConst(int64(len(tv.Val.Str)))})
			return
		}
		s.emit(Copy{Dst: dst, Src: s.addr(rhs), N: s.l.addrConst(t.Size())})
	default:
		s.emit(Copy{Dst: dst, Src: s.addr(rhs), N: s.l.addrConst(t.Size())})
	}
}

// directVar liefert die Variable, wenn e ein einfacher Variablenbezeichner
// (ohne with-Feld) ist. Überlagerungen (absolute) zählen nicht dazu: Auf sie
// geht jeder Zugriff über die Adresse ihres Ziels.
func (s *fnState) directVar(e ast.Expr) (*Var, bool) {
	v, pos, ok := s.varSym(e)
	if !ok || v.Absolute != nil {
		return nil, false
	}
	return s.variable(v, pos), true
}

// varSym liefert die Pascal-Variable zu einem einfachen Bezeichner.
func (s *fnState) varSym(e ast.Expr) (*types.Var, source.Pos, bool) {
	var id *ast.Ident
	switch e := e.(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		if _, isField := s.l.info.Fields[e.Sel]; isField {
			return nil, source.Pos{}, false
		}
		id = e.Sel
	default:
		return nil, source.Pos{}, false
	}
	if _, isField := s.l.info.Fields[id]; isField {
		return nil, source.Pos{}, false
	}
	v, ok := s.l.info.Uses[id].(*types.Var)
	if !ok {
		return nil, source.Pos{}, false
	}
	return v, id.Pos(), true
}

// loopVar ist die Laufvariable einer for-Schleife. Eine Überlagerung
// (absolute, Etappe 46) wird über die Adresse ihres Ziels gelesen und
// geschrieben, sonst direkt.
type loopVar struct {
	s    *fnState
	v    *Var       // Variable im Speicher, bei Überlagerungen das Ziel
	t    types.Type // Typ der Laufvariable
	vt   ValType
	mem  MemType
	over bool
	// scalar: einfacher Typ (bei for … in auch Aggregate)
	scalar bool
}

func (s *fnState) loopVar(id *ast.Ident) loopVar {
	tv := s.l.info.Uses[id].(*types.Var)
	lv := loopVar{s: s, v: s.variable(tv, id.Pos()), t: tv.Type, over: tv.Absolute != nil}
	lv.vt, lv.mem, lv.scalar = s.l.scalar(tv.Type)
	return lv
}

func (lv loopVar) addr() Expr { return lv.s.l.addrOf(lv.s.addressed(lv.v)) }

func (lv loopVar) get() Expr {
	if lv.over {
		return Load{Addr: lv.addr(), Mem: lv.mem}
	}
	return Get{Var: lv.v}
}

func (lv loopVar) set(val Expr) {
	if lv.over {
		lv.s.emit(Store{Addr: lv.addr(), Mem: lv.mem, Val: val})
		return
	}
	lv.s.emit(Set{Var: lv.v, Val: val})
}

func (s *fnState) forStmt(st *ast.ForStmt) {
	at := s.at
	v := s.loopVar(st.Var)
	// Anfangswert und Grenze in dieser Reihenfolge auswerten, dann zuweisen
	// (for I := 1 to I + 5 sieht das alte I). Konstanten brauchen keine
	// Hilfsvariable (Etappe 33).
	from := s.forBound(s.value(st.From, v.t), v.t)
	end := s.forBound(s.value(st.To, v.t), v.t)
	v.set(from)
	body, incr, step, exit := s.fn.NewBlock(), s.fn.NewBlock(), s.fn.NewBlock(), s.fn.NewBlock()
	cmp, inc, eq := LeI, AddI, EqI
	if st.Down {
		cmp, inc = GeI, SubI
	}
	if types.IsLongWord(v.t) { // ohne Vorzeichen (Etappe 27)
		cmp = unsignedOps[cmp]
	}
	var one Expr = IntConst{V: 1}
	if v.vt == I64 {
		if types.IsQWord(v.t) {
			cmp = unsignedLongOps[cmp]
		} else {
			cmp = Long(cmp)
		}
		inc, eq, one = Long(inc), EqL, Int64Const{V: 1}
	}
	s.branch(Bin{Op: cmp, X: from, Y: end}, body, exit)
	s.cur = body
	s.loop(exit, incr, func() { s.stmt(st.Body) })
	s.jump(incr)
	s.cur = incr
	s.at = at
	s.mark()
	s.branch(Bin{Op: eq, X: v.get(), Y: end}, exit, step)
	s.cur = step
	v.set(Bin{Op: inc, X: v.get(), Y: one})
	s.jump(body)
	s.cur = exit
}

// forBound liefert Anfangswert oder Grenze einer for-Schleife: Konstanten
// direkt (außer mit NoOptimize), sonst einmal ausgewertet in einer
// Hilfsvariable.
func (s *fnState) forBound(e Expr, t types.Type) Expr {
	if !s.l.opts.NoOptimize && isConst(e) {
		return e
	}
	tmp := s.temp(t)
	s.emit(Set{Var: tmp, Val: e})
	return Get{Var: tmp}
}

// forIn läuft über Array-Elemente, String-Zeichen oder Mengenelemente.
func (s *fnState) forIn(st *ast.ForInStmt) {
	at := s.at
	v := s.loopVar(st.Var)
	coll := s.typeOf(st.In)
	idx := s.temp(types.LongInt)
	end := s.temp(types.LongInt)
	base := s.tempAddr()
	var elemT types.Type
	var elemAddr func() Expr
	var skip func() Expr // nicht 0: Element überspringen (Mengen)
	decode := false      // String zeichenweise (WideChar-Laufvariable, UTF8Next)
	switch coll.(type) {
	case *types.Array, *types.OpenArray, *types.Set:
	default:
		decode = types.Is(v.t, types.WideChar)
	}
	wideIdx := decode && s.l.wide()
	if wideIdx {
		idx = s.temp(s.l.m.Layout.Integer)
		end = s.temp(s.l.m.Layout.Integer)
	}
	overArray := func(elem types.Type, high Expr) {
		s.emit(Set{Var: base, Val: s.designator(st.In)})
		s.emit(Set{Var: idx, Val: IntConst{V: 0}})
		s.emit(Set{Var: end, Val: high})
		elemT = elem
		elemAddr = func() Expr {
			off := Expr(Get{Var: idx})
			if s.l.wide() {
				off = Un{Op: ExtS64, X: off}
			}
			return s.l.addrAdd(Get{Var: base}, s.l.addrMulConst(off, elem.Size()))
		}
	}
	switch t := coll.(type) {
	case *types.Array:
		overArray(t.Elem, IntConst{V: int32(t.Len() - 1)})
	case *types.OpenArray:
		high := s.openHigh(st.In)
		if high.VT() == I64 { // höchstens 2 GB, also auch so viele Elemente
			high = Un{Op: WrapL, X: high}
		}
		overArray(t.Elem, high)
	case *types.Set:
		// Über eine Kopie der Menge, damit der Rumpf sie ändern darf.
		cp := s.temp(t)
		s.emit(Copy{Dst: s.l.addrOf(cp), Src: s.setAddr(st.In), N: s.l.addrConst(32)})
		s.emit(Set{Var: base, Val: s.l.addrOf(cp)})
		lo, hi := int64(0), int64(255)
		if t.Elem != nil {
			lo, hi = types.Bounds(t.Elem)
		}
		s.emit(Set{Var: idx, Val: IntConst{V: int32(max(lo, 0))}})
		s.emit(Set{Var: end, Val: IntConst{V: int32(min(hi, 255))}})
		elemT = v.t
		skip = func() Expr { return Un{Op: EqzI, X: s.bitTest(Get{Var: base}, Get{Var: idx})} }
	default: // String oder Char
		s.emit(Set{Var: base, Val: s.strAddr(st.In)})
		if wideIdx {
			s.emit(Set{Var: idx, Val: Int64Const{V: 1}})
			s.emit(Set{Var: end, Val: Un{Op: ExtU64, X: Load{Addr: Get{Var: base}, Mem: MemU8}}})
		} else {
			s.emit(Set{Var: idx, Val: IntConst{V: 1}})
			s.emit(Set{Var: end, Val: Load{Addr: Get{Var: base}, Mem: MemU8}})
		}
		elemT = types.Char
		elemAddr = func() Expr {
			off := Expr(Get{Var: idx})
			if s.l.wide() {
				off = Un{Op: ExtS64, X: off}
			}
			return s.l.addrAdd(Get{Var: base}, off)
		}
	}
	head, body, next, exit := s.fn.NewBlock(), s.fn.NewBlock(), s.fn.NewBlock(), s.fn.NewBlock()
	s.jump(head)
	s.cur = head
	s.at = at
	s.mark() // das Element wird vor dem Rumpf geladen (Etappe 33)
	if wideIdx {
		s.branch(Bin{Op: LeL, X: Get{Var: idx}, Y: Get{Var: end}}, body, exit)
	} else {
		s.branch(Bin{Op: LeI, X: Get{Var: idx}, Y: Get{Var: end}}, body, exit)
	}
	s.cur = body
	if skip != nil {
		take := s.fn.NewBlock()
		s.branch(skip(), next, take)
		s.cur = take
		var val Expr = Get{Var: idx}
		if v.vt == I64 {
			val = Un{Op: ExtS64, X: val}
		}
		v.set(val)
	} else if decode {
		w := s.rtlValue("UTF8Next", types.WideChar, Get{Var: base}, s.l.addrOf(s.addressed(idx)))
		v.set(s.coerce(w, types.WideChar, v.t))
	} else if v.scalar {
		_, mem, _ := s.l.scalar(elemT)
		v.set(s.coerce(Load{Addr: elemAddr(), Mem: mem}, elemT, v.t))
	} else if obj := vmtObject(v.t); obj != nil { // wie eine Zuweisung
		s.copyFields(obj, s.l.addrOf(v.v), s.keepAddr(elemAddr()))
	} else if obj, ok := v.t.(*types.Object); ok { // auch aus Nachfahren: Größe des Ziels
		s.emit(Copy{Dst: s.l.addrOf(v.v), Src: elemAddr(), N: s.l.addrConst(obj.Size())})
	} else {
		s.emit(Copy{Dst: s.l.addrOf(v.v), Src: elemAddr(), N: s.l.addrConst(elemT.Size())})
	}
	s.loop(exit, next, func() { s.stmt(st.Body) })
	s.jump(next)
	s.cur = next
	if !decode { // UTF8Next hat den Index schon weitergesetzt
		s.emit(Set{Var: idx, Val: Bin{Op: AddI, X: Get{Var: idx}, Y: IntConst{V: 1}}})
	}
	s.jump(head)
	s.cur = exit
}

// Schwellen für case mit Sprungtabelle (Etappe 45). Eine Marke ist ein
// Wert oder ein Bereich a..b: Beide kosten in der Vergleichskette höchstens
// zwei Vergleiche, erst ab switchMinLabels lohnt der indirekte Sprung. Die
// Tabelle darf höchstens switchMaxSpan Einträge haben, davon mindestens
// jeden switchDensity-ten belegt, und höchstens switchPerLabel je Marke:
// Sonst ergäben vier breite Bereiche (wenige Vergleiche) eine Tabelle mit
// Tausenden Einträgen.
const (
	switchMinLabels = 4
	switchMaxSpan   = 4096
	switchDensity   = 4
	switchPerLabel  = 64
)

// caseRange ist eine Marke lo..hi des Zweigs arm einer case-Anweisung. key
// und keyHi sind lo und hi so umgerechnet, dass der Vergleich ohne
// Vorzeichen die Ordnung des Selektortyps ergibt.
type caseRange struct {
	arm        int
	lo         int64
	key, keyHi uint64
}

// switchPlan ist die Sprungtabelle einer case-Anweisung: je Wert ab lo der
// Zweig, -1 für keinen (else).
type switchPlan struct {
	lo   int64
	arms []int
}

// caseLabels sammelt die Marken von st, gekürzt auf die Breite des
// Selektors wie in der Vergleichskette; leere Bereiche entfallen.
func (s *fnState) caseLabels(st *ast.CaseStmt, xt types.Type, label func(ast.Expr) int64) []caseRange {
	norm := func(v int64) (int64, uint64) {
		const sign = 1 << 63
		switch {
		case types.IsQWord(xt):
			return v, uint64(v)
		case types.Is64BitInt(xt):
			return v, uint64(v) ^ sign
		case types.IsLongWord(xt):
			return int64(int32(v)), uint64(uint32(v))
		}
		v = int64(int32(v))
		return v, uint64(v) ^ sign
	}
	var out []caseRange
	for i, arm := range st.Arms {
		for _, lb := range arm.Labels {
			r := caseRange{arm: i}
			r.lo, r.key = norm(label(lb.Lo))
			r.keyHi = r.key
			if lb.Hi != nil {
				_, r.keyHi = norm(label(lb.Hi))
			}
			if r.key <= r.keyHi {
				out = append(out, r)
			}
		}
	}
	return out
}

// planSwitch entscheidet, ob die Marken eine Sprungtabelle bekommen, und
// legt sie an; bei mehrfach belegten Werten gilt der erste Zweig.
func planSwitch(ls []caseRange) (switchPlan, bool) {
	if len(ls) < switchMinLabels {
		return switchPlan{}, false
	}
	lo, hi, first := ls[0].key, ls[0].keyHi, ls[0].lo
	for _, r := range ls[1:] {
		if r.key < lo {
			lo, first = r.key, r.lo
		}
		hi = max(hi, r.keyHi)
	}
	// hi-lo statt der Spanne hi-lo+1, die bei 0..High(QWord) überliefe
	if hi-lo >= switchMaxSpan {
		return switchPlan{}, false
	}
	p := switchPlan{lo: first, arms: make([]int, hi-lo+1)}
	if len(p.arms) > switchPerLabel*len(ls) {
		return switchPlan{}, false
	}
	for i := range p.arms {
		p.arms[i] = -1
	}
	n := 0 // belegte Werte
	for _, r := range ls {
		for k := r.key - lo; k <= r.keyHi-lo; k++ {
			if p.arms[k] < 0 {
				p.arms[k] = r.arm
				n++
			}
		}
	}
	return p, len(p.arms) <= switchDensity*n
}

// caseSwitch übersetzt case mit dem Selektor sel über die Sprungtabelle p.
func (s *fnState) caseSwitch(st *ast.CaseStmt, sel Expr, p switchPlan) {
	bodies := make([]*Block, len(st.Arms))
	for i := range bodies {
		bodies[i] = s.fn.NewBlock()
	}
	def, join := s.fn.NewBlock(), s.fn.NewBlock()
	sw := Switch{Sel: sel, Lo: p.lo, Targets: make([]*Block, len(p.arms)), Default: def}
	for i, arm := range p.arms {
		sw.Targets[i] = def
		if arm >= 0 {
			sw.Targets[i] = bodies[arm]
		}
	}
	s.terminate(sw)
	for i, arm := range st.Arms {
		s.cur = bodies[i]
		s.stmt(arm.Body)
		s.jump(join)
	}
	s.cur = def
	for _, e := range st.Else {
		s.stmt(e)
	}
	s.jump(join)
	s.cur = join
}

func (s *fnState) caseStmt(st *ast.CaseStmt) {
	xt := s.typeOf(st.X)
	is64 := types.Is64BitInt(xt)
	selType := types.Type(types.LongInt)
	if is64 {
		selType = xt
	}
	eq, ge, le := EqI, GeI, LeI
	switch {
	case types.IsQWord(xt):
		eq, ge, le = EqL, GeUL, LeUL
	case is64:
		eq, ge, le = EqL, GeL, LeL
	case types.IsLongWord(xt): // ohne Vorzeichen (Etappe 27)
		ge, le = GeU, LeU
	}
	caseConst := func(v int64) Expr {
		if is64 {
			return Int64Const{V: v}
		}
		return IntConst{V: int32(v)}
	}
	label := func(e ast.Expr) int64 {
		if types.IsQWord(xt) { // $FFFFFFFF ist hier 4294967295 (Etappe 35)
			v, _ := check.U64Value(s.l.info.Types[e])
			return v
		}
		return s.l.info.Types[e].Val.Int
	}
	if p, ok := planSwitch(s.caseLabels(st, xt, label)); ok {
		// mit 32 Bit rechnet der Abschluss den Selektor selbst aus, einmal;
		// unter WASM liest br_table einen mit 64 Bit zweimal
		x := s.expr(st.X)
		if is64 {
			sel := s.temp(selType)
			s.emit(Set{Var: sel, Val: x})
			x = Get{Var: sel}
		}
		s.caseSwitch(st, x, p)
		return
	}
	sel := s.temp(selType)
	s.emit(Set{Var: sel, Val: s.expr(st.X)})
	join := s.fn.NewBlock()
	for _, arm := range st.Arms {
		var test Expr
		for _, lb := range arm.Labels {
			lo := label(lb.Lo)
			var t Expr = Bin{Op: eq, X: Get{Var: sel}, Y: caseConst(lo)}
			if lb.Hi != nil {
				hi := label(lb.Hi)
				t = Bin{Op: AndI,
					X: Bin{Op: ge, X: Get{Var: sel}, Y: caseConst(lo)},
					Y: Bin{Op: le, X: Get{Var: sel}, Y: caseConst(hi)}}
			}
			if test == nil {
				test = t
			} else {
				test = Bin{Op: OrI, X: test, Y: t}
			}
		}
		body, next := s.fn.NewBlock(), s.fn.NewBlock()
		s.branch(test, body, next)
		s.cur = body
		s.stmt(arm.Body)
		s.jump(join)
		s.cur = next
	}
	for _, e := range st.Else {
		s.stmt(e)
	}
	s.jump(join)
	s.cur = join
}

// ---------------------------------------------------------------------------
// Bedingungen (Kurzschlussauswertung, wie {$B-})

func isBoolOp(e ast.Expr, info *check.Info) (*ast.BinaryExpr, bool) {
	b, ok := e.(*ast.BinaryExpr)
	if !ok || (b.Op != lexAnd && b.Op != lexOr) {
		return nil, false
	}
	return b, types.IsBool(info.Types[b.X].Type)
}

// cond übersetzt eine Bedingung als Sprung nach then oder els und schließt
// den aktuellen Block ab.
func (s *fnState) cond(e ast.Expr, then, els *Block) {
	if tv := s.l.info.Types[e]; tv.Mode == check.Constant {
		if tv.Val.Int != 0 {
			s.jump(then)
		} else {
			s.jump(els)
		}
		return
	}
	if b, ok := isBoolOp(e, s.l.info); ok {
		mid := s.fn.NewBlock()
		if b.Op == lexAnd {
			s.cond(b.X, mid, els)
		} else {
			s.cond(b.X, then, mid)
		}
		s.cur = mid
		s.cond(b.Y, then, els)
		return
	}
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == lexNot {
		s.cond(u.X, els, then)
		return
	}
	s.branch(s.expr(e), then, els)
}

// boolValue berechnet and/or als Wert über Sprünge (Kurzschluss).
func (s *fnState) boolValue(e ast.Expr) Expr {
	t := s.temp(types.Boolean)
	then, els, join := s.fn.NewBlock(), s.fn.NewBlock(), s.fn.NewBlock()
	s.cond(e, then, els)
	s.cur = then
	s.emit(Set{Var: t, Val: IntConst{V: 1}})
	s.jump(join)
	s.cur = els
	s.emit(Set{Var: t, Val: IntConst{V: 0}})
	s.jump(join)
	s.cur = join
	return Get{Var: t}
}

// ifElse verzweigt über eine Bedingung.
func (s *fnState) ifElse(c Expr, then, els func()) {
	tb, eb, join := s.fn.NewBlock(), s.fn.NewBlock(), s.fn.NewBlock()
	s.branch(c, tb, eb)
	s.cur = tb
	then()
	s.jump(join)
	s.cur = eb
	els()
	s.jump(join)
	s.cur = join
}

// ---------------------------------------------------------------------------
// external-Routinen (Etappe 17)

// boundaryVT ist die WASM-Darstellung eines Parameters oder Ergebnisses an
// der Grenze zum Host (wie check.boundaryKind): Adressen in Adressbreite,
// Ordinalwerte i32, Int64/UInt64 und Comp i64, Single f32, übrige Real-Typen f64.
func (l *lowerer) boundaryVT(t types.Type, mode types.ParamMode) ValType {
	vt, _, ok := l.scalar(t)
	switch {
	case mode == types.ByVar || t == nil || !ok:
		return l.m.AddrVT
	case types.Is(t, types.Single):
		return F32
	case types.Is(t, types.Comp):
		return I64
	}
	return vt
}

// externHost liefert den Import einer external-Routine; derselbe Import
// (Modul und Name) ergibt dasselbe Objekt, die Typprüfung hat gleiche
// Signaturen sichergestellt.
func (l *lowerer) externHost(p *types.Proc) *Host {
	if h, ok := l.externs[p]; ok {
		return h
	}
	mod := p.External.Module
	if l.opts.Windows {
		if mod == "wasi_snapshot_preview1" {
			target := "win32"
			if l.m.PtrSize == 8 {
				target = "win64"
			}
			unsupported(p.Pos(), "WASI import under "+target)
		}
		if !strings.Contains(mod, ".") {
			mod += ".dll"
		}
	}
	key := mod + "\x00" + p.External.Name
	h, ok := l.hosts[key]
	if !ok {
		h = &Host{Module: mod, Name: p.External.Name, Cdecl: p.Sig.Conv == types.ConvCdecl}
		// TP-ANNAHME: Die external-Routinen der System-Unit (WASI,
		// kernel32.dll) rufen nie in Pascal-Code zurück (Etappe 33).
		for _, prm := range p.Sig.Params {
			h.Params = append(h.Params, l.boundaryVT(prm.Type, prm.Mode))
		}
		if p.IsFunc {
			h.Result = []ValType{l.boundaryVT(p.Sig.Result, types.ByValue)}
		}
		l.hosts[key] = h
	}
	if l.systemMode {
		h.Quiet = true
	}
	l.externs[p] = h
	return h
}

// tableFunc liefert den Eintrag der Funktionstabelle für p. Eine
// external-Routine steht dort direkt als Import, wenn ihre Signatur der
// eines Aufrufs über eine Prozedurvariable gleicht; mit Single oder Comp an
// der Grenze unterscheiden sie sich (f32/i64 statt f64), dann ruft eine
// Hüllfunktion den Import. Ebenso mit var S: string ohne stdcall/cdecl: Der
// prozedurale Typ übergibt dafür auch High (Etappe 47), das der Import nicht
// bekommt.
func (l *lowerer) tableFunc(p *types.Proc) *Func {
	h := l.externs[p]
	if h == nil {
		return l.funcs[p]
	}
	callSig := *p.Sig
	isHigh := map[int]bool{} // Stellen in callSig.Params, die High sind
	callSig.Params = nil
	for _, prm := range p.Sig.Params {
		q := *prm
		q.Open = p.Sig.Conv == types.ConvDefault && q.Mode == types.ByVar && q.Type == types.Type(types.StringType)
		callSig.Params = append(callSig.Params, &q)
		if q.Open {
			isHigh[len(callSig.Params)+len(isHigh)] = true
		}
	}
	sig := l.funcSig(&callSig)
	stub := &Func{Name: p.External.Module + "." + p.External.Name, Display: p.Text(), Pos: l.pos(p.Pos()), RTL: true}
	if SigKey(sig.Params, sig.Results) == SigKey(h.Params, h.Result) {
		stub.Host = h
		for i, vt := range h.Params {
			stub.Params = append(stub.Params, &Var{Name: "p" + itoa(i), Scalar: true, VT: vt, Param: i})
		}
		if len(h.Result) == 1 {
			stub.Result = &Var{Name: "Result", Scalar: true, VT: h.Result[0]}
		}
		return stub
	}
	// Hüllfunktion: Parameter wie bei einem Aufruf über eine Prozedurvariable
	stub.Name += "$wrap"
	mem := map[ValType]MemType{I32: MemI32, I64: MemI64, F64: MemF64}
	var args []Expr
	for i, vt := range sig.Params {
		v := stub.NewVar(&Var{Name: "p" + itoa(i), Scalar: true, VT: vt, Mem: mem[vt], Param: i})
		stub.Params = append(stub.Params, v)
		if isHigh[i] {
			continue
		}
		var a Expr = Get{Var: v}
		switch want := h.Params[len(args)]; {
		case want == F32:
			a = Un{Op: ToF32, X: a}
		case want == I64 && vt == F64:
			a = Un{Op: FToL, X: a}
		}
		args = append(args, a)
	}
	var dst *Var
	if len(sig.Results) == 1 {
		dst = stub.NewVar(&Var{Name: "Result", Scalar: true, VT: sig.Results[0], Mem: mem[sig.Results[0]], Param: -1})
		stub.Result = dst
	}
	stub.Entry = stub.NewBlock()
	stub.Entry.Instrs = []Instr{HostCall{Fn: h, Args: args, Dst: dst}}
	stub.Entry.Term = Return{}
	l.m.Funcs = append(l.m.Funcs, stub)
	return stub
}

// emitHostCall ruft eine external-Routine direkt als Import auf.
func (s *fnState) emitHostCall(p *types.Proc, h *Host, args []ast.Expr, dst *Var) {
	var in []Expr
	for i, prm := range p.Sig.Params {
		in = append(in, toBoundary(s.arg(args[i], prm.Mode, prm.Type), h.Params[i]))
	}
	s.emit(HostCall{Fn: h, Args: in, Dst: dst, Pos: s.at})
	s.normalizeBool(p.Sig, dst)
}

// lowByteBool ist ein Boolean aus fremdem Code: nur das unterste Byte
// zählt, wie bei bool in C (Etappe 29).
func lowByteBool(x Expr) Expr {
	return Bin{Op: NeI, X: Bin{Op: AndI, X: x, Y: IntConst{V: 255}}, Y: IntConst{V: 0}}
}

// normalizeBool normalisiert das Boolean-Ergebnis eines Aufrufs in fremden
// Code (external, prozeduraler Typ mit stdcall/cdecl) in dst (Etappe 29).
func (s *fnState) normalizeBool(sig *types.Signature, dst *Var) {
	if dst != nil && types.Is(sig.Result, types.Boolean) {
		s.emit(Set{Var: dst, Val: lowByteBool(Get{Var: dst})})
	}
}

// toBoundary wandelt ein Argument in das Format der Grenze vt: Single als
// f32, Comp als i64.
func toBoundary(a Expr, vt ValType) Expr {
	switch {
	case vt == F32:
		return Un{Op: ToF32, X: a}
	case vt == I64 && a.VT() == F64: // Comp
		return Un{Op: FToL, X: a}
	}
	return a
}
