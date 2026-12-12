package check

import (
	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// ---------------------------------------------------------------------------
// Aufrufe

// callee löst den aufgerufenen Namen auf, ohne ihn als Ausdruck zu bewerten.
func (c *checker) callee(fun ast.Expr) (types.Symbol, *ast.Ident) {
	switch f := fun.(type) {
	case *ast.Ident:
		if c.isMember(f) {
			return nil, f
		}
		return c.lookup(f), f
	case *ast.SelectorExpr:
		if sym, ok := c.qualified(f); ok {
			return sym, f.Sel
		}
	}
	return nil, nil
}

func (c *checker) call(e *ast.CallExpr) TypeAndValue {
	if call, ok := c.methodCallee(e.Fun); ok { // Methode (Etappe 22)
		c.info.Calls[e] = call
		c.args(e, call.Proc.Sig.Params)
		return methodResult(call.Method)
	}
	sym, id := c.callee(e.Fun)
	switch s := sym.(type) {
	case *types.Proc:
		c.info.Calls[e] = &Call{Kind: CallProc, Proc: s}
		c.args(e, s.Sig.Params)
		if s.IsFunc {
			return TypeAndValue{Mode: Value, Type: s.Sig.Result}
		}
		return TypeAndValue{Mode: NoValue}
	case *types.Builtin:
		c.info.Calls[e] = &Call{Kind: CallBuiltin, Builtin: s}
		return c.builtin(id, s, e.Args, e.Rparen)
	case *types.TypeName:
		c.noOpenString(s.Type, e.Pos(), source.ErrInExpression)
		c.info.Calls[e] = &Call{Kind: CallTypecast, Type: s.Type}
		return c.typecast(e, s.Type)
	case *types.Unit, *types.Label, *types.Const:
		c.fail(e.Fun.Pos(), source.ErrInvalidProcRef, "")
	}
	// Aufruf über eine Prozedurvariable (TP 5.0)
	x := c.exprNoCall(e.Fun)
	pt, ok := x.Type.(*types.ProcType)
	if !ok || (x.Mode != Variable && x.Mode != Value) {
		if x.Type == untyped {
			c.fail(e.Fun.Pos(), source.ErrIllegalAssignment, "") // P^(1)
		}
		if e == c.stmtCall {
			c.fail(e.Fun.Pos(), source.ErrAssignExpected, "") // I(1) als Anweisung
		}
		c.fail(e.Fun.Pos(), source.ErrProcVarExpected, "")
	}
	c.info.Calls[e] = &Call{Kind: CallIndirect, Sig: pt.Sig, Fun: e.Fun}
	c.args(e, pt.Sig.Params)
	if pt.IsFunc {
		return TypeAndValue{Mode: Value, Type: pt.Sig.Result}
	}
	return TypeAndValue{Mode: NoValue}
}

// argCount prüft die Zahl der Argumente wie TP: zu viele ergibt `")" expected`
// beim ersten überzähligen, zu wenige `"," expected` vor der Klammer, leere
// Klammern Error 42, weil dort ein Ausdruck fehlt.
func (c *checker) argCount(args []ast.Expr, rparen source.Pos, lo, hi int) {
	if len(args) > hi {
		c.fail(args[hi].Pos(), source.ErrRParenExpected, "")
	}
	if len(args) == 0 && lo > 0 {
		c.fail(rparen, source.ErrInExpression, "")
	}
	if len(args) < lo {
		c.fail(rparen, source.ErrCommaExpected, "")
	}
}

func (c *checker) args(e *ast.CallExpr, params []*types.Param) {
	if len(e.Args) == 0 && len(params) > 0 && params[0].Mode == types.ByVar {
		c.fail(e.Rparen, source.ErrVarIdentExpected, "")
	}
	c.argCount(e.Args, e.Rparen, len(params), len(params))
	for i, a := range e.Args {
		p := params[i]
		next := source.ErrCommaExpected // was hinter dem Argument folgen muss
		if i == len(params)-1 {
			next = source.ErrRParenExpected
		}
		if oa, ok := p.Type.(*types.OpenArray); ok {
			c.openArg(p.Mode, oa, a, next)
			continue
		}
		switch {
		case p.Open: // offener String: jede String-Variable (Etappe 47)
			if x := c.varArg(a, next); !types.IsString(x.Type) {
				c.fail(a.Pos(), source.ErrTypeMismatch, "")
			}
		case p.Mode == types.ByVar:
			x := c.varArg(a, next)
			// {$V-}: jede String-Variable für einen String-Parameter (Etappe 22a)
			relaxed := !c.strictVar && types.IsString(p.Type) && types.IsString(x.Type)
			if p.Type != nil && x.Type != p.Type && !objectAssignable(p.Type, x.Type) && !relaxed {
				c.fail(a.Pos(), source.ErrTypeMismatch, "")
			}
		case p.Type == nil: // untypisierter const-Parameter
			c.readArg(a, next)
		default:
			c.assignable(p.Type, c.operand(p.Type, a), a)
		}
	}
}

// openArg prüft ein Argument für einen offenen Array-Parameter (Etappe 46):
// eine Variable vom Elementtyp (ein Element), ein Array oder offenes Array
// mit diesem Elementtyp; ohne var auch das Array-Ergebnis einer Funktion und
// bei Char und WideChar eine Zeichenkettenkonstante. Elementtypen müssen
// derselbe Typ sein.
func (c *checker) openArg(mode types.ParamMode, t *types.OpenArray, a ast.Expr, next int) {
	var x TypeAndValue
	if mode == types.ByVar {
		x = c.varArg(a, next)
	} else if _, isProc := t.Elem.(*types.ProcType); isProc {
		x = c.operand(t.Elem, a) // Prozedurvariable, kein Aufruf
	} else {
		x = c.expr(a)
	}
	if x.Mode == Constant && isStringish(x.Type) {
		switch t.Elem {
		case types.Char:
			c.pcharLit(a, strValue(x))
			return
		case types.WideChar:
			s := strValue(x)
			if types.Is(x.Type, types.Char) {
				s = WideString(x.Val.Int) // über den Code, wie sonst auch
			}
			c.pwideLit(a, s)
			return
		}
	}
	if x.Type == t.Elem && x.Mode == Variable {
		return // ein Element, auch wenn T selbst ein Array ist
	}
	switch xt := x.Type.(type) {
	case *types.OpenArray:
		if xt.Elem == t.Elem {
			return
		}
	case *types.Array:
		if xt.Elem == t.Elem {
			return
		}
	}
	if x.Mode != Variable {
		c.fail(a.Pos(), source.ErrInvalidVarRef, "") // ein Wert ist keine Variable: Sum(5)
	}
	c.fail(a.Pos(), source.ErrTypeMismatch, "")
}

// typecast prüft T(x): Wertumwandlung zwischen Ordinaltypen, zwischen Zeigern
// sowie zwischen Zeigern und Ganzzahlen mit der Größe eines Zeigers (unter
// win64 auch ganzzahlige Konstanten mit 4 Byte); sonst Variablenumwandlung
// bei gleicher Größe.
func (c *checker) typecast(e *ast.CallExpr, t types.Type) TypeAndValue {
	_, tPtr := t.(*types.Pointer)
	_, tProc := t.(*types.ProcType)
	if len(e.Args) == 0 && !tPtr && !types.IsOrdinal(t) {
		c.fail(e.Rparen, source.ErrVarIdentExpected, "") // in andere Typen nur Variablen
	}
	c.argCount(e.Args, e.Rparen, 1, 1)
	a := e.Args[0]
	if _, ok := a.(*ast.BinaryExpr); ok && tProc {
		c.refArg(a, source.ErrRParenExpected) // TProc(P + 1)
	}
	x := c.exprNoCall(a)
	// Eine Funktionsvariable ist in TRec(F) und TProc(F) die Variable selbst,
	// in LongInt(F) und Pointer(F) ihr Aufruf (Etappe 51).
	if _, ok := x.Type.(*types.ProcType); ok && !tProc &&
		(tPtr || types.IsOrdinal(t) || x.Mode != Variable || x.Type.Size() != t.Size()) {
		x = c.autoCall(a, x)
	}
	if x.Mode == Variable && (x.Type == untyped || (x.Type.Size() == t.Size() && !types.IsOrdinal(t) && !types.IsOrdinal(x.Type))) {
		return TypeAndValue{Mode: Variable, Type: t, ReadOnly: x.ReadOnly}
	}
	_, xPtr := x.Type.(*types.Pointer)
	xPtr = xPtr || x.Type == types.Nil
	// Pointer ↔ prozeduraler Typ wie Zeiger untereinander (TP 5.0: TProc(P))
	tPtr = tPtr || tProc
	if _, ok := x.Type.(*types.ProcType); ok {
		xPtr = true
	}
	switch {
	case types.IsOrdinal(t) && types.IsOrdinal(x.Type):
		if x.Mode == Constant {
			return TypeAndValue{Mode: Constant, Type: t, Val: types.IntVal(truncate(t, x.Val.Int))}
		}
		if x.Mode == Variable && x.Type.Size() == t.Size() {
			return TypeAndValue{Mode: Variable, Type: t, ReadOnly: x.ReadOnly}
		}
		return TypeAndValue{Mode: Value, Type: t}
	case tPtr && xPtr,
		tPtr && types.IsInteger(x.Type) && x.Type.Size() == c.layout.PtrSize,
		// Konstanten mit 4 Byte auch bei 8-Byte-Zeigern wie Delphi
		// (Etappe 38: Pointer($12345678) unter win64); erweitert wie die
		// Umwandlung nach Int64
		tPtr && types.IsInteger(x.Type) && x.Mode == Constant && x.Type.Size() == 4 && c.layout.PtrSize == 8,
		xPtr && types.IsInteger(t) && (t.Size() == c.layout.PtrSize || types.Is64BitInt(t)):
		return TypeAndValue{Mode: Value, Type: t}
	case x.Mode == Variable && x.Type.Size() == t.Size():
		return TypeAndValue{Mode: Variable, Type: t, ReadOnly: x.ReadOnly}
	}
	if !tPtr && !types.IsOrdinal(t) {
		c.refArg(a, source.ErrRParenExpected) // in andere Typen nur Variablen: Real(5)
	}
	c.fail(e.Pos(), source.ErrInvalidTypecast, "")
	return TypeAndValue{}
}

// truncate schneidet einen Ordinalwert bei einer Typumwandlung auf die Breite
// des Zieltyps zu.
func truncate(t types.Type, v int64) int64 {
	lo, _ := types.Bounds(t)
	switch {
	case t.Size() == 1 && lo < 0:
		return int64(int8(v))
	case t.Size() == 1:
		return int64(uint8(v))
	case t.Size() == 2 && lo < 0:
		return int64(int16(v))
	case t.Size() == 2:
		return int64(uint16(v))
	case t.Size() == 8:
		return v
	case types.Is(t, types.LongBool): // jeder Wert ungleich 0 ist True (Etappe 29)
		if v != 0 {
			return 1
		}
		return 0
	case lo >= 0: // LongWord (Etappe 27)
		return int64(uint32(v))
	}
	return int64(int32(v))
}

// ---------------------------------------------------------------------------
// Anweisungen

func (c *checker) compound(s *ast.CompoundStmt) {
	for _, st := range s.Stmts {
		c.stmt(st)
	}
}

func (c *checker) cond(e ast.Expr) {
	if x := c.expr(e); !types.IsBool(x.Type) {
		c.fail(e.Pos(), source.ErrBoolExprExpected, "")
	}
}

func (c *checker) loopBody(s ast.Stmt) {
	c.loops++
	c.stmt(s)
	c.loops--
}

func (c *checker) stmt(s ast.Stmt) {
	if b, ok := ast.StmtBaseOf(s); ok {
		saved := c.strictVar
		c.strictVar = b.StrictVarStrings
		defer func() { c.strictVar = saved }()
	}
	switch s := s.(type) {
	case *ast.EmptyStmt:
	case *ast.CompoundStmt:
		c.compound(s)
	case *ast.AssignStmt:
		c.assign(s)
	case *ast.CallStmt:
		// Aufrufe eigener Funktionen dürfen als Anweisung stehen, das Ergebnis
		// wird verworfen (wie {$X+} in TP 6/7 und Delphi, hier immer an). Wie
		// dort gilt das nicht für die Standardfunktionen der System-Unit.
		if s.Paren {
			c.parenStmt(s)
			break
		}
		c.stmtHead(s.Call)
		c.stmtCall = headCall(s.Call)
		x := c.exprOrType(s.Call)
		old := c.info.Calls[s.Call]
		if pt, ok := x.Type.(*types.ProcType); ok && (x.Mode == Variable || x.Mode == Value) && (old == nil || old.Kind == CallTypecast) {
			// parameterlose Prozedurvariable als Anweisung: P;
			if len(pt.Sig.Params) > 0 {
				c.fail(s.End, source.ErrLParenExpected, "")
			}
			c.callProcVar(s.Call, x, pt)
			break
		}
		if x.Type == untyped {
			c.fail(s.Call.Pos(), source.ErrIllegalAssignment, "") // P^ mit P: Pointer
		}
		switch s.Call.(type) {
		case *ast.IndexExpr, *ast.DerefExpr:
			c.fail(s.End, source.ErrAssignExpected, "")
		}
		if x.Mode == Variable {
			c.fail(s.End, source.ErrAssignExpected, "")
		}
		if x.Mode != NoValue && !c.isProcCall(s.Call) {
			c.fail(s.Call.Pos(), source.ErrInvalidVarRef, "")
		}
	case *ast.IfStmt:
		c.cond(s.Cond)
		c.stmt(s.Then)
		if s.Else != nil {
			c.stmt(s.Else)
		}
	case *ast.CaseStmt:
		x := c.expr(s.X)
		// Int64 und QWord als Selektor (Etappe 35): Integer ist unter Layout64
		// Int64, case mit Integer muss dort ebenso gehen.
		if !types.IsOrdinal(x.Type) || types.Is(x.Type, types.LongBool) {
			c.fail(s.X.Pos(), source.ErrOrdinalExprExpected, "")
		}
		for _, arm := range s.Arms {
			for _, l := range arm.Labels {
				for _, e := range []ast.Expr{l.Lo, l.Hi} {
					if e == nil {
						continue
					}
					k := c.constExpr(e)
					if isWide(x.Type) {
						k = c.wideLiteral(k, e)
					}
					if !types.IsOrdinal(k.Type) || !compatible(x.Type, k.Type) {
						c.fail(e.Pos(), source.ErrCaseConstType, "")
					}
					if types.IsLongWord(x.Type) {
						if _, ok := U32Value(k); !ok {
							c.fail(e.Pos(), source.ErrConstOutOfRange, "")
						}
					}
					if types.IsQWord(x.Type) { // case mit QWord (Etappe 35)
						if _, ok := U64Value(k); !ok {
							c.fail(e.Pos(), source.ErrConstOutOfRange, "")
						}
					}
				}
			}
			c.stmt(arm.Body)
		}
		for _, st := range s.Else {
			c.stmt(st)
		}
	case *ast.WhileStmt:
		c.cond(s.Cond)
		c.loopBody(s.Body)
	case *ast.RepeatStmt:
		c.loops++
		for _, st := range s.Body {
			c.stmt(st)
		}
		c.loops--
		c.cond(s.Cond)
	case *ast.ForStmt:
		v := c.forVar(s.Var)
		if !types.IsOrdinal(v.Type) || types.Is(v.Type, types.LongBool) {
			c.fail(s.Var.Pos(), source.ErrInvalidForVar, "")
		}
		c.assignable(v.Type, c.expr(s.From), s.From)
		c.assignable(v.Type, c.expr(s.To), s.To)
		c.loopBody(s.Body)
	case *ast.ForInStmt:
		c.forIn(s)
	case *ast.WithStmt:
		n := len(c.withs)
		for i := range s.Records {
			x := c.autoDeref(&s.Records[i], c.autoCall(s.Records[i], c.exprNoCall(s.Records[i])))
			r := s.Records[i]
			w := withEntry{expr: r, readOnly: x.ReadOnly}
			switch t := x.Type.(type) {
			case *types.Record:
				w.rec = t
			case *types.Object: // Felder und Methoden (Etappe 22)
				w.rec, w.obj = t, t
			}
			if x.Mode == Constant {
				code := source.ErrInvalidVarRef // (5)
				if _, ok := r.(*ast.Ident); ok {
					code = source.ErrVarIdentExpected
				}
				c.fail(r.Pos(), code, "")
			}
			if w.rec == nil || x.Mode != Variable {
				c.fail(r.Pos(), source.ErrRecordVarExpected, "")
			}
			c.withs = append(c.withs, w)
		}
		c.stmt(s.Body)
		c.withs = c.withs[:n]
	case *ast.GotoStmt:
		l := c.labelSym(s.Label)
		if !l.Used {
			l.Used, l.UsedAt = true, s.Label.Pos()
		}
	case *ast.LabeledStmt:
		c.label(s.Label)
		c.stmt(s.Stmt)
	default:
		panic("check: unbekannte Anweisung")
	}
}

// parenHead prüft einen Ausdruck, der ganz in Klammern am Anfang einer
// Anweisung steht (Etappe 51). TP nimmt dort nur Variablen.
func (c *checker) parenHead(e ast.Expr) TypeAndValue {
	x := c.exprNoCall(e)
	if pt, ok := x.Type.(*types.ProcType); ok && !pt.IsFunc {
		c.fail(e.Pos(), source.ErrInvalidProcRef, "")
	} else if x.Mode != Variable || ok {
		c.fail(e.Pos(), source.ErrInvalidVarRef, "")
	}
	return x
}

// parenStmt meldet eine Anweisung, die nur aus einer Klammer besteht: (I).
func (c *checker) parenStmt(s *ast.CallStmt) {
	if x := c.parenHead(s.Call); x.Type == untyped {
		c.fail(s.Call.Pos(), source.ErrIllegalAssignment, "")
	}
	c.fail(s.End, source.ErrAssignExpected, "")
}

// isProcCall meldet, ob e ein Aufruf einer eigenen Prozedur oder Funktion ist.
func (c *checker) isProcCall(e ast.Expr) bool {
	key := e
	if sel, ok := e.(*ast.SelectorExpr); ok {
		key = sel.Sel
	}
	call := c.info.Calls[key]
	return call != nil && (call.Kind == CallProc || call.Kind == CallIndirect)
}

func (c *checker) assign(s *ast.AssignStmt) {
	var dst types.Type
	// Zuweisung an den Funktionsnamen setzt das Ergebnis.
	if id, ok := s.Lhs.(*ast.Ident); ok && !s.Paren {
		if m, isMember := c.memberLookup(id); isMember {
			// Zuweisung an den Namen der Methodenfunktion in ihrem Rumpf
			if p := methodProc(m); p != nil && p.IsFunc && c.enclosed[p] {
				dst = p.Sig.Result
				c.info.Uses[id] = p
				c.record(id, TypeAndValue{Mode: Variable, Type: dst})
			}
		} else if p, ok := c.lookup(id).(*types.Proc); ok && p.IsFunc && c.enclosed[p] {
			dst = p.Sig.Result
			c.record(id, TypeAndValue{Mode: Variable, Type: dst})
		}
	}
	if dst == nil {
		var x TypeAndValue
		if s.Paren {
			x = c.parenHead(s.Lhs)
		} else {
			c.stmtHead(s.Lhs)
			c.stmtCall = headCall(s.Lhs)
			x = c.exprOrType(s.Lhs)
		}
		_, isFile := x.Type.(*types.File)
		switch {
		case x.Mode == NoValue: // hinter einem Prozeduraufruf ist die Anweisung zu Ende
			c.fail(s.Lhs.Pos(), source.ErrSemicolonExpected, "")
		case x.Mode != Variable:
			c.fail(s.Lhs.Pos(), c.refCode(s.Lhs, x), "")
		case x.ReadOnly:
			c.fail(s.Lhs.Pos(), c.readOnlyCode(s.Lhs), "")
		case isFile || x.Type == untyped:
			c.fail(s.Lhs.Pos(), source.ErrIllegalAssignment, "")
		}
		dst = x.Type
	}
	c.assignable(dst, c.operand(dst, s.Rhs), s.Rhs)
}

// forVar prüft die Laufvariable: eine einfache, beschreibbare Variable des
// aktuellen Blocks.
func (c *checker) forVar(id *ast.Ident) *types.Var {
	if c.isMember(id) {
		c.fail(id.Pos(), source.ErrInvalidForVar, "")
	}
	sym := c.lookup(id)
	v, ok := sym.(*types.Var)
	if !ok {
		code := source.ErrVarIdentExpected
		switch s := sym.(type) {
		case *types.TypeName:
			code = source.ErrLParenExpected
		case *types.Proc:
			if s.IsFunc {
				code = source.ErrInvalidVarRef
			}
		}
		c.fail(id.Pos(), code, "")
	}
	if isConstParam(v) {
		c.fail(id.Pos(), source.ErrInvalidVarRef, "")
	}
	if v.ReadOnly || c.readOnly[v] || v.Owner != c.proc ||
		(v.Kind != types.LocalVar && v.Kind != types.GlobalVar && !(v.Kind == types.ParamVar && v.Mode == types.ByValue)) {
		c.fail(id.Pos(), source.ErrInvalidForVar, "")
	}
	c.record(id, TypeAndValue{Mode: Variable, Type: v.Type})
	return v
}

func (c *checker) forIn(s *ast.ForInStmt) {
	v := c.forVar(s.Var)
	x := c.expr(s.In)
	var elem types.Type
	switch t := x.Type.(type) {
	case *types.Array:
		elem = t.Elem
	case *types.OpenArray:
		elem = t.Elem
	case *types.String:
		// Mit WideChar-Laufvariable läuft die Schleife über die Zeichen
		// (UTF-8 dekodiert), sonst über die Bytes.
		elem = types.Char
		if isWide(v.Type) {
			elem = types.WideChar
		}
	case *types.Set:
		elem = t.Elem
		if elem == nil {
			elem = v.Type
		}
	default:
		switch {
		case types.Is(x.Type, types.Char):
			elem = types.Char
		case types.Is(x.Type, types.WideChar):
			elem = types.WideChar
		default:
			c.fail(s.In.Pos(), source.ErrTypeMismatch, "array, string or set expected")
		}
	}
	if !c.isAssignable(v.Type, TypeAndValue{Mode: Value, Type: elem}) {
		c.fail(s.Var.Pos(), source.ErrTypeMismatch, "")
	}
	if c.readOnly == nil {
		c.readOnly = map[*types.Var]bool{}
	}
	c.readOnly[v] = true
	c.loopBody(s.Body)
	delete(c.readOnly, v)
}

// labelSym löst eine Marke auf; sie muss im aktuellen Block deklariert sein
// (TP erlaubt keine Sprünge aus einer Prozedur heraus).
func (c *checker) labelSym(id *ast.Ident) *types.Label {
	sym, sc := c.scope.Lookup(id.Name)
	l, ok := sym.(*types.Label)
	switch {
	case sym == nil:
		c.fail(id.Pos(), source.ErrUnknownIdent, "%s", id.Text)
	case !ok:
		c.fail(id.Pos(), source.ErrLabelExpected, "")
	case sc != c.scope:
		c.fail(id.Pos(), source.ErrLabelNotInBlock, "")
	}
	c.info.Uses[id] = l
	return l
}

func (c *checker) label(id *ast.Ident) {
	if sym, _ := c.scope.Lookup(id.Name); !c.isMember(id) {
		switch sym.(type) { // I: … ohne Marke I ist eine angefangene Anweisung
		case *types.Var:
			c.fail(id.Pos(), source.ErrAssignExpected, "")
		case *types.Proc:
			c.fail(id.Pos(), source.ErrSemicolonExpected, "")
		}
	}
	l := c.labelSym(id)
	if l.Defined {
		c.fail(id.Pos(), source.ErrLabelDefined, "")
	}
	l.Defined = true
}

// methodProc liefert die Routine einer Methode, nil bei Feldern.
func methodProc(m member) *types.Proc {
	if m.method == nil {
		return nil
	}
	return m.method.Proc
}
