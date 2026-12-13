package ir

import (
	"math"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/check"
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

const (
	lexAnd = lexer.And
	lexOr  = lexer.Or
	lexNot = lexer.Not
)

func isAddrType(t types.Type) bool {
	switch t.(type) {
	case *types.Pointer, *types.ProcType, types.NilType:
		return true
	}
	return false
}

func (l *lowerer) memOf(t types.Type) MemType {
	_, m, _ := l.scalar(t)
	return m
}

// value übersetzt e und passt das Ergebnis an den Zieltyp want an.
func (s *fnState) value(e ast.Expr, want types.Type) Expr {
	if types.IsCharPtr(want) {
		if el, ptr := types.CharPtrElem(s.typeOf(e)); el != nil && !ptr {
			return s.addr(e) // null-basiertes Char-Array als PChar (Etappe 19, PWideChar 25)
		}
	}
	if tv := s.l.info.Types[e]; types.IsQWord(want) && tv.Mode == check.Constant && types.IsInteger(tv.Type) {
		if v, ok := check.U64Value(tv); ok {
			return Int64Const{V: v} // $FFFFFFFF ist neben QWord 4294967295 (Etappe 35)
		}
	}
	if types.Is64BitInt(want) && types.Is(s.typeOf(e), types.Comp) && s.l.info.Types[e].Mode == check.Variable {
		// Comp-Variable → Int64 ohne Umweg über f64 (exakt, Etappe 17)
		return Load{Addr: s.designator(e), Mem: MemI64}
	}
	return s.coerce(s.expr(e), s.typeOf(e), want)
}

// CompBits ist der Speicherwert von Comp zu x: zur nächsten Ganzzahl
// gerundet (bei Gleichstand zur geraden, wie der 8087), außerhalb des
// Bereichs und für NaN $8000000000000000 („indefinite“, TP-ANNAHME).
func CompBits(x float64) int64 {
	if !(x < 0x1p63 && x >= -0x1p63) {
		return math.MinInt64
	}
	return int64(math.RoundToEven(x))
}

// coerce wandelt einen Wert vom Typ from in den Typ to: Ganzzahl nach Real,
// Kürzung auf 8 bzw. 16 Bit, Int64/UInt64 ↔ 32 Bit (PLAN.md, Festlegungen).
func (s *fnState) coerce(x Expr, from, to types.Type) Expr {
	toVT, _, _ := s.l.scalar(to)
	if (types.IsLongWord(from) || isAddrType(from)) && x.VT() == I32 && (types.IsReal(to) || toVT == I64) {
		// LongWord und 32-Bit-Adressen: mit Nullen auf 64 Bit erweitern
		if c, ok := x.(IntConst); ok {
			x = Int64Const{V: int64(uint32(c.V))}
		} else {
			x = Un{Op: ExtU64, X: x}
		}
		from = types.Int64
	}
	wide := x.VT() == I64
	if types.IsReal(to) {
		switch {
		case types.IsReal(from):
			return x
		case wide && types.IsQWord(from): // Etappe 35
			if c, ok := x.(Int64Const); ok {
				return FloatConst{V: float64(uint64(c.V))}
			}
			return Un{Op: ULToF, X: x}
		case wide:
			if c, ok := x.(Int64Const); ok {
				return FloatConst{V: float64(c.V)}
			}
			return Un{Op: LToF, X: x}
		}
		if c, ok := x.(IntConst); ok {
			return FloatConst{V: float64(c.V)}
		}
		return Un{Op: IntToF, X: x}
	}
	if toVT == I64 {
		switch {
		case wide:
			return x
		case types.IsReal(from): // Comp → Int64
			if c, ok := x.(FloatConst); ok {
				return Int64Const{V: CompBits(c.V)}
			}
			return Un{Op: FToL, X: x}
		}
		return widen(x)
	}
	if wide && x.VT() == I64 {
		x = wrap(x)
		if !types.IsOrdinal(to) {
			return x
		}
		return s.l.narrow(x, to)
	}
	if from == to {
		return x
	}
	return s.l.narrow(x, to)
}

// widen erweitert einen i32-Wert mit Vorzeichen auf i64.
func widen(x Expr) Expr {
	if x.VT() == I64 {
		return x
	}
	if c, ok := x.(IntConst); ok {
		return Int64Const{V: int64(c.V)}
	}
	return Un{Op: ExtS64, X: x}
}

// wrap schneidet einen i64-Wert auf die unteren 32 Bit ab.
func wrap(x Expr) Expr {
	if x.VT() != I64 {
		return x
	}
	if c, ok := x.(Int64Const); ok {
		return IntConst{V: int32(c.V)}
	}
	return Un{Op: WrapL, X: x}
}

// i32 liefert einen Ganzzahlwert als i32 (Int64 abgeschnitten), für
// Laufzeitroutinen und Operationen, die 32 Bit erwarten.
func (s *fnState) i32(e ast.Expr) Expr { return wrap(s.expr(e)) }

// narrow kürzt einen Ordinalwert auf die Speicherbreite von t.
func (l *lowerer) narrow(x Expr, t types.Type) Expr {
	if !types.IsOrdinal(t) {
		return x
	}
	switch l.memOf(t) {
	case MemU8:
		if c, ok := x.(IntConst); ok {
			return IntConst{V: int32(uint8(c.V))}
		}
		return Bin{Op: AndI, X: x, Y: IntConst{V: 255}}
	case MemI8:
		if c, ok := x.(IntConst); ok {
			return IntConst{V: int32(int8(c.V))}
		}
		return Un{Op: Ext8, X: x}
	case MemU16:
		if c, ok := x.(IntConst); ok {
			return IntConst{V: int32(uint16(c.V))}
		}
		return Bin{Op: AndI, X: x, Y: IntConst{V: 0xFFFF}}
	case MemI16:
		if c, ok := x.(IntConst); ok {
			return IntConst{V: int32(int16(c.V))}
		}
		return Un{Op: Ext16, X: x}
	}
	return x
}

// constant übersetzt einen skalaren Konstantenwert.
func (l *lowerer) constant(tv check.TypeAndValue) Expr {
	switch tv.Val.Kind {
	case types.VInt:
		if types.Is64BitInt(tv.Type) {
			return Int64Const{V: tv.Val.Int}
		}
		return IntConst{V: int32(tv.Val.Int)}
	case types.VReal:
		return FloatConst{V: tv.Val.Real}
	case types.VNil:
		return l.addrConst(0)
	}
	return nil
}

// expr übersetzt einen skalaren Ausdruck. Aufrufe werden als Anweisungen
// vorgezogen; der Ausdruck selbst bleibt frei von Seiteneffekten.
func (s *fnState) expr(e ast.Expr) Expr {
	x := s.expr0(e)
	if tv := s.l.info.Types[e]; tv.Mode != check.Constant && types.Is(tv.Type, types.LongBool) {
		// LongBool: jeder Wert ungleich 0 ist True; beim Lesen auf 0/1 (Etappe 29)
		return Bin{Op: NeI, X: x, Y: IntConst{V: 0}}
	}
	return x
}

func (s *fnState) expr0(e ast.Expr) Expr {
	tv := s.l.info.Types[e]
	if lit, ok := s.l.info.PCharLits[e]; ok { // String als PChar (Etappe 19)
		return s.l.addrConst(s.l.pchars[lit])
	}
	if lit, ok := s.l.info.PWideLits[e]; ok { // String als PWideChar (Etappe 27)
		return s.l.addrConst(s.l.pwides[lit])
	}
	if tv.Mode == check.Constant {
		if c := s.l.constant(tv); c != nil {
			return c
		}
	}
	if p := s.l.info.ProcRefs[e]; p != nil { // Routine als Wert
		return s.l.funcRef(p)
	}
	switch e := e.(type) {
	case *ast.Ident:
		if call := s.l.info.Calls[e]; call != nil {
			return s.call(e, call, nil)
		}
		if v, ok := s.directVar(e); ok && v.Scalar {
			return Get{Var: v}
		}
		return Load{Addr: s.designator(e), Mem: s.l.memOf(tv.Type)}
	case *ast.SelectorExpr:
		if call := s.l.info.Calls[e.Sel]; call != nil {
			return s.call(e.Sel, call, nil)
		}
		if call := s.l.info.Calls[e]; call != nil { // Funktionsvariable R.F
			return s.call(e, call, nil)
		}
		if v, ok := s.directVar(e); ok && v.Scalar {
			return Get{Var: v}
		}
		return Load{Addr: s.designator(e), Mem: s.l.memOf(tv.Type)}
	case *ast.IndexExpr, *ast.DerefExpr:
		if call := s.l.info.Calls[e]; call != nil { // parameterlose Funktionsvariable
			return s.call(e, call, nil)
		}
		return Load{Addr: s.designator(e), Mem: s.l.memOf(tv.Type)}
	case *ast.InheritedExpr: // inherited Name ohne Klammern (Etappe 22)
		return s.call(e, s.l.info.Calls[e], nil)
	case *ast.CallExpr:
		call := s.l.info.Calls[e]
		if call.Kind == check.CallTypecast {
			return s.typecast(e, tv)
		}
		return s.call(e, call, e.Args)
	case *ast.UnaryExpr:
		return s.unary(e)
	case *ast.BinaryExpr:
		return s.binary(e)
	}
	panic("ir: unerwarteter skalarer Ausdruck")
}

func (s *fnState) typecast(e *ast.CallExpr, tv check.TypeAndValue) Expr {
	from := s.typeOf(e.Args[0])
	if _, _, ok := s.l.scalar(from); !ok || tv.Mode == check.Variable && !(types.IsOrdinal(tv.Type) && types.IsOrdinal(from)) {
		// Variablenumwandlung: an derselben Adresse mit dem Zieltyp lesen
		return Load{Addr: s.refAddr(e.Args[0], false), Mem: s.l.memOf(tv.Type)}
	}
	x := s.expr(e.Args[0])
	toVT, _, _ := s.l.scalar(tv.Type)
	switch {
	case toVT == I64:
		if x.VT() == I64 {
			return x
		}
		if types.IsLongWord(from) || isAddrType(from) {
			if c, ok := x.(IntConst); ok {
				return Int64Const{V: int64(uint32(c.V))}
			}
			return Un{Op: ExtU64, X: x} // Adressen und LongWord sind vorzeichenlos
		}
		return widen(x)
	case types.IsOrdinal(tv.Type):
		return s.l.narrow(wrap(x), tv.Type)
	}
	return wrap(x) // Zeiger ↔ Zeiger, Zeiger ↔ LongInt, Int64 → Zeiger (32-Bit)
}

func (s *fnState) unary(e *ast.UnaryExpr) Expr {
	t := s.typeOf(e.X)
	switch e.Op {
	case lexer.Not:
		x := s.expr(e.X)
		if types.IsBool(t) {
			return Un{Op: EqzI, X: x}
		}
		if x.VT() == I64 {
			return Bin{Op: XorL, X: x, Y: Int64Const{V: -1}}
		}
		return Bin{Op: XorI, X: x, Y: IntConst{V: -1}}
	case lexer.Minus:
		if types.IsLongWord(t) { // -LongWord rechnet in Int64 (Etappe 27)
			return Bin{Op: SubL, X: Int64Const{V: 0}, Y: s.value(e.X, types.Int64)}
		}
		x := s.expr(e.X)
		if types.IsReal(t) {
			return Un{Op: NegF, X: x}
		}
		if x.VT() == I64 {
			return Bin{Op: SubL, X: Int64Const{V: 0}, Y: x}
		}
		return Bin{Op: SubI, X: IntConst{V: 0}, Y: x}
	case lexer.Plus:
		return s.expr(e.X)
	}
	// @@P: Adresse der Prozedurvariable selbst (Etappe 48)
	if in, ok := e.X.(*ast.UnaryExpr); ok && in.Op == lexer.At {
		return s.place(in.X)
	}
	// @x; @Routine und @P (Prozedurvariable) liefern den Tabellenindex
	if p := s.l.info.ProcRefs[e.X]; p != nil {
		return s.l.funcRef(p)
	}
	if _, ok := t.(*types.ProcType); ok {
		return s.procValue(e.X)
	}
	return s.designator(e.X)
}

// procValue liefert den Wert einer Prozedurvariable (Tabellenindex), ohne
// sie aufzurufen, auch wenn der Ausdruck selbst ein Aufruf ohne Klammern ist.
func (s *fnState) procValue(e ast.Expr) Expr {
	switch e := e.(type) {
	case *ast.CallExpr: // Umwandlung, die selbst aufgerufen wird (Etappe 51)
		if call := s.l.info.Calls[e]; call.Cast != nil {
			return s.typecast(e, *call.Cast)
		}
	case *ast.Ident, *ast.SelectorExpr:
		if s.l.info.Fields[selIdent(e)] == nil {
			if v, ok := s.directVar(e); ok && v.Scalar {
				return Get{Var: v}
			}
		}
		return Load{Addr: s.place(e), Mem: s.l.m.AddrMem}
	case *ast.IndexExpr, *ast.DerefExpr:
		return Load{Addr: s.place(e), Mem: s.l.m.AddrMem}
	}
	return s.expr(e)
}

// selIdent liefert den Bezeichner eines Ident bzw. den Selektor eines
// SelectorExpr.
func selIdent(e ast.Expr) *ast.Ident {
	if sel, ok := e.(*ast.SelectorExpr); ok {
		return sel.Sel
	}
	id, _ := e.(*ast.Ident)
	return id
}

var intOps = map[lexer.Kind]Op{
	lexer.Plus: AddI, lexer.Minus: SubI, lexer.Star: MulI, lexer.Div: DivI, lexer.Mod: RemI,
	lexer.And: AndI, lexer.Or: OrI, lexer.Xor: XorI, lexer.Shl: ShlI, lexer.Shr: ShrI,
	lexer.Eq: EqI, lexer.Ne: NeI, lexer.Lt: LtI, lexer.Le: LeI, lexer.Gt: GtI, lexer.Ge: GeI,
}

var realOps = map[lexer.Kind]Op{
	lexer.Plus: AddF, lexer.Minus: SubF, lexer.Star: MulF, lexer.Slash: DivF,
	lexer.Eq: EqF, lexer.Ne: NeF, lexer.Lt: LtF, lexer.Le: LeF, lexer.Gt: GtF, lexer.Ge: GeF,
}

func isSet(t types.Type) bool { _, ok := t.(*types.Set); return ok }

func (s *fnState) binary(e *ast.BinaryExpr) Expr {
	if _, ok := isBoolOp(e, s.l.info); ok {
		return s.boolValue(e)
	}
	if e.Op == lexer.In {
		return s.inSet(e)
	}
	xt, yt := s.typeOf(e.X), s.typeOf(e.Y)
	rt := s.typeOf(e) // PChar auch bei Char-Array + N (Etappe 53)
	if types.IsPChar(xt) || types.IsPChar(yt) || types.IsPChar(rt) {
		// PChar: Arithmetik in Bytes, Vergleich vorzeichenlos (Etappe 19)
		return s.charPtrBinary(e.Op, s.pcharOperand(e.X), s.pcharOperand(e.Y), xt, yt, 1)
	}
	if types.IsPWideChar(xt) || types.IsPWideChar(yt) || types.IsPWideChar(rt) {
		// PWideChar (Etappe 25): Arithmetik in Elementen zu 2 Byte, Vergleich vorzeichenlos
		return s.charPtrBinary(e.Op, s.pcharOperand(e.X), s.pcharOperand(e.Y), xt, yt, 2)
	}
	switch {
	case isSet(xt):
		a, b := s.setAddr(e.X), s.setAddr(e.Y)
		switch e.Op {
		case lexer.Eq:
			return SetCmp{Op: SetEq, A: a, B: b}
		case lexer.Ne:
			return Un{Op: EqzI, X: SetCmp{Op: SetEq, A: a, B: b}}
		case lexer.Le:
			return SetCmp{Op: SetSub, A: a, B: b}
		default: // >=
			return SetCmp{Op: SetSub, A: b, B: a}
		}
	case types.IsString(xt) || types.IsString(yt) || types.IsCharArray(xt) || types.IsCharArray(yt):
		r := s.temp(types.LongInt)
		s.callRtl("_StrCmp", r, s.strAddr(e.X), s.strAddr(e.Y))
		return Bin{Op: intOps[e.Op], X: Get{Var: r}, Y: IntConst{V: 0}}
	case types.IsInteger(xt) && types.IsInteger(yt) && e.Op != lexer.Slash && s.intDomain(e) != nil:
		return s.intBinary(e, s.intDomain(e))
	case types.IsOrdinal(xt) && types.IsOrdinal(yt) && e.Op != lexer.Slash,
		!types.IsNumeric(xt) && !types.IsNumeric(yt): // Zeiger
		x, y := s.expr(e.X), s.expr(e.Y)
		if x.VT() == I64 || y.VT() == I64 {
			// Int64: beide Operanden in 64 Bit (auch die Schiebeweite)
			x, y = widen(x), widen(y)
			if e.Op == lexer.Div || e.Op == lexer.Mod {
				if c, ok := y.(Int64Const); !ok || c.V == 0 {
					y = s.keep(y)
					s.check(Un{Op: EqzL, X: y}, ErrDivByZero)
				}
			}
			return Bin{Op: Long(intOps[e.Op]), X: x, Y: y}
		}
		if e.Op == lexer.Div || e.Op == lexer.Mod {
			if c, ok := y.(IntConst); !ok || c.V == 0 {
				y = s.keep(y)
				s.check(Un{Op: EqzI, X: y}, ErrDivByZero)
			}
		}
		return Bin{Op: intOps[e.Op], X: x, Y: y}
	default:
		x, y := s.value(e.X, types.Real), s.value(e.Y, types.Real)
		if e.Op == lexer.Slash {
			if c, ok := y.(FloatConst); !ok || c.V == 0 {
				y = s.keep(y)
				s.check(Bin{Op: EqF, X: y, Y: FloatConst{V: 0}}, ErrDivByZero)
			}
		}
		return Bin{Op: realOps[e.Op], X: x, Y: y}
	}
}

// unsignedOps sind die Operationen ohne Vorzeichen für LongWord (Etappe 27)
// bzw. UInt64 (Layout64).
var unsignedOps = map[Op]Op{DivI: DivU, RemI: RemU, LtI: LtU, LeI: LeU, GtI: GtU, GeI: GeU}
var unsignedLongOps = map[Op]Op{DivI: DivUL, RemI: RemUL, LtI: LtUL, LeI: LeUL, GtI: GtUL, GeI: GeUL}

// charPtrBinary übersetzt Arithmetik und vorzeichenlose Vergleiche auf
// PChar (elemSize=1) und PWideChar (elemSize=2) in der Adressbreite des Ziels.
func (s *fnState) charPtrBinary(op lexer.Kind, x, y Expr, xt, yt types.Type, elemSize int64) Expr {
	ex, _ := types.CharPtrElem(xt)
	ey, _ := types.CharPtrElem(yt)
	switch op {
	case lexer.Plus, lexer.Minus:
		if op == lexer.Minus && ex != nil && ey != nil {
			diff := s.l.addrSub(x, y)
			if elemSize > 1 {
				return s.l.addrBin(DivI, diff, s.l.addrConst(elemSize))
			}
			return diff
		}
		if ey == nil {
			if elemSize > 1 {
				y = s.l.addrMulConst(y, elemSize)
			}
			return s.l.addrBin(intOps[op], x, y) // P ± N
		}
		if elemSize > 1 {
			x = s.l.addrMulConst(x, elemSize)
		}
		return s.l.addrAdd(x, y) // N + P
	}
	// Zeigervergleich: Gleichheit in Adressbreite, Ordnung vorzeichenlos
	iop := intOps[op]
	if s.l.wide() {
		if u, ok := unsignedLongOps[iop]; ok {
			return Bin{Op: u, X: x, Y: y}
		}
		return Bin{Op: Long(iop), X: x, Y: y}
	}
	if u, ok := unsignedOps[iop]; ok {
		return Bin{Op: u, X: x, Y: y}
	}
	return Bin{Op: iop, X: x, Y: y}
}

// intDomain liefert für Ganzzahloperationen mit LongWord oder UInt64 den Typ
// der Rechnung (check.IntDomain; bei shl/shr der Ergebnistyp), sonst nil: Dann
// gilt der bisherige Weg über die Werttypen.
func (s *fnState) intDomain(e *ast.BinaryExpr) types.Type {
	tx, ty := s.l.info.Types[e.X], s.l.info.Types[e.Y]
	if !types.IsLongWord(tx.Type) && !types.IsLongWord(ty.Type) &&
		!types.IsQWord(tx.Type) && !types.IsQWord(ty.Type) {
		return nil
	}
	if e.Op == lexer.Shl || e.Op == lexer.Shr {
		return s.typeOf(e)
	}
	return check.IntDomain(tx, ty)
}

// intBinary übersetzt eine Ganzzahloperation mit LongWord oder UInt64: in
// 64 Bit (mit oder ohne Vorzeichen) oder in 32 Bit ohne Vorzeichen.
func (s *fnState) intBinary(e *ast.BinaryExpr, dom types.Type) Expr {
	op := intOps[e.Op]
	if dom == types.Int64 && isCompare(op) {
		if qx, qy := types.IsQWord(s.typeOf(e.X)), types.IsQWord(s.typeOf(e.Y)); qx != qy {
			return s.mixedCompare(op, e, qx)
		}
	}
	if types.Is64BitInt(dom) {
		x, y := s.value(e.X, dom), s.value(e.Y, dom)
		if e.Op == lexer.Div || e.Op == lexer.Mod {
			if c, ok := y.(Int64Const); !ok || c.V == 0 {
				y = s.keep(y)
				s.check(Un{Op: EqzL, X: y}, ErrDivByZero)
			}
		}
		if types.IsQWord(dom) {
			if u, ok := unsignedLongOps[op]; ok {
				return Bin{Op: u, X: x, Y: y}
			}
		}
		return Bin{Op: Long(op), X: x, Y: y}
	}
	x, y := s.i32(e.X), s.i32(e.Y)
	if u, ok := unsignedOps[op]; ok {
		op = u
	}
	if e.Op == lexer.Div || e.Op == lexer.Mod {
		if c, ok := y.(IntConst); !ok || c.V == 0 {
			y = s.keep(y)
			s.check(Un{Op: EqzI, X: y}, ErrDivByZero)
		}
	}
	return Bin{Op: op, X: x, Y: y}
}

func isCompare(op Op) bool { return op >= EqI && op <= GeI }

// mixedCompare vergleicht QWord mit einem Typ mit Vorzeichen mathematisch
// richtig (Etappe 35): Ist der QWord-Wert q >= 2^63 (als Int64 negativ), ist
// er größer als jeder andere Wert; sonst gilt der Vergleich als Int64.
func (s *fnState) mixedCompare(op Op, e *ast.BinaryExpr, qLeft bool) Expr {
	x := s.keep(s.value(e.X, types.Int64))
	y := s.keep(s.value(e.Y, types.Int64))
	q := y
	if qLeft {
		q = x
	}
	cmp := Bin{Op: Long(op), X: x, Y: y}
	// Ergebnis für großes q: q links ist größer, q rechts kleiner
	big := op == NeI || (qLeft && (op == GtI || op == GeI)) || (!qLeft && (op == LtI || op == LeI))
	if big {
		return Bin{Op: OrI, X: Bin{Op: LtL, X: q, Y: Int64Const{V: 0}}, Y: cmp}
	}
	return Bin{Op: AndI, X: Bin{Op: GeL, X: q, Y: Int64Const{V: 0}}, Y: cmp}
}

// pcharOperand liefert einen Operanden neben einem PChar: ein null-basiertes
// Char-Array als Adresse, sonst den Wert in Adressbreite.
func (s *fnState) pcharOperand(e ast.Expr) Expr {
	if el, ptr := types.CharPtrElem(s.typeOf(e)); el != nil && !ptr {
		return s.addr(e)
	}
	return s.value(e, s.l.m.Layout.Integer)
}

// bitTest prüft das Element x (0..255) in der Menge an Adresse set.
func (s *fnState) bitTest(set, x Expr) Expr {
	off := s.l.addrOffset(Bin{Op: ShrI, X: x, Y: IntConst{V: 3}})
	b := Load{Addr: s.l.addrAdd(set, off), Mem: MemU8}
	return Bin{Op: AndI, X: Bin{Op: ShrI, X: b, Y: Bin{Op: AndI, X: x, Y: IntConst{V: 7}}}, Y: IntConst{V: 1}}
}

// inSet übersetzt x in Menge.
func (s *fnState) inSet(e *ast.BinaryExpr) Expr {
	x := s.keep(s.expr(e.X))
	wide := x.VT() == I64
	if tv := s.l.info.Types[e.Y]; tv.Mode == check.Constant {
		// konstante Menge: Vergleich mit ihren Bereichen
		var test Expr = IntConst{V: 0}
		for v := int64(0); v < 256; v++ {
			if !tv.Val.SetHas(v) {
				continue
			}
			hi := v
			for hi+1 < 256 && tv.Val.SetHas(hi+1) {
				hi++
			}
			var t Expr
			if wide {
				t = Bin{Op: EqL, X: x, Y: Int64Const{V: v}}
				if hi > v {
					t = Bin{Op: AndI,
						X: Bin{Op: GeUL, X: x, Y: Int64Const{V: v}},
						Y: Bin{Op: LeUL, X: x, Y: Int64Const{V: hi}}}
				}
			} else {
				t = Bin{Op: EqI, X: x, Y: IntConst{V: int32(v)}}
				if hi > v {
					t = Bin{Op: AndI,
						X: Bin{Op: GeI, X: x, Y: IntConst{V: int32(v)}},
						Y: Bin{Op: LeI, X: x, Y: IntConst{V: int32(hi)}}}
				}
			}
			test = Bin{Op: OrI, X: test, Y: t}
			v = hi
		}
		return test
	}
	set := s.keep(s.setAddr(e.Y))
	if wide {
		inRange := Un{Op: EqzL, X: Bin{Op: AndL, X: x, Y: Int64Const{V: ^255}}}
		return Bin{Op: AndI, X: inRange, Y: s.bitTest(set, Bin{Op: AndI, X: Un{Op: WrapL, X: x}, Y: IntConst{V: 255}})}
	}
	inRange := Un{Op: EqzI, X: Bin{Op: AndI, X: x, Y: IntConst{V: ^255}}}
	return Bin{Op: AndI, X: inRange, Y: s.bitTest(set, Bin{Op: AndI, X: x, Y: IntConst{V: 255}})}
}

// ---------------------------------------------------------------------------
// Adressen

// addr liefert die Adresse eines Aggregatwerts: Strings und Mengen über
// strAddr/setAddr (Ausdrücke landen in Hilfsvariablen), sonst designator.
func (s *fnState) addr(e ast.Expr) Expr { return s.addrW(e, false) }

// addrW ist addr; mit write ist die Adresse Ziel eines Schreibzugriffs
// (Schreibschutz für PChar-Literale, Etappe 19).
func (s *fnState) addrW(e ast.Expr, write bool) Expr {
	if write {
		return s.designatorW(e, true)
	}
	switch s.typeOf(e).(type) {
	case *types.String:
		return s.strAddr(e)
	case *types.Set:
		return s.setAddr(e)
	}
	return s.designator(e)
}

// designator liefert die Adresse einer Variable, eines Feldes, Elements oder
// dereferenzierten Zeigers, einer Typumwandlung einer Variable oder eines
// Aggregat-Funktionsergebnisses (in einer Hilfsvariable).
func (s *fnState) designator(e ast.Expr) Expr { return s.designatorW(e, false) }

// target ist designator für das Ziel eines Schreibzugriffs: Eine
// Dereferenzierung prüft dann Adresse < RoEnd statt Adresse = 0, damit
// PChar-Literale schreibgeschützt sind (Etappe 19; nil liegt darin).
func (s *fnState) target(e ast.Expr) Expr { return s.designatorW(e, true) }

// designatorW ist designator, mit write als Ziel eines Schreibzugriffs.
func (s *fnState) designatorW(e ast.Expr, write bool) Expr {
	switch e := e.(type) {
	case *ast.Ident, *ast.IndexExpr, *ast.DerefExpr, *ast.InheritedExpr:
		if call := s.l.info.Calls[e]; call != nil {
			return s.aggregateCall(call, nil)
		}
	case *ast.SelectorExpr:
		if _, isField := s.l.info.Fields[e.Sel]; !isField {
			if call := s.l.info.Calls[e.Sel]; call != nil {
				return s.aggregateCall(call, nil)
			}
		}
		if call := s.l.info.Calls[e]; call != nil {
			return s.aggregateCall(call, nil)
		}
	}
	return s.placeW(e, write)
}

// place ist designator ohne Aufrufe ohne Klammern: die Adresse der
// Variable selbst (auch einer Prozedurvariable).
func (s *fnState) place(e ast.Expr) Expr { return s.placeW(e, false) }

// checkPtr prüft einen Zeiger vor dem Zugriff: lesend auf nil, schreibend
// auf Adresse < RoEnd (nil und PChar-Literale), jeweils Runtime error 216.
func (s *fnState) checkPtr(p Expr, write bool) {
	if write {
		s.check(s.readOnly(p), ErrNilPointer)
		return
	}
	s.check(s.l.addrEqz(p), ErrNilPointer)
}

// readOnly ist ungleich 0, wenn die Adresse p nicht beschrieben werden darf:
// die freie Seite ab 0 und die PChar-Literale und VMTs am Anfang des
// Datensegments. Unter wasip1 liegt alles andere darüber (p < RoEnd,
// vorzeichenlos); unter win32 liegen Stack und Heap auch unterhalb des
// Datensegments, dann gilt p < 64 KB oder DataBase <= p < RoEnd (Etappe 23,
// jeweils vorzeichenlos, damit Adressen >= $80000000 beschreibbar bleiben).
// p muss ein Hilfswert oder eine Konstante sein.
func (s *fnState) readOnly(p Expr) Expr {
	roEnd := s.l.addrConst(s.l.roEnd)
	if s.l.m.DataBase == DefaultDataBase {
		return s.l.addrLtU(p, roEnd)
	}
	return Bin{Op: OrI,
		X: s.l.addrLtU(p, s.l.addrConst(DefaultDataBase)),
		Y: Bin{Op: AndI,
			X: s.l.addrGeU(p, s.l.addrConst(s.l.m.DataBase)),
			Y: s.l.addrLtU(p, roEnd)}}
}

// placeW ist place, mit write als Ziel eines Schreibzugriffs.
func (s *fnState) placeW(e ast.Expr, write bool) Expr {
	switch e := e.(type) {
	case *ast.Ident:
		if f, ok := s.l.info.Fields[e]; ok { // Feld über with oder Self (Etappe 22)
			return s.l.addrAddConst(s.recvAddr(s.l.info.WithRecs[e]), f.Offset)
		}
		v, pos, _ := s.varSym(e)
		return s.l.addrOf(s.addressed(s.variable(v, pos)))
	case *ast.SelectorExpr:
		if f, ok := s.l.info.Fields[e.Sel]; ok {
			return s.l.addrAddConst(s.addrW(e.X, write), f.Offset)
		}
		v, pos, _ := s.varSym(e)
		return s.l.addrOf(s.addressed(s.variable(v, pos)))
	case *ast.IndexExpr:
		t := s.typeOf(e.X)
		if types.IsCharPtr(t) {
			// P[I]: Lesen prüft P auf nil, Schreiben P + I < RoEnd (Etappe 19);
			// PWideChar: Versatz 2 * I (Etappe 25)
			p := s.keep(s.expr(e.X))
			if !write {
				s.checkPtr(p, false)
			}
			i := s.value(e.Indices[0], s.l.m.Layout.Integer)
			if types.IsPWideChar(t) {
				i = s.l.addrMulConst(i, 2)
			}
			a := s.keep(s.l.addrAdd(p, i))
			if write {
				s.checkPtr(a, true)
			}
			return a
		}
		base := s.addrW(e.X, write)
		for _, ie := range e.Indices {
			if st, ok := t.(*types.String); ok {
				base = s.l.addrAdd(base, s.strIndex(ie, e.X, st))
				t = types.Char
				continue
			}
			if oa, ok := t.(*types.OpenArray); ok {
				if tv := s.l.info.Types[ie]; tv.Mode == check.Constant && !s.rangeChecks() {
					base = s.l.addrAddConst(base, tv.Val.Int*oa.Elem.Size())
				} else {
					base = s.l.addrAdd(base, s.l.addrMulConst(s.openIndex(ie, e.X), oa.Elem.Size()))
				}
				t = oa.Elem
				continue
			}
			arr := t.(*types.Array)
			size := arr.Elem.Size()
			if tv := s.l.info.Types[ie]; tv.Mode == check.Constant {
				base = s.l.addrAddConst(base, (tv.Val.Int-arr.Lo)*size)
			} else {
				i := s.l.addrSub(s.checkedIndex(ie, arr.Lo, arr.Hi), s.l.addrConst(arr.Lo))
				base = s.l.addrAdd(base, s.l.addrMulConst(i, size))
			}
			t = arr.Elem
		}
		return base
	case *ast.DerefExpr:
		p := s.keep(s.expr(e.X))
		if !s.untypedDeref(e) {
			s.checkPtr(p, write)
		}
		return p
	case *ast.CallExpr:
		call := s.l.info.Calls[e]
		switch call.Kind {
		case check.CallProc, check.CallIndirect:
			return s.aggregateCall(call, e.Args)
		case check.CallTypecast:
			return s.refAddr(e.Args[0], write)
		}
	}
	panic("ir: Ausdruck hat keine Adresse")
}

// untypedDeref meldet P^ mit P: Pointer (Etappe 50). Der Ausdruck hat keinen
// Typ und die Größe 0, greift also selbst auf nichts zu: designator prüft den
// Zeiger nicht. FillChar, Move, BlockRead und BlockWrite prüfen ihn bei einer
// Länge über 0 (checkRange), Umwandlungen und Parameter über refAddr.
func (s *fnState) untypedDeref(e ast.Expr) bool {
	d, ok := e.(*ast.DerefExpr)
	if !ok {
		return false
	}
	t := s.typeOf(d.X)
	p, ok := t.(*types.Pointer)
	return ok && p.Elem == nil || t == types.Nil
}

// refAddr ist designatorW, prüft aber auch bei P^ mit P: Pointer den Zeiger.
func (s *fnState) refAddr(e ast.Expr, write bool) Expr {
	a := s.designatorW(e, write)
	if s.untypedDeref(e) {
		a = s.keep(a)
		s.checkPtr(a, write)
	}
	return a
}

// addressed markiert eine skalare Variable als adressiert (sie muss dann im
// Speicher liegen).
func (s *fnState) addressed(v *Var) *Var {
	if v.Scalar && v.Storage != Global && v.Storage != Indirect {
		v.Addressed = true
	}
	return v
}

// strAddr liefert die Adresse eines String-Werts; Zeichen und Ausdrücke
// landen in Hilfsvariablen.
func (s *fnState) strAddr(e ast.Expr) Expr {
	tv := s.l.info.Types[e]
	if tv.Mode == check.Constant {
		if tv.Val.Kind == types.VString {
			return s.l.addrConst(s.l.stringAddr(tv.Val.Str))
		}
		if types.Is(tv.Type, types.WideChar) {
			return s.l.addrConst(s.l.stringAddr(check.WideString(tv.Val.Int)))
		}
		return s.l.addrConst(s.l.stringAddr(string([]byte{byte(tv.Val.Int)})))
	}
	if types.Is(tv.Type, types.WideChar) { // als UTF-8
		return s.rtlString("_WideCharToStr", s.expr(e))
	}
	if types.Is(tv.Type, types.Char) {
		t := s.temp(types.StringType)
		s.emit(Store{Addr: s.l.addrOf(t), Mem: MemU8, Val: IntConst{V: 1}})
		s.emit(Store{Addr: s.l.addrOf(t), Off: 1, Mem: MemU8, Val: s.expr(e)})
		return s.l.addrOf(t)
	}
	if types.IsCharArray(tv.Type) { // alle Elemente, auch #0 (Etappe 54)
		a := tv.Type.(*types.Array)
		n := IntConst{V: int32(a.Len())}
		if types.Is(a.Elem, types.WideChar) {
			return s.rtlString("_WideBufToStr", s.addr(e), n)
		}
		src := s.keep(s.addr(e))
		t := s.temp(types.StringType)
		s.emit(Store{Addr: s.l.addrOf(t), Mem: MemU8, Val: n})
		s.emit(Copy{Dst: s.l.addrAddConst(s.l.addrOf(t), 1), Src: src, N: s.l.addrConst(a.Len())})
		return s.l.addrOf(t)
	}
	switch e := e.(type) {
	case *ast.BinaryExpr: // Verkettung
		t := s.temp(types.StringType)
		s.callRtl("_StrConcat", nil, s.l.addrOf(t), s.strAddr(e.X), s.strAddr(e.Y))
		return s.l.addrOf(t)
	case *ast.CallExpr:
		if call := s.l.info.Calls[e]; call.Kind == check.CallBuiltin {
			switch call.Builtin.ID {
			case check.BCopy:
				t := s.temp(types.StringType)
				s.callRtl("_StrCopy", nil, s.l.addrOf(t), s.strAddr(e.Args[0]), s.i32(e.Args[1]), s.i32(e.Args[2]))
				return s.l.addrOf(t)
			case check.BConcat:
				acc := s.strAddr(e.Args[0])
				for _, a := range e.Args[1:] {
					t := s.temp(types.StringType)
					s.callRtl("_StrConcat", nil, s.l.addrOf(t), acc, s.strAddr(a))
					acc = s.l.addrOf(t)
				}
				return acc
			}
			return s.builtin(e, call.Builtin, e.Args) // ParamStr usw.
		}
	}
	return s.designator(e)
}

// setAddr liefert die Adresse eines Mengenwerts.
func (s *fnState) setAddr(e ast.Expr) Expr {
	tv := s.l.info.Types[e]
	if tv.Mode == check.Constant {
		return s.l.addrConst(s.l.setConstAddr(tv.Val.Set))
	}
	switch e := e.(type) {
	case *ast.SetLit:
		t := s.temp(tv.Type)
		dst := s.l.addrOf(t)
		s.emit(Fill{Dst: dst, Val: IntConst{V: 0}, N: s.l.addrConst(32)})
		for _, el := range e.Elems {
			lo := s.i32(el.Lo)
			if el.Hi != nil {
				s.callRtl("_SetRange", nil, dst, lo, s.i32(el.Hi))
				continue
			}
			x := s.keep(Bin{Op: AndI, X: lo, Y: IntConst{V: 255}})
			off := s.l.addrOffset(Bin{Op: ShrI, X: x, Y: IntConst{V: 3}})
			byteAddr := s.keep(s.l.addrAdd(dst, off))
			bit := Bin{Op: ShlI, X: IntConst{V: 1}, Y: Bin{Op: AndI, X: x, Y: IntConst{V: 7}}}
			s.emit(Store{Addr: byteAddr, Mem: MemU8, Val: Bin{Op: OrI, X: Load{Addr: byteAddr, Mem: MemU8}, Y: bit}})
		}
		return dst
	case *ast.BinaryExpr:
		t := s.temp(tv.Type)
		op := map[lexer.Kind]SetOpKind{lexer.Plus: SetUnion, lexer.Star: SetInter, lexer.Minus: SetDiff}[e.Op]
		s.emit(SetOp{Op: op, Dst: s.l.addrOf(t), A: s.setAddr(e.X), B: s.setAddr(e.Y)})
		return s.l.addrOf(t)
	}
	return s.designator(e)
}

// aggregateCall ruft eine Funktion mit Aggregat-Ergebnis auf; das Ergebnis
// landet in einer Hilfsvariable, deren Adresse zurückkommt.
func (s *fnState) aggregateCall(call *check.Call, args []ast.Expr) Expr {
	tmp := s.temp(call.Result())
	s.emitCallOf(call, args, tmp)
	return s.l.addrOf(tmp)
}

// ---------------------------------------------------------------------------
// Aufrufe

// call übersetzt einen Aufruf in Wertposition.
func (s *fnState) call(at ast.Node, call *check.Call, args []ast.Expr) Expr {
	if call.Kind == check.CallBuiltin {
		return s.builtin(at, call.Builtin, args)
	}
	tmp := s.temp(call.Result())
	s.emitCallOf(call, args, tmp)
	return Get{Var: tmp}
}

// emitCallOf ruft eine eigene Routine direkt oder über eine
// Prozedurvariable auf.
func (s *fnState) emitCallOf(call *check.Call, args []ast.Expr, dst *Var) {
	if call.Method != nil { // Methode (Etappe 22)
		s.emitMethod(call, args, dst)
		return
	}
	if call.Kind == check.CallIndirect {
		s.emitIndirect(call, args, dst)
		return
	}
	s.emitCall(call.Proc, args, dst)
}

// emitIndirect erzeugt einen Aufruf über eine Prozedurvariable. Der
// Tabellenindex kommt in einen Hilfswert, damit ein Fortsetzen nach dem
// Anhalten dieselbe Routine trifft (docs/etappen.md, Etappe 16); nil ist
// Runtime error 216.
func (s *fnState) emitIndirect(call *check.Call, args []ast.Expr, dst *Var) {
	idx := s.tempAddr()
	s.emit(Set{Var: idx, Val: s.procValue(call.Fun)})
	s.check(s.l.addrEqz(Get{Var: idx}), ErrNilPointer)
	var in []Expr
	if r := call.Sig.Result; r != nil {
		if _, _, ok := s.l.scalar(r); !ok {
			if dst == nil {
				dst = s.temp(r)
			}
			in = append(in, s.l.addrOf(dst))
			dst = nil
		}
	}
	for i, prm := range call.Sig.Params {
		if prm.HasHigh() {
			in = append(in, s.openParam(args[i], prm)...)
			continue
		}
		a := s.arg(args[i], prm.Mode, prm.Type)
		if s.l.opts.Windows && call.Sig.Conv != types.ConvDefault {
			a = toBoundary(a, s.l.boundaryVT(prm.Type, prm.Mode))
		}
		in = append(in, a)
	}
	s.emit(CallIndirect{Sig: s.l.funcSig(call.Sig), Index: Get{Var: idx}, Args: in, Dst: dst, Pos: s.at})
	if call.Sig.Conv != types.ConvDefault {
		s.normalizeBool(call.Sig, dst) // möglicherweise fremder Code (Etappe 29)
	}
}

// emitCall erzeugt den Aufruf; dst nimmt das Ergebnis auf (bei Aggregaten
// über die versteckte Ergebnisadresse) oder ist nil.
func (s *fnState) emitCall(p *types.Proc, args []ast.Expr, dst *Var) {
	if h := s.l.externs[p]; h != nil {
		s.emitHostCall(p, h, args, dst)
		return
	}
	f := s.l.funcs[p]
	var in []Expr
	if f.Parent != nil {
		in = append(in, s.l.frameBase(f.Parent))
	}
	if f.Result != nil && !f.Result.Scalar {
		if dst == nil {
			dst = s.temp(p.Sig.Result)
		}
		in = append(in, s.l.addrOf(dst))
		dst = nil
	}
	for i, prm := range p.Sig.Params {
		if prm.HasHigh() {
			in = append(in, s.openParam(args[i], prm)...)
			continue
		}
		a := s.arg(args[i], prm.Mode, prm.Type)
		if s.l.opts.Windows && p.Sig.Conv != types.ConvDefault {
			a = toBoundary(a, s.l.boundaryVT(prm.Type, prm.Mode))
		}
		in = append(in, a)
	}
	s.emit(Call{Fn: f, Args: in, Dst: dst, Pos: s.at})
}

// arg übersetzt ein Argument für einen Parameter der Art mode und des Typs t.
func (s *fnState) arg(a ast.Expr, mode types.ParamMode, t types.Type) Expr {
	if mode == types.ByVar || t == nil {
		if s.untypedDeref(a) {
			return s.refAddr(a, false)
		}
		return s.place(a)
	}
	if _, _, ok := s.l.scalar(t); ok {
		return s.checkedValue(a, t)
	}
	switch t.(type) { // nach dem Parametertyp: auch ein Char wird zum String
	case *types.String:
		return s.strAddr(a)
	case *types.Set:
		return s.setAddr(a)
	}
	return s.addr(a)
}

// callRtl ruft eine Routine der System-Unit mit fertigen Argumenten auf.
func (s *fnState) callRtl(name string, dst *Var, args ...Expr) {
	s.emit(Call{Fn: s.l.rtl(name), Args: args, Dst: dst, Pos: s.at})
}

func (s *fnState) callStmt(e ast.Expr) {
	var at *ast.Ident
	var args []ast.Expr
	key := e
	switch c := e.(type) {
	case *ast.Ident:
		at = c
	case *ast.SelectorExpr:
		at, key = c.Sel, c.Sel
	case *ast.CallExpr:
		args = c.Args
		at, _ = c.Fun.(*ast.Ident)
		if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
			at = sel.Sel
		}
	}
	call := s.l.info.Calls[key]
	if call == nil && key != e { // Prozedurvariable R.P als Anweisung
		call = s.l.info.Calls[e]
	}
	if call.Kind == check.CallBuiltin {
		s.builtin(at, call.Builtin, args)
		return
	}
	s.emitCallOf(call, args, nil)
}
