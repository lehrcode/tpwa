package check

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// untypedT ist der Typ untypisierter var-/const-Parameter und von P^ mit
// P: Pointer (Etappe 50). Mit ihm passt keine
// Regel außer Typumwandlung und Weitergabe an untypisierte Parameter.
type untypedT struct{}

func (untypedT) String() string { return "untyped" }
func (untypedT) Size() int64    { return 0 }
func (untypedT) Align() int64   { return 1 }

var untyped types.Type = untypedT{}

// host liefert den Wirtstyp eines Ordinaltyps für Verträglichkeitsprüfungen:
// alle Ganzzahltypen außer Int64 werden zu LongInt, Teilbereiche zu ihrem
// Basistyp. Int64 bleibt Int64, damit in 64 Bit gerechnet wird.
func host(t types.Type) types.Type {
	t = types.Underlying(t)
	if b, ok := t.(*types.Basic); ok && b.IsInteger() && b.Kind != types.KInt64 {
		return types.LongInt
	}
	if t == types.LongBool {
		return types.Boolean // verträglich mit Boolean (Etappe 29)
	}
	return t
}

// isStringish meldet String, Char und WideChar (für +, Vergleiche, Zuweisung
// an String und alle Standardroutinen mit String-Argument; ein WideChar wird
// dort als UTF-8 eingesetzt) sowie Arrays daraus bis 255 Elemente (Etappe 54).
func isStringish(t types.Type) bool {
	return types.IsString(t) || types.Is(t, types.Char) || types.Is(t, types.WideChar) || types.IsCharArray(t)
}

// charPair meldet, ob a und b (als Wirtstypen) Char und WideChar sind; sie
// sind ordinal verträglich, Char wird dabei erweitert.
func charPair(a, b types.Type) bool {
	a, b = host(a), host(b)
	return (a == types.Char && b == types.WideChar) || (a == types.WideChar && b == types.Char)
}

// isWide meldet WideChar und Teilbereiche davon.
func isWide(t types.Type) bool { return host(t) == types.WideChar }

// wideLiteral wandelt eine String-Konstante mit genau einem Zeichen in eine
// WideChar-Konstante, wenn ein WideChar erwartet wird (Zuweisung, Parameter,
// Vergleich, case-Marke, Teilbereichsgrenze). Ein Zeichen ab U+10000 ergibt
// Error 76. Ohne passende Konstante bleibt x unverändert.
func (c *checker) wideLiteral(x TypeAndValue, e ast.Expr) TypeAndValue {
	if x.Mode != Constant || !types.IsString(x.Type) || x.Val.Kind != types.VString {
		return x
	}
	s := x.Val.Str
	r, size := utf8.DecodeRuneInString(s)
	if size != len(s) || size < 2 || r == utf8.RuneError {
		return x
	}
	if r > 0xFFFF {
		c.fail(e.Pos(), source.ErrConstOutOfRange, "")
	}
	return c.record(e, TypeAndValue{Mode: Constant, Type: types.WideChar, Val: types.IntVal(int64(r))})
}

// readKeyCall liefert den Aufruf, wenn e ReadKey der eingebauten Unit Crt
// aufruft (ReadKey, ReadKey(), Crt.ReadKey), sonst nil.
func (c *checker) readKeyCall(e ast.Expr) *Call {
	var key ast.Expr
	switch e := e.(type) {
	case *ast.Ident:
		key = e
	case *ast.CallExpr:
		if len(e.Args) == 0 {
			key = e
		}
	case *ast.SelectorExpr:
		key = e.Sel
	}
	if key == nil {
		return nil
	}
	call := c.info.Calls[key]
	if call == nil || call.Kind != CallProc || call.Proc == nil || call.Method != nil {
		return nil
	}
	st := c.units["crt"]
	if st == nil || !st.info.RTL || st.info.Intf == nil || st.info.Intf.Syms["readkey"] != types.Symbol(call.Proc) {
		return nil
	}
	return call
}

// readKeyWide ersetzt einen Aufruf von ReadKey der Unit Crt durch
// _ReadKeyW, wenn sein Ergebnis zu einem WideChar wird (Zuweisung,
// Wertparameter, Vergleich; Etappe 44): W := ReadKey liest so ein ganzes
// UTF-8-Zeichen statt eines Bytes. Sonst bleibt x unverändert.
func (c *checker) readKeyWide(x TypeAndValue, e ast.Expr) TypeAndValue {
	call := c.readKeyCall(e)
	if call == nil {
		return x
	}
	w, ok := c.units["crt"].info.Intf.Syms["_readkeyw"].(*types.Proc)
	if !ok || !w.IsFunc || !isWide(w.Sig.Result) {
		return x
	}
	call.Proc = w
	return c.record(e, TypeAndValue{Mode: Value, Type: w.Sig.Result})
}

// compatible meldet die Typverträglichkeit für Operatoren (TP: "compatible").
func compatible(a, b types.Type) bool {
	if a == b {
		return true
	}
	if types.IsInteger(a) && types.IsInteger(b) {
		return true
	}
	if types.IsOrdinal(a) && types.IsOrdinal(b) {
		return host(a) == host(b) || charPair(a, b)
	}
	if types.IsNumeric(a) && types.IsNumeric(b) {
		return true
	}
	if isStringish(a) && isStringish(b) {
		return true
	}
	if sa, ok := a.(*types.Set); ok {
		if sb, ok := b.(*types.Set); ok {
			return sa.Elem == nil || sb.Elem == nil || host(sa.Elem) == host(sb.Elem)
		}
	}
	return pointersCompatible(a, b) || objPointer(a, b) || objPointer(b, a)
}

func pointersCompatible(a, b types.Type) bool {
	if a == types.Nil {
		a, b = b, a
	}
	pa, ok := a.(*types.Pointer)
	if !ok {
		return false
	}
	if b == types.Nil {
		return true
	}
	pb, ok := b.(*types.Pointer)
	return ok && (pa == pb || pa.Elem == nil || pb.Elem == nil || pa.Elem == pb.Elem)
}

// assignable prüft die Zuweisungsverträglichkeit von x an den Typ dst und
// meldet sonst Error 26 bzw. 76 für Konstanten außerhalb des Wertebereichs.
func (c *checker) assignable(dst types.Type, x TypeAndValue, e ast.Expr) {
	if isWide(dst) {
		x = c.wideLiteral(x, e)
		x = c.readKeyWide(x, e)
	}
	if !c.isAssignable(dst, x) {
		if _, ok := dst.(*types.ProcType); ok && x.Mode == Constant {
			c.fail(e.Pos(), source.ErrVarIdentExpected, "") // P := 5
		}
		c.fail(e.Pos(), source.ErrTypeMismatch, "")
	}
	if types.IsPChar(dst) && x.Mode == Constant && isStringish(x.Type) {
		c.pcharLit(e, strValue(x))
	}
	if types.IsPWideChar(dst) && x.Mode == Constant && isStringish(x.Type) {
		c.pwideLit(e, strValue(x))
	}
	if x.Mode == Constant && types.IsOrdinal(dst) && x.Val.Kind == types.VInt {
		v := x.Val.Int
		if types.IsLongWord(dst) && types.IsInteger(x.Type) {
			v = domainVal(x, types.LongWord) // $FFFFFFFF ist hier 4294967295
		}
		switch {
		case types.IsQWord(dst):
			if _, ok := U64Value(x); !ok && types.IsInteger(x.Type) {
				c.fail(e.Pos(), source.ErrConstOutOfRange, "") // Q := -1 (Etappe 35)
			}
		case x.Val.U64 && v < 0, !types.InRange(dst, v):
			c.fail(e.Pos(), source.ErrConstOutOfRange, "")
		}
	}
	if x.Mode == Constant && x.Val.Kind == types.VSet {
		if s, ok := dst.(*types.Set); ok && s.Elem != nil {
			lo, hi := types.Bounds(s.Elem)
			for v := int64(0); v < 256; v++ {
				if x.Val.SetHas(v) && (v < lo || v > hi) {
					c.fail(e.Pos(), source.ErrConstOutOfRange, "")
				}
			}
		}
	}
}

func (c *checker) isAssignable(dst types.Type, x TypeAndValue) bool {
	src := x.Type
	if _, isFile := dst.(*types.File); isFile || src == untyped || dst == untyped {
		return false
	}
	if _, open := dst.(*types.OpenArray); open {
		return false // offene Arrays nur als Parameter, nie als Ganzes zuweisbar
	}
	if dst == src {
		return true
	}
	switch {
	case types.IsInteger(dst) && types.IsInteger(src):
		// auch Int64 ↔ kleinere Ganzzahlen (abgeschnitten wie {$R-})
		return true
	case types.IsInt64(dst) && types.Is(src, types.Comp):
		return true // Comp → Int64 über den Ganzzahlwert (Etappe 17)
	case types.IsOrdinal(dst) && types.IsOrdinal(src):
		// Char → WideChar implizit, umgekehrt nur über Char(w)
		return host(dst) == host(src) || (isWide(dst) && host(src) == types.Char)
	case types.IsReal(dst):
		return types.IsNumeric(src)
	case types.IsString(dst):
		return isStringish(src)
	}
	switch d := dst.(type) {
	case *types.Array:
		// packed array[1..n] of Char := 'n Zeichen'
		return d.Packed && types.Is(d.Elem, types.Char) && x.Mode == Constant &&
			x.Val.Kind == types.VString && int64(len(x.Val.Str)) == d.Len()
	case *types.Set:
		s, ok := src.(*types.Set)
		return ok && (s.Elem == nil || d.Elem == nil || host(s.Elem) == host(d.Elem))
	case *types.Object:
		return objectAssignable(d, src) // Nachfahr an Vorfahr (Etappe 22)
	case *types.Pointer:
		if objPointer(d, src) {
			return true
		}
		if types.IsPChar(d) {
			// Etappe 19: konstante Strings und null-basierte Char-Arrays
			if x.Mode == Constant && isStringish(src) || types.IsZeroCharArray(src) {
				return true
			}
		}
		if types.IsPWideChar(d) {
			// Etappe 25: null-basierte WideChar-Arrays; Etappe 27: konstante
			// Strings und Zeichen als UTF-16-Literal
			if e, ptr := types.CharPtrElem(src); e == types.WideChar && !ptr {
				return true
			}
			if x.Mode == Constant && isStringish(src) {
				return true
			}
		}
		return pointersCompatible(d, src)
	case *types.ProcType:
		if src == types.Nil {
			return true
		}
		sp, ok := src.(*types.ProcType)
		return ok && sp.IsFunc == d.IsFunc && types.SameProcSig(d.Sig, sp.Sig)
	}
	return false
}

// pcharLit vermerkt einen konstanten String als PChar-Literal.
func (c *checker) pcharLit(e ast.Expr, s string) {
	if _, seen := c.info.PCharLits[e]; seen {
		return
	}
	c.info.PCharLits[e] = s
	for _, o := range c.info.PCharOrder {
		if o == s {
			return
		}
	}
	c.info.PCharOrder = append(c.info.PCharOrder, s)
}

// pwideLit vermerkt einen konstanten String als PWideChar-Literal (Etappe 27).
func (c *checker) pwideLit(e ast.Expr, s string) {
	if _, seen := c.info.PWideLits[e]; seen {
		return
	}
	c.info.PWideLits[e] = s
	for _, o := range c.info.PWideOrder {
		if o == s {
			return
		}
	}
	c.info.PWideOrder = append(c.info.PWideOrder, s)
}

// charPtrPair meldet, ob x und y als Paar von PChar- bzw. PWideChar-Werten
// dienen (mindestens einer ein Zeiger, gleicher Elementtyp), für
// Vergleiche und P - Q.
func charPtrPair(x, y types.Type) bool {
	ex, px := types.CharPtrElem(x)
	ey, py := types.CharPtrElem(y)
	return ex != nil && ex == ey && (px || py)
}

// charPtrType ist der Zeigertyp, als der t in P + N und P - N rechnet: PChar
// und PWideChar selbst, für null-basierte Char- und WideChar-Arrays mit
// ganzzahligem Index der Zeiger auf das erste Element (wie TP 7.0, Etappe 53),
// sonst nil.
func (c *checker) charPtrType(t types.Type) types.Type {
	if types.IsCharPtr(t) {
		return t
	}
	el, _ := types.CharPtrElem(t)
	if a, ok := t.(*types.Array); !ok || el == nil || !types.IsInteger(a.Index) {
		return nil
	}
	return &types.Pointer{Elem: el, PtrSize: c.layout.PtrSize}
}

// ---------------------------------------------------------------------------
// Einstieg

func (c *checker) record(e ast.Expr, x TypeAndValue) TypeAndValue {
	// Konstanten vom Typ QWord tragen U64, alle anderen nicht (Etappe 35).
	if x.Mode == Constant && x.Val != nil && x.Val.Kind == types.VInt && x.Val.U64 != types.IsQWord(x.Type) {
		v := *x.Val
		v.U64 = !v.U64
		x.Val = &v
	}
	c.info.Types[e] = x
	return x
}

// expr prüft einen Ausdruck, der einen Wert liefern muss (auch Variable oder
// Konstante). Eine parameterlose Funktionsvariable wird dabei aufgerufen,
// wie in TP 5.0; wo der prozedurale Wert selbst gemeint ist, gilt
// exprNoCall bzw. operand.
func (c *checker) expr(e ast.Expr) TypeAndValue {
	x := c.exprNoCall(e)
	if pt, ok := x.Type.(*types.ProcType); ok {
		switch {
		case !pt.IsFunc:
			c.fail(e.Pos(), source.ErrInvalidProcRef, "") // eine Prozedur hat keinen Wert
		case len(pt.Sig.Params) > 0:
			c.fail(e.Pos(), source.ErrLParenExpected, "")
		}
	}
	return c.autoCall(e, x)
}

// exprNoCall ist expr ohne den Aufruf parameterloser Funktionsvariablen.
func (c *checker) exprNoCall(e ast.Expr) TypeAndValue {
	x := c.exprOrType(e)
	switch x.Mode {
	case TypeExpr:
		c.fail(e.Pos(), source.ErrLParenExpected, "")
	case NoValue:
		if c.isBuiltinCall(e) {
			c.fail(e.Pos(), source.ErrInExpression, "")
		}
		c.fail(e.Pos(), source.ErrInvalidProcRef, "")
	}
	return x
}

// autoCall macht aus einer parameterlosen Funktionsvariable einen Aufruf.
func (c *checker) autoCall(e ast.Expr, x TypeAndValue) TypeAndValue {
	pt, ok := x.Type.(*types.ProcType)
	if !ok || !pt.IsFunc || len(pt.Sig.Params) > 0 || c.info.ProcRefs[e] != nil {
		return x
	}
	// Schon ein anderer Aufruf (Funktion mit prozeduralem Ergebnis)? Ein
	// früherer autoCall desselben Knotens zählt nicht: Manche Argumente
	// werden zweimal geprüft (Write erkennt erst die Datei).
	if call := c.info.Calls[e]; call != nil && call.Kind != CallTypecast && (call.Kind != CallIndirect || call.Fun != e) {
		return x
	}
	return c.callProcVar(e, x, pt)
}

// callProcVar trägt den Aufruf der Prozedurvariable e (Ergebnis x) ohne
// Klammern ein. e kann auch eine Umwandlung sein, TProc(P) (Etappe 51); wie
// in TP muss ihr Argument dann eine Variable sein.
func (c *checker) callProcVar(e ast.Expr, x TypeAndValue, pt *types.ProcType) TypeAndValue {
	call := &Call{Kind: CallIndirect, Sig: pt.Sig, Fun: e}
	if old := c.info.Calls[e]; old != nil && old.Kind == CallTypecast {
		arg := e.(*ast.CallExpr).Args[0]
		if ax := c.info.Types[arg]; ax.Mode != Variable {
			c.fail(arg.Pos(), c.refCode(arg, ax), "")
		}
		call.Cast = &x
	}
	c.info.Calls[e] = call
	return c.record(e, TypeAndValue{Mode: Value, Type: pt.Sig.Result})
}

// operand prüft e als Wert für ein Ziel vom Typ dst. Ist dst prozedural,
// bezeichnet ein Routinenname die Routine selbst und eine Prozedurvariable
// ihren Wert (kein Aufruf).
func (c *checker) operand(dst types.Type, e ast.Expr) TypeAndValue {
	if _, ok := dst.(*types.ProcType); !ok {
		return c.expr(e)
	}
	if p, ok := c.procRef(e, false); ok {
		return c.procRefValue(e, p)
	}
	return c.exprNoCall(e)
}

// procRef meldet, ob e eine Routine als Wert bezeichnet (Bezeichner oder
// Unit.Name). Als prozeduraler Wert sind nur Routinen der obersten Ebene
// erlaubt, verschachtelte ergeben Error 143 wie in TP. Mit addr geht es um
// die Adresse (@, Addr): Sie gibt es auch von verschachtelten Routinen
// (Etappe 49). Standardroutinen sind nie ein Wert: Error 20, bei Funktionen
// ohne addr 88, weil dort ein Aufruf erwartet wird, bzw. 122, wenn sie ohne
// Argumente auskommen.
func (c *checker) procRef(e ast.Expr, addr bool) (*types.Proc, bool) {
	var sym types.Symbol
	var id *ast.Ident
	switch e := e.(type) {
	case *ast.Ident:
		if c.isMember(e) {
			return nil, false
		}
		sym, _ = c.scope.Lookup(e.Name)
		id = e
	case *ast.SelectorExpr:
		s, ok := c.qualified(e)
		if !ok {
			return nil, false
		}
		sym, id = s, e.Sel
	default:
		return nil, false
	}
	switch s := sym.(type) {
	case *types.Proc:
		if s.Level > 1 && !addr {
			c.fail(id.Pos(), source.ErrInvalidProcRef, "")
		}
		c.info.Uses[id] = s
		c.info.ProcRefs[e] = s
		return s, true
	case *types.Builtin:
		if s.IsFunc && !addr {
			if noArgs[s.ID] {
				c.fail(id.Pos(), source.ErrInvalidVarRef, "")
			}
			c.fail(id.Pos(), source.ErrLParenExpected, "")
		}
		c.fail(id.Pos(), source.ErrVarIdentExpected, "")
	}
	return nil, false
}

// routineAddr meldet, ob der Operand e von @ bzw. Addr eine Routine
// bezeichnet, und vermerkt sie in Info.ProcRefs: Routinen jeder Ebene und
// Methoden als Typ.Methode (TP 7, Etappe 49). Der Wert ist immer ein Pointer
// auf die Implementierung genau dieses Typs, auch bei virtuellen Methoden.
func (c *checker) routineAddr(e ast.Expr) bool {
	p, ok := c.methodRef(e)
	if !ok {
		p, ok = c.procRef(e, true)
	}
	if ok {
		c.procRefValue(e, p)
	}
	return ok
}

// methodRef löst Typ.Methode bzw. Unit.Typ.Methode als Operand von @ auf.
// Eine Methode einer Instanz (Obj.Methode, im Rumpf einer Methode auch nur
// Methode) hat wie in TP keine Adresse: Error 143.
func (c *checker) methodRef(e ast.Expr) (*types.Proc, bool) {
	if sel, ok := e.(*ast.SelectorExpr); ok {
		if obj := c.objectTypeName(sel.X); obj != nil {
			m := obj.Method(sel.Sel.Name)
			if m == nil || !c.visibleMethod(m) {
				c.fail(sel.Sel.Pos(), source.ErrMethodExpected, "%s", sel.Sel.Text)
			}
			c.info.Uses[sel.Sel] = m.Proc
			c.info.ProcRefs[e] = m.Proc
			return m.Proc, true
		}
	}
	if _, ok := c.methodCallee(e); ok {
		pos := e.Pos()
		if sel, ok := e.(*ast.SelectorExpr); ok {
			pos = sel.Sel.Pos()
		}
		c.fail(pos, source.ErrInvalidProcRef, "")
	}
	return nil, false
}

// objectTypeName liefert den Objekttyp, wenn e sein Name ist (Typ oder
// Unit.Typ), sonst nil.
func (c *checker) objectTypeName(e ast.Expr) *types.Object {
	var sym types.Symbol
	switch e := e.(type) {
	case *ast.Ident:
		if c.isMember(e) {
			return nil
		}
		sym, _ = c.scope.Lookup(e.Name)
		if tn, ok := sym.(*types.TypeName); ok {
			c.info.Uses[e] = tn
		}
	case *ast.SelectorExpr:
		sym, _ = c.qualified(e)
	}
	if tn, ok := sym.(*types.TypeName); ok {
		obj, _ := tn.Type.(*types.Object)
		return obj
	}
	return nil
}

// procRefValue ist der Wert einer Routine als prozeduraler Typ.
func (c *checker) procRefValue(e ast.Expr, p *types.Proc) TypeAndValue {
	return c.record(e, TypeAndValue{Mode: Value, Type: &types.ProcType{Sig: p.Sig, IsFunc: p.IsFunc}})
}

// constExpr prüft einen Konstantenausdruck.
func (c *checker) constExpr(e ast.Expr) TypeAndValue {
	x := c.expr(e)
	if x.Mode != Constant {
		c.fail(e.Pos(), source.ErrCannotEvaluate, "")
	}
	return x
}

// constInt prüft einen ganzzahligen Konstantenausdruck.
func (c *checker) constInt(e ast.Expr) int64 {
	x := c.constExpr(e)
	if !types.IsInteger(x.Type) {
		c.fail(e.Pos(), source.ErrIntConstExpected, "")
	}
	return x.Val.Int
}

// exprOrType prüft einen Ausdruck, der auch ein Typ sein darf.
func (c *checker) exprOrType(e ast.Expr) TypeAndValue {
	switch e := e.(type) {
	case *ast.IntLit:
		return c.record(e, c.intLit(e))
	case *ast.RealLit:
		v, err := strconv.ParseFloat(e.Text, 64)
		if err != nil || math.IsInf(v, 0) {
			c.fail(e.Pos(), source.ErrConstOutOfRange, "")
		}
		return c.record(e, TypeAndValue{Mode: Constant, Type: types.Real, Val: types.RealVal(v)})
	case *ast.StrLit:
		if e.CodePoint != 0 { // genau ein #n über 255
			return c.record(e, TypeAndValue{Mode: Constant, Type: types.WideChar, Val: types.IntVal(int64(e.CodePoint))})
		}
		return c.record(e, strConst(e.Value))
	case *ast.NilLit:
		return c.record(e, TypeAndValue{Mode: Constant, Type: types.Nil, Val: &types.Value{Kind: types.VNil}})
	case *ast.Ident:
		return c.record(e, c.ident(e))
	case *ast.SelectorExpr:
		return c.record(e, c.selector(e))
	case *ast.IndexExpr:
		return c.record(e, c.index(e))
	case *ast.InheritedExpr:
		return c.record(e, c.inheritedOperand(e))
	case *ast.DerefExpr:
		x := c.expr(e.X)
		var t types.Type
		if p, ok := x.Type.(*types.Pointer); ok {
			t = p.Elem
		} else if x.Type != types.Nil { // (nil)^ ist wie P^ mit P: Pointer
			c.fail(e.X.Pos(), source.ErrInvalidQualifier, "")
		}
		if t == nil {
			t = untyped // P^ mit P: Pointer wie ein untypisierter Parameter (Etappe 50)
		}
		return c.record(e, TypeAndValue{Mode: Variable, Type: t})
	case *ast.CallExpr:
		return c.record(e, c.call(e))
	case *ast.UnaryExpr:
		return c.record(e, c.unary(e))
	case *ast.BinaryExpr:
		return c.record(e, c.binary(e))
	case *ast.SetLit:
		return c.record(e, c.setLit(e))
	case *ast.FormatArg:
		c.fail(e.Pos(), source.ErrInvalidFormat, "")
	}
	c.fail(e.Pos(), source.ErrInExpression, "")
	return TypeAndValue{}
}

func strConst(s string) TypeAndValue {
	// Ein Literal mit genau einem Byte ist ein Char, sonst ein String (PLAN.md).
	if len(s) == 1 {
		return TypeAndValue{Mode: Constant, Type: types.Char, Val: types.IntVal(int64(s[0]))}
	}
	return TypeAndValue{Mode: Constant, Type: types.StringType, Val: types.StrVal(s)}
}

func (c *checker) intLit(e *ast.IntLit) TypeAndValue {
	if e.Text[0] == '$' {
		digits := strings.TrimLeft(e.Text[1:], "0")
		if len(digits) > 8 {
			// 9 bis 16 Ziffern: Int64 (Etappe 17), $FFFFFFFFFFFFFFFF = -1
			v, err := strconv.ParseUint(e.Text[1:], 16, 64)
			if err != nil {
				c.fail(e.Pos(), source.ErrIntConst, "")
			}
			// TP-ANNAHME: wie Free Pascal negativ; neben einem QWord gelten sie
			// ohne Vorzeichen (Hex64, Etappe 35).
			val := types.IntVal(int64(v))
			val.Hex64 = v > math.MaxInt64
			return TypeAndValue{Mode: Constant, Type: types.Int64, Val: val}
		}
		v, err := strconv.ParseUint(e.Text[1:], 16, 32)
		if err != nil {
			c.fail(e.Pos(), source.ErrIntConst, "")
		}
		// TP-ANNAHME: $80000000..$FFFFFFFF ergeben negative LongInt-Werte;
		// neben einem LongWord gelten sie positiv (Hex32, Etappe 27).
		val := types.IntVal(int64(int32(uint32(v))))
		val.Hex32 = v > types.MaxLongInt
		return TypeAndValue{Mode: Constant, Type: types.LongInt, Val: val}
	}
	v, err := strconv.ParseInt(e.Text, 10, 64)
	if err != nil {
		// Über High(Int64) bis High(QWord): QWord (Etappe 35); größer: Error 7.
		u, err := strconv.ParseUint(e.Text, 10, 64)
		if err != nil {
			c.fail(e.Pos(), source.ErrIntConst, "")
		}
		return TypeAndValue{Mode: Constant, Type: types.QWord, Val: &types.Value{Kind: types.VInt, Int: int64(u), U64: true}}
	}
	if v > types.MaxLongInt {
		return TypeAndValue{Mode: Constant, Type: types.Int64, Val: types.IntVal(v)}
	}
	return TypeAndValue{Mode: Constant, Type: types.LongInt, Val: types.IntVal(v)}
}

// ---------------------------------------------------------------------------
// Bezeichner

// ident bewertet einen Bezeichner: Feld oder Methode über with bzw. Self
// (Etappe 22), sonst ein Symbol.
func (c *checker) ident(id *ast.Ident) TypeAndValue {
	if m, ok := c.memberLookup(id); ok {
		return c.memberOperand(id, m)
	}
	return c.symbolOperand(id, c.lookup(id))
}

// symbolOperand bewertet ein aufgelöstes Symbol als Ausdruck.
func (c *checker) symbolOperand(id *ast.Ident, sym types.Symbol) TypeAndValue {
	switch s := sym.(type) {
	case *types.Const:
		return TypeAndValue{Mode: Constant, Type: s.Type, Val: s.Val}
	case *types.TypeName:
		c.noOpenString(s.Type, id.Pos(), source.ErrInExpression)
		return TypeAndValue{Mode: TypeExpr, Type: s.Type}
	case *types.Var:
		t := s.Type
		if t == nil {
			t = untyped
		}
		return TypeAndValue{Mode: Variable, Type: t, ReadOnly: s.ReadOnly || c.readOnly[s]}
	case *types.Proc:
		// Funktionsaufruf ohne Klammern.
		c.info.Calls[id] = &Call{Kind: CallProc, Proc: s}
		if len(s.Sig.Params) > 0 {
			c.fail(id.Pos(), source.ErrLParenExpected, "")
		}
		if !s.IsFunc {
			return TypeAndValue{Mode: NoValue}
		}
		return TypeAndValue{Mode: Value, Type: s.Sig.Result}
	case *types.Builtin:
		c.info.Calls[id] = &Call{Kind: CallBuiltin, Builtin: s}
		return c.builtin(id, s, nil, noPos)
	case *types.Unit:
		c.fail(id.Pos(), source.ErrSyntax, "unit name %s used as value", id.Text)
	case *types.Label:
		c.fail(id.Pos(), source.ErrUnknownIdent, "%s", id.Text)
	}
	panic("check: unbekanntes Symbol")
}

// qualified löst Unit.Name auf, falls X ein Unit-Name ist.
func (c *checker) qualified(e *ast.SelectorExpr) (types.Symbol, bool) {
	id, ok := e.X.(*ast.Ident)
	if !ok {
		return nil, false
	}
	if c.isMember(id) {
		return nil, false
	}
	sym, _ := c.scope.Lookup(id.Name)
	u, ok := sym.(*types.Unit)
	if !ok {
		return nil, false
	}
	c.info.Uses[id] = u
	s, found := u.Scope.Syms[e.Sel.Name]
	if !found && u.Name() == "system" && c.info.SystemIntf != nil {
		s, found = c.info.SystemIntf.Syms[e.Sel.Name]
	}
	if !found {
		c.fail(e.Sel.Pos(), source.ErrUnknownIdent, "%s", e.Sel.Text)
	}
	if b, ok := s.(*types.Builtin); ok && b.RTLOnly && !c.inRTL {
		c.fail(e.Sel.Pos(), source.ErrUnknownIdent, "%s", e.Sel.Text)
	}
	if b, ok := s.(*types.Builtin); ok && b.Unsupported {
		c.fail(e.Sel.Pos(), source.ErrNotSupported, "%s", e.Sel.Text)
	}
	c.info.Uses[e.Sel] = s
	return s, true
}

func (c *checker) selector(e *ast.SelectorExpr) TypeAndValue {
	if sym, ok := c.qualified(e); ok {
		return c.symbolOperand(e.Sel, sym)
	}
	if call, ok := c.ancestorCall(e); ok { // Vorfahr.Methode (Etappe 22)
		return c.methodSelector(e, call)
	}
	x := c.exprOrType(e.X)
	if x.Mode == TypeExpr {
		c.typeMember(e, x.Type)
	}
	x = c.autoDeref(&e.X, c.expr(e.X))
	var f *types.Field
	switch t := x.Type.(type) {
	case *types.Record:
		f = t.Field(e.Sel.Name)
	case *types.Object:
		// Feld oder Methode (Aufruf ohne Klammern); private nur in der Unit
		f = t.Field(e.Sel.Name)
		if f == nil {
			if m := t.Method(e.Sel.Name); m != nil && c.visibleMethod(m) {
				return c.methodSelector(e, &Call{Kind: CallProc, Proc: m.Proc, Method: m, Recv: e.X, VMT: t})
			}
		} else if !c.visibleField(f) {
			f = nil
		}
	default:
		if p, ok := x.Type.(*types.Pointer); ok && derefType(p.Elem) != nil {
			c.fail(e.X.Pos(), source.ErrInvalidQualifier, "use ^") // Zeiger auf einen Zeiger: nur eine Ebene
		}
		c.fail(e.X.Pos(), source.ErrInvalidQualifier, "")
	}
	if f == nil {
		c.fail(e.Sel.Pos(), source.ErrFieldIdentExpected, "%s", e.Sel.Text)
	}
	c.info.Fields[e.Sel] = f
	mode := x.Mode
	if mode == Constant {
		mode = Value
	}
	return TypeAndValue{Mode: mode, Type: f.Type, ReadOnly: x.ReadOnly}
}

// derefType liefert den Record- oder Objekttyp, auf den der Zeigertyp t zeigt,
// sonst nil.
func derefType(t types.Type) types.Type {
	if p, ok := t.(*types.Pointer); ok {
		switch p.Elem.(type) {
		case *types.Record, *types.Object:
			return p.Elem
		}
	}
	return nil
}

// autoDeref setzt die automatische Dereferenzierung um (Etappe 49): Ist *e
// (schon geprüft, Ergebnis x) ein Zeiger auf einen Record oder ein Objekt,
// wird daraus *e^, mit dem Typ in Info wie bei einem geschriebenen ^. So
// gelten P.Feld, P.Methode und with P do ohne ^; spätere Stufen sehen nur
// den DerefExpr. Es ist höchstens eine Ebene.
func (c *checker) autoDeref(e *ast.Expr, x TypeAndValue) TypeAndValue {
	t := derefType(x.Type)
	if t == nil || x.Mode == TypeExpr {
		return x
	}
	d := &ast.DerefExpr{Base: ast.At((*e).Pos()), X: *e}
	*e = d
	return c.record(d, TypeAndValue{Mode: Variable, Type: t})
}

// methodSelector bewertet Obj.Methode bzw. Vorfahr.Methode ohne Klammern.
func (c *checker) methodSelector(e *ast.SelectorExpr, call *Call) TypeAndValue {
	c.info.Calls[e.Sel] = call
	if len(call.Proc.Sig.Params) > 0 {
		c.fail(e.Sel.Pos(), source.ErrLParenExpected, "")
	}
	return methodResult(call.Method)
}

func (c *checker) index(e *ast.IndexExpr) TypeAndValue {
	x := c.expr(e.X)
	t := x.Type
	switch e.X.(type) {
	case *ast.BinaryExpr, *ast.StrLit: // (S + 'a')[1], ('abc')[1]
		if !types.IsCharPtr(t) {
			c.fail(e.X.Pos(), source.ErrInvalidQualifier, "")
		}
	}
	for _, ie := range e.Indices {
		switch a := t.(type) {
		case *types.Array:
			i := c.expr(ie)
			c.assignable(a.Index, i, ie)
			t = a.Elem
		case *types.OpenArray:
			// 0..High, geprüft nur mit {$R+} zur Laufzeit (Etappe 46)
			i := c.expr(ie)
			c.assignable(c.layout.Integer, i, ie)
			if i.Mode == Constant && i.Val.Int < 0 && !i.Val.U64 {
				c.fail(ie.Pos(), source.ErrConstOutOfRange, "")
			}
			t = a.Elem
		case *types.Pointer:
			// P[I] auf PChar: Byte an Versatz I (Etappe 19), auch schreibbar;
			// PWideChar: WideChar an Versatz 2 * I (Etappe 25)
			if !types.IsCharPtr(a) {
				c.fail(ie.Pos(), source.ErrInvalidQualifier, "array or string expected")
			}
			if i := c.expr(ie); !types.IsInteger(i.Type) || i.Type.Size() > c.layout.PtrSize {
				c.fail(ie.Pos(), source.ErrTypeMismatch, "")
			}
			t = a.Elem
			x.Mode, x.ReadOnly = Variable, false
		case *types.String:
			i := c.expr(ie)
			if !types.IsInteger(i.Type) {
				c.fail(ie.Pos(), source.ErrTypeMismatch, "")
			}
			if i.Mode == Constant && (i.Val.Int < 0 || i.Val.Int > a.Max) {
				c.fail(ie.Pos(), source.ErrConstOutOfRange, "")
			}
			t = types.Char
		default:
			c.fail(ie.Pos(), source.ErrInvalidQualifier, "array or string expected")
		}
	}
	mode := x.Mode
	if mode == Constant {
		mode = Value
	}
	return TypeAndValue{Mode: mode, Type: t, ReadOnly: x.ReadOnly}
}

// ---------------------------------------------------------------------------
// Operatoren

func (c *checker) unary(e *ast.UnaryExpr) TypeAndValue {
	if e.Op == lexer.At {
		if in, ok := e.X.(*ast.UnaryExpr); ok && in.Op == lexer.At {
			return c.doubleAt(in)
		}
		// @Routine, @Typ.Methode: Zeiger auf die Routine; @P mit einer Prozedurvariable:
		// ihr Wert als Pointer (TP 5.0)
		if c.routineAddr(e.X) {
			return TypeAndValue{Mode: Value, Type: c.layout.PointerType}
		}
		x := c.exprOrType(e.X)
		if _, isProc := x.Type.(*types.ProcType); isProc && (x.Mode == Variable || x.Mode == Value) {
			return TypeAndValue{Mode: Value, Type: c.layout.PointerType}
		}
		if x.Mode != Variable {
			c.fail(e.X.Pos(), c.refCode(e.X, x), "")
		}
		if x.ReadOnly {
			c.fail(e.X.Pos(), source.ErrInvalidAt, "")
		}
		return TypeAndValue{Mode: Value, Type: c.addrType(x.Type, e.TypedAt)}
	}
	x := c.expr(e.X)
	if _, isProc := x.Type.(*types.ProcType); isProc {
		c.fail(e.X.Pos(), source.ErrInvalidProcRef, "")
	}
	res := TypeAndValue{Mode: Value, Type: x.Type}
	switch e.Op {
	case lexer.Not:
		switch {
		case types.IsBool(x.Type):
			res.Type = types.Boolean
			if x.Mode == Constant {
				res.Mode, res.Val = Constant, types.BoolVal(x.Val.Int == 0)
			}
		case types.IsLongWord(x.Type):
			res.Type = types.LongWord
			if x.Mode == Constant {
				res.Mode, res.Val = Constant, types.IntVal(int64(^uint32(x.Val.Int)))
			}
		case types.IsQWord(x.Type):
			res.Type = types.QWord
			if x.Mode == Constant {
				res.Mode, res.Val = Constant, types.IntVal(^x.Val.Int)
			}
		case types.IsInteger(x.Type):
			res.Type = intResult(x.Type, x.Type)
			if x.Mode == Constant {
				res.Mode, res.Val = Constant, types.IntVal(^x.Val.Int)
			}
		default:
			c.fail(e.X.Pos(), source.ErrOperandTypes, "")
		}
	case lexer.Minus, lexer.Plus:
		switch {
		case (types.IsLongWord(x.Type) || types.IsQWord(x.Type)) && e.Op == lexer.Minus:
			res.Type = types.Int64 // -LongWord und -QWord rechnen in Int64 (Delphi)
		case types.IsLongWord(x.Type):
			res.Type = types.LongWord
		case types.IsQWord(x.Type):
			res.Type = types.QWord
		case types.IsInteger(x.Type):
			res.Type = intResult(x.Type, x.Type)
		case types.IsReal(x.Type):
			res.Type = types.Real
		default:
			c.fail(e.X.Pos(), source.ErrOperandTypes, "")
		}
		if x.Mode == Constant {
			res.Mode, res.Val = Constant, x.Val
			if e.Op == lexer.Minus {
				if x.Val.Kind == types.VInt {
					res.Val = c.foldIntOp(e, res.Type, lexer.Minus, TypeAndValue{Mode: Constant, Type: types.LongInt, Val: types.IntVal(0)}, x)
				} else {
					res.Val = types.RealVal(-x.Val.Real)
				}
			}
		}
	}
	return res
}

// addrType ist der Typ von @X für eine Variable X vom Typ t: mit {$T+} (TP 7,
// Etappe 48) ^t, sonst Pointer.
// TP-ANNAHME: Untypisierte Parameter und offene Arrays haben keinen Typ, auf
// den ein Zeiger deklariert werden könnte; dort bleibt es beim Pointer.
func (c *checker) addrType(t types.Type, typed bool) types.Type {
	if _, open := t.(*types.OpenArray); !typed || open || t == untyped {
		return c.layout.PointerType
	}
	return &types.Pointer{Elem: t, PtrSize: c.layout.PtrSize}
}

// doubleAt prüft @@P: die Adresse der Prozedurvariable P selbst, während @P
// ihr Wert ist (TP 7, Etappe 48). in ist der innere Ausdruck @P.
// TP-ANNAHME: Das Ergebnis ist auch mit {$T+} ein Pointer.
func (c *checker) doubleAt(in *ast.UnaryExpr) TypeAndValue {
	if c.routineAddr(in.X) {
		c.fail(in.Pos(), source.ErrInvalidVarRef, "") // @@Routine
	}
	x := c.exprOrType(in.X)
	if _, isProc := x.Type.(*types.ProcType); !isProc || x.Mode != Variable || x.ReadOnly {
		c.fail(in.Pos(), source.ErrInvalidVarRef, "")
	}
	c.record(in, TypeAndValue{Mode: Value, Type: c.layout.PointerType})
	return TypeAndValue{Mode: Value, Type: c.layout.PointerType}
}

// U32Value liefert den Wert einer Ganzzahlkonstante im LongWord-Zusammenhang
// (Hex-Literale ab $80000000 positiv) und ob er in 0..2^32-1 liegt.
func U32Value(x TypeAndValue) (int64, bool) {
	if x.Mode != Constant || x.Val == nil || x.Val.Kind != types.VInt {
		return 0, false
	}
	v := x.Val.Int
	if x.Val.Hex32 {
		v += 1 << 32
	}
	return v, v >= 0 && v <= types.MaxLongWord
}

// U64Value liefert den Wert einer Ganzzahlkonstante im QWord-Zusammenhang
// als Bitmuster (Hex-Literale ab $80000000 bzw. $8000000000000000 positiv)
// und ob er in 0..2^64-1 liegt (Etappe 35).
func U64Value(x TypeAndValue) (int64, bool) {
	if x.Mode != Constant || x.Val == nil || x.Val.Kind != types.VInt {
		return 0, false
	}
	v := x.Val
	switch {
	case v.U64 || v.Hex64:
		return v.Int, true
	case v.Hex32:
		return v.Int + 1<<32, true
	}
	return v.Int, v.Int >= 0
}

// bigVal liefert den mathematischen Wert einer Ganzzahlkonstante.
func bigVal(v *types.Value) *big.Int {
	if v.U64 {
		return new(big.Int).SetUint64(uint64(v.Int))
	}
	return big.NewInt(v.Int)
}

// IntDomain liefert den Typ, in dem eine zweistellige Ganzzahloperation
// rechnet und vergleicht (Etappe 27, Regeln von Delphi): Int64, wenn ein
// Operand Int64 ist und kein LongWord beteiligt ist; mit LongWord LongWord,
// wenn der andere Operand keine Werte unter 0 hat (Byte, Word, LongWord,
// Teilbereiche ab 0, nicht-negative Konstanten), sonst Int64; ohne LongWord
// Integer. Mit QWord entsprechend QWord bzw. Int64 (Etappe 35).
// TP-ANNAHME: Teilbereiche zählen nach ihrer Untergrenze.
func IntDomain(x, y TypeAndValue) types.Type {
	if qx, qy := types.IsQWord(x.Type), types.IsQWord(y.Type); qx || qy {
		unsigned := func(o TypeAndValue, q bool) bool {
			switch {
			case q || types.IsLongWord(o.Type):
				return true
			case o.Mode == Constant:
				_, ok := U64Value(o)
				return ok
			case types.IsInt64(o.Type):
				return false
			}
			lo, _ := types.Bounds(o.Type)
			return lo >= 0
		}
		if unsigned(x, qx) && unsigned(y, qy) {
			return types.QWord
		}
		return types.Int64
	}
	ux, uy := types.IsLongWord(x.Type), types.IsLongWord(y.Type)
	if !ux && !uy {
		return intResult(x.Type, y.Type)
	}
	unsigned := func(o TypeAndValue, u bool) bool {
		if u {
			return true
		}
		if o.Mode == Constant {
			_, ok := U32Value(o)
			return ok
		}
		if types.IsInt64(o.Type) {
			return false
		}
		lo, _ := types.Bounds(o.Type)
		return lo >= 0
	}
	if unsigned(x, ux) && unsigned(y, uy) {
		return types.LongWord
	}
	return types.Int64
}

// domainVal liefert den Wert einer Konstante für die Rechnung in dom.
func domainVal(x TypeAndValue, dom types.Type) int64 {
	switch dom {
	case types.LongWord:
		v, _ := U32Value(x)
		return v
	case types.QWord:
		v, _ := U64Value(x)
		return v
	}
	return x.Val.Int
}

// intResult ist der Ergebnistyp ganzzahliger Arithmetik: Int64, wenn ein
// Operand Int64 ist, sonst 32 Bit (Integer = LongInt, Etappe 27).
func intResult(a, b types.Type) types.Type {
	if types.IsInt64(a) || types.IsInt64(b) {
		return types.Int64
	}
	return types.LongInt
}

// checkInt prüft ein gefaltetes Ganzzahlergebnis auf den LongInt-Bereich.
func (c *checker) checkInt(e ast.Node, v int64) *types.Value {
	if v < types.MinLongInt || v > types.MaxLongInt {
		c.fail(e.Pos(), source.ErrConstOutOfRange, "")
	}
	return types.IntVal(v)
}

// foldInt faltet a op b für den Ergebnistyp t: bei Int64 in 64 Bit mit
// Überlaufprüfung, sonst im LongInt-Bereich (Error 76).
func (c *checker) foldInt(e ast.Node, t types.Type, op lexer.Kind, a, b int64) *types.Value {
	if t == types.LongWord { // modulo 2^32 wie zur Laufzeit (Etappe 27)
		var r uint32
		switch op {
		case lexer.Plus:
			r = uint32(a) + uint32(b)
		case lexer.Minus:
			r = uint32(a) - uint32(b)
		default:
			r = uint32(a) * uint32(b)
		}
		return types.IntVal(int64(r))
	}
	if !types.IsInt64(t) {
		switch op {
		case lexer.Plus:
			return c.checkInt(e, a+b)
		case lexer.Minus:
			return c.checkInt(e, a-b)
		}
		return c.checkInt(e, a*b)
	}
	x, y := big.NewInt(a), big.NewInt(b)
	switch op {
	case lexer.Plus:
		x.Add(x, y)
	case lexer.Minus:
		x.Sub(x, y)
	default:
		x.Mul(x, y)
	}
	if !x.IsInt64() {
		c.fail(e.Pos(), source.ErrConstOutOfRange, "")
	}
	return types.IntVal(x.Int64())
}

// foldIntOp faltet x op y (+, -, *) im Typ t. LongWord rechnet modulo 2^32,
// die übrigen Typen mit den mathematischen Werten und Überlaufprüfung
// (Error 76), QWord ohne Vorzeichen (Etappe 35).
func (c *checker) foldIntOp(e ast.Node, t types.Type, op lexer.Kind, x, y TypeAndValue) *types.Value {
	if t == types.LongWord {
		return c.foldInt(e, t, op, domainVal(x, t), domainVal(y, t))
	}
	a, b := bigVal(x.Val), bigVal(y.Val)
	if t == types.QWord {
		av, _ := U64Value(x)
		bv, _ := U64Value(y)
		a, b = new(big.Int).SetUint64(uint64(av)), new(big.Int).SetUint64(uint64(bv))
	}
	r := new(big.Int)
	switch op {
	case lexer.Plus:
		r.Add(a, b)
	case lexer.Minus:
		r.Sub(a, b)
	default:
		r.Mul(a, b)
	}
	switch {
	case t == types.QWord:
		if !r.IsUint64() {
			c.fail(e.Pos(), source.ErrConstOutOfRange, "")
		}
		return &types.Value{Kind: types.VInt, Int: int64(r.Uint64()), U64: true}
	case !r.IsInt64():
		c.fail(e.Pos(), source.ErrConstOutOfRange, "")
	case types.IsInt64(t):
		return types.IntVal(r.Int64())
	}
	return c.checkInt(e, r.Int64())
}

func (c *checker) binary(e *ast.BinaryExpr) TypeAndValue {
	x, y := c.expr(e.X), c.expr(e.Y)
	both := x.Mode == Constant && y.Mode == Constant
	res := TypeAndValue{Mode: Value}
	bad := func() { c.badOperands(e, x, y) }
	at := opNode{e.OpPos}
	xs, ys := asSet(x.Type), asSet(y.Type)
	offset := func(t types.Type) bool { return types.IsInteger(t) && t.Size() <= c.layout.PtrSize }

	switch e.Op {
	case lexer.Plus, lexer.Minus, lexer.Star:
		switch {
		case e.Op != lexer.Star && c.charPtrType(x.Type) != nil && offset(y.Type):
			res.Type = c.charPtrType(x.Type) // P + N, P - N, auch mit einem Char-Array (Etappe 53)
		case e.Op == lexer.Plus && offset(x.Type) && c.charPtrType(y.Type) != nil:
			res.Type = c.charPtrType(y.Type) // N + P
		case e.Op == lexer.Minus && charPtrPair(x.Type, y.Type):
			res.Type = c.layout.Integer // P - Q: vorzeichenbehafteter Abstand in Elementen
		case e.Op == lexer.Plus && isStringish(x.Type) && isStringish(y.Type):
			res.Type = types.StringType
			if both {
				res.Val = types.StrVal(strValue(x) + strValue(y))
			}
		case xs != nil && ys != nil:
			if !compatible(x.Type, y.Type) {
				bad()
			}
			res.Type = mergeSet(xs, ys)
			if both {
				v := &types.Value{Kind: types.VSet}
				for i := range v.Set {
					switch e.Op {
					case lexer.Plus:
						v.Set[i] = x.Val.Set[i] | y.Val.Set[i]
					case lexer.Minus:
						v.Set[i] = x.Val.Set[i] &^ y.Val.Set[i]
					default:
						v.Set[i] = x.Val.Set[i] & y.Val.Set[i]
					}
				}
				res.Val = v
			}
		case types.IsInteger(x.Type) && types.IsInteger(y.Type):
			res.Type = IntDomain(x, y)
			if both {
				res.Val = c.foldIntOp(at, res.Type, e.Op, x, y)
			}
		case types.IsNumeric(x.Type) && types.IsNumeric(y.Type):
			res.Type = types.Real
			if both {
				a, b := x.Val.AsReal(), y.Val.AsReal()
				switch e.Op {
				case lexer.Plus:
					res.Val = types.RealVal(a + b)
				case lexer.Minus:
					res.Val = types.RealVal(a - b)
				default:
					res.Val = types.RealVal(a * b)
				}
			}
		default:
			bad()
		}
	case lexer.Slash:
		if !types.IsNumeric(x.Type) || !types.IsNumeric(y.Type) {
			bad()
		}
		res.Type = types.Real
		if both {
			if y.Val.AsReal() == 0 {
				c.fail(e.OpPos, source.ErrDivisionByZero, "")
			}
			res.Val = types.RealVal(x.Val.AsReal() / y.Val.AsReal())
		}
	case lexer.Div, lexer.Mod, lexer.Shl, lexer.Shr:
		if !types.IsInteger(x.Type) || !types.IsInteger(y.Type) {
			bad()
		}
		res.Type = IntDomain(x, y)
		if e.Op == lexer.Shl || e.Op == lexer.Shr {
			// Schieben: Typ des linken Operanden (Etappe 27)
			res.Type = intResult(x.Type, y.Type)
			if types.IsLongWord(x.Type) {
				res.Type = types.LongWord
			}
			if types.IsQWord(x.Type) {
				res.Type = types.QWord
			}
		}
		if both && res.Type == types.LongWord {
			a, b := uint32(domainVal(x, res.Type)), domainVal(y, types.LongWord)
			switch e.Op {
			case lexer.Div, lexer.Mod:
				if b == 0 {
					c.fail(e.OpPos, source.ErrDivisionByZero, "")
				}
				if e.Op == lexer.Div {
					res.Val = types.IntVal(int64(a / uint32(b)))
				} else {
					res.Val = types.IntVal(int64(a % uint32(b)))
				}
			case lexer.Shl:
				res.Val = types.IntVal(int64(a << (uint64(b) & 31)))
			default:
				res.Val = types.IntVal(int64(a >> (uint64(b) & 31)))
			}
		} else if both && res.Type == types.QWord {
			a, b := uint64(domainVal(x, res.Type)), uint64(domainVal(y, res.Type))
			if e.Op == lexer.Shl || e.Op == lexer.Shr {
				b = uint64(y.Val.Int)
			}
			var r uint64
			switch e.Op {
			case lexer.Div, lexer.Mod:
				if b == 0 {
					c.fail(e.OpPos, source.ErrDivisionByZero, "")
				}
				if e.Op == lexer.Div {
					r = a / b
				} else {
					r = a % b
				}
			case lexer.Shl:
				r = a << (b & 63)
			default:
				r = a >> (b & 63)
			}
			res.Val = types.IntVal(int64(r))
		} else if both {
			a, b := domainVal(x, res.Type), domainVal(y, res.Type)
			switch e.Op {
			case lexer.Div, lexer.Mod:
				if b == 0 {
					c.fail(e.OpPos, source.ErrDivisionByZero, "")
				}
				switch {
				case e.Op == lexer.Div && types.IsInt64(res.Type):
					if a == math.MinInt64 && b == -1 {
						c.fail(e.OpPos, source.ErrConstOutOfRange, "")
					}
					res.Val = types.IntVal(a / b)
				case e.Op == lexer.Div:
					res.Val = c.checkInt(at, a/b)
				case b == -1:
					res.Val = types.IntVal(0) // a mod -1, auch für Low(Int64)
				default:
					res.Val = types.IntVal(a % b)
				}
			case lexer.Shl:
				if types.IsInt64(res.Type) {
					res.Val = types.IntVal(int64(uint64(a) << (uint64(b) & 63)))
				} else {
					res.Val = types.IntVal(int64(int32(uint32(a) << (uint64(b) & 31))))
				}
			default:
				if types.IsInt64(res.Type) {
					res.Val = types.IntVal(int64(uint64(a) >> (uint64(b) & 63)))
				} else {
					res.Val = types.IntVal(int64(int32(uint32(a) >> (uint64(b) & 31))))
				}
			}
		}
	case lexer.And, lexer.Or, lexer.Xor:
		switch {
		case types.IsBool(x.Type) && types.IsBool(y.Type):
			res.Type = types.Boolean
		case types.IsInteger(x.Type) && types.IsInteger(y.Type):
			res.Type = IntDomain(x, y)
		default:
			bad()
		}
		if both {
			a, b := domainVal(x, res.Type), domainVal(y, res.Type)
			switch e.Op {
			case lexer.And:
				res.Val = types.IntVal(a & b)
			case lexer.Or:
				res.Val = types.IntVal(a | b)
			default:
				res.Val = types.IntVal(a ^ b)
			}
		}
	case lexer.In:
		if !types.IsOrdinal(x.Type) || ys == nil || (ys.Elem != nil && host(x.Type) != host(ys.Elem) &&
			!(types.IsInteger(x.Type) && types.IsInteger(ys.Elem)) && !charPair(x.Type, ys.Elem)) {
			bad()
		}
		res.Type = types.Boolean
		if both {
			res.Val = types.BoolVal(y.Val.SetHas(x.Val.Int))
		}
	case lexer.Eq, lexer.Ne, lexer.Lt, lexer.Le, lexer.Gt, lexer.Ge:
		res.Type = types.Boolean
		// Ein Literal mit einem Zeichen gegenüber einem WideChar wird selbst
		// WideChar; verglichen wird dann ordinal (docs/etappen.md, Etappe 14).
		if isWide(x.Type) {
			y = c.wideLiteral(y, e.Y)
			y = c.readKeyWide(y, e.Y)
		} else if isWide(y.Type) {
			x = c.wideLiteral(x, e.X)
			x = c.readKeyWide(x, e.X)
		} else if c.readKeyCall(e.X) != nil {
			// ReadKey = 'ä': das Literal wird WideChar, ReadKey dann auch
			if y = c.wideLiteral(y, e.Y); isWide(y.Type) {
				x = c.readKeyWide(x, e.X)
			}
		} else if c.readKeyCall(e.Y) != nil {
			if x = c.wideLiteral(x, e.X); isWide(x.Type) {
				y = c.readKeyWide(y, e.Y)
			}
		}
		both = x.Mode == Constant && y.Mode == Constant
		pcharPair := charPtrPair(x.Type, y.Type)
		if !compatible(x.Type, y.Type) && !pcharPair {
			bad()
		}
		ordered := e.Op == lexer.Lt || e.Op == lexer.Gt
		switch {
		case !pcharPair && (types.IsOrdinal(x.Type) || types.IsNumeric(x.Type) || isStringish(x.Type)):
		case xs != nil:
			if ordered {
				bad()
			}
		case pointersCompatible(x.Type, y.Type), charPtrPair(x.Type, y.Type):
			if e.Op != lexer.Eq && e.Op != lexer.Ne {
				bad()
			}
		default:
			bad()
		}
		if both {
			if types.IsInteger(x.Type) && types.IsInteger(y.Type) {
				switch dom := IntDomain(x, y); dom {
				case types.LongWord:
					x.Val, y.Val = types.IntVal(domainVal(x, dom)), types.IntVal(domainVal(y, dom))
				case types.QWord:
					x.Val = &types.Value{Kind: types.VInt, Int: domainVal(x, dom), U64: true}
					y.Val = &types.Value{Kind: types.VInt, Int: domainVal(y, dom), U64: true}
				}
			}
			res.Val = types.BoolVal(compareConst(e.Op, x, y))
		}
	default:
		bad()
	}
	if both && res.Val != nil {
		res.Mode = Constant
		// Hex-Literale ab $80000000 bleiben über gefaltete 32-Bit-Ausdrücke
		// hinweg im LongWord-Zusammenhang positiv ($80000000 or $40000000,
		// Etappe 27)
		if res.Val.Kind == types.VInt && res.Type == types.LongInt && res.Val.Int < 0 &&
			(x.Val.Hex32 || y.Val.Hex32) {
			res.Val.Hex32 = true
		}
		if res.Val.Kind == types.VInt && res.Type == types.Int64 && res.Val.Int < 0 &&
			(x.Val.Hex64 || y.Val.Hex64) {
			res.Val.Hex64 = true // ebenso $8000000000000000 or 1 neben QWord
		}
	}
	return res
}

// opNode liefert die Operatorposition für Fehler in gefalteten Ausdrücken.
type opNode struct{ pos source.Pos }

func (o opNode) Pos() source.Pos { return o.pos }

func asSet(t types.Type) *types.Set { s, _ := t.(*types.Set); return s }

func mergeSet(a, b *types.Set) types.Type {
	if a.Elem == nil {
		return b
	}
	return a
}

func strValue(x TypeAndValue) string {
	if x.Val.Kind == types.VInt {
		if types.Is(x.Type, types.WideChar) {
			return WideString(x.Val.Int)
		}
		return string([]byte{byte(x.Val.Int)})
	}
	return x.Val.Str
}

// WideString liefert einen WideChar-Wert als UTF-8; Surrogate werden wie zur
// Laufzeit zu U+FFFD, damit nie ungültiges UTF-8 entsteht.
func WideString(v int64) string {
	r := rune(v & 0xFFFF)
	if r >= 0xD800 && r <= 0xDFFF {
		r = utf8.RuneError
	}
	return string(r)
}

// compareConst vergleicht zwei verträgliche Konstanten.
func compareConst(op lexer.Kind, x, y TypeAndValue) bool {
	var cmp int
	switch {
	case x.Val.Kind == types.VSet:
		sub := func(a, b *types.Value) bool { // a ⊆ b
			for i := range a.Set {
				if a.Set[i]&^b.Set[i] != 0 {
					return false
				}
			}
			return true
		}
		switch op {
		case lexer.Eq:
			return x.Val.Set == y.Val.Set
		case lexer.Ne:
			return x.Val.Set != y.Val.Set
		case lexer.Le:
			return sub(x.Val, y.Val)
		default:
			return sub(y.Val, x.Val)
		}
	case x.Val.Kind == types.VNil || y.Val.Kind == types.VNil:
		cmp = 0
		if x.Val.Kind != y.Val.Kind {
			cmp = 1
		}
	case isStringish(x.Type) && isStringish(y.Type) && (x.Val.Kind == types.VString || y.Val.Kind == types.VString):
		a, b := strValue(x), strValue(y)
		switch {
		case a < b:
			cmp = -1
		case a > b:
			cmp = 1
		}
	case x.Val.Kind == types.VInt && y.Val.Kind == types.VInt:
		cmp = bigVal(x.Val).Cmp(bigVal(y.Val)) // mathematisch, auch QWord (Etappe 35)
	default:
		a, b := x.Val.AsReal(), y.Val.AsReal()
		switch {
		case a < b:
			cmp = -1
		case a > b:
			cmp = 1
		}
	}
	switch op {
	case lexer.Eq:
		return cmp == 0
	case lexer.Ne:
		return cmp != 0
	case lexer.Lt:
		return cmp < 0
	case lexer.Le:
		return cmp <= 0
	case lexer.Gt:
		return cmp > 0
	}
	return cmp >= 0
}

func (c *checker) setLit(e *ast.SetLit) TypeAndValue {
	res := TypeAndValue{Mode: Constant, Val: &types.Value{Kind: types.VSet}}
	var elem types.Type
	add := func(x TypeAndValue, ex ast.Expr) {
		if !types.IsOrdinal(x.Type) {
			c.fail(ex.Pos(), source.ErrOrdinalExprExpected, "")
		}
		h := host(x.Type)
		if types.IsInteger(x.Type) {
			h = types.LongInt // Mengen enthalten nur 0..255, auch bei Int64/QWord (Etappe 36)
		}
		if elem == nil {
			elem = h
		} else if h != elem {
			c.fail(ex.Pos(), source.ErrTypeMismatch, "")
		}
		if x.Mode == Constant && (x.Val.Int < 0 || x.Val.Int > 255) {
			c.fail(ex.Pos(), source.ErrConstOutOfRange, "")
		}
		if x.Mode != Constant {
			res.Mode = Value
		}
	}
	for _, el := range e.Elems {
		lo := c.expr(el.Lo)
		add(lo, el.Lo)
		if el.Hi == nil {
			if lo.Mode == Constant {
				res.Val.SetAdd(lo.Val.Int)
			}
			continue
		}
		hi := c.expr(el.Hi)
		add(hi, el.Hi)
		if lo.Mode == Constant && hi.Mode == Constant {
			for v := lo.Val.Int; v <= hi.Val.Int; v++ {
				res.Val.SetAdd(v)
			}
		}
	}
	if res.Mode != Constant {
		res.Val = nil
	}
	res.Type = &types.Set{Elem: elem}
	return res
}
