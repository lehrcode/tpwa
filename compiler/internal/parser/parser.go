// Package parser ist ein Recursive-Descent-Parser für Turbo Pascal 7.0 samt
// den Erweiterungen aus PLAN.md. Er bricht beim ersten Fehler ab.
package parser

import (
	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/source"
)

// Parse liest ein Programm oder eine Unit. Text nach dem abschließenden
// "end." wird wie in TP nicht mehr gelesen.
func Parse(lx *lexer.Lexer) (f ast.File, err error) {
	return ParseDepth(lx, 0)
}

// DefaultMaxDepth ist die Voreinstellung für die Schachtelungstiefe.
const DefaultMaxDepth = 500

// ParseDepth ist Parse mit einer Grenze für die Schachtelungstiefe von
// Ausdrücken, Anweisungen, Typen, typisierten Konstanten und Prozeduren
// (Error 904). 0 heißt DefaultMaxDepth, eine negative Zahl keine Grenze. Die
// Grenze schützt auch die späteren Phasen, die rekursiv über den AST laufen.
func ParseDepth(lx *lexer.Lexer, maxDepth int) (f ast.File, err error) {
	if maxDepth == 0 {
		maxDepth = DefaultMaxDepth
	}
	p := &parser{lx: lx, maxDepth: maxDepth}
	defer func() {
		if r := recover(); r != nil {
			b, ok := r.(bailout)
			if !ok {
				panic(r)
			}
			f, err = nil, b.err
		}
	}()
	p.next()
	if p.tok.Kind == lexer.Unit {
		return p.unit(), nil
	}
	return p.program(), nil
}

type bailout struct{ err error }

type parser struct {
	lx     *lexer.Lexer
	tok    lexer.Token  // aktuelles Token
	peeked *lexer.Token // ein Token Vorschau, falls angefordert

	depth, maxDepth int // aktuelle Schachtelung und Grenze (<0: keine)

	labels map[string]bool // deklarierte Marken (aller Blöcke), für Error 3
}

// enter betritt eine Ebene der Schachtelung; leave verlässt sie. Ketten
// (a+b+c, a.b.c, p^^) zählen je Glied eine Ebene, weil der AST dort tiefer
// wird; sie geben ihre Ebenen am Ende mit leaveN zurück.
func (p *parser) enter() {
	p.depth++
	if p.maxDepth > 0 && p.depth > p.maxDepth {
		p.failHere(source.ErrNestingTooDeep)
	}
}

func (p *parser) leave() { p.depth-- }

func (p *parser) leaveN(n int) { p.depth -= n }

// ---------------------------------------------------------------------------
// Token-Verwaltung und Fehler

func (p *parser) next() {
	if p.peeked != nil {
		p.tok, p.peeked = *p.peeked, nil
		return
	}
	tok, err := p.lx.Next()
	if err != nil {
		panic(bailout{err})
	}
	p.tok = tok
}

// peek liefert das Token nach dem aktuellen. Es darf nicht an Stellen benutzt
// werden, an denen das nächste Token im Typmodus gelesen werden muss.
func (p *parser) peek() lexer.Token {
	if p.peeked == nil {
		tok, err := p.lx.Next()
		if err != nil {
			panic(bailout{err})
		}
		p.peeked = &tok
	}
	return *p.peeked
}

// nextType geht weiter und liest das folgende Token im Typmodus, damit ^C dort
// als Zeiger auf C und nicht als Steuerzeichen gilt.
func (p *parser) nextType() {
	if p.peeked != nil {
		panic("parser: nextType nach peek")
	}
	p.lx.SetTypeMode(true)
	p.next()
	p.lx.SetTypeMode(false)
}

func (p *parser) fail(pos source.Pos, code int, detail string, args ...any) {
	panic(bailout{source.Errorf(pos, code, detail, args...)})
}

// failHere meldet code am aktuellen Token; am Dateiende stattdessen Error 10.
func (p *parser) failHere(code int) {
	if p.tok.Kind == lexer.EOF {
		p.fail(p.tok.Pos, source.ErrUnexpectedEOF, "")
	}
	p.fail(p.tok.Pos, code, "")
}

var expectCodes = map[lexer.Kind]int{
	lexer.Ident:          source.ErrIdentExpected,
	lexer.Semicolon:      source.ErrSemicolonExpected,
	lexer.Colon:          source.ErrColonExpected,
	lexer.Comma:          source.ErrCommaExpected,
	lexer.LParen:         source.ErrLParenExpected,
	lexer.RParen:         source.ErrRParenExpected,
	lexer.Eq:             source.ErrEqExpected,
	lexer.Assign:         source.ErrAssignExpected,
	lexer.LBrack:         source.ErrLBrackExpected,
	lexer.RBrack:         source.ErrRBrackExpected,
	lexer.Dot:            source.ErrDotExpected,
	lexer.DotDot:         source.ErrDotDotExpected,
	lexer.Begin:          source.ErrBeginExpected,
	lexer.End:            source.ErrEndExpected,
	lexer.Do:             source.ErrDoExpected,
	lexer.Of:             source.ErrOfExpected,
	lexer.Interface:      source.ErrInterfaceExpected,
	lexer.Then:           source.ErrThenExpected,
	lexer.Implementation: source.ErrImplExpected,
}

// check meldet einen Fehler, wenn das aktuelle Token nicht k ist.
func (p *parser) check(k lexer.Kind) {
	if p.tok.Kind != k {
		code, ok := expectCodes[k]
		if !ok {
			code = source.ErrSyntax
		}
		p.failHere(code)
	}
}

// expect prüft auf k und geht weiter.
func (p *parser) expect(k lexer.Kind) lexer.Token {
	p.check(k)
	tok := p.tok
	p.next()
	return tok
}

func (p *parser) got(k lexer.Kind) bool {
	if p.tok.Kind == k {
		p.next()
		return true
	}
	return false
}

// isDirective meldet, ob das aktuelle Token der Bezeichner name ist (für
// Standarddirektiven wie forward, die keine reservierten Wörter sind).
func (p *parser) isDirective(name string) bool {
	return p.tok.Kind == lexer.Ident && p.tok.Name == name
}

// unsupported meldet Sprachmittel, die TPWA bewusst weglässt.
func (p *parser) unsupported() {
	if p.tok.Kind == lexer.Inline {
		p.fail(p.tok.Pos, source.ErrNotSupported, "inline")
	}
	// far, near und assembler (TP 6.0): bewusste Abweichung (Etappe 22a)
	for _, d := range []string{"external", "interrupt", "far", "near", "assembler"} {
		if p.isDirective(d) {
			p.fail(p.tok.Pos, source.ErrNotSupported, "%s", d)
		}
	}
}

// ---------------------------------------------------------------------------
// Bezeichner

func (p *parser) ident() *ast.Ident {
	p.check(lexer.Ident)
	id := &ast.Ident{Base: ast.At(p.tok.Pos), Name: p.tok.Name, Text: p.tok.Text}
	p.next()
	return id
}

func (p *parser) identList() []*ast.Ident {
	ids := []*ast.Ident{p.ident()}
	for p.got(lexer.Comma) {
		ids = append(ids, p.ident())
	}
	return ids
}

// label liest eine Marke: Ziffernfolge oder Bezeichner.
func (p *parser) label() *ast.Ident {
	if p.tok.Kind == lexer.Int && p.tok.Text[0] != '$' {
		id := &ast.Ident{Base: ast.At(p.tok.Pos), Name: p.tok.Text, Text: p.tok.Text}
		p.next()
		return id
	}
	return p.ident()
}

// ---------------------------------------------------------------------------
// Programm und Unit

func (p *parser) program() *ast.Program {
	prog := &ast.Program{Base: ast.At(p.tok.Pos)}
	if p.got(lexer.Program) {
		prog.Name = p.ident()
		if p.got(lexer.LParen) {
			prog.Params = p.identList()
			p.expect(lexer.RParen)
		}
		p.expect(lexer.Semicolon)
	}
	p.lx.FreezeSwitches() // {$O}, {$D}, {$R} stehen fest (Etappe 41)
	prog.Uses = p.uses()
	p.lx.FreezeFileSwitches() // {$T} (Etappe 48)
	prog.Block = p.block()
	p.check(lexer.Dot) // nicht weiterlesen: Text danach wird ignoriert
	return prog
}

func (p *parser) uses() []*ast.Ident {
	if !p.got(lexer.Uses) {
		return nil
	}
	ids := p.identList()
	p.expect(lexer.Semicolon)
	return ids
}

func (p *parser) unit() *ast.Unit {
	u := &ast.Unit{Base: ast.At(p.tok.Pos)}
	p.next()
	u.Name = p.ident()
	p.expect(lexer.Semicolon)
	p.expect(lexer.Interface)
	u.IntfUses = p.uses()
	p.lx.FreezeFileSwitches() // {$T} (Etappe 48)
	u.Intf = p.decls(true)
	p.expect(lexer.Implementation)
	u.ImplUses = p.uses()
	u.Impl = p.decls(false)
	if p.tok.Kind == lexer.Begin {
		u.Init = p.compound()
	} else {
		p.expect(lexer.End)
	}
	p.check(lexer.Dot)
	return u
}

// ---------------------------------------------------------------------------
// Deklarationen

func (p *parser) block() *ast.Block {
	p.enter()
	defer p.leave()
	b := &ast.Block{Base: ast.At(p.tok.Pos)}
	b.Decls = p.decls(false)
	b.Body = p.compound()
	return b
}

// decls liest Deklarationsteile in beliebiger Reihenfolge. Im Interface-Teil
// (intf) gibt es nur Köpfe von Prozeduren und keine Labels.
func (p *parser) decls(intf bool) []ast.Decl {
	var ds []ast.Decl
	for {
		switch p.tok.Kind {
		case lexer.Label:
			if intf {
				return ds
			}
			ds = append(ds, p.labelDecl())
		case lexer.Const:
			ds = append(ds, p.constSection()...)
		case lexer.Type:
			ds = append(ds, p.typeSection()...)
		case lexer.Var:
			ds = append(ds, p.varSection()...)
		case lexer.Procedure, lexer.Function, lexer.Constructor, lexer.Destructor:
			ds = append(ds, p.procDecl(intf))
		default:
			return ds
		}
	}
}

func (p *parser) labelDecl() ast.Decl {
	d := &ast.LabelDecl{Base: ast.At(p.tok.Pos)}
	p.next()
	d.Labels = []*ast.Ident{p.label()}
	for p.got(lexer.Comma) {
		d.Labels = append(d.Labels, p.label())
	}
	for _, l := range d.Labels {
		if p.labels == nil {
			p.labels = map[string]bool{}
		}
		p.labels[l.Name] = true
	}
	p.expect(lexer.Semicolon)
	return d
}

func (p *parser) constSection() []ast.Decl {
	p.next()
	var ds []ast.Decl
	for first := true; first || p.tok.Kind == lexer.Ident; first = false {
		d := &ast.ConstDecl{Base: ast.At(p.tok.Pos)}
		d.Name = p.ident()
		if p.tok.Kind == lexer.Colon {
			p.nextType()
			d.Type = p.typeExpr()
			p.expect(lexer.Eq)
			d.Value = p.typedConst()
		} else {
			p.expect(lexer.Eq)
			d.Value = p.expr()
		}
		p.expect(lexer.Semicolon)
		ds = append(ds, d)
	}
	return ds
}

func (p *parser) typeSection() []ast.Decl {
	p.next()
	var ds []ast.Decl
	for first := true; first || p.tok.Kind == lexer.Ident; first = false {
		d := &ast.TypeDecl{Base: ast.At(p.tok.Pos)}
		d.Name = p.ident()
		p.check(lexer.Eq)
		p.nextType()
		d.Type = p.typeExpr()
		p.expect(lexer.Semicolon)
		ds = append(ds, d)
	}
	return ds
}

func (p *parser) varSection() []ast.Decl {
	p.next()
	var ds []ast.Decl
	for first := true; first || p.tok.Kind == lexer.Ident; first = false {
		d := &ast.VarDecl{Base: ast.At(p.tok.Pos)}
		d.Names = p.identList()
		p.check(lexer.Colon)
		p.nextType()
		d.Type = p.typeExpr()
		p.unsupported()
		if p.isDirective("absolute") {
			p.absolute(d)
		} else if p.tok.Kind == lexer.Eq {
			// Anfangswert (Etappe 19): nur für eine Variable je Deklaration
			if len(d.Names) > 1 {
				p.failHere(source.ErrOneVarInit)
			}
			p.next()
			d.Value = p.typedConst()
		}
		p.expect(lexer.Semicolon)
		ds = append(ds, d)
	}
	return ds
}

// absolute liest absolute [Unit.]Variable hinter dem Typ einer Variable
// (Etappe 46), auch hinter mehreren Namen (Etappe 52). Feste Adressen (absolute $0040:$0049) gibt es nicht (902).
func (p *parser) absolute(d *ast.VarDecl) {
	pos := p.tok.Pos
	p.next()
	switch p.tok.Kind {
	case lexer.Ident:
	case lexer.Int, lexer.Minus, lexer.Plus, lexer.LParen:
		p.fail(pos, source.ErrNotSupported, "absolute")
	case lexer.String, lexer.Nil:
		p.failHere(source.ErrIntConstExpected)
	default:
		p.failHere(source.ErrInExpression)
	}
	var x ast.Expr = p.ident()
	if p.tok.Kind == lexer.Dot {
		sel := &ast.SelectorExpr{Base: ast.At(x.Pos()), X: x}
		p.next()
		sel.Sel = p.ident()
		x = sel
	}
	if p.tok.Kind == lexer.Colon { // Segment:Offset mit Konstanten
		p.fail(pos, source.ErrNotSupported, "absolute")
	}
	d.Absolute = x
}

// procKinds ordnet den Schlüsselwörtern die Art der Routine zu.
var procKinds = map[lexer.Kind]ast.ProcKind{
	lexer.Procedure: ast.KindProcedure, lexer.Function: ast.KindFunction,
	lexer.Constructor: ast.KindConstructor, lexer.Destructor: ast.KindDestructor,
}

// procHead liest den Kopf einer Routine bis einschließlich ";". Mit recv
// ist auch Typ.Name erlaubt (Implementierung einer Methode, Etappe 22).
func (p *parser) procHead(recv bool) *ast.ProcDecl {
	d := &ast.ProcDecl{Base: ast.At(p.tok.Pos), Kind: procKinds[p.tok.Kind], IsFunc: p.tok.Kind == lexer.Function}
	p.next()
	d.Name = p.ident()
	if recv && p.got(lexer.Dot) {
		d.Recv, d.Name = d.Name, p.ident()
	}
	if p.tok.Kind == lexer.LParen {
		d.Params = p.params()
	}
	if d.IsFunc && p.got(lexer.Colon) {
		d.Result = p.paramType()
	}
	p.expect(lexer.Semicolon)
	return d
}

// callConv liest eine Direktive stdcall oder cdecl (Etappe 25), falls sie
// folgt.
func (p *parser) callConv() ast.CallConv {
	switch {
	case p.isDirective("stdcall"):
		p.next()
		return ast.ConvStdcall
	case p.isDirective("cdecl"):
		p.next()
		return ast.ConvCdecl
	}
	return ast.ConvDefault
}

func (p *parser) procDecl(intf bool) ast.Decl {
	d := p.procHead(true)
	d.ConvPos = p.tok.Pos
	if d.Conv = p.callConv(); d.Conv != ast.ConvDefault {
		p.expect(lexer.Semicolon)
	}
	if p.isDirective("external") && p.peek().Kind == lexer.String {
		d.External = p.external()
		return d
	}
	if intf {
		return d
	}
	p.unsupported() // external ohne Modul, interrupt, inline
	if p.isDirective("forward") {
		p.next()
		p.expect(lexer.Semicolon)
		d.Forward = true
		return d
	}
	d.Block = p.block()
	p.expect(lexer.Semicolon)
	return d
}

// external liest external 'modul' [name 'importname'] ; (das aktuelle
// Token ist external).
func (p *parser) external() *ast.External {
	e := &ast.External{Base: ast.At(p.tok.Pos)}
	p.next()
	e.Module = p.expect(lexer.String).Value
	if p.isDirective("name") {
		p.next()
		e.Name = p.expect(lexer.String).Value
	}
	p.expect(lexer.Semicolon)
	return e
}

func (p *parser) params() []*ast.ParamGroup {
	p.expect(lexer.LParen)
	if p.got(lexer.RParen) {
		// leere Klammern wie in Delphi (Etappe 28): keine Parameter
		return []*ast.ParamGroup{}
	}
	var gs []*ast.ParamGroup
	for {
		g := &ast.ParamGroup{Base: ast.At(p.tok.Pos)}
		switch {
		case p.got(lexer.Var):
			g.Mode = ast.ByVar
		case p.got(lexer.Const):
			g.Mode = ast.ByConst
		}
		g.Names = p.identList()
		if g.Mode == ast.ByValue || p.tok.Kind == lexer.Colon {
			p.expect(lexer.Colon)
			if p.tok.Kind == lexer.Array {
				g.Type = p.openArray()
			} else {
				g.Type = p.paramType()
			}
		}
		gs = append(gs, g)
		if !p.got(lexer.Semicolon) {
			break
		}
	}
	p.expect(lexer.RParen)
	return gs
}

// openArray liest array of T als Typ eines Parameters (TP 7, Etappe 46); T
// ist ein Typbezeichner oder string.
func (p *parser) openArray() ast.TypeExpr {
	t := &ast.OpenArrayType{Base: ast.At(p.tok.Pos)}
	p.next()
	p.check(lexer.Of)
	p.nextType()
	if p.tok.Kind != lexer.StringKw {
		p.checkType()
	}
	t.Elem = p.paramType()
	return t
}

// checkVar verlangt den Anfang einer Variable, auch in Klammern (Error 20).
func (p *parser) checkVar() {
	if p.tok.Kind != lexer.Ident && p.tok.Kind != lexer.Inherited && p.tok.Kind != lexer.StringKw && p.tok.Kind != lexer.LParen {
		p.failHere(source.ErrVarIdentExpected)
	}
}

// checkType verlangt einen Typbezeichner (Error 12).
func (p *parser) checkType() {
	if p.tok.Kind != lexer.Ident {
		p.failHere(source.ErrTypeIdentExpected)
	}
}

// paramType liest den Typ eines Parameters oder Funktionsergebnisses: nur
// Typbezeichner, string oder file.
func (p *parser) paramType() ast.TypeExpr {
	pos := p.tok.Pos
	switch p.tok.Kind {
	case lexer.StringKw:
		p.next()
		return &ast.StringType{Base: ast.At(pos)}
	case lexer.File:
		p.next()
		return &ast.FileType{Base: ast.At(pos)}
	case lexer.Ident:
		return p.namedType()
	}
	p.failHere(source.ErrTypeIdentExpected)
	return nil
}

func (p *parser) namedType() *ast.NamedType {
	t := &ast.NamedType{Base: ast.At(p.tok.Pos), Name: p.ident()}
	if p.got(lexer.Dot) {
		t.Unit, t.Name = t.Name, p.ident()
	}
	return t
}

// ---------------------------------------------------------------------------
// Typen

func (p *parser) typeExpr() ast.TypeExpr {
	p.enter()
	defer p.leave()
	pos := p.tok.Pos
	switch p.tok.Kind {
	case lexer.Caret:
		p.next()
		if p.tok.Kind == lexer.StringKw {
			p.next()
			return &ast.PointerType{Base: ast.At(pos), Elem: &ast.StringType{Base: ast.At(pos)}}
		}
		return &ast.PointerType{Base: ast.At(pos), Elem: p.namedType()}
	case lexer.LParen:
		p.next()
		// Aufzählung, Namen mit festem Wert wie in Delphi 6 (Etappe 29)
		t := &ast.EnumType{Base: ast.At(pos)}
		for {
			t.Names = append(t.Names, p.ident())
			var v ast.Expr
			if p.got(lexer.Eq) {
				v = p.expr()
			}
			t.Values = append(t.Values, v)
			if !p.got(lexer.Comma) {
				break
			}
		}
		p.expect(lexer.RParen)
		return t
	case lexer.Packed:
		p.next()
		switch p.tok.Kind {
		case lexer.Array, lexer.Record, lexer.Set, lexer.File, lexer.Object:
		default:
			p.failHere(source.ErrInType)
		}
		t := p.typeExpr()
		switch t := t.(type) {
		case *ast.ArrayType:
			t.Packed, t.At = true, pos
		case *ast.RecordType:
			t.Packed, t.At = true, pos
		case *ast.SetType:
			t.Packed, t.At = true, pos
		case *ast.FileType:
			t.Packed, t.At = true, pos
		case *ast.ObjectType:
			t.Packed, t.At = true, pos
		}
		return t
	case lexer.Array:
		p.next()
		t := &ast.ArrayType{Base: ast.At(pos)}
		p.expect(lexer.LBrack)
		t.Index = []ast.TypeExpr{p.typeExpr()}
		for p.got(lexer.Comma) {
			t.Index = append(t.Index, p.typeExpr())
		}
		p.expect(lexer.RBrack)
		p.check(lexer.Of)
		p.nextType()
		t.Elem = p.typeExpr()
		return t
	case lexer.Record:
		t := &ast.RecordType{Base: ast.At(pos), Align: p.tok.Align}
		p.next()
		t.Fields = p.fieldList()
		p.expect(lexer.End)
		return t
	case lexer.Object:
		return p.objectType()
	case lexer.Set:
		p.next()
		p.expect(lexer.Of)
		return &ast.SetType{Base: ast.At(pos), Elem: p.typeExpr()}
	case lexer.File:
		p.next()
		t := &ast.FileType{Base: ast.At(pos)}
		if p.tok.Kind == lexer.Of {
			p.nextType()
			t.Elem = p.typeExpr()
		}
		return t
	case lexer.Procedure, lexer.Function:
		// prozeduraler Typ (TP 5.0)
		t := &ast.ProcType{Base: ast.At(pos), IsFunc: p.tok.Kind == lexer.Function}
		p.next()
		if p.tok.Kind == lexer.LParen {
			t.Params = p.params()
		}
		if t.IsFunc {
			p.expect(lexer.Colon)
			t.Result = p.paramType()
		}
		// Aufrufkonvention wie in Delphi direkt oder nach ";" (Etappe 25);
		// das ";" danach gehört wieder der umgebenden Deklaration.
		if p.tok.Kind == lexer.Semicolon {
			if n := p.peek(); n.Kind == lexer.Ident && (n.Name == "stdcall" || n.Name == "cdecl") {
				p.next()
			}
		}
		t.Conv = p.callConv()
		return t
	case lexer.StringKw:
		p.next()
		t := &ast.StringType{Base: ast.At(pos)}
		if p.got(lexer.LBrack) {
			t.Len = p.expr()
			p.expect(lexer.RBrack)
		}
		return t
	case lexer.Ident:
		// Typbezeichner (auch Unit.Typ) oder Teilbereich, der mit einem
		// Konstantenbezeichner beginnt. Grenzen ohne Vergleichsoperatoren,
		// damit "const A: T = ..." und "R: 1..9 = 5" richtig enden.
		x := p.simpleExpr(nil)
		if p.got(lexer.DotDot) {
			return &ast.SubrangeType{Base: ast.At(pos), Lo: x, Hi: p.simpleExpr(nil)}
		}
		switch x := x.(type) {
		case *ast.Ident:
			return &ast.NamedType{Base: x.Base, Name: x}
		case *ast.SelectorExpr:
			if u, ok := x.X.(*ast.Ident); ok {
				return &ast.NamedType{Base: u.Base, Unit: u, Name: x.Sel}
			}
		}
		p.fail(pos, source.ErrInType, "")
	case lexer.Int, lexer.Real, lexer.String, lexer.Plus, lexer.Minus, lexer.Not, lexer.Nil, lexer.At, lexer.LBrack:
	default:
		p.failHere(source.ErrInType)
	}
	// Teilbereich mit Konstante: 1..10, -5..5, 'a'..'z'
	lo := p.simpleExpr(nil)
	p.expect(lexer.DotDot)
	return &ast.SubrangeType{Base: ast.At(pos), Lo: lo, Hi: p.simpleExpr(nil)}
}

// objectType liest object [(Vorfahr)] … end (Etappe 22). Abschnitte
// private und public dürfen beliebig oft wechseln; in jedem stehen erst die
// Felder, dann die Methoden (TP 7). private und public sind
// Standarddirektiven und nur hier wirksam.
func (p *parser) objectType() ast.TypeExpr {
	t := &ast.ObjectType{Base: ast.At(p.tok.Pos), Align: p.tok.Align}
	p.next()
	if p.got(lexer.LParen) {
		if p.tok.Kind != lexer.Ident {
			p.failHere(source.ErrTypeIdentExpected)
		}
		t.Parent = p.namedType()
		p.expect(lexer.RParen)
	}
	private, methods := false, false
	for p.tok.Kind != lexer.End {
		switch {
		case p.isDirective("private") || p.isDirective("public"):
			private, methods = p.tok.Name == "private", false
			p.next()
		case p.tok.Kind == lexer.Ident:
			if methods {
				// Felder stehen in jedem Abschnitt vor den Methoden (TP 7.0)
				p.fail(p.tok.Pos, source.ErrEndExpected, "field after method")
			}
			g := &ast.FieldGroup{Base: ast.At(p.tok.Pos), Names: p.identList(), Private: private}
			p.check(lexer.Colon)
			p.nextType()
			g.Type = p.typeExpr()
			t.Fields = append(t.Fields, g)
			if !p.got(lexer.Semicolon) && p.tok.Kind != lexer.End {
				p.failHere(source.ErrSemicolonExpected)
			}
		case p.tok.Kind == lexer.Procedure || p.tok.Kind == lexer.Function ||
			p.tok.Kind == lexer.Constructor || p.tok.Kind == lexer.Destructor:
			methods = true
			d := p.procHead(false)
			d.Private = private
			if p.isDirective("virtual") {
				d.Virtual = &ast.Ident{Base: ast.At(p.tok.Pos), Name: p.tok.Name, Text: p.tok.Text}
				p.next()
				p.expect(lexer.Semicolon)
			}
			t.Methods = append(t.Methods, d)
		default:
			p.failHere(source.ErrEndExpected)
		}
	}
	p.next()
	return t
}

// fieldList liest Felder bis end bzw. ")" (Variantenzweig).
func (p *parser) fieldList() *ast.FieldList {
	p.enter()
	defer p.leave()
	fl := &ast.FieldList{}
	for p.tok.Kind == lexer.Ident {
		g := &ast.FieldGroup{Base: ast.At(p.tok.Pos), Names: p.identList()}
		p.check(lexer.Colon)
		p.nextType()
		g.Type = p.typeExpr()
		fl.Fixed = append(fl.Fixed, g)
		if !p.got(lexer.Semicolon) {
			break
		}
	}
	if p.tok.Kind == lexer.Case {
		fl.Variant = p.variantPart()
	}
	return fl
}

func (p *parser) variantPart() *ast.VariantPart {
	v := &ast.VariantPart{Base: ast.At(p.tok.Pos)}
	p.next()
	if p.tok.Kind == lexer.Ident && p.peek().Kind == lexer.Colon {
		v.Tag = p.ident()
		p.next()
	}
	if p.tok.Kind != lexer.Ident {
		p.failHere(source.ErrTypeIdentExpected)
	}
	v.TagType = p.namedType()
	p.expect(lexer.Of)
	for p.tok.Kind != lexer.End && p.tok.Kind != lexer.RParen {
		c := &ast.VariantCase{Base: ast.At(p.tok.Pos)}
		c.Labels = []ast.Expr{p.expr()}
		for p.got(lexer.Comma) {
			c.Labels = append(c.Labels, p.expr())
		}
		p.expect(lexer.Colon)
		p.expect(lexer.LParen)
		c.Fields = p.fieldList()
		p.expect(lexer.RParen)
		v.Cases = append(v.Cases, c)
		if !p.got(lexer.Semicolon) {
			break
		}
	}
	return v
}

// typedConst liest den Wert einer typisierten Konstante: Ausdruck,
// Array-Konstante (a, b, c) oder Record-Konstante (x: 1; y: 2).
func (p *parser) typedConst() ast.Expr {
	p.enter()
	defer p.leave()
	if p.tok.Kind != lexer.LParen {
		return p.expr()
	}
	pos := p.tok.Pos
	p.next()
	if p.tok.Kind == lexer.Ident && p.peek().Kind == lexer.Colon {
		rc := &ast.RecordConst{Base: ast.At(pos)}
		for p.tok.Kind == lexer.Ident {
			fi := &ast.FieldInit{Base: ast.At(p.tok.Pos), Name: p.ident()}
			p.expect(lexer.Colon)
			fi.Value = p.typedConst()
			rc.Fields = append(rc.Fields, fi)
			if !p.got(lexer.Semicolon) {
				break
			}
		}
		p.expect(lexer.RParen)
		return rc
	}
	first := p.typedConst()
	cl := &ast.ConstList{Base: ast.At(pos), Elems: []ast.Expr{first}}
	if p.tok.Kind == lexer.Comma {
		for p.got(lexer.Comma) {
			cl.Elems = append(cl.Elems, p.typedConst())
		}
		p.expect(lexer.RParen)
		return cl
	}
	p.expect(lexer.RParen)
	// Geklammerter Ausdruck wie (1 + 2) * 3: mit den Operatoren weiterlesen.
	if x := p.exprFrom(first); x != first {
		return x
	}
	return cl // ein Array mit einem Element oder nur ein Wert in Klammern
}

// ---------------------------------------------------------------------------
// Anweisungen

func (p *parser) stmtBase() ast.StmtBase {
	return ast.StmtBase{Base: ast.At(p.tok.Pos), IOChecks: p.tok.IOChecks, StrictVarStrings: p.tok.StrictVarStrings}
}

func (p *parser) compound() *ast.CompoundStmt {
	s := &ast.CompoundStmt{StmtBase: p.stmtBase()}
	p.expect(lexer.Begin)
	s.Stmts = p.stmtList()
	p.endOfList(lexer.End)
	return s
}

// stmtList liest Anweisungen, getrennt durch ";".
func (p *parser) stmtList() []ast.Stmt {
	list := []ast.Stmt{p.stmt()}
	for p.got(lexer.Semicolon) {
		if p.tok.Kind == lexer.Else {
			p.fail(p.tok.Pos, source.ErrInStatement, "")
		}
		list = append(list, p.stmt())
	}
	return list
}

// endOfList erwartet das Ende einer Anweisungsliste (end oder until). Steht
// dort etwas anderes, fehlt in TP-Manier ein ";".
func (p *parser) endOfList(k lexer.Kind) {
	if p.tok.Kind != k {
		p.failHere(source.ErrSemicolonExpected)
	}
	p.next()
}

func (p *parser) stmt() ast.Stmt {
	p.enter()
	defer p.leave()
	base := p.stmtBase()
	if p.tok.Kind == lexer.Int || (p.tok.Kind == lexer.Ident && p.peek().Kind == lexer.Colon) {
		s := &ast.LabeledStmt{StmtBase: base, Label: p.label()}
		if p.tok.Kind != lexer.Colon && !p.labels[s.Label.Name] {
			// 5 := 1: eine Zahl ist nur als deklarierte Marke ein Bezeichner
			p.fail(s.Label.Pos(), source.ErrUnknownIdent, "%s", s.Label.Text)
		}
		p.expect(lexer.Colon)
		s.Stmt = p.stmt()
		return s
	}
	switch p.tok.Kind {
	case lexer.Begin:
		return p.compound()
	case lexer.If:
		p.next()
		s := &ast.IfStmt{StmtBase: base, Cond: p.expr()}
		p.expect(lexer.Then)
		s.Then = p.stmt()
		if p.got(lexer.Else) {
			s.Else = p.stmt()
		}
		return s
	case lexer.Case:
		return p.caseStmt(base)
	case lexer.While:
		p.next()
		s := &ast.WhileStmt{StmtBase: base, Cond: p.expr()}
		p.expect(lexer.Do)
		s.Body = p.stmt()
		return s
	case lexer.Repeat:
		p.next()
		s := &ast.RepeatStmt{StmtBase: base, Body: p.stmtList()}
		p.endOfList(lexer.Until)
		s.Cond = p.expr()
		return s
	case lexer.For:
		p.next()
		p.checkVar()
		v := p.forVar()
		if p.got(lexer.In) {
			s := &ast.ForInStmt{StmtBase: base, Var: v, In: p.expr()}
			p.expect(lexer.Do)
			s.Body = p.stmt()
			return s
		}
		p.expect(lexer.Assign)
		s := &ast.ForStmt{StmtBase: base, Var: v, From: p.expr()}
		switch p.tok.Kind {
		case lexer.To:
		case lexer.Downto:
			s.Down = true
		default:
			p.failHere(source.ErrToDowntoExpected)
		}
		p.next()
		s.To = p.expr()
		p.expect(lexer.Do)
		s.Body = p.stmt()
		return s
	case lexer.With:
		p.next()
		p.checkVar()
		s := &ast.WithStmt{StmtBase: base, Records: []ast.Expr{p.designator()}}
		for p.got(lexer.Comma) {
			p.checkVar()
			s.Records = append(s.Records, p.designator())
		}
		p.expect(lexer.Do)
		s.Body = p.stmt()
		return s
	case lexer.Goto:
		p.next()
		return &ast.GotoStmt{StmtBase: base, Label: p.label()}
	case lexer.Ident, lexer.Inherited, lexer.StringKw, lexer.LParen:
		if p.isDirective("asm") {
			// asm ist in TPWA ein normaler Bezeichner; folgt nichts, was
			// eine Anweisung fortsetzt, ist es eine asm-Anweisung (TP 6.0)
			switch p.peek().Kind {
			case lexer.Assign, lexer.Dot, lexer.LBrack, lexer.Caret, lexer.LParen,
				lexer.Semicolon, lexer.End, lexer.Else, lexer.Until:
			default:
				p.fail(p.tok.Pos, source.ErrNotSupported, "asm")
			}
		}
		x, paren := p.operand()
		if p.got(lexer.Assign) {
			return &ast.AssignStmt{StmtBase: base, Lhs: x, Rhs: p.expr(), Paren: paren}
		}
		if paren { // (I), (H), (I = 1): keine Anweisung, siehe checker.parenStmt
			switch p.tok.Kind {
			case lexer.Semicolon, lexer.End, lexer.Else, lexer.Until:
			default:
				p.failHere(source.ErrAssignExpected) // (I) = 1
			}
			return &ast.CallStmt{StmtBase: base, Call: x, End: p.tok.Pos, Paren: true}
		}
		switch x.(type) {
		case *ast.Ident, *ast.SelectorExpr:
			// I = 1: hinter einer Variable fehlt ":=". Ob x eine Variable ist,
			// weiß erst die Typprüfung; ein Operator oder Komma folgt aber
			// auch auf keinen Aufruf.
			switch p.tok.Kind {
			case lexer.Eq, lexer.Ne, lexer.Lt, lexer.Le, lexer.Gt, lexer.Ge, lexer.Plus, lexer.Minus,
				lexer.Star, lexer.Slash, lexer.Comma:
				p.failHere(source.ErrAssignExpected)
			}
			return &ast.CallStmt{StmtBase: base, Call: x, End: p.tok.Pos}
		case *ast.CallExpr, *ast.InheritedExpr:
			return &ast.CallStmt{StmtBase: base, Call: x, End: p.tok.Pos}
		case *ast.IndexExpr, *ast.DerefExpr:
			// parameterlose Prozedurvariable (A[1]; P^;); ob es eine ist,
			// prüft erst die Typprüfung (sonst Error 91 an End)
			switch p.tok.Kind {
			case lexer.Semicolon, lexer.End, lexer.Else, lexer.Until:
				return &ast.CallStmt{StmtBase: base, Call: x, End: p.tok.Pos}
			}
		}
		p.failHere(source.ErrAssignExpected)
	case lexer.Semicolon, lexer.End, lexer.Until, lexer.Else:
		return &ast.EmptyStmt{StmtBase: base}
	case lexer.Inline:
		p.unsupported()
	}
	p.failHere(source.ErrInStatement)
	return nil
}

// forVar liest die Laufvariable einer for-Anweisung, auch in Klammern
// (Etappe 51).
func (p *parser) forVar() *ast.Ident {
	if p.tok.Kind != lexer.LParen {
		return p.ident()
	}
	pos := p.tok.Pos
	x := p.designator()
	id, ok := x.(*ast.Ident)
	if !ok {
		code := source.ErrInvalidVarRef // (I + 1)
		switch x.(type) {
		case *ast.SelectorExpr, *ast.IndexExpr, *ast.DerefExpr:
			code = source.ErrInvalidForVar
		}
		p.fail(pos, code, "")
	}
	return id
}

func (p *parser) caseStmt(base ast.StmtBase) ast.Stmt {
	p.next()
	s := &ast.CaseStmt{StmtBase: base, X: p.expr()}
	p.expect(lexer.Of)
	for p.tok.Kind != lexer.End && p.tok.Kind != lexer.Else {
		arm := &ast.CaseArm{Base: ast.At(p.tok.Pos)}
		for {
			l := ast.CaseLabel{Lo: p.expr()}
			if p.got(lexer.DotDot) {
				l.Hi = p.expr()
			}
			arm.Labels = append(arm.Labels, l)
			if !p.got(lexer.Comma) {
				break
			}
		}
		p.expect(lexer.Colon)
		arm.Body = p.stmt()
		s.Arms = append(s.Arms, arm)
		if !p.got(lexer.Semicolon) {
			break
		}
	}
	if p.got(lexer.Else) {
		s.HasElse = true
		s.Else = p.stmtList()
	}
	p.endOfList(lexer.End)
	return s
}

// ---------------------------------------------------------------------------
// Ausdrücke

func (p *parser) expr() ast.Expr { return p.exprFrom(nil) }

// exprFrom liest einen Ausdruck; ist f nicht nil, ist es der bereits gelesene
// erste Faktor.
func (p *parser) exprFrom(f ast.Expr) ast.Expr {
	p.enter()
	defer p.leave()
	x := p.simpleExpr(f)
	switch p.tok.Kind {
	case lexer.Eq, lexer.Ne, lexer.Lt, lexer.Le, lexer.Gt, lexer.Ge, lexer.In:
		op, pos := p.tok.Kind, p.tok.Pos
		p.next()
		x = &ast.BinaryExpr{Base: ast.At(x.Pos()), OpPos: pos, Op: op, X: x, Y: p.simpleExpr(nil)}
	}
	return x
}

func (p *parser) simpleExpr(f ast.Expr) ast.Expr {
	x := p.term(f)
	n := 0
	defer func() { p.leaveN(n) }()
	for {
		switch p.tok.Kind {
		case lexer.Plus, lexer.Minus, lexer.Or, lexer.Xor:
			op, pos := p.tok.Kind, p.tok.Pos
			p.enter()
			n++
			p.next()
			x = &ast.BinaryExpr{Base: ast.At(x.Pos()), OpPos: pos, Op: op, X: x, Y: p.term(nil)}
		default:
			return x
		}
	}
}

func (p *parser) term(f ast.Expr) ast.Expr {
	x := f
	if x == nil {
		x = p.factor()
	}
	n := 0
	defer func() { p.leaveN(n) }()
	for {
		switch p.tok.Kind {
		case lexer.Star, lexer.Slash, lexer.Div, lexer.Mod, lexer.And, lexer.Shl, lexer.Shr:
			op, pos := p.tok.Kind, p.tok.Pos
			p.enter()
			n++
			p.next()
			x = &ast.BinaryExpr{Base: ast.At(x.Pos()), OpPos: pos, Op: op, X: x, Y: p.factor()}
		default:
			return x
		}
	}
}

// factor liest einen Faktor. Vorzeichen binden wie not am stärksten, damit
// wie in TP auch a * -b erlaubt ist.
func (p *parser) factor() ast.Expr {
	p.enter()
	defer p.leave()
	pos := p.tok.Pos
	switch p.tok.Kind {
	case lexer.Int:
		x := &ast.IntLit{Base: ast.At(pos), Text: p.tok.Text}
		p.next()
		return p.literal(x)
	case lexer.Real:
		x := &ast.RealLit{Base: ast.At(pos), Text: p.tok.Text}
		p.next()
		return p.literal(x)
	case lexer.String:
		x := &ast.StrLit{Base: ast.At(pos), Value: p.tok.Value, CodePoint: p.tok.CodePoint}
		p.next()
		return p.literal(x)
	case lexer.Nil:
		p.next()
		return p.literal(&ast.NilLit{Base: ast.At(pos)})
	case lexer.LBrack:
		return p.literal(p.setLit())
	case lexer.Not, lexer.Minus, lexer.Plus, lexer.At:
		op := p.tok.Kind
		p.next()
		return &ast.UnaryExpr{Base: ast.At(pos), Op: op, X: p.factor(), TypedAt: op == lexer.At && p.lx.Switch('T')}
	case lexer.Ident, lexer.Inherited, lexer.StringKw, lexer.LParen:
		return p.designator()
	}
	p.failHere(source.ErrInExpression)
	return nil
}

// literal liefert das Literal x; ein Selektor dahinter ('abc'[1]) ist Error
// 121 wie in TP.
func (p *parser) literal(x ast.Expr) ast.Expr {
	ok := true
	switch p.tok.Kind {
	case lexer.LBrack:
		ok = false
	case lexer.Caret: // 'a'^ ist für TP zu Ende
		_, ok = x.(*ast.StrLit)
	case lexer.Dot:
		_, ok = x.(*ast.IntLit) // ebenso 5.X
	}
	if !ok {
		p.failHere(source.ErrInvalidQualifier)
	}
	return x
}

func (p *parser) setLit() ast.Expr {
	s := &ast.SetLit{Base: ast.At(p.tok.Pos)}
	p.next()
	if p.got(lexer.RBrack) {
		return s
	}
	for {
		e := ast.SetElem{Lo: p.expr()}
		if p.got(lexer.DotDot) {
			e.Hi = p.expr()
		}
		s.Elems = append(s.Elems, e)
		if !p.got(lexer.Comma) {
			break
		}
	}
	p.expect(lexer.RBrack)
	return s
}

// designator liest Bezeichner mit Selektoren: a.b, a[i], p^, f(x); auch
// inherited Name (Etappe 22) und das reservierte Wort string als Typname, für
// string(X) und SizeOf(string) (Etappe 50). Am Anfang kann auch ein Ausdruck
// in Klammern stehen: (P + 1)^, (R).X (Etappe 51).
func (p *parser) designator() ast.Expr {
	x, _ := p.operand()
	return x
}

// operand ist designator und meldet außerdem, ob der Ausdruck nur aus einer
// Klammer ohne Selektoren besteht. Im Baum kommen Klammern nicht vor; ein
// Aufruf (F)(1) ist wie in TP nicht erlaubt.
func (p *parser) operand() (x ast.Expr, paren bool) {
	start := p.tok.Pos
	switch {
	case p.got(lexer.LParen):
		x, paren = p.expr(), true
		p.expect(lexer.RParen)
	case p.got(lexer.Inherited):
		x = &ast.InheritedExpr{Base: ast.At(start), Name: p.ident()}
	case p.got(lexer.StringKw):
		x = &ast.Ident{Base: ast.At(start), Name: "string", Text: "string"}
	default:
		x = p.ident()
	}
	n := 0
	defer func() { p.leaveN(n) }()
	for {
		if k := p.tok.Kind; k == lexer.Dot || k == lexer.LBrack || k == lexer.Caret || k == lexer.LParen {
			p.enter()
			n++
		}
		switch p.tok.Kind {
		case lexer.Dot:
			p.next()
			x = &ast.SelectorExpr{Base: ast.At(start), X: x, Sel: p.ident()}
		case lexer.LBrack:
			p.next()
			ix := &ast.IndexExpr{Base: ast.At(start), X: x, Indices: []ast.Expr{p.expr()}}
			for p.got(lexer.Comma) {
				ix.Indices = append(ix.Indices, p.expr())
			}
			p.expect(lexer.RBrack)
			x = ix
		case lexer.Caret:
			p.next()
			x = &ast.DerefExpr{Base: ast.At(start), X: x}
		case lexer.LParen:
			if paren {
				return x, paren
			}
			p.next()
			c := &ast.CallExpr{Base: ast.At(start), Fun: x}
			if p.tok.Kind != lexer.RParen { // leere Klammern: Aufruf ohne Argumente (Etappe 28)
				c.Args = []ast.Expr{p.arg()}
				for p.got(lexer.Comma) {
					c.Args = append(c.Args, p.arg())
				}
			}
			c.Rparen = p.tok.Pos
			p.expect(lexer.RParen)
			x = c
		default:
			return x, paren
		}
		paren = false
	}
}

// arg liest ein Aufrufargument, gegebenenfalls mit Formatangabe x:w:d.
func (p *parser) arg() ast.Expr {
	pos := p.tok.Pos
	x := p.expr()
	if !p.got(lexer.Colon) {
		return x
	}
	f := &ast.FormatArg{Base: ast.At(pos), X: x, Width: p.expr()}
	if p.got(lexer.Colon) {
		f.Prec = p.expr()
	}
	return f
}
