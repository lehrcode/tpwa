// Package ir definiert die Zwischendarstellung: je Prozedur ein
// Kontrollflussgraph aus Basisblöcken mit Anweisungen über Ausdrucksbäumen.
//
// Entwurfsregeln:
//   - Aufrufe stehen nur auf Anweisungsebene (Call, HostCall), nie in
//     Ausdrücken; ihre Ergebnisse landen in Hilfsvariablen. Deshalb werden
//     Funktionsaufrufe vor dem übrigen Ausdruck ausgewertet
//     (docs/abweichungen.md, Etappe 4). Bis Etappe 20 konnte eine Prozedur so
//     nach jedem Aufruf anhalten (Scheduler, docs/etappen.md, Etappe 8).
//   - Variablen werden abstrakt angesprochen (Get, Set, Addr). Wo sie liegen
//     (WASM-Local, Frame auf dem Schatten-Stack, Datensegment), entscheidet
//     erst die Codegenerierung; jede Variable lässt sich in den Frame legen.
package ir

import (
	"fmt"
	"strings"

	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// ValType ist die Darstellung eines Werts auf dem WASM-Stack.
type ValType int

// Werttypen. Gleitkommawerte sind in Ausdrücken immer F64; Single wird nur
// beim Speichern zu f32.
const (
	I32 ValType = iota
	F64
	I64 // Int64 (und Comp im Speicher)
	F32 // nur an der Grenze zu external-Routinen (Single)
)

// MemType ist die Darstellung eines skalaren Werts im Speicher.
type MemType int

// Speichertypen.
const (
	MemI8  MemType = iota // Byte mit Vorzeichen (ShortInt, Teilbereiche mit negativer Untergrenze)
	MemU8                 // Byte ohne Vorzeichen
	MemI16                // 16 Bit mit Vorzeichen (SmallInt, Teilbereiche)
	MemU16                // 16 Bit ohne Vorzeichen (Word, Teilbereiche, Aufzählungen)
	MemI32
	MemF32
	MemF64
	MemI64  // Int64
	MemComp // Comp: Wert f64, im Speicher i64 (gerundet, außerhalb $8000000000000000)
)

// Size liefert die Größe in Byte.
func (m MemType) Size() int64 {
	switch m {
	case MemI8, MemU8:
		return 1
	case MemI16, MemU16:
		return 2
	case MemF64, MemI64, MemComp:
		return 8
	}
	return 4
}

// Storage ist der Ablageort einer Variable.
type Storage int

// Ablageorte.
const (
	Undecided Storage = iota // die Codegenerierung entscheidet: Local oder Frame
	Local                    // WASM-Local
	Frame                    // Slot im Frame auf dem Schatten-Stack
	Global                   // feste Adresse im Datensegment
	Indirect                 // Adresse steht in einem WASM-Parameter (var-Parameter u. ä.)
)

// Var ist eine Variable, ein Parameter oder ein Hilfswert.
type Var struct {
	Name string
	Type types.Type
	// Scalar: Wert passt in VT/Mem; sonst Aggregat, nur über Addr zugänglich.
	Scalar bool
	VT     ValType
	Mem    MemType

	Storage Storage
	Offset  int64 // Frame-Offset (Frame) oder absolute Adresse (Global)
	// Addressed: Die Adresse wird gebraucht (var-Argument); erzwingt den Frame.
	Addressed bool
	// Temp: Hilfswert der Übersetzung; liegt immer in einem WASM-Local.
	Temp bool
	// Param ist der Index des WASM-Parameters, über den der Wert (bei Indirect:
	// die Adresse) hereinkommt, sonst -1.
	Param int
	// Owner ist die Funktion, in deren Frame bzw. Locals die Variable liegt
	// (nil bei globalen). Greift eine innere Prozedur zu, geht es über den
	// Static Link.
	Owner *Func
	// Init sind die Anfangsbytes globaler typisierter Konstanten.
	Init []byte
	// MinSize und MinAlign sind Größe und Ausrichtung, die eine Überlagerung
	// der Variable mindestens braucht (absolute, Etappe 46), sonst 0.
	MinSize, MinAlign int64
}

func (v *Var) String() string { return v.Name }

// Size ist die Größe im Speicher.
func (v *Var) Size() int64 {
	if v.Scalar {
		return v.Mem.Size()
	}
	return v.Type.Size()
}

// Space ist der Platz, den die Variable im Speicher belegt: Größe und
// Ausrichtung, für eine größere Überlagerung (absolute) vergrößert.
func (v *Var) Space() (size, align int64) {
	size, align = v.Size(), v.Size()
	if !v.Scalar {
		align = v.Type.Align()
	}
	return max(size, v.MinSize), max(align, v.MinAlign, 1)
}

// ---------------------------------------------------------------------------
// Ausdrücke

// Expr ist ein seiteneffektfreier Ausdruck.
type Expr interface {
	VT() ValType
	String() string
}

// IntConst ist eine i32-Konstante.
type IntConst struct{ V int32 }

// FuncRef ist eine Routine als prozeduraler Wert: unter wasip1 ihr Index
// in der Funktionstabelle (Module.Table, ab 1), unter win32 ihre
// Code-Adresse (Etappe 24).
type FuncRef struct {
	Index int32
	Wide  bool // 64-Bit-Wert (Layout64)
}

// Int64Const ist eine i64-Konstante.
type Int64Const struct{ V int64 }

// FloatConst ist eine f64-Konstante.
type FloatConst struct{ V float64 }

// Get liest eine skalare Variable.
type Get struct{ Var *Var }

// Addr ist die Adresse einer Variable im Speicher.
type Addr struct {
	Var  *Var
	Wide bool // 64-Bit-Adresse (Layout64)
}

// Load liest einen Skalar von Adresse+Off.
type Load struct {
	Addr Expr
	Off  int64
	Mem  MemType
}

// Op ist ein Operator.
type Op int

// Operatoren. Suffix I: i32, F: f64.
const (
	AddI Op = iota
	SubI
	MulI
	DivI // mit Vorzeichen, schneidet ab
	RemI
	AndI
	OrI
	XorI
	ShlI
	ShrI // logisch (TP: shr)
	EqI
	NeI
	LtI
	LeI
	GtI
	GeI
	AddF
	SubF
	MulF
	DivF
	EqF
	NeF
	LtF
	LeF
	GtF
	GeF
	// einstellig
	EqzI     // not bei Boolean
	NegF     // -x bei Real
	AbsF     // Abs bei Real
	SqrtF    // Sqrt
	TruncF   // f64.trunc (Richtung null)
	IntToF   // i32 → f64
	FToInt   // f64 → i32 (abschneiden)
	Ext8     // Vorzeichenerweiterung des unteren Bytes
	Ext16    // Vorzeichenerweiterung der unteren 16 Bit
	RoundF32 // auf Single-Genauigkeit runden (f64 → f32 → f64)
	ExtS64   // i32 → i64 mit Vorzeichen
	ExtU64   // i32 → i64 ohne Vorzeichen
	// 64 Bit (Int64): wie die I-Varianten, Vergleiche liefern i32
	AddL
	SubL
	MulL
	DivL
	RemL
	AndL
	OrL
	XorL
	ShlL
	ShrL
	EqL
	NeL
	LtL
	LeL
	GtL
	GeL
	EqzL  // i64 = 0 (i32)
	WrapL // i64 → i32 (untere 32 Bit)
	LToF  // i64 → f64
	FToL  // f64 → i64 wie beim Speichern von Comp (gerundet, außerhalb $8000000000000000)
	ToF32 // f64 → f32 (Single an external-Routinen)
	// 32 Bit ohne Vorzeichen (LongWord, Etappe 27); Vergleiche liefern i32
	LtU
	LeU
	GtU
	GeU
	DivU
	RemU
	// 64 Bit ohne Vorzeichen (Layout64 / 64-Bit-Adressen); Vergleiche liefern i32
	LtUL
	LeUL
	GtUL
	GeUL
	DivUL
	RemUL
	ULToF // i64 ohne Vorzeichen → f64 (QWord, Etappe 35)
	// FToIntL: f64 → i64 (abschneiden) für Trunc und Round mit 64-Bit-Integer
	// (Etappe 37; außerhalb des Bereichs Laufzeitfehler 207 wie FToInt)
	FToIntL
)

// Long liefert zur 32-Bit-Ganzzahloperation op die 64-Bit-Variante.
func Long(op Op) Op {
	if op >= AddI && op <= GeI {
		return op - AddI + AddL
	}
	if op == EqzI {
		return EqzL
	}
	return op
}

var opNames = [...]string{
	"add", "sub", "mul", "div", "rem", "and", "or", "xor", "shl", "shr",
	"eq", "ne", "lt", "le", "gt", "ge",
	"fadd", "fsub", "fmul", "fdiv", "feq", "fne", "flt", "fle", "fgt", "fge",
	"eqz", "fneg", "fabs", "fsqrt", "ftrunc", "itof", "ftoi", "ext8", "ext16", "f32", "ext64s", "ext64u",
	"ladd", "lsub", "lmul", "ldiv", "lrem", "land", "lor", "lxor", "lshl", "lshr",
	"leq", "lne", "llt", "lle", "lgt", "lge", "leqz", "wrap", "ltof", "ftol", "tof32",
	"ltu", "leu", "gtu", "geu", "divu", "remu",
	"lltu", "lleu", "lgtu", "lgeu", "ldivu", "lremu", "ultof", "ftoil",
}

func (o Op) String() string { return opNames[o] }

// FrameBase ist die Frame-Adresse der (umschließenden) Funktion F, aus der
// aktuellen Funktion über die Kette der Static Links erreicht.
type FrameBase struct {
	F    *Func
	Wide bool // 64-Bit-Adresse (Layout64)
}

// HeapBase ist die erste Adresse hinter dem Schatten-Stack (Beginn des Heaps).
type HeapBase struct{ Wide bool }

// MemSize ist die aktuelle Speichergröße in Seiten zu 64 KB.
type MemSize struct{ Wide bool }

// GetPos ist die vorgemerkte Stellennummer (siehe SetPos), nur unter wasip1;
// die Windows-Ziele lesen die Variable _RtPos der Laufzeit.
type GetPos struct{}

// SetCmpOp vergleicht zwei Mengen.
type SetCmpOp int

// Mengenvergleiche.
const (
	SetEq  SetCmpOp = iota // A = B
	SetSub                 // A ⊆ B
)

// SetCmp vergleicht die 32-Byte-Mengen an den Adressen A und B.
type SetCmp struct {
	Op   SetCmpOp
	A, B Expr
}

// Bin ist ein zweistelliger Operator.
type Bin struct {
	Op   Op
	X, Y Expr
}

// Un ist ein einstelliger Operator.
type Un struct {
	Op Op
	X  Expr
}

func addrVT(wide bool) ValType {
	if wide {
		return I64
	}
	return I32
}

func (f FrameBase) VT() ValType    { return addrVT(f.Wide) }
func (h HeapBase) VT() ValType     { return addrVT(h.Wide) }
func (m MemSize) VT() ValType      { return addrVT(m.Wide) }
func (GetPos) VT() ValType         { return I32 }
func (SetCmp) VT() ValType         { return I32 }
func (f FrameBase) String() string { return "frame(" + f.F.Name + ")" }
func (HeapBase) String() string    { return "heapbase" }
func (MemSize) String() string     { return "memsize" }
func (GetPos) String() string      { return "getpos" }
func (s SetCmp) String() string    { return fmt.Sprintf("setcmp%d(%s, %s)", s.Op, s.A, s.B) }

func (IntConst) VT() ValType   { return I32 }
func (f FuncRef) VT() ValType  { return addrVT(f.Wide) }
func (Int64Const) VT() ValType { return I64 }
func (FloatConst) VT() ValType { return F64 }
func (g Get) VT() ValType      { return g.Var.VT }
func (a Addr) VT() ValType     { return addrVT(a.Wide) }
func (l Load) VT() ValType {
	switch l.Mem {
	case MemF32, MemF64, MemComp:
		return F64
	case MemI64:
		return I64
	}
	return I32
}
func (b Bin) VT() ValType {
	switch {
	case b.Op >= AddF && b.Op <= DivF:
		return F64
	case (b.Op >= AddL && b.Op <= ShrL) || b.Op == DivUL || b.Op == RemUL:
		return I64
	}
	return I32
}
func (u Un) VT() ValType {
	switch u.Op {
	case NegF, AbsF, SqrtF, TruncF, IntToF, RoundF32:
		return F64
	case ExtS64, ExtU64, FToL, FToIntL:
		return I64
	case LToF, ULToF:
		return F64
	case ToF32:
		return F32
	}
	return I32
}

func (c IntConst) String() string   { return fmt.Sprint(c.V) }
func (f FuncRef) String() string    { return fmt.Sprintf("func#%d", f.Index) }
func (c Int64Const) String() string { return fmt.Sprint(c.V) + "L" }
func (c FloatConst) String() string { return fmt.Sprint(c.V) }
func (g Get) String() string        { return g.Var.Name }
func (a Addr) String() string       { return "&" + a.Var.Name }
func (l Load) String() string       { return fmt.Sprintf("load%d(%s+%d)", l.Mem, l.Addr, l.Off) }
func (b Bin) String() string        { return fmt.Sprintf("(%s %s %s)", b.Op, b.X, b.Y) }
func (u Un) String() string         { return fmt.Sprintf("(%s %s)", u.Op, u.X) }

// ---------------------------------------------------------------------------
// Anweisungen

// Instr ist eine Anweisung in einem Basisblock.
type Instr interface{ String() string }

// Set weist einer skalaren Variable zu.
type Set struct {
	Var *Var
	Val Expr
}

// Store schreibt einen Skalar nach Adresse+Off.
type Store struct {
	Addr Expr
	Off  int64
	Mem  MemType
	Val  Expr
}

// Copy kopiert N Bytes (memory.copy, Überlappung erlaubt).
type Copy struct {
	Dst, Src Expr
	N        Expr
}

// Fill füllt N Bytes mit Val (memory.fill).
type Fill struct {
	Dst, Val, N Expr
}

// StackCopy kopiert einen Wertparameter array of T auf den Stack (Etappe
// 46): N Byte belegen, den Inhalt der übergebenen Adresse von Var (Indirect,
// Parameter der Funktion) dorthin kopieren und Var auf die Kopie zeigen
// lassen. Freigegeben wird mit dem Frame. Reicht der Stack nicht, bricht das
// Programm mit 202 an der Deklaration der Routine ab. Steht nur am Anfang
// des Rumpfs, vor jeder Anweisung; N liest nur Wertparameter.
type StackCopy struct {
	Var *Var
	N   Expr
}

// SetOpKind ist eine Mengenoperation.
type SetOpKind int

// Mengenoperationen.
const (
	SetUnion SetOpKind = iota
	SetInter
	SetDiff
)

// SetOp verknüpft die 32-Byte-Mengen A und B nach Dst (v128).
type SetOp struct {
	Op        SetOpKind
	Dst, A, B Expr
}

// Grow vergrößert den Speicher um Pages Seiten; Dst erhält die alte Größe
// oder -1 (memory.grow).
type Grow struct {
	Pages Expr
	Dst   *Var
}

// Syscall ist ein Systemaufruf unter Linux (Etappe 55): Nummer Nr, bis zu
// sechs Argumente (je in der Breite von Integer des Ziels); Dst erhält das
// Ergebnis des Kernels (−4095..−1 = −errno). Er ruft nie in Pascal-Code
// zurück und bricht nicht ab; er kann aber Speicher beschreiben (read).
type Syscall struct {
	Nr   Expr
	Args []Expr
	Dst  *Var
}

// Pos ist eine Quelltextstelle: Index in Module.Files und Zeile.
type Pos struct{ File, Line int }

// Line markiert den Anfang einer Anweisung (bzw. einer Schleifenbedingung)
// an der Stelle Pos. Sie erzeugt keinen Code; PlacePos setzt daraus SetPos,
// wo eine Stelle gebraucht wird (Etappe 33). ID ist die Nummer der Stelle
// (nur mit PosOptions.HardwarePC, sonst 0; Etappe 34).
type Line struct {
	Pos Pos
	ID  int
}

// Call ruft eine Funktion auf; Dst nimmt ein skalares Ergebnis auf. Pos ist
// die Stelle des Aufrufs (ohne Optimierung danach wieder vorgemerkt).
type Call struct {
	Fn   *Func
	Args []Expr
	Dst  *Var
	Pos  Pos
}

// FuncSig ist die WASM-Signatur eines indirekten Aufrufs (prozedurale
// Typen, TP 5.0). Gleiche Signaturen teilen sich ein Objekt (Module.Sig).
type FuncSig struct {
	Params, Results []ValType
	Cdecl           bool // win32: der Aufrufer räumt die Argumente ab (Etappe 25); linux64: System V (Etappe 56)
}

// CallIndirect ruft den prozeduralen Wert Index auf (wasip1:
// call_indirect mit dem Tabellenindex, win32: Code-Adresse). Index ist ein
// Hilfswert, der vor den Argumenten berechnet wird.
type CallIndirect struct {
	Sig   *FuncSig
	Index Expr
	Args  []Expr
	Dst   *Var
	Pos   Pos
}

func (c CallIndirect) String() string {
	return callString(c.Dst, "indirect["+c.Index.String()+"]", c.Args)
}

// Host ist eine importierte Funktion.
type Host struct {
	Module, Name string
	Params       []ValType
	Result       []ValType
	Cdecl        bool // win32: der Aufrufer räumt die Argumente ab (Etappe 25)
	// Quiet: in der System-Unit deklariert; ruft nie in Pascal-Code zurück
	// und lässt die vorgemerkte Stelle unverändert (Etappe 33).
	Quiet bool
}

// HostCall ruft eine importierte Funktion auf; Pos ist die Stelle des
// Aufrufs.
type HostCall struct {
	Fn   *Host
	Args []Expr
	Dst  *Var
	Pos  Pos
}

func (s Set) String() string { return fmt.Sprintf("%s := %s", s.Var.Name, s.Val) }
func (s Store) String() string {
	return fmt.Sprintf("store%d(%s+%d) := %s", s.Mem, s.Addr, s.Off, s.Val)
}
func (c Copy) String() string { return fmt.Sprintf("copy(%s, %s, %s)", c.Dst, c.Src, c.N) }
func (f Fill) String() string { return fmt.Sprintf("fill(%s, %s, %s)", f.Dst, f.Val, f.N) }
func (s StackCopy) String() string {
	return fmt.Sprintf("%s := stackcopy(%s)", s.Var.Name, s.N)
}
func (s SetOp) String() string { return fmt.Sprintf("setop%d(%s, %s, %s)", s.Op, s.Dst, s.A, s.B) }
func (g Grow) String() string  { return fmt.Sprintf("%s := grow(%s)", g.Dst.Name, g.Pages) }
func (c Syscall) String() string {
	return callString(c.Dst, "syscall", append([]Expr{c.Nr}, c.Args...))
}
func (l Line) String() string { return fmt.Sprintf("line %d:%d", l.Pos.File, l.Pos.Line) }
func (c Call) String() string { return callString(c.Dst, c.Fn.Name, c.Args) }
func (c HostCall) String() string {
	return callString(c.Dst, c.Fn.Module+"."+c.Fn.Name, c.Args)
}

func callString(dst *Var, name string, args []Expr) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a.String()
	}
	s := name + "(" + strings.Join(parts, ", ") + ")"
	if dst != nil {
		s = dst.Name + " := " + s
	}
	return s
}

// ---------------------------------------------------------------------------
// Blöcke und Funktionen

// Term ist der Abschluss eines Basisblocks.
type Term interface{ String() string }

// Jump springt nach To.
type Jump struct{ To *Block }

// Branch verzweigt nach Then, wenn Cond ungleich 0 ist, sonst nach Else.
type Branch struct {
	Cond       Expr
	Then, Else *Block
}

// Switch springt nach Targets[Sel - Lo], wenn Sel - Lo (vorzeichenlos, in
// der Breite von Sel) kleiner als len(Targets) ist, sonst nach Default
// (case mit Sprungtabelle, Etappe 45).
type Switch struct {
	Sel     Expr     // I32 oder I64
	Lo      int64    // kleinste Marke (Bitmuster bei LongWord und QWord)
	Targets []*Block // ein Eintrag je Wert Lo .. Lo+len-1
	Default *Block
}

// Return verlässt die Funktion (mit dem Wert der Ergebnisvariable).
type Return struct{}

// Unreachable beendet einen Block, der nie fortgesetzt wird (nach Halt).
type Unreachable struct{}

// Trap bricht mit dem Laufzeitfehler Code (oder dem Wert von CodeVar) an
// der Stelle Pos ab (Nummer PosID, von PlacePos vergeben). KeepPos: die
// vorgemerkte Stelle des Aufrufers behalten (Fehler in der Laufzeit).
type Trap struct {
	Code    int
	CodeVar *Var
	Pos     Pos
	PosID   int
	KeepPos bool
}

func (j Jump) String() string { return fmt.Sprintf("jump b%d", j.To.ID) }
func (b Branch) String() string {
	return fmt.Sprintf("branch %s b%d b%d", b.Cond, b.Then.ID, b.Else.ID)
}
func (s Switch) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "switch %s", s.Sel)
	for i := 0; i < len(s.Targets); {
		j := i + 1
		for j < len(s.Targets) && s.Targets[j] == s.Targets[i] {
			j++
		}
		if s.Targets[i] != s.Default {
			fmt.Fprintf(&b, " %d", s.Lo+int64(i))
			if j > i+1 {
				fmt.Fprintf(&b, "..%d", s.Lo+int64(j-1))
			}
			fmt.Fprintf(&b, ":b%d", s.Targets[i].ID)
		}
		i = j
	}
	fmt.Fprintf(&b, " else b%d", s.Default.ID)
	return b.String()
}
func (Return) String() string      { return "return" }
func (Unreachable) String() string { return "unreachable" }
func (t Trap) String() string      { return fmt.Sprintf("trap %d", t.Code) }

// Block ist ein Basisblock. PosID ist die am Anfang gewünschte Stelle (nur
// mit PosOptions.HardwarePC, Etappe 34): eine Nummer, 0 bei
// widersprüchlichen Stellen der Vorgänger, PosCaller vor der ersten
// Markierung der Routine.
type Block struct {
	ID     int
	Instrs []Instr
	Term   Term
	PosID  int
}

// Succs liefert die Nachfolger (bei Switch ohne Doppelte, in der Reihenfolge
// ihres ersten Auftretens in der Tabelle, Default zuletzt).
func (b *Block) Succs() []*Block {
	switch t := b.Term.(type) {
	case Jump:
		return []*Block{t.To}
	case Branch:
		return []*Block{t.Then, t.Else}
	case Switch:
		return t.succs()
	}
	return nil
}

func (s Switch) succs() []*Block {
	var out []*Block
	seen := map[*Block]bool{s.Default: true}
	for _, b := range s.Targets {
		if !seen[b] {
			seen[b] = true
			out = append(out, b)
		}
	}
	return append(out, s.Default)
}

// Func ist eine übersetzte Prozedur, Funktion oder das Hauptprogramm.
type Func struct {
	Name string
	// Display ist der Name in Laufzeitfehlermeldungen; Pos die Deklaration,
	// PosID ihre Nummer in Module.Positions (für Fehler 202 im Prolog;
	// 0 bei Routinen der Laufzeit).
	Display string
	Pos     Pos
	PosID   int
	Proc    *types.Proc // nil beim Hauptprogramm
	// Parent ist die umschließende Funktion bei verschachtelten Prozeduren.
	// Dann ist StaticLink der versteckte erste Parameter: die Frame-Adresse
	// von Parent. Er liegt immer im Frame, damit tiefere Ebenen ihn finden.
	Parent     *Func
	StaticLink *Var
	// HasNested: Es gibt innere Prozeduren; die Funktion braucht einen Frame.
	HasNested bool
	// RTL: Routine der System-Unit; sie lässt die vorgemerkte Quelltextstelle
	// unverändert, damit Fehler darin die Anweisung des Aufrufers nennen.
	RTL bool
	// Host: Die Funktion ist der Import selbst (external-Routine in der
	// Funktionstabelle, Etappe 17); sie hat keinen Rumpf und steht nur in
	// Module.Table.
	Host *Host
	// Conv ist die Aufrufkonvention (stdcall/cdecl, Etappe 25). Unter win32
	// kommen Single und Comp dann im Format der Grenze (4 Byte Single, Comp
	// als Int64), und bei cdecl räumt der Aufrufer die Argumente ab.
	Conv types.CallConv
	// HasGoto: Der Kontrollfluss kann irreduzibel sein; die Funktion wird als
	// Dispatch-Schleife übersetzt.
	HasGoto bool
	// HasStackCopy: Der Rumpf enthält StackCopy; die Funktion braucht einen
	// Frame, und ihr Stackzeiger liegt nicht fest unter der Frame-Adresse.
	HasStackCopy bool
	Params       []*Var // WASM-Parameter in Reihenfolge
	// Result ist die Ergebnisvariable: skalar → Rückgabewert; Aggregat →
	// Indirect über den versteckten ersten Parameter.
	Result *Var
	Vars   []*Var // alle Variablen der Funktion (auch Parameter und Hilfswerte)
	Blocks []*Block
	Entry  *Block
}

// NewBlock legt einen Block an.
func (f *Func) NewBlock() *Block {
	b := &Block{ID: len(f.Blocks)}
	f.Blocks = append(f.Blocks, b)
	return b
}

// NewVar legt eine Variable der Funktion an.
func (f *Func) NewVar(v *Var) *Var {
	v.Owner = f
	f.Vars = append(f.Vars, v)
	return v
}

// ResultVT liefert den WASM-Ergebnistyp oder false bei Prozeduren und
// Aggregat-Ergebnissen.
func (f *Func) ResultVT() (ValType, bool) {
	if f.Result == nil || !f.Result.Scalar {
		return 0, false
	}
	return f.Result.VT, true
}

// String gibt die Funktion lesbar aus (für Tests und Fehlersuche).
func (f *Func) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "func %s(", f.Name)
	for i, p := range f.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(p.Name)
	}
	b.WriteString(")\n")
	for _, blk := range f.Blocks {
		fmt.Fprintf(&b, "b%d:\n", blk.ID)
		for _, in := range blk.Instrs {
			fmt.Fprintf(&b, "  %s\n", in)
		}
		fmt.Fprintf(&b, "  %s\n", blk.Term)
	}
	return b.String()
}

// DefaultDataBase ist die Adresse des Datensegments unter wasip1; darunter
// liegt die freie Seite für nil (PLAN.md, Speicheraufteilung). Andere Ziele
// geben ihre Adresse über Options.DataBase vor (win32: Anfang des
// Datenabschnitts der .exe, Etappe 23).
const DefaultDataBase = 65536

// Module ist das übersetzte Programm.
type Module struct {
	Layout  *types.Layout // Ziel-Layout (Zeigergröße, Integer, Cardinal …)
	PtrSize int64         // Zeigergröße in Byte (4 oder 8)
	AddrVT  ValType       // Werttyp für Adressen (I32 oder I64)
	AddrMem MemType       // Speichertyp für Adressen (MemI32 oder MemI64)
	Files   []string      // Dateinamen für Pos.File
	Funcs   []*Func       // alle Funktionen; Main ist enthalten
	Main    *Func
	Globals []*Var // im Datensegment bzw. BSS, Offset = absolute Adresse
	// DataBase ist die Adresse des Datensegments (Options.DataBase); alle
	// Adressen von Daten stehen als absolute Konstanten in der IR.
	DataBase int64
	Data     []byte // Inhalt des Datensegments ab DataBase (initialisierte Daten)
	// BSS: nicht initialisierte globale Variablen ab BSSBase (hinter Data,
	// auf 16 ausgerichtet), BSSSize Byte. Sie stehen nicht im Modul; frischer
	// WASM-Speicher ist ohnehin 0.
	BSSBase, BSSSize int64
	StackSize        int64
	// ErrorExit (rtl: _ErrorExit) beendet das Programm nach einem
	// Laufzeitfehler über die Exit-Prozeduren; der Host ruft sie über den
	// Export _exit. nil ohne System-Unit.
	ErrorExit *Func
	// Nur native Ziele (win32 seit Etappe 26, linux64 seit Etappe 55):
	// ErrorTrap (rtl: _ErrorTrap(Code)) meldet einen Laufzeitfehler an der
	// vorgemerkten Stelle; RtPos nimmt die Stellennummer auf (wie das Global
	// __rt_pos unter wasip1, Etappe 33), RtNames die Adresse der
	// Namentabelle des Codegenerators.
	ErrorTrap      *Func
	RtPos, RtNames *Var
	// StartSP (nur Linux, Etappe 55; rtl: _StartSP) nimmt beim Start den
	// Stapelzeiger des Kernels auf: argc, argv, envp.
	StartSP *Var
	// StackGuard (nur Linux, Etappe 56; rtl: _StackGuard) nimmt die Adresse
	// der Schutzseite unter dem eigenen Stapel auf: Ein Zugriff darauf ist
	// Laufzeitfehler 202.
	StackGuard *Var
	// Positions ist die Stellentabelle (Etappe 33): Nummer i+1 ist
	// Positions[i]; PosID legt Einträge an.
	Positions []PosEntry
	posIndex  map[posKey]int
	// Table ist die Funktionstabelle für prozedurale Typen: Table[i] hat den
	// Index i+1, Index 0 ist nil. Ein Eintrag mit Host ist der Import selbst
	// (external-Routine) und steht nicht in Funcs.
	Table []*Func
	// CodeRefs sind die Adressen der prozeduralen Werte im Datensegment
	// (typisierte Konstanten, initialisierte Variablen, VMTs): Dort steht
	// der Tabellenindex, den win32 durch die Code-Adresse ersetzt.
	CodeRefs []int64
	// Sigs sind die Signaturen indirekter Aufrufe, nach SigKey.
	Sigs map[string]*FuncSig
}

// SigKey ist der Schlüssel einer WASM-Signatur für Module.Sigs.
func SigKey(params, results []ValType) string {
	b := make([]byte, 0, len(params)+len(results)+1)
	for _, p := range params {
		b = append(b, byte('0'+p))
	}
	b = append(b, ':')
	for _, r := range results {
		b = append(b, byte('0'+r))
	}
	return string(b)
}

// WasmSig liefert Parameter- und Ergebnistypen der Funktion f in WASM.
func (m *Module) WasmSig(f *Func) (params, results []ValType) {
	addr := I32
	if m != nil {
		addr = m.AddrVT
	}
	for _, p := range f.Params {
		if p.Storage == Indirect {
			params = append(params, addr)
		} else {
			params = append(params, p.VT)
		}
	}
	if vt, ok := f.ResultVT(); ok {
		results = []ValType{vt}
	}
	return params, results
}
