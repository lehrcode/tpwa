// Package types enthält das Typsystem von TPWA: Typen mit Größen und
// Ausrichtung nach dem Speichermodell aus PLAN.md, Konstantenwerte, Symbole
// und Scopes.
//
// Typidentität ist Objektidentität: Jeder Typausdruck im Quelltext erzeugt ein
// neues Typobjekt, ein Typbezeichner liefert das Objekt seiner Deklaration.
// Das entspricht der Namensäquivalenz von Turbo Pascal.
package types

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Type ist ein Pascal-Typ.
type Type interface {
	// String liefert den Namen oder, bei anonymen Typen, die Struktur.
	String() string
	// Size ist die Größe im linearen Speicher in Byte.
	Size() int64
	// Align ist die Ausrichtung im Speicher.
	Align() int64
}

// named ist in alle zusammengesetzten Typen eingebettet und trägt den Namen
// der ersten Typdeklaration, die den Typ benennt.
type named struct{ name string }

// SetName benennt einen anonymen Typ; ein vorhandener Name bleibt.
func (n *named) SetName(s string) {
	if n.name == "" {
		n.name = s
	}
}

// Name liefert den Namen oder "".
func (n *named) Name() string { return n.name }

// Nameable ist ein Typ, der durch eine Typdeklaration benannt werden kann.
type Nameable interface {
	Type
	SetName(string)
	Name() string
}

// ---------------------------------------------------------------------------
// Einfache Typen

// BasicKind unterscheidet die vordefinierten einfachen Typen.
type BasicKind int

// Vordefinierte einfache Typen.
const (
	KBoolean  BasicKind = iota
	KLongBool           // Etappe 29
	KChar
	KWideChar
	KShortInt
	KByte
	KSmallInt
	KLongInt // 32 Bit; Integer auf 32-Bit-Zielen (Etappe 35)
	KWord
	KLongWord // 32 Bit; Cardinal auf 32-Bit-Zielen (Etappe 35)
	KInt64
	KQWord // 64 Bit ohne Vorzeichen (Etappe 35); Cardinal unter Layout64
	KReal
	KSingle
	KDouble
	KExtended
	KComp
)

// Basic ist ein vordefinierter einfacher Typ.
type Basic struct {
	Kind   BasicKind
	name   string
	size   int64
	Lo, Hi int64 // Wertebereich bei Ordinaltypen
}

func (b *Basic) String() string { return b.name }
func (b *Basic) Size() int64    { return b.size }
func (b *Basic) Align() int64   { return b.size }

// IsInteger meldet Ganzzahltypen.
func (b *Basic) IsInteger() bool { return b.Kind >= KShortInt && b.Kind <= KQWord }

// IsReal meldet Gleitkommatypen.
func (b *Basic) IsReal() bool { return b.Kind >= KReal }

// Vordefinierte Typen. Grundtypen sind nur die festen Typen; Integer und
// Cardinal sind zweite Namen, je nach Layout für LongInt und LongWord (32
// Bit) bzw. Int64 und QWord (Layout64, Etappe 35). SmallInt und Word
// belegen wie in TP 2 Byte.
var (
	Boolean  = &Basic{Kind: KBoolean, name: "Boolean", size: 1, Lo: 0, Hi: 1}
	LongBool = &Basic{Kind: KLongBool, name: "LongBool", size: 4, Lo: 0, Hi: 1}
	Char     = &Basic{Kind: KChar, name: "Char", size: 1, Lo: 0, Hi: 255}
	WideChar = &Basic{Kind: KWideChar, name: "WideChar", size: 2, Lo: 0, Hi: 0xFFFF}
	ShortInt = &Basic{Kind: KShortInt, name: "ShortInt", size: 1, Lo: -128, Hi: 127}
	Byte     = &Basic{Kind: KByte, name: "Byte", size: 1, Lo: 0, Hi: 255}
	SmallInt = &Basic{Kind: KSmallInt, name: "SmallInt", size: 2, Lo: -32768, Hi: 32767}
	LongInt  = &Basic{Kind: KLongInt, name: "LongInt", size: 4, Lo: MinLongInt, Hi: MaxLongInt}
	Word     = &Basic{Kind: KWord, name: "Word", size: 2, Lo: 0, Hi: 65535}
	LongWord = &Basic{Kind: KLongWord, name: "LongWord", size: 4, Lo: 0, Hi: MaxLongWord}
	Int64    = &Basic{Kind: KInt64, name: "Int64", size: 8, Lo: math.MinInt64, Hi: math.MaxInt64}
	// QWord ist 64 Bit ohne Vorzeichen (Etappe 35). Hi ist der größte Wert
	// als Bitmuster (-1); Bereichsprüfungen über InRange.
	QWord    = &Basic{Kind: KQWord, name: "QWord", size: 8, Lo: 0, Hi: -1}
	Real     = &Basic{Kind: KReal, name: "Real", size: 8}
	Single   = &Basic{Kind: KSingle, name: "Single", size: 4}
	Double   = &Basic{Kind: KDouble, name: "Double", size: 8}
	Extended = &Basic{Kind: KExtended, name: "Extended", size: 8}
	Comp     = &Basic{Kind: KComp, name: "Comp", size: 8}
)

// Grenzen von LongInt (und Integer).
const (
	MinLongInt = -1 << 31
	MaxLongInt = 1<<31 - 1
)

// MaxLongWord ist der größte Wert von LongWord (Etappe 27).
const MaxLongWord = 1<<32 - 1

// MaxStructSize ist die größte erlaubte Struktur (2 GB, PLAN.md Größengrenzen).
const MaxStructSize = 1<<31 - 1

// Layout beschreibt die plattformabhängigen Größen und Typen eines Ziels
// (32-Bit oder 64-Bit). Ein Layout ist unveränderlich, damit mehrere
// Übersetzungen nebenläufig laufen können.
type Layout struct {
	PtrSize       int64    // Zeigergröße in Byte (4 oder 8)
	PtrAlign      int64    // Zeigerausrichtung in Byte (4 oder 8)
	Integer       *Basic   // Integer: 32 Bit LongInt, 64 Bit Int64 (Etappe 35)
	Cardinal      *Basic   // Cardinal: 32 Bit LongWord, 64 Bit QWord (Etappe 35)
	MaxStructSize int64    // größte erlaubte Struktur in Byte
	FileRecSize   int64    // Größe von _TFileRec in rtl/system.pas
	TextRecSize   int64    // Größe von _TTextRec in rtl/system.pas
	FileAlign     int64    // Ausrichtung von File/Text
	PointerType   *Pointer // vordefinierter Typ Pointer dieses Layouts
	Text          *File    // vordefinierter Typ Text dieses Layouts
}

// Layout32 ist das Ziel-Layout für 32-Bit-Ziele (wasip1, win32).
var Layout32 = &Layout{
	PtrSize:       4,
	PtrAlign:      4,
	Integer:       LongInt,
	Cardinal:      LongWord,
	MaxStructSize: MaxStructSize,
	FileRecSize:   FileRecSize,
	TextRecSize:   TextRecSize,
	FileAlign:     4,
	PointerType:   PointerType,
	Text:          Text,
}

var (
	pointerType64 = &Pointer{named: named{name: "Pointer"}, PtrSize: 8}
	textType64    = &File{Text: true, named: named{name: "Text"}}
)

// Layout64 ist das vorbereitete Ziel-Layout für 64-Bit-Ziele (Memory64, AMD64).
var Layout64 = &Layout{
	PtrSize:       8,
	PtrAlign:      8,
	Integer:       Int64,
	Cardinal:      QWord,
	MaxStructSize: MaxStructSize,
	FileRecSize:   288,
	TextRecSize:   560,
	FileAlign:     8,
	PointerType:   pointerType64,
	Text:          textType64,
}

func init() {
	textType64.Layout = Layout64
}

// ---------------------------------------------------------------------------
// Aufzählungen und Teilbereiche

// Enum ist ein Aufzählungstyp. Values[i] ist der Wert von Names[i]: ohne
// feste Werte i, mit festen Werten (Delphi 6, Etappe 29) beliebig, auch
// doppelt oder negativ; Lo und Hi sind der kleinste und der größte Wert.
type Enum struct {
	named
	Names    []string
	Values   []int64
	Lo, Hi   int64
	Explicit bool // mindestens ein fester Wert
}

func (e *Enum) String() string {
	if e.name != "" {
		return e.name
	}
	return e.Structure()
}

// Structure schreibt die Aufzählung aus, mit festen Werten als Name = Wert.
func (e *Enum) Structure() string {
	parts := make([]string, len(e.Names))
	for i, n := range e.Names {
		parts[i] = n
		if e.Explicit {
			parts[i] = fmt.Sprintf("%s = %d", n, e.Values[i])
		}
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

// Size richtet sich wie bei Teilbereichen nach dem Wertebereich: 1 Byte,
// wenn alle Werte in 0..255 oder -128..127 passen, 2 Byte in 0..65535 oder
// -32768..32767, sonst 4 (ohne feste Werte wie in TP).
func (e *Enum) Size() int64 {
	switch {
	case (e.Lo >= 0 && e.Hi <= 255) || (e.Lo >= -128 && e.Hi <= 127):
		return 1
	case (e.Lo >= 0 && e.Hi <= 65535) || (e.Lo >= -32768 && e.Hi <= 32767):
		return 2
	}
	return 4
}
func (e *Enum) Align() int64 { return e.Size() }

// Subrange ist ein Teilbereich lo..hi eines Ordinaltyps.
type Subrange struct {
	named
	Base   Type // Basic (ordinal) oder Enum, nie selbst ein Subrange
	Lo, Hi int64
}

func (s *Subrange) String() string {
	if s.name != "" {
		return s.name
	}
	return fmt.Sprintf("%s..%s", FormatOrd(s.Base, s.Lo), FormatOrd(s.Base, s.Hi))
}

// Size richtet sich wie in TP nach dem Wertebereich (PLAN.md): 1 Byte, wenn
// alle Werte in 0..255 oder -128..127 passen, 2 Byte in 0..65535 oder
// -32768..32767, sonst 4.
func (s *Subrange) Size() int64 {
	switch {
	case (s.Lo >= 0 && s.Hi <= 255) || (s.Lo >= -128 && s.Hi <= 127):
		return 1
	case (s.Lo >= 0 && s.Hi <= 65535) || (s.Lo >= -32768 && s.Hi <= 32767):
		return 2
	}
	return 4
}
func (s *Subrange) Align() int64 { return s.Size() }

// FormatOrd schreibt einen Ordinalwert des Typs t lesbar.
func FormatOrd(t Type, v int64) string {
	switch t := Underlying(t).(type) {
	case *Enum:
		for i, x := range t.Values {
			if x == v {
				return t.Names[i]
			}
		}
	case *Basic:
		switch t.Kind {
		case KChar:
			if v >= 32 && v < 127 && v != '\'' {
				return fmt.Sprintf("'%c'", rune(v))
			}
			return fmt.Sprintf("#%d", v)
		case KWideChar:
			if v >= 32 && v < 127 && v != '\'' {
				return fmt.Sprintf("'%c'", rune(v))
			}
			return fmt.Sprintf("#$%04X", v)
		case KQWord:
			return strconv.FormatUint(uint64(v), 10)
		case KBoolean, KLongBool:
			if v == 0 {
				return "False"
			}
			return "True"
		}
	}
	return fmt.Sprint(v)
}

// ---------------------------------------------------------------------------
// Strings, Mengen, Arrays, Records

// String ist string[Max]; im Speicher immer 256 Byte (PLAN.md).
type String struct {
	named
	Max int64
}

func (s *String) String() string {
	if s.name != "" {
		return s.name
	}
	if s.Max == 255 {
		return "string"
	}
	return fmt.Sprintf("string[%d]", s.Max)
}
func (s *String) Size() int64  { return 256 }
func (s *String) Align() int64 { return 1 }

// StringType ist der Typ string (= string[255]).
// Der Name steht fest, damit SetName bei type T = string nichts ändert.
var StringType = &String{named: named{name: "string"}, Max: 255}

// OpenString ist der Typ hinter dem Bezeichner OpenString (TP 7, Etappe 47).
// Er steht nur in Parameterlisten und wird dort zu StringType.
var OpenString = &String{named: named{name: "OpenString"}, Max: 255}

// Set ist set of Elem; im Speicher immer 32 Byte (256 Bit).
type Set struct {
	named
	Packed bool
	Elem   Type // Ordinaltyp mit Werten in 0..255; nil für die leere Menge []
}

func (s *Set) String() string {
	if s.name != "" {
		return s.name
	}
	if s.Elem == nil {
		return "set of ()"
	}
	return "set of " + s.Elem.String()
}
func (s *Set) Size() int64  { return 32 }
func (s *Set) Align() int64 { return 4 }

// Array ist array[Index] of Elem; mehrdimensionale Arrays sind verschachtelt.
type Array struct {
	named
	Packed bool
	Index  Type // Ordinaltyp
	Lo, Hi int64
	Elem   Type
}

func (a *Array) String() string {
	if a.name != "" {
		return a.name
	}
	p := ""
	if a.Packed {
		p = "packed "
	}
	return fmt.Sprintf("%sarray[%s] of %s", p, a.Index, a.Elem)
}

// Len ist die Zahl der Elemente.
func (a *Array) Len() int64      { return a.Hi - a.Lo + 1 }
func (a *Array) Size() int64     { return a.Len() * a.Elem.Size() }
func (a *Array) Align() int64    { return a.Elem.Align() }
func (a *Array) ElemSize() int64 { return a.Elem.Size() }

// OpenArray ist der Typ eines offenen Array-Parameters (array of T, TP 7,
// Etappe 46). Er kommt nur bei Parametern vor; wie viele Elemente es sind,
// steht erst zur Laufzeit fest. Jede Deklaration hat ein eigenes Objekt,
// verglichen wird mit Identical.
type OpenArray struct {
	Elem Type
}

func (a *OpenArray) String() string { return "array of " + a.Elem.String() }

// Size ist -1: Ein offenes Array hat keine feste Größe (SizeOf rechnet zur
// Laufzeit). Niemand darf damit Speicher anlegen oder Größen vergleichen.
func (a *OpenArray) Size() int64  { return -1 }
func (a *OpenArray) Align() int64 { return a.Elem.Align() }

// Identical meldet, ob a und b als Parametertypen derselbe Typ sind.
func Identical(a, b Type) bool {
	if a == b {
		return true
	}
	x, ok := a.(*OpenArray)
	y, ok2 := b.(*OpenArray)
	return ok && ok2 && x.Elem == y.Elem
}

// Field ist ein Recordfeld mit Offset.
type Field struct {
	Name    string // normalisiert
	Text    string // Schreibweise der Deklaration
	Type    Type
	Offset  int64
	Variant int // 0: fester Teil, sonst Nummer des Variantenzweigs (für die Ausgabe)
	// Private: Feld eines Objekttyps im Abschnitt private (Etappe 22), nur in
	// Module (Unit bzw. Programm des Typs) sichtbar.
	Private bool
	Module  any
}

// Record ist ein Record; variante Teile überlagern sich wie eine Union.
type Record struct {
	named
	Packed bool
	Fields []*Field
	size   int64
	align  int64
}

func (r *Record) String() string {
	if r.name != "" {
		return r.name
	}
	var parts []string
	for _, f := range r.Fields {
		parts = append(parts, f.Text+": "+f.Type.String())
	}
	return "record " + strings.Join(parts, "; ") + " end"
}
func (r *Record) Size() int64  { return r.size }
func (r *Record) Align() int64 { return r.align }

// Field sucht ein Feld nach normalisiertem Namen.
func (r *Record) Field(name string) *Field {
	for _, f := range r.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// SetLayout setzt Größe und Ausrichtung (berechnet vom Checker).
func (r *Record) SetLayout(size, align int64) { r.size, r.align = size, align }

// AlignTo rundet off auf ein Vielfaches von align auf.
func AlignTo(off, align int64) int64 {
	if align <= 1 {
		return off
	}
	return (off + align - 1) / align * align
}

// ---------------------------------------------------------------------------
// Objekte (Etappe 22, Turbo Pascal 5.5/6.0)

// MethodKind unterscheidet Methoden.
type MethodKind int

// Arten von Methoden.
const (
	MProcedure MethodKind = iota
	MFunction
	MConstructor
	MDestructor
)

// Method ist eine Methode eines Objekttyps. Proc trägt Signatur und Rumpf;
// Owner ist der Typ, der sie deklariert.
type Method struct {
	Name    string // normalisiert
	Text    string
	Kind    MethodKind
	Proc    *Proc
	Owner   *Object
	Virtual bool
	Slot    int // Index in der VMT, -1 bei statischen Methoden
	Private bool
}

// Object ist ein Objekttyp. Fields enthält auch die Felder der Vorfahren
// (dieselben Feld-Objekte, sie liegen als Präfix an denselben Offsets);
// Methods nur die eigenen, Method sucht auch bei den Vorfahren.
type Object struct {
	named
	Parent  *Object
	Fields  []*Field
	Methods []*Method
	// VMTOffset ist der Offset des VMT-Felds, -1 ohne VMT. Es liegt hinter
	// den Feldern des ersten Typs der Kette mit virtuellen Methoden oder
	// Konstruktor (TP-Regel), Nachfahren übernehmen es.
	VMTOffset int64
	// Virtuals sind die Einträge der VMT in Reihenfolge der Slots: die
	// geerbten (gegebenenfalls überschrieben), danach die neuen.
	Virtuals []*Method
	// Module ist die Unit bzw. das Programm der Deklaration (für private).
	Module any
	size   int64
	align  int64
}

func (o *Object) String() string {
	if o.name != "" {
		return o.name
	}
	return "object"
}
func (o *Object) Size() int64  { return o.size }
func (o *Object) Align() int64 { return o.align }

// SetLayout setzt Größe und Ausrichtung (berechnet vom Checker).
func (o *Object) SetLayout(size, align int64) { o.size, o.align = size, align }

// Field sucht ein Feld (auch geerbt) nach normalisiertem Namen.
func (o *Object) Field(name string) *Field {
	for _, f := range o.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// Method sucht eine Methode beim Typ und seinen Vorfahren; der nächste
// Vorfahr gewinnt.
func (o *Object) Method(name string) *Method {
	for t := o; t != nil; t = t.Parent {
		for _, m := range t.Methods {
			if m.Name == name {
				return m
			}
		}
	}
	return nil
}

// HasVMT meldet, ob der Typ ein VMT-Feld hat.
func (o *Object) HasVMT() bool { return o.VMTOffset >= 0 }

// IsDescendant meldet, ob o gleich anc oder ein Nachfahr davon ist.
func (o *Object) IsDescendant(anc *Object) bool {
	for t := o; t != nil; t = t.Parent {
		if t == anc {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Zeiger und Dateien

// Pointer ist ^Elem; Elem nil ist der untypisierte Typ Pointer. Elem kann bei
// Vorwärtsverweisen im type-Teil zunächst nil sein und wird nachgetragen.
// PtrSize 0 bedeutet 4 Byte (Layout32).
type Pointer struct {
	named
	Elem    Type
	PtrSize int64
}

func (p *Pointer) String() string {
	if p.name != "" {
		return p.name
	}
	if p.Elem == nil {
		return "Pointer"
	}
	return "^" + p.Elem.String()
}
func (p *Pointer) Size() int64 {
	if p.PtrSize > 0 {
		return p.PtrSize
	}
	return 4
}
func (p *Pointer) Align() int64 { return p.Size() }

// PointerType ist der vordefinierte untypisierte Zeigertyp Pointer.
var PointerType = &Pointer{named: named{name: "Pointer"}}

// NilType ist der Typ von nil.
type NilType struct{}

func (NilType) String() string { return "nil" }
func (NilType) Size() int64    { return 4 }
func (NilType) Align() int64   { return 4 }

// Nil ist der Typ der Konstante nil.
var Nil Type = NilType{}

// Größen der Laufzeit-Records für Dateien; sie müssen zu TFileRec und
// TTextRec in rtl/system.pas passen (geprüft in den Tests des Compilers).
const (
	FileRecSize = 272 // Handle, Mode, RecSize, Reserve, Name
	TextRecSize = 536 // Handle, Mode, BufPos, BufEnd, Name, BufSize, BufPtr, Puffer mit 256 Byte
)

// File ist file, file of Elem oder Text. Layout nil bedeutet Layout32.
type File struct {
	named
	Packed bool
	Text   bool
	Elem   Type // nil bei untypisierten Dateien und Text
	Layout *Layout
}

func (f *File) String() string {
	switch {
	case f.name != "":
		return f.name
	case f.Text:
		return "Text"
	case f.Elem == nil:
		return "file"
	}
	return "file of " + f.Elem.String()
}
func (f *File) Size() int64 {
	l := f.Layout
	if l == nil {
		l = Layout32
	}
	if f.Text {
		return l.TextRecSize
	}
	return l.FileRecSize
}
func (f *File) Align() int64 {
	if f.Layout != nil {
		return f.Layout.FileAlign
	}
	return Layout32.FileAlign
}

// Text ist der vordefinierte Typ Text.
var Text = &File{Text: true, named: named{name: "Text"}}

// ---------------------------------------------------------------------------
// Prozeduren

// ParamMode ist die Übergabeart.
type ParamMode int

// Übergabearten.
const (
	ByValue ParamMode = iota
	ByVar
	ByConst
)

// Param ist ein formaler Parameter. Type ist nil bei untypisierten var-/const-
// Parametern.
type Param struct {
	Name string
	Mode ParamMode
	Type Type
	// Open: offener String-Parameter (OpenString, Etappe 47), ein
	// var-Parameter vom Typ string, der die Maximallänge des Arguments
	// übernimmt; so auch in Var.
	Open bool
	// OpenName: mit dem Bezeichner OpenString deklariert, an der Grenze zu
	// fremdem Code also ein Fehler und nicht einfach eine Adresse.
	OpenName bool
	Var      *Var
}

// HasHigh meldet offene Parameter (Arrays und Strings): Übergeben werden
// Adresse und High.
func (p *Param) HasHigh() bool {
	_, open := p.Type.(*OpenArray)
	return open || p.Open
}

// Signature ist die Parameterliste mit Ergebnistyp (nil bei Prozeduren).
type Signature struct {
	Params []*Param
	Result Type
	Conv   CallConv // Etappe 25
}

// CallConv ist die Aufrufkonvention (stdcall, cdecl, Etappe 25). Unter
// wasip1 ohne Wirkung; prozedurale Werte sind nur bei gleicher Konvention
// zuweisbar.
type CallConv int

// Aufrufkonventionen.
const (
	ConvDefault CallConv = iota
	ConvStdcall
	ConvCdecl
)

// String formatiert die Signatur wie im Quelltext.
func (s *Signature) String() string {
	var b strings.Builder
	if len(s.Params) > 0 {
		b.WriteString("(")
		for i, p := range s.Params {
			if i > 0 {
				b.WriteString("; ")
			}
			switch p.Mode {
			case ByVar:
				b.WriteString("var ")
			case ByConst:
				b.WriteString("const ")
			}
			b.WriteString(p.Name)
			if p.Type != nil {
				b.WriteString(": " + p.Type.String())
			}
		}
		b.WriteString(")")
	}
	if s.Result != nil {
		b.WriteString(": " + s.Result.String())
	}
	return b.String()
}

// ProcType ist ein prozeduraler Typ (procedure(...) bzw. function(...): T,
// TP 5.0). Ein Wert ist der Index der Routine in der WASM-Funktionstabelle
// bzw. eine Code-Adresse unter nativen Zielen, 0 ist nil.
type ProcType struct {
	named
	Sig     *Signature
	IsFunc  bool
	PtrSize int64 // 0 bedeutet 4 Byte (Layout32)
}

func (p *ProcType) String() string {
	if p.name != "" {
		return p.name
	}
	if p.IsFunc {
		return "function" + p.Sig.String()
	}
	return "procedure" + p.Sig.String()
}
func (p *ProcType) Size() int64 {
	if p.PtrSize > 0 {
		return p.PtrSize
	}
	return 4
}
func (p *ProcType) Align() int64 { return p.Size() }

// SameProcSig meldet, ob zwei Signaturen für prozedurale Typen verträglich
// sind: gleiche Zahl, Art und Typen der Parameter, gleicher Ergebnistyp;
// Parameternamen zählen nicht.
func SameProcSig(a, b *Signature) bool {
	if len(a.Params) != len(b.Params) || a.Result != b.Result || a.Conv != b.Conv {
		return false
	}
	for i := range a.Params {
		if a.Params[i].Mode != b.Params[i].Mode || !Identical(a.Params[i].Type, b.Params[i].Type) {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// Hilfsfunktionen

// Underlying liefert bei Teilbereichen den Basistyp, sonst t selbst.
func Underlying(t Type) Type {
	if s, ok := t.(*Subrange); ok {
		return s.Base
	}
	return t
}

// IsOrdinal meldet Ordinaltypen: Ganzzahlen, Char, Boolean, Aufzählungen und
// Teilbereiche.
func IsOrdinal(t Type) bool {
	switch t := Underlying(t).(type) {
	case *Basic:
		return !t.IsReal()
	case *Enum:
		return true
	}
	return false
}

// IsInteger meldet Ganzzahltypen samt deren Teilbereichen.
func IsInteger(t Type) bool {
	b, ok := Underlying(t).(*Basic)
	return ok && b.IsInteger()
}

// IsPChar meldet PChar und gleichwertige Zeiger auf Char (^Char): Für sie
// gilt die erweiterte Syntax von TP 7 (Etappe 19).
func IsPChar(t Type) bool {
	p, ok := t.(*Pointer)
	return ok && p.Elem == Char
}

// IsPWideChar meldet PWideChar und gleichwertige Zeiger auf WideChar
// (Etappe 25): erweiterte Syntax wie PChar, Elemente mit 2 Byte.
func IsPWideChar(t Type) bool {
	p, ok := t.(*Pointer)
	return ok && p.Elem == WideChar
}

// CharPtrElem liefert für PChar, PWideChar und null-basierte Arrays aus
// Char bzw. WideChar den Elementtyp (Char oder WideChar), sonst nil; ptr
// meldet einen Zeiger.
func CharPtrElem(t Type) (elem Type, ptr bool) {
	switch t := t.(type) {
	case *Pointer:
		if t.Elem == Char || t.Elem == WideChar {
			return t.Elem, true
		}
	case *Array:
		if t.Lo == 0 && (t.Elem == Char || t.Elem == WideChar) {
			return t.Elem, false
		}
	}
	return nil, false
}

// IsWideCharArray0 meldet null-basierte WideChar-Arrays (wie PWideChar).
func IsWideCharArray0(t Type) bool {
	el, ptr := CharPtrElem(t)
	return el == WideChar && !ptr
}

// IsCharPtr meldet PChar und PWideChar.
func IsCharPtr(t Type) bool { return IsPChar(t) || IsPWideChar(t) }

// IsZeroCharArray meldet null-basierte Char-Arrays (array[0..N] of Char); sie
// sind mit PChar verträglich.
func IsZeroCharArray(t Type) bool {
	a, ok := t.(*Array)
	return ok && a.Lo == 0 && a.Elem == Char
}

// IsCharArray meldet Arrays aus Char oder WideChar (auch Teilbereichen davon)
// mit höchstens 255 Elementen: Sie gelten wie in TP 7.0 als String-Wert mit
// allen Elementen (Etappe 54), WideChar-Arrays als eigene Erweiterung.
func IsCharArray(t Type) bool {
	a, ok := t.(*Array)
	return ok && a.Len() <= 255 && (Is(a.Elem, Char) || Is(a.Elem, WideChar))
}

// IsInt64 meldet Int64 (und Teilbereiche davon, die es nicht gibt).
func IsInt64(t Type) bool { return Underlying(t) == Int64 }

// IsQWord meldet QWord (64 Bit ohne Vorzeichen, Etappe 35).
func IsQWord(t Type) bool { return Underlying(t) == QWord }

// Is64BitInt meldet 64-Bit-Ganzzahltypen (Int64 und QWord).
func Is64BitInt(t Type) bool {
	u := Underlying(t)
	return u == Int64 || u == QWord
}

// IsBool meldet Boolean und LongBool (Etappe 29).
func IsBool(t Type) bool { return Is(t, Boolean) || Is(t, LongBool) }

// IsLongWord meldet LongWord (Cardinal) und seine Teilbereiche: 32 Bit ohne
// Vorzeichen (Etappe 27).
func IsLongWord(t Type) bool { return Underlying(t) == LongWord }

// IsReal meldet Gleitkommatypen.
func IsReal(t Type) bool {
	b, ok := t.(*Basic)
	return ok && b.IsReal()
}

// IsNumeric meldet Ganzzahl- und Gleitkommatypen.
func IsNumeric(t Type) bool { return IsInteger(t) || IsReal(t) }

// Is meldet, ob t (oder sein Basistyp) der vordefinierte Typ b ist.
func Is(t Type, b *Basic) bool { return Underlying(t) == b }

// IsString meldet String-Typen.
func IsString(t Type) bool { _, ok := t.(*String); return ok }

// Bounds liefert den Wertebereich eines Ordinaltyps.
// InRange meldet, ob der Ordinalwert v im Wertebereich von t liegt. Bei
// QWord ist v das Bitmuster (Hi = -1 passt nicht in int64), jedes liegt im
// Bereich (Etappe 35).
func InRange(t Type, v int64) bool {
	if IsQWord(t) {
		return true
	}
	lo, hi := Bounds(t)
	return v >= lo && v <= hi
}

func Bounds(t Type) (lo, hi int64) {
	switch t := t.(type) {
	case *Subrange:
		return t.Lo, t.Hi
	case *Enum:
		return t.Lo, t.Hi
	case *Basic:
		return t.Lo, t.Hi
	}
	return 0, -1
}
