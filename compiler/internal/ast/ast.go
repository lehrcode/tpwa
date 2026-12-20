// Package ast definiert die Knoten des abstrakten Syntaxbaums.
//
// Der Parser erzeugt den Baum ohne Namensauflösung: Ob a.b ein Recordfeld oder
// ein qualifizierter Bezeichner (Unit.Name) ist und ob f(x) ein Aufruf oder eine
// Typumwandlung ist, entscheidet erst die Typprüfung.
package ast

import (
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/source"
)

// Node ist jeder Knoten des Baums. Pos ist bei Ausdrücken immer der Anfang
// des Ausdrucks (bei a.b, a[i], p^, f(x) und a + b also der Anfang von a).
type Node interface {
	Pos() source.Pos
}

// Base trägt die Position eines Knotens.
type Base struct {
	At source.Pos
}

// Pos liefert die Position des ersten Tokens des Knotens.
func (b Base) Pos() source.Pos { return b.At }

// At erzeugt eine Base für pos.
func At(pos source.Pos) Base { return Base{At: pos} }

// StmtBase ist die Basis aller Anweisungen. IOChecks ist der Zustand von
// {$I+}/{$I-} am Beginn der Anweisung, StrictVarStrings der von {$V+}/{$V-}
// (Etappe 22a).
type StmtBase struct {
	Base
	IOChecks         bool
	StrictVarStrings bool
}

// ---------------------------------------------------------------------------
// Übersetzungseinheiten

// File ist ein Programm oder eine Unit.
type File interface {
	Node
	fileNode()
}

// Program ist ein Hauptprogramm. Name ist nil, wenn die Kopfzeile fehlt.
type Program struct {
	Base
	Name   *Ident
	Params []*Ident // program X(Input, Output); ohne Bedeutung
	Uses   []*Ident
	Block  *Block
}

// Unit ist eine Unit mit Interface- und Implementation-Teil.
type Unit struct {
	Base
	Name     *Ident
	IntfUses []*Ident
	Intf     []Decl // ProcDecl ohne Block
	ImplUses []*Ident
	Impl     []Decl
	Init     *CompoundStmt // nil, wenn die Unit nur mit end. schließt
}

func (*Program) fileNode() {}
func (*Unit) fileNode()    {}

// Block ist ein Deklarationsteil mit Anweisungsteil.
type Block struct {
	Base
	Decls []Decl
	Body  *CompoundStmt
}

// ---------------------------------------------------------------------------
// Bezeichner und Ausdrücke

// Expr ist ein Ausdruck.
type Expr interface {
	Node
	exprNode()
}

// Ident ist ein Bezeichner. Name ist normalisiert (Kleinbuchstaben, höchstens
// 63 Zeichen), Text die Schreibweise im Quelltext. Labels aus Ziffern sind
// ebenfalls Idents.
type Ident struct {
	Base
	Name string
	Text string
}

// IntLit ist eine Ganzzahlkonstante wie 42 oder $FF.
type IntLit struct {
	Base
	Text string
}

// RealLit ist eine Real-Konstante wie 1.5E3.
type RealLit struct {
	Base
	Text string
}

// StrLit ist eine Zeichenkettenkonstante; Value enthält die Bytes.
type StrLit struct {
	Base
	Value string
	// CodePoint ist bei genau einem #n über 255 der Codepoint (WideChar), sonst 0.
	CodePoint rune
}

// NilLit ist nil.
type NilLit struct{ Base }

// SetLit ist ein Mengenkonstruktor [a, b..c].
type SetLit struct {
	Base
	Elems []SetElem
}

// SetElem ist ein Element oder (mit Hi) ein Bereich eines Mengenkonstruktors.
type SetElem struct {
	Lo, Hi Expr
}

// UnaryExpr ist +x, -x, not x oder @x.
type UnaryExpr struct {
	Base
	Op lexer.Kind
	X  Expr
	// TypedAt: Operator @ mit {$T+}, das Ergebnis ist typisiert (Etappe 48).
	TypedAt bool
}

// BinaryExpr ist ein zweistelliger Operator. Pos ist der Anfang von X,
// OpPos die Stelle des Operators.
type BinaryExpr struct {
	Base
	Op    lexer.Kind
	OpPos source.Pos
	X, Y  Expr
}

// CallExpr ist f(args): Funktions-/Prozeduraufruf oder Typumwandlung T(x).
type CallExpr struct {
	Base
	Fun    Expr
	Args   []Expr
	Rparen source.Pos // Position der schließenden Klammer
}

// FormatArg ist ein Argument mit Formatangabe x:breite[:nachkomma], erlaubt
// nur bei Write/WriteLn/Str (geprüft in der Typprüfung).
type FormatArg struct {
	Base
	X, Width, Prec Expr
}

// IndexExpr ist a[i, j].
type IndexExpr struct {
	Base
	X       Expr
	Indices []Expr
}

// SelectorExpr ist x.sel (Recordfeld oder qualifizierter Bezeichner).
type SelectorExpr struct {
	Base
	X   Expr
	Sel *Ident
}

// DerefExpr ist p^.
type DerefExpr struct {
	Base
	X Expr
}

// InheritedExpr ist inherited Name (TP 6.0, Etappe 22): die Methode Name
// des direkten Vorfahren, statisch aufgerufen. Argumente stehen in einem
// umschließenden CallExpr.
type InheritedExpr struct {
	Base
	Name *Ident
}

// ConstList ist (a, b, c) in einer typisierten Konstante (Array).
type ConstList struct {
	Base
	Elems []Expr
}

// RecordConst ist (x: 1; y: 2) in einer typisierten Konstante.
type RecordConst struct {
	Base
	Fields []*FieldInit
}

// FieldInit ist ein Feld einer RecordConst.
type FieldInit struct {
	Base
	Name  *Ident
	Value Expr
}

func (*Ident) exprNode()         {}
func (*IntLit) exprNode()        {}
func (*RealLit) exprNode()       {}
func (*StrLit) exprNode()        {}
func (*NilLit) exprNode()        {}
func (*SetLit) exprNode()        {}
func (*UnaryExpr) exprNode()     {}
func (*BinaryExpr) exprNode()    {}
func (*CallExpr) exprNode()      {}
func (*FormatArg) exprNode()     {}
func (*IndexExpr) exprNode()     {}
func (*SelectorExpr) exprNode()  {}
func (*DerefExpr) exprNode()     {}
func (*InheritedExpr) exprNode() {}
func (*ConstList) exprNode()     {}
func (*RecordConst) exprNode()   {}

// ---------------------------------------------------------------------------
// Typen

// TypeExpr ist ein Typausdruck.
type TypeExpr interface {
	Node
	typeNode()
}

// NamedType ist ein Typbezeichner, optional mit Unit (Crt.TColor).
type NamedType struct {
	Base
	Unit *Ident
	Name *Ident
}

// StringType ist string oder string[Len].
type StringType struct {
	Base
	Len Expr
}

// SubrangeType ist lo..hi.
type SubrangeType struct {
	Base
	Lo, Hi Expr
}

// EnumType ist (a, b, c); Values[i] ist der feste Wert von Names[i]
// (a = 1, Etappe 29) oder nil.
type EnumType struct {
	Base
	Names  []*Ident
	Values []Expr
}

// ArrayType ist [packed] array[I1, I2] of Elem.
type ArrayType struct {
	Base
	Packed bool
	Index  []TypeExpr
	Elem   TypeExpr
}

// OpenArrayType ist array of Elem als Typ eines Parameters (offenes Array,
// Etappe 46).
type OpenArrayType struct {
	Base
	Elem TypeExpr
}

// RecordType ist [packed] record ... end. Align ist die größte Ausrichtung
// eines Felds nach {$A n} beim Wort record (1, 2, 4, 8; 0 gilt als 8,
// Etappe 60); packed heißt 1.
type RecordType struct {
	Base
	Packed bool
	Align  uint8
	Fields *FieldList
}

// FieldList ist der Inhalt eines Records oder eines Variantenzweigs.
type FieldList struct {
	Fixed   []*FieldGroup
	Variant *VariantPart
}

// FieldGroup ist a, b: T. Private ist bei Feldern eines Objekttyps im
// Abschnitt private gesetzt (Etappe 22).
type FieldGroup struct {
	Base
	Names   []*Ident
	Type    TypeExpr
	Private bool
}

// VariantPart ist case [tag:] T of ... in einem Record.
type VariantPart struct {
	Base
	Tag     *Ident
	TagType *NamedType
	Cases   []*VariantCase
}

// VariantCase ist ein Zweig k1, k2: (Felder).
type VariantCase struct {
	Base
	Labels []Expr
	Fields *FieldList
}

// SetType ist [packed] set of Elem.
type SetType struct {
	Base
	Packed bool
	Elem   TypeExpr
}

// FileType ist file oder file of Elem.
type FileType struct {
	Base
	Packed bool
	Elem   TypeExpr // nil: untypisierte Datei
}

// PointerType ist ^T.
type PointerType struct {
	Base
	Elem TypeExpr // NamedType oder StringType
}

// ProcType ist ein prozeduraler Typ procedure(...) bzw. function(...): T
// (TP 5.0).
type ProcType struct {
	Base
	IsFunc bool
	Params []*ParamGroup
	Result TypeExpr
	Conv   CallConv // stdcall/cdecl dahinter (Etappe 25)
}

// CallConv ist die Aufrufkonvention einer Routine oder eines prozeduralen
// Typs (Direktiven stdcall und cdecl, Etappe 25).
type CallConv int

// Aufrufkonventionen.
const (
	ConvDefault CallConv = iota
	ConvStdcall
	ConvCdecl
)

// ObjectType ist object [(Vorfahr)] … end (Etappe 22). Fields und Methods
// stehen in der Reihenfolge der Deklaration; die Abschnitte private und
// public stecken in FieldGroup.Private bzw. ProcDecl.Private. Methods sind
// Köpfe ohne Block.
type ObjectType struct {
	Base
	Packed  bool  // packed object (Delphi, Etappe 60)
	Align   uint8 // wie RecordType.Align
	Parent  *NamedType
	Fields  []*FieldGroup
	Methods []*ProcDecl
}

func (*ObjectType) typeNode()    {}
func (*NamedType) typeNode()     {}
func (*ProcType) typeNode()      {}
func (*StringType) typeNode()    {}
func (*SubrangeType) typeNode()  {}
func (*EnumType) typeNode()      {}
func (*OpenArrayType) typeNode() {}
func (*ArrayType) typeNode()     {}
func (*RecordType) typeNode()    {}
func (*SetType) typeNode()       {}
func (*FileType) typeNode()      {}
func (*PointerType) typeNode()   {}

// ---------------------------------------------------------------------------
// Deklarationen

// Decl ist eine Deklaration.
type Decl interface {
	Node
	declNode()
}

// LabelDecl ist label 10, Ende;
type LabelDecl struct {
	Base
	Labels []*Ident
}

// ConstDecl ist eine Konstante; Type ist bei typisierten Konstanten gesetzt.
type ConstDecl struct {
	Base
	Name  *Ident
	Type  TypeExpr
	Value Expr
}

// TypeDecl ist Name = Typ.
type TypeDecl struct {
	Base
	Name *Ident
	Type TypeExpr
}

// VarDecl ist a, b: T oder (Etappe 19) a: T = Wert. Value ist nil ohne
// Anfangswert.
type VarDecl struct {
	Base
	Names []*Ident
	Type  TypeExpr
	Value Expr
	// Absolute ist die Variable, auf der Name liegt (absolute, Etappe 46):
	// *Ident oder *SelectorExpr (Unit.Variable), sonst nil.
	Absolute Expr
}

// ParamMode ist die Übergabeart eines Parameters.
type ParamMode int

// Übergabearten.
const (
	ByValue ParamMode = iota
	ByVar
	ByConst
)

// ParamGroup ist [var|const] a, b[: T]. Type ist nil bei untypisierten
// var-/const-Parametern.
type ParamGroup struct {
	Base
	Mode  ParamMode
	Names []*Ident
	Type  TypeExpr
}

// ProcKind ist die Art einer Routine (Etappe 22: auch Konstruktor und
// Destruktor).
type ProcKind int

// Arten von Routinen.
const (
	KindProcedure ProcKind = iota
	KindFunction
	KindConstructor
	KindDestructor
)

// ProcDecl ist eine Prozedur oder Funktion. Block ist nil bei forward und bei
// Köpfen im Interface-Teil. Result ist bei Funktionen gesetzt, außer bei der
// verkürzten Wiederholung des Kopfes nach forward oder im Implementation-Teil.
//
// Methoden (Etappe 22): Im Objekttyp steht der Kopf mit Virtual und Private;
// die Implementierung heißt Typ.Name, dann ist Recv der Typbezeichner.
type ProcDecl struct {
	Base
	Kind     ProcKind
	IsFunc   bool
	Recv     *Ident
	Name     *Ident
	Params   []*ParamGroup
	Result   TypeExpr
	Forward  bool
	External *External // external 'modul' [name 'x'] (Etappe 17), sonst nil
	Conv     CallConv  // stdcall/cdecl (Etappe 25)
	ConvPos  source.Pos
	Block    *Block
	Virtual  *Ident // Direktive virtual im Objekttyp, sonst nil
	Private  bool
}

// External ist die Angabe external 'modul' [name 'importname']. Name ist
// leer ohne name-Teil.
type External struct {
	Base
	Module, Name string
}

func (*LabelDecl) declNode() {}
func (*ConstDecl) declNode() {}
func (*TypeDecl) declNode()  {}
func (*VarDecl) declNode()   {}
func (*ProcDecl) declNode()  {}

// ---------------------------------------------------------------------------
// Anweisungen

// Stmt ist eine Anweisung.
type Stmt interface {
	Node
	stmtNode()
}

// CompoundStmt ist begin ... end.
type CompoundStmt struct {
	StmtBase
	Stmts []Stmt
}

// EmptyStmt ist die leere Anweisung.
type EmptyStmt struct{ StmtBase }

// AssignStmt ist lhs := rhs. Paren: lhs steht ganz in Klammern, (I) := 1
// (Etappe 51).
type AssignStmt struct {
	StmtBase
	Lhs, Rhs Expr
	Paren    bool
}

// CallStmt ist ein Prozeduraufruf (Ident, SelectorExpr oder CallExpr; über
// eine Prozedurvariable auch IndexExpr oder DerefExpr). End ist die Stelle
// des Tokens nach dem Aufruf. Paren: Call steht ganz in Klammern; das ist
// immer ein Fehler, dessen Nummer die Typprüfung bestimmt (Etappe 51).
type CallStmt struct {
	StmtBase
	Call  Expr
	End   source.Pos
	Paren bool
}

// IfStmt ist if Cond then Then [else Else].
type IfStmt struct {
	StmtBase
	Cond Expr
	Then Stmt
	Else Stmt // nil ohne else
}

// CaseStmt ist case X of ... [else ...] end.
type CaseStmt struct {
	StmtBase
	X       Expr
	Arms    []*CaseArm
	HasElse bool
	Else    []Stmt
}

// CaseArm ist ein Zweig k1, k2..k3: Body.
type CaseArm struct {
	Base
	Labels []CaseLabel
	Body   Stmt
}

// CaseLabel ist eine Marke oder (mit Hi) ein Bereich.
type CaseLabel struct {
	Lo, Hi Expr
}

// WhileStmt ist while Cond do Body.
type WhileStmt struct {
	StmtBase
	Cond Expr
	Body Stmt
}

// RepeatStmt ist repeat Body until Cond.
type RepeatStmt struct {
	StmtBase
	Body []Stmt
	Cond Expr
}

// ForStmt ist for Var := From to|downto To do Body.
type ForStmt struct {
	StmtBase
	Var      *Ident
	From, To Expr
	Down     bool
	Body     Stmt
}

// ForInStmt ist for Var in In do Body (Erweiterung aus Delphi).
type ForInStmt struct {
	StmtBase
	Var  *Ident
	In   Expr
	Body Stmt
}

// WithStmt ist with r1, r2 do Body.
type WithStmt struct {
	StmtBase
	Records []Expr
	Body    Stmt
}

// GotoStmt ist goto Label.
type GotoStmt struct {
	StmtBase
	Label *Ident
}

// LabeledStmt ist Label: Stmt.
type LabeledStmt struct {
	StmtBase
	Label *Ident
	Stmt  Stmt
}

func (*CompoundStmt) stmtNode() {}
func (*EmptyStmt) stmtNode()    {}
func (*AssignStmt) stmtNode()   {}
func (*CallStmt) stmtNode()     {}
func (*IfStmt) stmtNode()       {}
func (*CaseStmt) stmtNode()     {}
func (*WhileStmt) stmtNode()    {}
func (*RepeatStmt) stmtNode()   {}
func (*ForStmt) stmtNode()      {}
func (*ForInStmt) stmtNode()    {}
func (*WithStmt) stmtNode()     {}
func (*GotoStmt) stmtNode()     {}
func (*LabeledStmt) stmtNode()  {}
