package check

import (
	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Objekte im Stil von Turbo Pascal 5.5/6.0 (Etappe 22).

// methodKinds ordnet den Arten von Routinen die Arten von Methoden zu.
var methodKinds = map[ast.ProcKind]types.MethodKind{
	ast.KindProcedure: types.MProcedure, ast.KindFunction: types.MFunction,
	ast.KindConstructor: types.MConstructor, ast.KindDestructor: types.MDestructor,
}

// hidden meldet, ob ein Feld oder eine Methode hier unsichtbar ist: private
// gilt für die ganze Unit bzw. das Programm des Typs, nicht je Typ (TP).
func (c *checker) hidden(private bool, module any) bool {
	return private && module != c.module
}

func (c *checker) visibleField(f *types.Field) bool { return !c.hidden(f.Private, f.Module) }

func (c *checker) visibleMethod(m *types.Method) bool {
	return !c.hidden(m.Private, m.Owner.Module)
}

// objMember meldet, ob obj (samt Vorfahren) ein Feld oder eine Methode name
// hat, unabhängig von der Sichtbarkeit.
func (c *checker) objMember(obj *types.Object, name string) bool {
	return obj.Field(name) != nil || obj.Method(name) != nil
}

// objectDecl prüft die Deklaration eines Objekttyps: Felder (Vorfahren als
// Präfix), Methodenköpfe, VMT-Slots und das VMT-Feld.
func (c *checker) objectDecl(d *ast.TypeDecl, ot *ast.ObjectType) {
	if c.proc != nil {
		c.fail(ot.Pos(), source.ErrLocalObjectType, "")
	}
	obj := &types.Object{VMTOffset: -1, Module: c.module}
	obj.SetName(d.Name.Text)
	c.declare(d.Name, types.NewTypeName(d.Name.Name, d.Name.Text, d.Name.Pos(), obj))
	off, align := int64(0), int64(1)
	pack := packAlign(ot.Packed, ot.Align)
	if ot.Parent != nil {
		par, ok := c.namedType(ot.Parent, source.ErrUnknownIdent, source.ErrTypeIdentExpected).(*types.Object)
		if !ok {
			c.fail(ot.Parent.Pos(), source.ErrObjectTypeExpected, "")
		}
		obj.Parent = par
		obj.Fields = append(obj.Fields, par.Fields...)
		obj.VMTOffset = par.VMTOffset
		obj.Virtuals = append(obj.Virtuals, par.Virtuals...)
		off, align = par.Size(), par.Align()
	}
	for _, g := range ot.Fields {
		t := c.typeExpr(g.Type)
		for _, id := range g.Names {
			if c.objMember(obj, id.Name) {
				c.fail(id.Pos(), source.ErrDuplicateIdent, "%s", id.Text)
			}
			a := min(t.Align(), pack)
			off = types.AlignTo(off, a)
			f := &types.Field{Name: id.Name, Text: id.Text, Type: t, Offset: off, Private: g.Private, Module: c.module}
			obj.Fields = append(obj.Fields, f)
			c.info.Fields[id] = f
			off += t.Size()
			align = max(align, a)
		}
	}
	needVMT := false
	for _, md := range ot.Methods {
		// geerbte Methoden dürfen überdeckt werden, Felder und eigene Methoden nicht
		if obj.Field(md.Name.Name) != nil || ownMethod(obj, md.Name.Name) != nil {
			c.fail(md.Name.Pos(), source.ErrDuplicateIdent, "%s", md.Name.Text)
		}
		p := types.NewProc(md.Name.Name, md.Name.Text, md.Name.Pos(), md.IsFunc)
		p.Level = 1
		p.Sig = c.signature(md)
		if md.IsFunc && p.Sig.Result == nil {
			c.fail(md.Name.Pos(), source.ErrColonExpected, "")
		}
		m := &types.Method{Name: md.Name.Name, Text: md.Name.Text, Kind: methodKinds[md.Kind], Proc: p,
			Owner: obj, Slot: -1, Private: md.Private}
		p.Method, p.Forward = m, true
		p.Self = types.NewVar("self", "Self", md.Name.Pos(), types.ParamVar, obj)
		p.Self.Mode, p.Self.Owner = types.ByVar, p
		c.info.Defs[md.Name] = p
		c.paramDefs(md, p)
		c.info.Procs[md] = p
		var inh *types.Method
		if obj.Parent != nil {
			inh = obj.Parent.Method(md.Name.Name)
		}
		switch {
		case md.Virtual != nil:
			if m.Kind == types.MConstructor {
				c.fail(md.Virtual.Pos(), source.ErrVirtualConstructor, "")
			}
			m.Virtual = true
			if inh != nil && inh.Virtual {
				// gleiche Art und Signatur wie die überschriebene Methode
				if inh.Kind != m.Kind || !types.SameProcSig(inh.Proc.Sig, p.Sig) {
					c.fail(md.Name.Pos(), source.ErrHeaderMismatch, "%s", md.Name.Text)
				}
				if !inh.Private && m.Private {
					c.fail(md.Name.Pos(), source.ErrReduceVisibility, "%s", md.Name.Text)
				}
				m.Slot = inh.Slot
				obj.Virtuals[m.Slot] = m
			} else {
				m.Slot = len(obj.Virtuals)
				obj.Virtuals = append(obj.Virtuals, m)
			}
			needVMT = true
		case inh != nil && inh.Virtual:
			c.fail(md.Name.Pos(), source.ErrVirtualExpected, "")
		}
		if m.Kind == types.MConstructor {
			needVMT = true
		}
		obj.Methods = append(obj.Methods, m)
		c.methods = append(c.methods, m)
	}
	if !obj.HasVMT() && needVMT {
		// TP-Regel: hinter den Feldern des ersten Typs der Kette mit
		// virtuellen Methoden oder Konstruktor
		// das VMT-Feld folgt der Ausrichtung wie ein Zeigerfeld (Etappe 60)
		a := min(c.layout.PtrAlign, pack)
		off = types.AlignTo(off, a)
		obj.VMTOffset = off
		off += c.layout.PtrSize
		align = max(align, a)
	}
	obj.SetLayout(types.AlignTo(off, align), align)
	c.checkSize(ot, obj.Size())
	c.info.Objects = append(c.info.Objects, obj)
}

// ownMethod sucht eine Methode nur beim Typ selbst.
func ownMethod(obj *types.Object, name string) *types.Method {
	for _, m := range obj.Methods {
		if m.Name == name {
			return m
		}
	}
	return nil
}

// paramDefs trägt die Parameter einer Deklaration in Info.Defs ein.
func (c *checker) paramDefs(d *ast.ProcDecl, p *types.Proc) {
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

// checkMethods meldet Methoden der Unit bzw. des Programms in Arbeit, die
// keinen Rumpf bekommen haben (Error 59 wie bei forward).
func (c *checker) checkMethods() {
	for _, m := range c.methods {
		if m.Owner.Module == c.module && !m.Proc.Defined {
			c.fail(m.Proc.Pos(), source.ErrUndefinedForward, "%s.%s", m.Owner, m.Text)
		}
	}
}

// methodBody prüft die Implementierung Typ.Name einer Methode.
func (c *checker) methodBody(d *ast.ProcDecl, intf bool) {
	if intf || c.proc != nil {
		c.fail(d.Recv.Pos(), source.ErrSyntax, "method implementation not allowed here")
	}
	// Ohne Objekttyp davor liest TP procedure Name; als neue Prozedur.
	sym, _ := c.scope.Lookup(d.Recv.Name)
	if sym == nil {
		c.fail(d.Recv.Pos(), source.ErrSemicolonExpected, "%s is not an object type", d.Recv.Text)
	}
	tn, ok := sym.(*types.TypeName)
	if !ok {
		c.fail(d.Recv.Pos(), source.ErrDuplicateIdent, "%s", d.Recv.Text)
	}
	obj, ok := tn.Type.(*types.Object)
	if !ok {
		c.fail(d.Recv.Pos(), source.ErrDuplicateIdent, "%s", d.Recv.Text)
	}
	c.info.Uses[d.Recv] = tn
	m := ownMethod(obj, d.Name.Name)
	if m == nil || obj.Module != c.module {
		c.fail(d.Name.Pos(), source.ErrMethodExpected, "%s", d.Name.Text)
	}
	p := m.Proc
	if m.Kind != methodKinds[d.Kind] {
		c.fail(d.Name.Pos(), source.ErrHeaderMismatch, "%s", d.Name.Text)
	}
	if p.Defined {
		c.fail(d.Name.Pos(), source.ErrDuplicateIdent, "%s", d.Name.Text)
	}
	if d.Params != nil || d.Result != nil {
		if !sameSig(c.signature(d), p.Sig) {
			c.fail(d.Name.Pos(), source.ErrHeaderMismatch, "%s", d.Name.Text)
		}
		c.paramDefs(d, p)
	}
	c.info.Defs[d.Name] = p
	c.info.Procs[d] = p
	if d.Forward || d.External != nil {
		c.fail(d.Name.Pos(), source.ErrSyntax, "method implementation expected")
	}
	p.Defined = true
	c.procBody(p, d)
}

// ---------------------------------------------------------------------------
// Bezeichner ohne Präfix: Felder und Methoden über with oder Self

// member ist ein Feld oder eine Methode, die ein Bezeichner ohne Präfix
// bezeichnet; recv ist der Ausdruck mit dem Record bzw. Objekt.
type member struct {
	field    *types.Field
	method   *types.Method
	recv     ast.Expr
	readOnly bool
	self     bool // über Self (im Methodenrumpf), nicht über with
}

// memberLookup sucht einen Bezeichner zuerst in den offenen with-Anweisungen
// (innerste zuerst), dann – im Rumpf einer Methode – nach den lokalen
// Bezeichnern der Methode in ihrem Objekt. Unsichtbare private Teile
// zählen nicht.
func (c *checker) memberLookup(id *ast.Ident) (member, bool) {
	for i := len(c.withs) - 1; i >= 0; i-- {
		w := c.withs[i]
		if f := w.rec.Field(id.Name); f != nil && c.visibleField(f) {
			return member{field: f, recv: w.expr, readOnly: w.readOnly}, true
		}
		if w.obj != nil {
			if m := w.obj.Method(id.Name); m != nil && c.visibleMethod(m) {
				return member{method: m, recv: w.expr}, true
			}
		}
	}
	if c.self == nil {
		return member{}, false
	}
	if _, sc := c.scope.Lookup(id.Name); sc != nil && c.inMethod(sc) {
		return member{}, false // lokale Bezeichner gehen vor
	}
	obj := c.self.obj
	if f := obj.Field(id.Name); f != nil && c.visibleField(f) {
		return member{field: f, recv: c.self.ident, self: true}, true
	}
	if m := obj.Method(id.Name); m != nil && c.visibleMethod(m) {
		return member{method: m, recv: c.self.ident, self: true}, true
	}
	return member{}, false
}

// inMethod meldet, ob der Scope sc zur Methode in Arbeit gehört (ihr Scope
// oder der einer darin verschachtelten Routine).
func (c *checker) inMethod(sc *types.Scope) bool {
	for s := c.scope; s != nil; s = s.Parent {
		if s == sc {
			return true
		}
		if s == c.self.scope {
			return false
		}
	}
	return false
}

// isMember meldet, ob id ohne Präfix ein Feld oder eine Methode bezeichnet.
func (c *checker) isMember(id *ast.Ident) bool {
	_, ok := c.memberLookup(id)
	return ok
}

// memberOperand bewertet einen Bezeichner, der ein Feld oder eine Methode
// (Aufruf ohne Klammern) bezeichnet.
func (c *checker) memberOperand(id *ast.Ident, m member) TypeAndValue {
	if m.field != nil {
		c.info.Fields[id] = m.field
		c.info.WithRecs[id] = m.recv
		return TypeAndValue{Mode: Variable, Type: m.field.Type, ReadOnly: m.readOnly}
	}
	call := c.memberCall(m)
	c.info.Calls[id] = call
	if len(m.method.Proc.Sig.Params) > 0 {
		c.fail(id.Pos(), source.ErrLParenExpected, "")
	}
	return methodResult(m.method)
}

// memberCall ist der Aufruf einer Methode ohne Präfix. Über with bekommt ein
// Konstruktor die VMT des statischen Typs, über Self bleibt das VMT-Feld.
func (c *checker) memberCall(m member) *Call {
	call := &Call{Kind: CallProc, Proc: m.method.Proc, Method: m.method, Recv: m.recv}
	if !m.self {
		call.VMT, _ = c.info.Types[m.recv].Type.(*types.Object)
	}
	return call
}

// methodResult ist das Ergebnis eines Methodenaufrufs: Konstruktoren liefern
// Boolean (False nach Fail), wie TP.
func methodResult(m *types.Method) TypeAndValue {
	switch {
	case m.Kind == types.MConstructor:
		return TypeAndValue{Mode: Value, Type: types.Boolean}
	case m.Proc.IsFunc:
		return TypeAndValue{Mode: Value, Type: m.Proc.Sig.Result}
	}
	return TypeAndValue{Mode: NoValue}
}

// ---------------------------------------------------------------------------
// Aufrufe

// methodCallee löst den aufgerufenen Ausdruck eines CallExpr auf, falls er
// eine Methode bezeichnet: Name ohne Präfix, Obj.Methode, Vorfahr.Methode
// oder inherited Name.
func (c *checker) methodCallee(fun ast.Expr) (*Call, bool) {
	switch f := fun.(type) {
	case *ast.Ident:
		if m, ok := c.memberLookup(f); ok && m.method != nil {
			return c.memberCall(m), true
		}
	case *ast.SelectorExpr:
		if _, ok := c.qualified(f); ok {
			return nil, false
		}
		if call, ok := c.ancestorCall(f); ok {
			return call, true
		}
		x := c.exprOrType(f.X)
		if x.Mode != TypeExpr {
			x = c.autoDeref(&f.X, c.autoCall(f.X, x))
		}
		if obj, ok := x.Type.(*types.Object); ok && x.Mode != TypeExpr {
			if m := obj.Method(f.Sel.Name); m != nil {
				if !c.visibleMethod(m) {
					c.fail(f.Sel.Pos(), source.ErrFieldIdentExpected, "%s", f.Sel.Text)
				}
				return &Call{Kind: CallProc, Proc: m.Proc, Method: m, Recv: f.X, VMT: obj}, true
			}
		}
	case *ast.InheritedExpr:
		return c.inherited(f), true
	}
	return nil, false
}

// ancestorCall erkennt Vorfahr.Methode im Rumpf einer Methode (TP 5.5): ein
// statischer Aufruf der Methode des Typs Vorfahr (auch des eigenen) mit Self.
func (c *checker) ancestorCall(e *ast.SelectorExpr) (*Call, bool) {
	id, ok := e.X.(*ast.Ident)
	if !ok || c.self == nil || c.isMember(id) {
		return nil, false
	}
	sym, _ := c.scope.Lookup(id.Name)
	tn, ok := sym.(*types.TypeName)
	if !ok {
		return nil, false
	}
	anc, ok := tn.Type.(*types.Object)
	if !ok || !c.self.obj.IsDescendant(anc) {
		return nil, false
	}
	m := anc.Method(e.Sel.Name)
	if m == nil || !c.visibleMethod(m) {
		c.fail(e.Sel.Pos(), source.ErrMethodExpected, "%s", e.Sel.Text)
	}
	c.info.Uses[id] = tn
	return &Call{Kind: CallProc, Proc: m.Proc, Method: m, Recv: c.self.ident, Static: true}, true
}

// inherited löst inherited Name auf: die Methode des direkten Vorfahren,
// statisch mit Self aufgerufen (TP 6.0).
func (c *checker) inherited(e *ast.InheritedExpr) *Call {
	if c.self == nil || c.self.obj.Parent == nil {
		c.fail(e.Pos(), source.ErrNoInherited, "")
	}
	m := c.self.obj.Parent.Method(e.Name.Name)
	if m == nil || !c.visibleMethod(m) {
		c.fail(e.Name.Pos(), source.ErrMethodExpected, "%s", e.Name.Text)
	}
	return &Call{Kind: CallProc, Proc: m.Proc, Method: m, Recv: c.self.ident, Static: true}
}

// inheritedOperand bewertet inherited Name ohne Klammern.
func (c *checker) inheritedOperand(e *ast.InheritedExpr) TypeAndValue {
	call := c.inherited(e)
	c.info.Calls[e] = call
	if len(call.Proc.Sig.Params) > 0 {
		c.fail(e.Name.Pos(), source.ErrLParenExpected, "")
	}
	return methodResult(call.Method)
}

// ctorArg prüft das zweite Argument von New bzw. Dispose: einen Konstruktor
// bzw. Destruktor des Objekttyps obj, mit Argumenten.
func (c *checker) ctorArg(e ast.Expr, obj *types.Object, kind types.MethodKind) {
	code := source.ErrConstructorExpected
	if kind == types.MDestructor {
		code = source.ErrDestructorExpected
	}
	var name *ast.Ident
	call, isCall := e.(*ast.CallExpr)
	switch e := e.(type) {
	case *ast.Ident:
		name = e
	case *ast.CallExpr:
		name, _ = e.Fun.(*ast.Ident)
	}
	if name == nil {
		c.fail(e.Pos(), code, "")
	}
	m := obj.Method(name.Name)
	if m == nil || m.Kind != kind || !c.visibleMethod(m) {
		c.fail(name.Pos(), code, "")
	}
	info := &Call{Kind: CallProc, Proc: m.Proc, Method: m}
	if kind == types.MConstructor {
		info.VMT = obj
	}
	if isCall {
		c.info.Calls[call] = info
		c.args(call, m.Proc.Sig.Params)
		return
	}
	if len(m.Proc.Sig.Params) > 0 {
		c.fail(name.Pos(), source.ErrLParenExpected, "")
	}
	c.info.Calls[name] = info
}

// objPointer meldet, ob dst und src Zeiger auf Objekttypen sind und src auf
// einen Nachfahren von dst zeigt.
func objPointer(dst, src types.Type) bool {
	pd, ok1 := dst.(*types.Pointer)
	ps, ok2 := src.(*types.Pointer)
	if !ok1 || !ok2 {
		return false
	}
	od, ok1 := pd.Elem.(*types.Object)
	os, ok2 := ps.Elem.(*types.Object)
	return ok1 && ok2 && os.IsDescendant(od)
}

// objectAssignable meldet, ob ein Wert vom Typ src an dst zugewiesen bzw.
// als var-Argument übergeben werden darf: Nachfahr an Vorfahr.
func objectAssignable(dst, src types.Type) bool {
	od, ok1 := dst.(*types.Object)
	os, ok2 := src.(*types.Object)
	return ok1 && ok2 && os.IsDescendant(od)
}
