package check

import (
	"unicode/utf16"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

var noPos source.Pos

// decls prüft Deklarationen in Reihenfolge. intf: Interface-Teil einer Unit.
func (c *checker) decls(ds []ast.Decl, intf bool) {
	for i := 0; i < len(ds); i++ {
		switch d := ds[i].(type) {
		case *ast.LabelDecl:
			for _, id := range d.Labels {
				c.declare(id, types.NewLabel(id.Name, id.Text, id.Pos()))
			}
		case *ast.ConstDecl:
			c.constDecl(d)
		case *ast.TypeDecl:
			// Ein type-Teil endet, wenn keine TypeDecl mehr folgt; erst dann
			// werden Zeiger mit Vorwärtsverweis aufgelöst.
			c.typeDecl(d)
			if i+1 == len(ds) || !isTypeDecl(ds[i+1]) {
				c.resolvePending()
			}
		case *ast.VarDecl:
			c.varDecl(d)
		case *ast.ProcDecl:
			c.procDecl(d, intf)
		}
	}
}

func isTypeDecl(d ast.Decl) bool { _, ok := d.(*ast.TypeDecl); return ok }

// ---------------------------------------------------------------------------
// Konstanten

func (c *checker) constDecl(d *ast.ConstDecl) {
	if d.Type == nil {
		x := c.expr(d.Value)
		if x.Mode != Constant {
			c.fail(d.Value.Pos(), source.ErrCannotEvaluate, "")
		}
		c.declare(d.Name, types.NewConst(d.Name.Name, d.Name.Text, d.Name.Pos(), x.Type, x.Val))
		return
	}
	t := c.typeExpr(d.Type)
	c.resolvePending()
	if containsFile(t) {
		c.fail(d.Type.Pos(), source.ErrFileNotAllowed, "")
	}
	c.addStatic(d.Name.Pos(), t.Size()) // vor dem Auswerten des Werts
	val := c.typedConst(t, d.Value)
	v := types.NewVar(d.Name.Name, d.Name.Text, d.Name.Pos(), types.TypedConst, t)
	v.ReadOnly, v.Val, v.Owner = true, val, c.proc
	c.declare(d.Name, v)
}

// typedConst wertet den Wert einer typisierten Konstante für den Typ t aus.
func (c *checker) typedConst(t types.Type, e ast.Expr) *types.Value {
	// (5) ist ein Array mit einem Element oder nur ein Wert in Klammern
	val, isList := e, false
	if l, ok := e.(*ast.ConstList); ok {
		if isList = len(l.Elems) > 1; !isList {
			val = l.Elems[0]
		}
	}
	switch t := t.(type) {
	case *types.Array:
		// Ein String passender Länge darf ein packed array of Char belegen.
		if types.Is(t.Elem, types.Char) {
			if !isList {
				x := c.expr(val)
				if x.Mode == Constant && x.Val.Kind == types.VString {
					if int64(len(x.Val.Str)) != t.Len() {
						c.fail(e.Pos(), source.ErrStringLenMismatch, "%d characters expected", t.Len())
					}
					elems := make([]*types.Value, t.Len())
					for i := range elems {
						elems[i] = types.IntVal(int64(x.Val.Str[i]))
					}
					return &types.Value{Kind: types.VList, Elems: elems}
				}
			}
		}
		// Ein String belegt ein WideChar-Array, wenn seine Länge in
		// UTF-16-Elementen genau passt (Etappe 27).
		if types.Is(t.Elem, types.WideChar) {
			if !isList {
				x := c.expr(val)
				if x.Mode == Constant && x.Val.Kind == types.VString {
					units := utf16.Encode([]rune(x.Val.Str))
					if int64(len(units)) != t.Len() {
						c.fail(e.Pos(), source.ErrStringLenMismatch, "%d characters expected", t.Len())
					}
					elems := make([]*types.Value, len(units))
					for i, u := range units {
						elems[i] = types.IntVal(int64(u))
					}
					return &types.Value{Kind: types.VList, Elems: elems}
				}
			}
		}
		elems := []ast.Expr{e} // 5 für ein Array mit einem Element (TP verlangt die Klammern)
		l, ok := e.(*ast.ConstList)
		if ok {
			elems = l.Elems
		}
		switch n := int64(len(elems)); {
		case n == t.Len():
		case !ok && (types.Is(t.Elem, types.Char) || types.Is(t.Elem, types.WideChar)):
			x := c.expr(e)
			if x.Mode != Constant && isStringish(x.Type) {
				c.fail(e.Pos(), source.ErrCannotEvaluate, "")
			}
			if isStringish(x.Type) { // 'a' ist ein Char (TP füllt mit #0 auf)
				c.fail(e.Pos(), source.ErrStringLenMismatch, "%d characters expected", t.Len())
			}
			c.fail(e.Pos(), source.ErrStringConstExpected, "")
		case !ok:
			c.fail(e.Pos(), source.ErrLParenExpected, "%d elements expected", t.Len())
		case n < t.Len():
			c.fail(e.Pos(), source.ErrCommaExpected, "%d elements expected", t.Len())
		default:
			c.fail(elems[t.Len()].Pos(), source.ErrRParenExpected, "%d elements expected", t.Len())
		}
		v := &types.Value{Kind: types.VList}
		for _, el := range elems {
			v.Elems = append(v.Elems, c.typedConst(t.Elem, el))
		}
		return v
	case *types.Record:
		return c.recordConst(t.Fields, e)
	case *types.Object:
		// Felder wie bei Records; das VMT-Feld setzt ir (Etappe 22, wie TP 5.5)
		return c.recordConst(t.Fields, e)
	}
	if val != e {
		return c.typedConst(t, val)
	}
	if isList {
		c.fail(e.(*ast.ConstList).Elems[1].Pos(), source.ErrRParenExpected, "") // nur Arrays haben mehrere Werte
	}
	switch t := t.(type) {
	case *types.ProcType:
		// Routine der obersten Ebene oder nil (TP 5.0)
		if _, isNil := e.(*ast.NilLit); isNil {
			c.expr(e)
			return &types.Value{Kind: types.VNil}
		}
		p, ok := c.procRef(e, false)
		if !ok {
			code := source.ErrVarIdentExpected
			switch c.exprOrType(e).Mode {
			case TypeExpr:
				code = source.ErrLParenExpected
			case Variable:
				code = source.ErrCannotEvaluate
			}
			c.fail(e.Pos(), code, "")
		}
		c.assignable(t, c.procRefValue(e, p), e)
		return &types.Value{Kind: types.VProc, Proc: p}
	}
	x := c.expr(e)
	if p := c.addrConst(e); p != nil {
		c.assignable(t, x, e)
		return &types.Value{Kind: types.VProc, Proc: p}
	}
	if x.Mode != Constant {
		if _, ptr := t.(*types.Pointer); ptr {
			if v := c.staticAddr(e); v != nil {
				// Char-Array als PChar, auch Buf + N (TP, Etappe 54)
				c.assignable(t, x, e)
				if c.isBuffer(e) {
					return v
				}
			}
		}
		c.fail(e.Pos(), source.ErrCannotEvaluate, "")
	}
	if isWide(t) {
		x = c.wideLiteral(x, e)
	}
	if types.IsString(t) && !isStringish(x.Type) {
		c.fail(e.Pos(), source.ErrStringConstExpected, "")
	}
	c.assignable(t, x, e)
	if types.IsCharPtr(t) && isStringish(x.Type) {
		return types.StrVal(strValue(x)) // Literal im Datensegment (Etappe 19, PWideChar 27)
	}
	if types.IsString(t) && types.Is(x.Type, types.WideChar) {
		return types.StrVal(WideString(x.Val.Int))
	}
	return convertConst(t, x.Val)
}

// staticAddr liefert die Adresse, die der schon geprüfte Ausdruck e zur
// Übersetzungszeit hat: eine globale Variable oder typisierte Konstante, ein
// Feld oder Element mit konstantem Index davon oder ein solches Char-Array
// plus/minus eine Konstante (Etappe 54), sonst nil.
func (c *checker) staticAddr(e ast.Expr) *types.Value {
	add := func(v *types.Value, off int64) *types.Value {
		if v == nil {
			return nil
		}
		return &types.Value{Kind: types.VAddr, Var: v.Var, Int: v.Int + off}
	}
	ofVar := func(sym types.Symbol) *types.Value {
		v, ok := sym.(*types.Var)
		if !ok {
			return nil
		}
		if v.Absolute != nil {
			v = v.Absolute
		}
		if v.Kind != types.GlobalVar && v.Kind != types.TypedConst {
			return nil
		}
		return &types.Value{Kind: types.VAddr, Var: v}
	}
	switch e := e.(type) {
	case *ast.Ident:
		if c.info.Fields[e] != nil {
			return nil // Feld über Self
		}
		return ofVar(c.info.Uses[e])
	case *ast.SelectorExpr:
		if f := c.info.Fields[e.Sel]; f != nil {
			return add(c.staticAddr(e.X), f.Offset)
		}
		return ofVar(c.info.Uses[e.Sel])
	case *ast.IndexExpr:
		v, t := c.staticAddr(e.X), c.info.Types[e.X].Type
		for _, ie := range e.Indices {
			a, ok := t.(*types.Array)
			i := c.info.Types[ie]
			if !ok || i.Mode != Constant {
				return nil
			}
			v, t = add(v, (i.Val.Int-a.Lo)*a.Elem.Size()), a.Elem
		}
		return v
	case *ast.BinaryExpr:
		x, y := c.info.Types[e.X], c.info.Types[e.Y]
		res, ok := c.info.Types[e].Type.(*types.Pointer)
		if !ok {
			return nil
		}
		switch {
		case e.Op == lexer.Plus && y.Mode == Constant && c.isBuffer(e.X):
			return add(c.staticAddr(e.X), y.Val.Int*res.Elem.Size())
		case e.Op == lexer.Plus && x.Mode == Constant && c.isBuffer(e.Y):
			return add(c.staticAddr(e.Y), x.Val.Int*res.Elem.Size())
		case e.Op == lexer.Minus && y.Mode == Constant && c.isBuffer(e.X):
			return add(c.staticAddr(e.X), -y.Val.Int*res.Elem.Size())
		}
	}
	return nil
}

// isBuffer meldet Operanden, deren Adresse der Zeigerwert ist: ein
// Char-Array oder wieder Buf + N, nicht aber eine PChar-Variable.
func (c *checker) isBuffer(e ast.Expr) bool {
	if _, ok := e.(*ast.BinaryExpr); ok {
		return true
	}
	_, ok := c.info.Types[e].Type.(*types.Array)
	return ok
}

// addrConst liefert die Routine, wenn der schon geprüfte Ausdruck e ihre
// Adresse ist: @Routine, @Typ.Methode oder dasselbe mit Addr. Sie ist als
// Wert einer typisierten Konstante erlaubt (TP, Etappe 49).
func (c *checker) addrConst(e ast.Expr) *types.Proc {
	switch e := e.(type) {
	case *ast.UnaryExpr:
		if e.Op == lexer.At {
			return c.info.ProcRefs[e.X]
		}
	case *ast.CallExpr:
		if call := c.info.Calls[e]; call != nil && call.Kind == CallBuiltin && call.Builtin.ID == BAddr {
			return c.info.ProcRefs[e.Args[0]]
		}
	}
	return nil
}

// recordConst wertet eine Record-Konstante (x: 1; y: 2) für die Felder
// fields aus.
func (c *checker) recordConst(fields []*types.Field, e ast.Expr) *types.Value {
	rc, ok := e.(*ast.RecordConst)
	if l, isList := e.(*ast.ConstList); isList {
		// (5) und (X = 1): es fehlt ein Feld bzw. der Doppelpunkt
		if b, ok := l.Elems[0].(*ast.BinaryExpr); ok && b.Op == lexer.Eq {
			if id, ok := b.X.(*ast.Ident); ok && c.fieldIndex(fields, id) >= 0 {
				c.fail(b.OpPos, source.ErrColonExpected, "")
			}
		}
		c.fail(l.Elems[0].Pos(), source.ErrFieldIdentExpected, "")
	}
	if !ok {
		c.fail(e.Pos(), source.ErrLParenExpected, "record constant")
	}
	v := &types.Value{Kind: types.VRecord, Elems: make([]*types.Value, len(fields))}
	last := -1
	for _, fi := range rc.Fields {
		idx := c.fieldIndex(fields, fi.Name)
		if idx < 0 {
			c.fail(fi.Name.Pos(), source.ErrFieldIdentExpected, "%s", fi.Name.Text)
		}
		if idx <= last { // Felder stehen in der Reihenfolge der Deklaration
			c.fail(fi.Name.Pos(), source.ErrFieldOrder, "")
		}
		last = idx
		c.info.Fields[fi.Name] = fields[idx]
		v.Elems[idx] = c.typedConst(fields[idx].Type, fi.Value)
	}
	return v
}

// fieldIndex sucht das sichtbare Feld id in fields; -1, wenn es fehlt.
func (c *checker) fieldIndex(fields []*types.Field, id *ast.Ident) int {
	for i, f := range fields {
		if f.Name == id.Name && c.visibleField(f) {
			return i
		}
	}
	return -1
}

// convertConst passt einen Konstantenwert an den Zieltyp an (Ganzzahl nach
// Real, Char nach String, leere Menge).
func convertConst(t types.Type, v *types.Value) *types.Value {
	switch {
	case types.IsReal(t) && v.Kind == types.VInt:
		return types.RealVal(float64(v.Int))
	case types.IsString(t) && v.Kind == types.VInt:
		return types.StrVal(string([]byte{byte(v.Int)}))
	}
	return v
}

// ---------------------------------------------------------------------------
// Typen

func (c *checker) typeDecl(d *ast.TypeDecl) {
	if ot, ok := d.Type.(*ast.ObjectType); ok {
		c.objectDecl(d, ot) // Etappe 22
		return
	}
	t := c.typeExpr(d.Type)
	if n, ok := t.(types.Nameable); ok {
		n.SetName(d.Name.Text)
	}
	c.declare(d.Name, types.NewTypeName(d.Name.Name, d.Name.Text, d.Name.Pos(), t))
}

// resolvePending löst Zeigertypen auf, deren Basistyp beim Lesen noch nicht
// deklariert war.
func (c *checker) resolvePending() {
	for _, p := range c.pending {
		p.ptr.Elem = c.namedType(p.name, source.ErrUndefinedPtrType, source.ErrUndefinedPtrType)
	}
	c.pending = nil
}

// namedType löst einen Typbezeichner auf; code ist der Fehler für unbekannte
// Namen, noType der für Namen, die keinen Typ bezeichnen. Mit noType = 0 darf
// dort jeder Typ stehen: Hinter einer Konstante fehlt dann der Teilbereich
// (95), alles andere ist Error 21.
func (c *checker) namedType(n *ast.NamedType, code, noType int) types.Type {
	fail := func(sym types.Symbol) {
		_, isConst := sym.(*types.Const)
		switch {
		case noType != 0:
			c.fail(n.Name.Pos(), noType, "")
		case isConst:
			c.fail(n.Name.Pos(), source.ErrDotDotExpected, "")
		}
		c.fail(n.Name.Pos(), source.ErrInType, "%s", n.Name.Text)
	}
	scope := c.scope
	if n.Unit != nil {
		u, ok := c.lookup(n.Unit).(*types.Unit)
		if !ok {
			c.fail(n.Unit.Pos(), source.ErrUnknownIdent, "%s", n.Unit.Text)
		}
		sym, found := u.Scope.Syms[n.Name.Name]
		if !found && u.Name() == "system" && c.info.SystemIntf != nil {
			sym, found = c.info.SystemIntf.Syms[n.Name.Name]
		}
		if found {
			if tn, ok := sym.(*types.TypeName); ok {
				c.info.Uses[n.Name] = tn
				return tn.Type
			}
		}
		fail(sym)
	}
	sym, _ := scope.Lookup(n.Name.Name)
	if sym == nil {
		c.fail(n.Name.Pos(), code, "%s", n.Name.Text)
	}
	tn, ok := sym.(*types.TypeName)
	if !ok {
		fail(sym)
	}
	c.info.Uses[n.Name] = tn
	return tn.Type
}

// identType prüft einen Typ, für den nur ein Typbezeichner stehen darf
// (Ergebnis einer Funktion, Element eines offenen Arrays): sonst Error 12.
func (c *checker) identType(e ast.TypeExpr) types.Type {
	if n, ok := e.(*ast.NamedType); ok {
		t := c.namedType(n, source.ErrUnknownIdent, source.ErrTypeIdentExpected)
		c.noOpenString(t, n.Pos(), source.ErrTypeIdentExpected)
		return t
	}
	return c.typeExpr(e)
}

func (c *checker) typeExpr(e ast.TypeExpr) types.Type {
	switch e := e.(type) {
	case *ast.NamedType:
		t := c.namedType(e, source.ErrUnknownIdent, 0)
		c.noOpenString(t, e.Pos(), source.ErrInType)
		return t
	case *ast.StringType:
		if e.Len == nil {
			return types.StringType
		}
		n := c.constInt(e.Len)
		if n < 1 || n > 255 {
			c.fail(e.Len.Pos(), source.ErrInvalidStringLen, "")
		}
		return &types.String{Max: n}
	case *ast.SubrangeType:
		lo := c.expr(e.Lo)
		if _, ok := e.Lo.(*ast.Ident); ok && lo.Mode != Constant {
			c.fail(e.Lo.Pos(), source.ErrInType, "") // I..5 beginnt mit keinem Typ
		}
		lo, hi := c.constExpr(e.Lo), c.constExpr(e.Hi)
		// Ist eine Grenze WideChar, wird ein Literal mit einem Zeichen auf der
		// anderen Seite ebenfalls WideChar, ein Char erweitert.
		if isWide(lo.Type) {
			hi = c.wideLiteral(hi, e.Hi)
		} else if isWide(hi.Type) {
			lo = c.wideLiteral(lo, e.Lo)
		}
		if !types.IsOrdinal(lo.Type) || !types.IsOrdinal(hi.Type) {
			c.fail(e.Pos(), source.ErrInvalidSubrangeBase, "")
		}
		lo, hi = subrangeBound(lo), subrangeBound(hi)
		// Teilbereich von LongWord (Etappe 27): eine Grenze ist LongWord, oder
		// die Obergrenze liegt über MaxLongInt und die Untergrenze nicht unter 0
		// (0..$FFFFFFFF, 3000000000..4000000000).
		if types.IsQWord(lo.Type) || types.IsQWord(hi.Type) {
			// Grenzen über High(Int64): Error 76, sonst wie Int64 kein
			// Teilbereich (Etappe 35)
			if (lo.Val.U64 && lo.Val.Int < 0) || (hi.Val.U64 && hi.Val.Int < 0) {
				c.fail(e.Pos(), source.ErrConstOutOfRange, "")
			}
			c.fail(e.Pos(), source.ErrOrdinalTypeExpected, "")
		}
		if types.IsInteger(lo.Type) && types.IsInteger(hi.Type) {
			lv, lok := U32Value(lo)
			hv, hok := U32Value(hi)
			if types.IsLongWord(lo.Type) || types.IsLongWord(hi.Type) || (lok && hok && hv > types.MaxLongInt) {
				if !lok || !hok {
					c.fail(e.Pos(), source.ErrConstOutOfRange, "")
				}
				if lv > hv {
					c.fail(e.Hi.Pos(), source.ErrLowerGtUpper, "")
				}
				return &types.Subrange{Base: types.LongWord, Lo: lv, Hi: hv}
			}
		}
		if types.IsInt64(lo.Type) || types.IsInt64(hi.Type) {
			c.fail(e.Pos(), source.ErrOrdinalTypeExpected, "") // kein Teilbereich von Int64
		}
		base := host(lo.Type)
		if charPair(lo.Type, hi.Type) {
			base = types.WideChar
		} else if host(hi.Type) != base {
			c.fail(e.Hi.Pos(), source.ErrTypeMismatch, "")
		}
		if lo.Val.Int > hi.Val.Int {
			c.fail(e.Hi.Pos(), source.ErrLowerGtUpper, "")
		}
		if b, ok := base.(*types.Basic); ok && b.IsInteger() {
			base = types.LongInt
		}
		return &types.Subrange{Base: base, Lo: lo.Val.Int, Hi: hi.Val.Int}
	case *ast.EnumType:
		t := &types.Enum{}
		next := int64(0)
		for i, id := range e.Names {
			v := next
			if e.Values[i] != nil {
				// fester Wert (Delphi 6, Etappe 29): Ganzzahl oder ein früherer
				// Name derselben Aufzählung
				x := c.constExpr(e.Values[i])
				if x.Val == nil || x.Val.Kind != types.VInt || (!types.IsInteger(x.Type) && x.Type != types.Type(t)) {
					c.fail(e.Values[i].Pos(), source.ErrIntConstExpected, "")
				}
				v = x.Val.Int
				if v < types.MinLongInt || v > types.MaxLongInt {
					c.fail(e.Values[i].Pos(), source.ErrConstOutOfRange, "")
				}
				t.Explicit = true
			} else if v > types.MaxLongInt {
				c.fail(id.Pos(), source.ErrConstOutOfRange, "")
			}
			if i == 0 || v < t.Lo {
				t.Lo = v
			}
			if i == 0 || v > t.Hi {
				t.Hi = v
			}
			t.Names = append(t.Names, id.Text)
			t.Values = append(t.Values, v)
			k := types.NewConst(id.Name, id.Text, id.Pos(), t, types.IntVal(v))
			k.EnumMember = true
			c.declare(id, k)
			next = v + 1
		}
		return t
	case *ast.ArrayType:
		return c.arrayType(e, 0)
	case *ast.RecordType:
		r := &types.Record{Packed: e.Packed}
		var variant int
		size, align := c.fieldList(r, e.Fields, 0, &variant, 0, packAlign(e.Packed, e.Align))
		align = max(align, 1)
		r.SetLayout(types.AlignTo(size, align), align)
		c.checkSize(e, r.Size())
		return r
	case *ast.SetType:
		elem := c.typeExpr(e.Elem)
		if !types.IsOrdinal(elem) || types.Is64BitInt(elem) || types.Is(elem, types.LongBool) {
			c.fail(e.Elem.Pos(), source.ErrOrdinalTypeExpected, "")
		}
		if lo, hi := types.Bounds(elem); lo < 0 || hi > 255 {
			c.fail(e.Elem.Pos(), source.ErrSetBaseRange, "")
		}
		return &types.Set{Packed: e.Packed, Elem: elem}
	case *ast.FileType:
		f := &types.File{Packed: e.Packed, Layout: c.layout}
		if e.Elem != nil {
			f.Elem = c.typeExpr(e.Elem)
			if _, isFile := f.Elem.(*types.File); isFile {
				c.fail(e.Elem.Pos(), source.ErrFileComponent, "")
			}
			if containsFile(f.Elem) {
				c.fail(e.Elem.Pos(), source.ErrInvalidFileType, "")
			}
		}
		return f
	case *ast.ProcType:
		sig := c.paramSig(e.Params, e.Result)
		sig.Conv = types.CallConv(e.Conv)
		if sig.Conv != types.ConvDefault {
			c.boundary(sig, func(int) source.Pos { return e.Pos() }, func() source.Pos { return e.Result.Pos() })
			if types.Is(sig.Result, types.Comp) {
				c.fail(e.Result.Pos(), source.ErrExternalType, "")
			}
		}
		return &types.ProcType{Sig: sig, IsFunc: e.IsFunc, PtrSize: c.layout.PtrSize}
	case *ast.ObjectType:
		// Objekttypen nur direkt in einer Typdeklaration
		c.fail(e.Pos(), source.ErrInType, "object type needs a name")
	case *ast.PointerType:
		p := &types.Pointer{PtrSize: c.layout.PtrSize}
		switch el := e.Elem.(type) {
		case *ast.StringType:
			p.Elem = types.StringType
		case *ast.NamedType:
			// Bekannte Typen sofort, sonst am Ende des type-Teils auflösen.
			if sym, _ := c.scope.Lookup(el.Name.Name); el.Unit != nil || sym != nil {
				if _, isType := sym.(*types.TypeName); isType || el.Unit != nil {
					p.Elem = c.namedType(el, source.ErrUndefinedPtrType, source.ErrUndefinedPtrType)
					c.noOpenString(p.Elem, el.Pos(), source.ErrUndefinedPtrType)
					return p
				}
			}
			c.pending = append(c.pending, &pendingPointer{ptr: p, name: el})
		}
		return p
	}
	panic("check: unbekannter Typausdruck")
}

// subrangeBound gibt der Grenze x eines Teilbereichs mit einem 64-Bit-Typ den
// 32-Bit-Typ mit gleichem Vorzeichen, wenn ihr Wert hineinpasst (Etappe 52).
// So gelten SizeOf und Length, die unter Layout64 QWord bzw. Int64 liefern,
// als Grenze wie auf den 32-Bit-Zielen: array[1..SizeOf(Pointer)].
func subrangeBound(x TypeAndValue) TypeAndValue {
	v := x.Val
	switch {
	case types.IsQWord(x.Type) && v.Int >= 0 && v.Int <= types.MaxLongWord:
		x.Type = types.LongWord
	case types.IsInt64(x.Type) && types.InRange(types.LongInt, v.Int):
		x.Type = types.LongInt
	}
	return x
}

func (c *checker) arrayType(e *ast.ArrayType, dim int) types.Type {
	idx := c.typeExpr(e.Index[dim])
	if !types.IsOrdinal(idx) || types.Is64BitInt(idx) || types.Is(idx, types.LongBool) {
		c.fail(e.Index[dim].Pos(), source.ErrOrdinalTypeExpected, "")
	}
	var elem types.Type
	if dim+1 < len(e.Index) {
		elem = c.arrayType(e, dim+1)
	} else {
		elem = c.typeExpr(e.Elem)
	}
	lo, hi := types.Bounds(idx)
	a := &types.Array{Packed: e.Packed, Index: idx, Lo: lo, Hi: hi, Elem: elem}
	if float64(a.Len())*float64(elem.Size()) > float64(c.layout.MaxStructSize) {
		c.fail(e.Pos(), source.ErrStructTooLarge, "")
	}
	return a
}

func (c *checker) checkSize(n ast.Node, size int64) {
	if size > c.layout.MaxStructSize {
		c.fail(n.Pos(), source.ErrStructTooLarge, "")
	}
}

func containsFile(t types.Type) bool {
	switch t := t.(type) {
	case *types.File:
		return true
	case *types.Array:
		return containsFile(t.Elem)
	case *types.Record:
		for _, f := range t.Fields {
			if containsFile(f.Type) {
				return true
			}
		}
	case *types.Object:
		for _, f := range t.Fields {
			if containsFile(f.Type) {
				return true
			}
		}
	}
	return false
}

// packAlign ist die größte Ausrichtung eines Felds in einem Record oder
// Objekt (Etappe 60): 1 bei packed, sonst n aus {$A n} (0 gilt als 8).
func packAlign(packed bool, n uint8) int64 {
	switch {
	case packed:
		return 1
	case n == 0:
		return 8
	}
	return int64(n)
}

// fieldList legt die Felder ab Offset off an und liefert Ende und Ausrichtung.
// Variantenzweige beginnen alle am selben Offset; das Ende ist das Maximum.
// Ein Feld liegt an min(eigene Ausrichtung, pack) wie bei MSVC und Delphi.
func (c *checker) fieldList(r *types.Record, fl *ast.FieldList, off int64, variant *int, cur int, pack int64) (int64, int64) {
	align := int64(1)
	add := func(id *ast.Ident, t types.Type) {
		if r.Field(id.Name) != nil {
			c.fail(id.Pos(), source.ErrDuplicateIdent, "%s", id.Text)
		}
		a := min(t.Align(), pack)
		off = types.AlignTo(off, a)
		f := &types.Field{Name: id.Name, Text: id.Text, Type: t, Offset: off, Variant: cur}
		r.Fields = append(r.Fields, f)
		c.info.Fields[id] = f
		off += t.Size()
		align = max(align, a)
	}
	for _, g := range fl.Fixed {
		t := c.typeExpr(g.Type)
		for _, id := range g.Names {
			add(id, t)
		}
	}
	if v := fl.Variant; v != nil {
		tagT := c.namedType(v.TagType, source.ErrUnknownIdent, source.ErrTypeIdentExpected)
		if !types.IsOrdinal(tagT) {
			c.fail(v.TagType.Pos(), source.ErrOrdinalTypeExpected, "")
		}
		if v.Tag != nil {
			add(v.Tag, tagT)
		}
		start, end := off, off
		for _, vc := range v.Cases {
			for _, l := range vc.Labels {
				x := c.constExpr(l)
				if !compatible(tagT, x.Type) {
					c.fail(l.Pos(), source.ErrCaseConstType, "")
				}
			}
			*variant++
			e, a := c.fieldList(r, vc.Fields, start, variant, *variant, pack)
			end = max(end, e)
			align = max(align, a)
		}
		off = end
	}
	return off, align
}

// ---------------------------------------------------------------------------
// Variablen

func (c *checker) varDecl(d *ast.VarDecl) {
	t := c.typeExpr(d.Type)
	c.resolvePending()
	kind := types.GlobalVar
	if c.proc != nil {
		kind = types.LocalVar
	}
	var val *types.Value
	if d.Value != nil {
		// Anfangswert wie bei typisierten Konstanten (Etappe 19)
		if containsFile(t) {
			c.fail(d.Type.Pos(), source.ErrFileNotAllowed, "")
		}
		val = c.typedConst(t, d.Value)
	}
	if d.Absolute != nil {
		// Das Ziel wird aufgelöst, bevor der neue Name gilt (Etappe 46)
		to := c.absoluteTarget(d.Absolute)
		for _, id := range d.Names { // alle liegen auf to (Etappe 52)
			v := types.NewVar(id.Name, id.Text, id.Pos(), kind, t)
			v.Owner, v.ReadOnly = c.proc, to.ReadOnly
			c.overlay(v, to)
			c.declare(id, v)
		}
		return
	}
	for _, id := range d.Names {
		if kind == types.GlobalVar {
			c.addStatic(id.Pos(), t.Size())
		}
		v := types.NewVar(id.Name, id.Text, id.Pos(), kind, t)
		v.Owner, v.Val = c.proc, val
		c.declare(id, v)
	}
}

// absoluteTarget löst das Ziel von absolute auf: eine Variable, ein
// Parameter oder eine typisierte Konstante, auch Unit.Variable (Etappe 46).
// Alles andere hat die Nummern von TP, das hinter absolute auch eine
// konstante Adresse Segment:Offset liest (Etappe 52); Felder über Self gibt es
// in TPWA nicht (20).
func (c *checker) absoluteTarget(e ast.Expr) *types.Var {
	var sym types.Symbol
	switch e := e.(type) {
	case *ast.Ident:
		if !c.isMember(e) {
			sym = c.lookup(e)
		}
	case *ast.SelectorExpr:
		s, ok := c.qualified(e)
		if x := e.X.(*ast.Ident); !ok && !c.isMember(x) {
			if _, isVar := c.lookup(x).(*types.Var); isVar { // unbekannt: Error 3
				c.fail(e.Sel.Pos(), source.ErrSemicolonExpected, "") // Feld R.X
			}
		}
		sym = s
	}
	code := source.ErrVarIdentExpected
	switch s := sym.(type) {
	case *types.Var:
		return s
	case *types.Const:
		code = source.ErrIntConstExpected
		if types.IsInteger(s.Type) {
			code = source.ErrColonExpected
		}
	case *types.TypeName:
		code = source.ErrLParenExpected
	case *types.Proc:
		switch {
		case !s.IsFunc:
			code = source.ErrInvalidProcRef
		case len(s.Sig.Params) > 0:
			code = source.ErrLParenExpected
		default:
			code = source.ErrCannotEvaluate
		}
	case *types.Builtin:
		switch {
		case !s.IsFunc:
			code = source.ErrInExpression
		case noArgs[s.ID]:
			code = source.ErrCannotEvaluate
		default:
			code = source.ErrLParenExpected
		}
	}
	c.fail(e.Pos(), code, "")
	return nil
}

// overlay legt v auf to und zählt den Platz mit, um den eine größere
// Überlagerung globale Daten vergrößert.
func (c *checker) overlay(v, to *types.Var) {
	v.Overlay(to)
	root := v.Absolute
	if root.Owner != nil || root.Type == nil {
		return
	}
	if c.overlaid == nil {
		c.overlaid = map[*types.Var]int64{}
	}
	had := max(root.Type.Size(), c.overlaid[root])
	if size := v.Type.Size(); size > had {
		c.addStatic(v.Pos(), size-had)
		c.overlaid[root] = size
	}
}

// ---------------------------------------------------------------------------
// Prozeduren

func (c *checker) signature(d *ast.ProcDecl) *types.Signature {
	sig := c.paramSig(d.Params, d.Result)
	sig.Conv = types.CallConv(d.Conv)
	return sig
}

// boundary prüft die Typen an der Grenze zu fremdem Code (external,
// stdcall/cdecl): nur einfache Typen (909). Fremder Code kennt keine offenen
// Strings: var S: string ist hier nur eine Adresse (Etappe 47).
func (c *checker) boundary(sig *types.Signature, param func(int) source.Pos, result func() source.Pos) string {
	var b []byte
	for i, prm := range sig.Params {
		k, ok := c.boundaryKind(prm.Type, prm.Mode)
		if !ok || prm.OpenName {
			c.fail(param(i), source.ErrExternalType, "")
		}
		if prm.Open {
			prm.Open, prm.Var.Open = false, false
		}
		b = append(b, k)
	}
	b = append(b, ':')
	if sig.Result != nil {
		k, ok := c.boundaryKind(sig.Result, types.ByValue)
		if !ok {
			c.fail(result(), source.ErrExternalType, "")
		}
		b = append(b, k)
	}
	return string(b)
}

// paramSig prüft Parameterliste und Ergebnistyp einer Routine oder eines
// prozeduralen Typs.
func (c *checker) paramSig(params []*ast.ParamGroup, result ast.TypeExpr) *types.Signature {
	sig := &types.Signature{}
	for _, g := range params {
		var t types.Type
		openString := false
		if oa, ok := g.Type.(*ast.OpenArrayType); ok {
			// offenes Array (Etappe 46). TP-ANNAHME: auch ohne {$P+}; das
			// Handbuch nennt den Schalter nur im Abschnitt über offene Arrays.
			elem := c.identType(oa.Elem)
			if containsFile(elem) && g.Mode != ast.ByVar {
				c.fail(oa.Elem.Pos(), source.ErrFilesMustBeVar, "")
			}
			t = &types.OpenArray{Elem: elem}
		} else if n, ok := g.Type.(*ast.NamedType); ok && c.isOpenString(n) {
			t, openString = types.StringType, true
		} else if g.Type != nil {
			t = c.identType(g.Type)
			if _, isFile := t.(*types.File); isFile && g.Mode != ast.ByVar {
				c.fail(g.Type.Pos(), source.ErrFilesMustBeVar, "")
			}
		}
		for _, id := range g.Names {
			p := &types.Param{Name: id.Text, Mode: types.ParamMode(g.Mode), Type: t}
			p.Var = types.NewVar(id.Name, id.Text, id.Pos(), types.ParamVar, t)
			p.Var.Mode = p.Mode
			p.Var.ReadOnly = p.Mode == types.ByConst
			// offener String (Etappe 47): var-Parameter vom Typ string oder
			// OpenString, wie im Handbuch mit {$P+}; als Wert- und
			// const-Parameter ein gewöhnlicher string. Auch ein Typname für
			// string (type T = string) zählt, weil er derselbe Typ ist. Die
			// System-Unit bekommt die Maximallänge als eigenen Parameter.
			if p.Mode == types.ByVar && t == types.Type(types.StringType) && (openString || !c.inSystem) {
				p.Open, p.Var.Open, p.OpenName = true, true, openString
			}
			sig.Params = append(sig.Params, p)
		}
	}
	if result != nil {
		// Wie in Delphi 1.0 sind alle Ergebnistypen außer Dateien erlaubt,
		// also auch Records, Arrays und Mengen.
		sig.Result = c.identType(result)
		if containsFile(sig.Result) {
			c.fail(result.Pos(), source.ErrInvalidResultType, "")
		}
	}
	return sig
}

// isOpenString meldet den Typnamen OpenString der System-Unit (Etappe 47).
func (c *checker) isOpenString(n *ast.NamedType) bool {
	return c.namedType(n, source.ErrUnknownIdent, source.ErrTypeIdentExpected) == types.Type(types.OpenString)
}

// noOpenString lehnt OpenString außerhalb von Parameterlisten mit code ab.
func (c *checker) noOpenString(t types.Type, pos source.Pos, code int) {
	if t == types.Type(types.OpenString) {
		c.fail(pos, code, "OpenString only allowed for parameters")
	}
}

func sameSig(a, b *types.Signature) bool {
	if len(a.Params) != len(b.Params) || a.Result != b.Result {
		return false
	}
	for i := range a.Params {
		p, q := a.Params[i], b.Params[i]
		if p.Mode != q.Mode || !types.Identical(p.Type, q.Type) || lower(p.Name) != lower(q.Name) {
			return false
		}
	}
	return true
}

func (c *checker) procDecl(d *ast.ProcDecl, intf bool) {
	if d.Recv != nil {
		c.methodBody(d, intf) // Typ.Name (Etappe 22)
		return
	}
	if d.Kind == ast.KindConstructor || d.Kind == ast.KindDestructor {
		c.fail(d.Name.Pos(), source.ErrMethodExpected, "%s", d.Name.Text)
	}
	var p *types.Proc
	// Definition einer forward- oder Interface-Prozedur?
	if old, sc := c.scope.Lookup(d.Name.Name); old != nil && d.Block != nil &&
		(sc == c.scope || (c.unitImpl == c.scope && sc == c.unitIntf)) {
		if op, ok := old.(*types.Proc); ok && op.Forward && !op.Defined && op.IsFunc == d.IsFunc {
			p = op
			if d.Params != nil || d.Result != nil {
				sig := c.signature(d)
				sig.Conv = p.Sig.Conv
				if !sameSig(sig, p.Sig) {
					c.fail(d.Name.Pos(), source.ErrHeaderMismatch, "%s", d.Name.Text)
				}
			}
			if d.Conv != ast.ConvDefault && types.CallConv(d.Conv) != p.Sig.Conv {
				c.fail(d.Name.Pos(), source.ErrHeaderMismatch, "%s", d.Name.Text)
			}
			c.info.Defs[d.Name] = p
		}
	}
	if p == nil {
		p = types.NewProc(d.Name.Name, d.Name.Text, d.Name.Pos(), d.IsFunc)
		p.Parent = c.proc
		p.Level = 1
		if c.proc != nil {
			p.Level = c.proc.Level + 1
		}
		p.Sig = c.signature(d)
		if d.IsFunc && p.Sig.Result == nil {
			c.fail(d.Name.Pos(), source.ErrColonExpected, "")
		}
		c.declare(d.Name, p)
	}
	if d.Params != nil {
		i := 0
		for _, g := range d.Params {
			for _, id := range g.Names {
				if i < len(p.Sig.Params) {
					c.info.Defs[id] = p.Sig.Params[i].Var
				}
				i++
			}
		}
	}
	c.info.Procs[d] = p
	if d.Conv != ast.ConvDefault && d.External == nil {
		// eigene Routine als Rückruf (Etappe 25): oberste Ebene, einfache Typen
		if c.proc != nil {
			c.fail(d.ConvPos, source.ErrNotSupported, "stdcall/cdecl in nested routine")
		}
		c.boundary(p.Sig, func(i int) source.Pos { return paramPos(d, i) }, func() source.Pos { return d.Result.Pos() })
		if types.Is(p.Sig.Result, types.Comp) { // Comp-Ergebnis nur bei external
			c.fail(d.Result.Pos(), source.ErrExternalType, "")
		}
	}
	if d.External != nil {
		c.external(d, p)
		return
	}
	if intf || d.Forward {
		p.Forward = true
		return
	}
	p.Defined = true
	c.procBody(p, d)
}

// external prüft eine external-Routine (Etappe 17): oberste Ebene, nur
// einfache Typen an der Grenze (909), ein Import mit gleicher Signatur
// (910).
func (c *checker) external(d *ast.ProcDecl, p *types.Proc) {
	e := d.External
	if c.noExternal != "" {
		c.fail(e.Pos(), source.ErrNotSupported, "external under %s", c.noExternal)
	}
	if c.proc != nil {
		c.fail(d.Name.Pos(), source.ErrNotSupported, "external in nested routine")
	}
	name := e.Name
	if name == "" {
		name = d.Name.Text
	}
	if p.IsFunc && p.Sig.Result == nil {
		c.fail(d.Result.Pos(), source.ErrExternalType, "")
	}
	sig := c.boundary(p.Sig, func(i int) source.Pos { return paramPos(d, i) }, func() source.Pos { return d.Result.Pos() })
	// ohne Direktive gilt stdcall (Vorgabe unter win32)
	if p.Sig.Conv == types.ConvCdecl {
		sig += "c"
	}
	key := e.Module + "\x00" + name
	if old, ok := c.imports[key]; ok && old != string(sig) {
		c.fail(e.Pos(), source.ErrExternalConflict, "%s.%s", e.Module, name)
	}
	c.imports[key] = sig
	p.External = &types.External{Module: e.Module, Name: name}
	p.Defined = true
}

// boundaryKind liefert die Darstellung eines Parameters bzw. Ergebnisses an
// der Grenze zum Host: i (i32), I (i64), f (f32), F (f64). var-Parameter,
// untypisierte Parameter, Zeiger und const-Parameter mit strukturiertem Typ
// kommen als Adresse (i auf 32 Bit, I auf 64 Bit). Strukturierte Werte und
// prozedurale Typen ohne stdcall/cdecl sind nicht erlaubt.
func (c *checker) boundaryKind(t types.Type, mode types.ParamMode) (byte, bool) {
	addr := byte('i')
	if c.layout.PtrSize == 8 {
		addr = 'I'
	}
	if _, open := t.(*types.OpenArray); open {
		return 0, false // zwei Werte, Adresse und High (Etappe 46)
	}
	if mode == types.ByVar || t == nil {
		return addr, true
	}
	switch t.(type) {
	case *types.Pointer:
		return addr, true
	case *types.String, *types.Record, *types.Array, *types.Set:
		return addr, mode == types.ByConst
	case *types.ProcType:
		// Rückruf: nur mit stdcall oder cdecl (Etappe 25)
		return addr, t.(*types.ProcType).Sig.Conv != types.ConvDefault
	case *types.File, *types.Object:
		return 0, false
	}
	switch {
	case types.Is64BitInt(t), types.Is(t, types.Comp):
		return 'I', true
	case types.Is(t, types.Single):
		return 'f', true
	case types.IsReal(t):
		return 'F', true
	case types.IsOrdinal(t):
		return 'i', true
	}
	return 0, false
}

// paramPos liefert die Stelle des i-ten Parameters einer Deklaration.
func paramPos(d *ast.ProcDecl, i int) source.Pos {
	for _, g := range d.Params {
		if i < len(g.Names) {
			if g.Type != nil {
				return g.Type.Pos()
			}
			return g.Names[i].Pos()
		}
		i -= len(g.Names)
	}
	return d.Name.Pos()
}

func (c *checker) procBody(p *types.Proc, d *ast.ProcDecl) {
	c.canceled()
	saveProc, saveWiths, saveLoops, saveSelf := c.proc, c.withs, c.loops, c.self
	c.proc, c.withs, c.loops = p, nil, 0
	scope := c.openScope(types.ProcScope, p)
	p.Scope = scope
	c.info.Scopes[d] = scope
	if m := p.Method; m != nil {
		// Self und die Teile des Objekts ohne Präfix (Etappe 22)
		self := &ast.Ident{Base: ast.At(d.Name.Pos()), Name: "self", Text: "Self"}
		c.info.Self[p] = self
		c.info.Uses[self] = p.Self
		c.info.Types[self] = TypeAndValue{Mode: Variable, Type: m.Owner}
		scope.Insert(p.Self)
		c.self = &selfCtx{obj: m.Owner, ident: self, scope: scope, proc: p}
		for _, prm := range p.Sig.Params {
			if c.objMember(m.Owner, prm.Var.Name()) {
				c.fail(prm.Var.Pos(), source.ErrDuplicateIdent, "%s", prm.Var.Text())
			}
		}
	}
	if p.IsFunc {
		r := types.NewVar("result", "Result", d.Name.Pos(), types.ResultVar, p.Sig.Result)
		r.Owner = p
		p.Result = r
		scope.Insert(r)
	}
	for _, prm := range p.Sig.Params {
		prm.Var.Owner = p
		if scope.Insert(prm.Var) != nil {
			c.fail(prm.Var.Pos(), source.ErrDuplicateIdent, "%s", prm.Var.Text())
		}
	}
	if c.enclosed == nil {
		c.enclosed = map[*types.Proc]bool{}
	}
	c.enclosed[p] = true
	c.block(d.Block)
	delete(c.enclosed, p)
	c.closeScope()
	c.proc, c.withs, c.loops, c.self = saveProc, saveWiths, saveLoops, saveSelf
}
