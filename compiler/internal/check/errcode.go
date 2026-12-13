package check

import (
	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Auswahl der Fehlernummer wie in TP 7.0 (Etappe 49). TP prüft die Typen beim
// Lesen; welche Nummer es meldet, hängt deshalb oft davon ab, womit ein
// Ausdruck beginnt und was dahinter stehen müsste. Die Regeln hier sind an
// TP 7.0 gemessen (testdata/etappe49/tp70_fehler.tsv).

// refCode ist die Nummer für einen Ausdruck e mit dem Ergebnis x, der dort
// steht, wo eine Variable verlangt ist: 20 für Konstanten und
// Standardprozeduren, 88 für einen Typnamen (es fehlt die Klammer der
// Umwandlung), 122 für Funktionen, Umwandlungen und andere Werte.
func (c *checker) refCode(e ast.Expr, x TypeAndValue) int {
	switch e := e.(type) {
	case *ast.UnaryExpr:
		if e.Op == lexer.At {
			return source.ErrInvalidVarRef
		}
		return source.ErrVarIdentExpected
	case *ast.BinaryExpr:
		return source.ErrInvalidVarRef
	case *ast.Ident, *ast.SelectorExpr, *ast.CallExpr, *ast.IndexExpr, *ast.DerefExpr, *ast.InheritedExpr:
		switch _, called := e.(*ast.CallExpr); {
		case x.Mode == TypeExpr:
			return source.ErrLParenExpected
		case x.Mode == NoValue && c.isBuiltinCall(e), x.Mode == Constant && !called, called && c.isNew(e):
			return source.ErrVarIdentExpected
		}
		return source.ErrInvalidVarRef
	}
	return source.ErrVarIdentExpected
}

// refArg prüft ein Argument, das eine Variable sein muss. next ist die Nummer
// für das Zeichen, das dahinter folgen muss ("," oder ")"): Bei P(I + 1)
// liest TP die Variable I und vermisst dann dieses Zeichen.
func (c *checker) refArg(a ast.Expr, next int) TypeAndValue {
	if b, ok := a.(*ast.BinaryExpr); ok {
		op, first := b.OpPos, b.X
		for {
			b, ok := first.(*ast.BinaryExpr)
			if !ok {
				break
			}
			op, first = b.OpPos, b.X
		}
		x := c.exprOrType(first)
		if x.Mode == Variable {
			c.fail(op, next, "")
		}
		c.fail(first.Pos(), c.refCode(first, x), "")
	}
	x := c.exprOrType(a)
	if x.Mode != Variable {
		c.fail(a.Pos(), c.refCode(a, x), "")
	}
	return x
}

// varArg prüft ein Argument für einen var-Parameter: eine beschreibbare
// Variable; next wie bei refArg.
func (c *checker) varArg(a ast.Expr, next int) TypeAndValue {
	x := c.refArg(a, next)
	if x.ReadOnly {
		c.fail(a.Pos(), source.ErrInvalidVarRef, "")
	}
	return x
}

// readArg prüft ein Argument, aus dem nur gelesen wird, das aber im Speicher
// liegen muss (untypisierter const-Parameter, Quelle von Move).
func (c *checker) readArg(a ast.Expr, next int) TypeAndValue {
	x := c.autoCall(a, c.refArg(a, next))
	if x.Mode != Variable {
		c.fail(a.Pos(), source.ErrInvalidVarRef, "") // Funktionsvariable: ihr Ergebnis
	}
	return x
}

// readOnlyCode ist die Nummer für das Schreiben in die schreibgeschützte
// Variable e: 122 für const-Parameter wie in TP; typisierte Konstanten und die
// Laufvariable von for … in sind nur in TPWA geschützt (43).
func (c *checker) readOnlyCode(e ast.Expr) int {
	for members := 0; ; {
		switch x := e.(type) {
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.DerefExpr:
			e = x.X
		case *ast.CallExpr: // Umwandlung einer Variable
			e = x.Args[0]
		case *ast.Ident:
			if m, ok := c.memberLookup(x); ok && members <= len(c.withs) {
				e = m.recv
				members++
				continue
			}
			sym, _ := c.scope.Lookup(x.Name)
			if v, ok := sym.(*types.Var); ok && isConstParam(v) {
				return source.ErrInvalidVarRef
			}
			return source.ErrIllegalAssignment
		default:
			return source.ErrIllegalAssignment
		}
	}
}

// isConstParam meldet einen const-Parameter, auch über absolute.
func isConstParam(v *types.Var) bool {
	if v.Absolute != nil {
		v = v.Absolute
	}
	return v.Kind == types.ParamVar && v.Mode == types.ByConst
}

// stmtHead prüft den Bezeichner, mit dem eine Zuweisung oder ein Aufruf
// beginnt: Eine Konstante leitet keine Anweisung ein (113), hinter einem
// Typnamen fehlt die Klammer (88), hinter einer Prozedur das Ende (85).
func (c *checker) stmtHead(e ast.Expr) {
	var id *ast.Ident
	var sym types.Symbol
	var parent ast.Expr // der Knoten, der direkt auf den Bezeichner folgt
	for id == nil {
		switch x := e.(type) {
		case *ast.SelectorExpr:
			if s, ok := c.qualified(x); ok {
				id, sym = x.Sel, s
				continue
			}
			parent, e = x, x.X
		case *ast.IndexExpr:
			parent, e = x, x.X
		case *ast.DerefExpr:
			parent, e = x, x.X
		case *ast.CallExpr:
			parent, e = x, x.Fun
		case *ast.Ident:
			if c.isMember(x) {
				return
			}
			id = x
			sym, _ = c.scope.Lookup(x.Name)
		default:
			return
		}
	}
	_, called := parent.(*ast.CallExpr)
	switch s := sym.(type) {
	case *types.Const:
		c.fail(id.Pos(), source.ErrInStatement, "")
	case *types.TypeName:
		if s.Type == types.Type(types.OpenString) {
			c.fail(id.Pos(), source.ErrInStatement, "OpenString only allowed for parameters")
		}
		_, selected := parent.(*ast.SelectorExpr)
		if _, obj := s.Type.(*types.Object); !called && !(selected && obj) {
			c.fail(id.Pos(), source.ErrLParenExpected, "")
		}
	case *types.Proc:
		if !s.IsFunc && parent != nil && !called {
			c.fail(id.Pos(), source.ErrSemicolonExpected, "")
		}
	case *types.Var:
		if pt, ok := s.Type.(*types.ProcType); ok && !pt.IsFunc && parent != nil && !called {
			c.fail(id.Pos(), source.ErrSemicolonExpected, "") // P^ mit P: procedure
		}
	case *types.Builtin:
		if !s.Unsupported && !s.IsFunc && parent != nil && !called {
			c.fail(id.Pos(), source.ErrSemicolonExpected, "")
		}
	}
}

// headCall ist der Aufruf, mit dem die Anweisung e beginnt, oder nil: F(1) in
// F(1), F(1)^ und F(1).X[2].
func headCall(e ast.Expr) *ast.CallExpr {
	var call *ast.CallExpr
	for {
		switch x := e.(type) {
		case *ast.CallExpr:
			call, e = x, x.Fun
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.DerefExpr:
			e = x.X
		default:
			return call
		}
	}
}

// typeMember meldet Typ.Name außerhalb der Methoden des Typs: Eine Methode
// lässt sich so nicht aufrufen (143), alles andere ist keine (150). Bei
// anderen Typen fehlt die Klammer der Umwandlung (88).
func (c *checker) typeMember(e *ast.SelectorExpr, t types.Type) {
	obj, ok := t.(*types.Object)
	if !ok {
		c.fail(e.X.Pos(), source.ErrLParenExpected, "")
	}
	if m := obj.Method(e.Sel.Name); m == nil || !c.visibleMethod(m) {
		c.fail(e.Sel.Pos(), source.ErrMethodExpected, "%s", e.Sel.Text)
	}
	c.fail(e.Sel.Pos(), source.ErrInvalidProcRef, "")
}

// badOperands meldet Operanden, für die es den Operator nicht gibt: 143 für
// Prozedurvariablen, 26, wenn die Typen nicht zueinander passen, 41, wenn der
// Operator für den Typ nicht definiert ist.
func (c *checker) badOperands(e *ast.BinaryExpr, x, y TypeAndValue) {
	for _, o := range []struct {
		t types.Type
		e ast.Expr
	}{{x.Type, e.X}, {y.Type, e.Y}} {
		if _, ok := o.t.(*types.ProcType); ok {
			c.fail(o.e.Pos(), source.ErrInvalidProcRef, "")
		}
	}
	code := source.ErrTypeMismatch
	if e.Op == lexer.In {
		if !types.IsOrdinal(x.Type) || asSet(y.Type) == nil {
			code = source.ErrOperandTypes
		}
	} else if compatible(x.Type, y.Type) || charPtrPair(x.Type, y.Type) {
		code = source.ErrOperandTypes
	}
	c.fail(e.OpPos, code, "")
}

// isBuiltinCall meldet, ob e der Aufruf einer Standardroutine ist.
func (c *checker) isBuiltinCall(e ast.Expr) bool {
	key := e
	if sel, ok := e.(*ast.SelectorExpr); ok {
		key = sel.Sel
	}
	call := c.info.Calls[key]
	return call != nil && call.Kind == CallBuiltin
}

// isNew meldet, ob e ein Aufruf New(…) im Ausdruck ist. Für TP bleibt New auch
// dort eine Standardprozedur.
func (c *checker) isNew(e ast.Expr) bool {
	call := c.info.Calls[e]
	return call != nil && call.Kind == CallBuiltin && call.Builtin.ID == BNew
}

// namesOpenString meldet, ob e der Name OpenString ist.
func (c *checker) namesOpenString(e ast.Node) bool {
	var id *ast.Ident
	switch e := e.(type) {
	case *ast.Ident:
		if c.isMember(e) {
			return false
		}
		id = e
	case *ast.NamedType:
		if e.Unit != nil {
			return false
		}
		id = e.Name
	default:
		return false
	}
	sym, _ := c.scope.Lookup(id.Name)
	tn, ok := sym.(*types.TypeName)
	return ok && tn.Type == types.Type(types.OpenString)
}
