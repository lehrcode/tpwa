package check

import (
	"strings"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// builtin prüft den Aufruf einer Standardprozedur oder -funktion. args ist nil
// bei einem Aufruf ohne Klammern; rparen ist dann leer.
func (c *checker) builtin(id *ast.Ident, b *types.Builtin, args []ast.Expr, rparen source.Pos) TypeAndValue {
	noParens := args == nil && rparen == noPos
	count := func(lo, hi int) {
		if noParens && lo > 0 {
			c.fail(id.Pos(), source.ErrLParenExpected, "")
		}
		if len(args) == 0 && lo > 0 && varFirst[b.ID] {
			code := source.ErrVarIdentExpected
			if b.ID == BNew && !c.isStmtCall(rparen) {
				code = source.ErrTypeIdentExpected // Q := New()
			}
			c.fail(rparen, code, "")
		}
		c.argCount(args, rparen, lo, hi)
	}
	const comma, paren = source.ErrCommaExpected, source.ErrRParenExpected // hinter einer Variable
	val := func(t types.Type) TypeAndValue { return TypeAndValue{Mode: Value, Type: t} }
	none := TypeAndValue{Mode: NoValue}

	switch b.ID {
	// ---------------------------------------------------------------- E/A
	case BWrite, BWriteLn:
		c.write(args, b.ID == BWriteLn)
		return none
	case BRead, BReadLn:
		c.read(args, b.ID == BReadLn)
		return none

	// ---------------------------------------------------------------- Ordinal
	case BInc, BDec:
		count(1, 2)
		x := c.varArg(args[0], paren)
		if !types.IsOrdinal(x.Type) && !types.IsCharPtr(x.Type) {
			c.fail(args[0].Pos(), source.ErrOrdinalVarExpected, "")
		}
		if len(args) == 2 {
			c.intExpr(args[1])
		}
		return none

	// ---------------------------------------------------------------- Heap
	case BNew, BDispose:
		count(1, 2)
		return c.newDispose(b.ID, args, rparen)
	case BGetMem, BFreeMem:
		count(2, 2)
		if b.ID == BFreeMem {
			c.pointerExpr(args[0])
		}
		c.pointerVar(args[0], comma)
		c.intExpr(args[1])
		return none
	case BMark, BRelease:
		count(1, 1)
		c.pointerVar(args[0], paren)
		return none

	// ---------------------------------------------------------------- Ablauf
	case BHalt:
		// Halt(Code: LongInt) wie Delphi (TP: Word; DOS gab ohnehin nur
		// das untere Byte weiter), passend zu ExitProcess und proc_exit
		count(0, 1)
		if len(args) == 1 {
			c.assignable(types.LongInt, c.intExpr(args[0]), args[0])
		}
		return none
	case BExit:
		// Exit(Wert) in Funktionen wie Result := Wert (Delphi 2009, Etappe 29)
		p := c.proc
		if p != nil && p.IsFunc && (p.Method == nil || p.Method.Kind != types.MConstructor) {
			count(0, 1)
			if len(args) == 1 {
				c.assignable(p.Sig.Result, c.expr(args[0]), args[0])
			}
		} else {
			count(0, 0)
		}
		return none
	case BInclude, BExclude:
		// Include(S, X), Exclude(S, X) (TP 7, Etappe 29)
		count(2, 2)
		s := c.varArg(args[0], comma)
		set, ok := s.Type.(*types.Set)
		if !ok {
			c.fail(args[0].Pos(), source.ErrOperandTypes, "set expected")
		}
		x := c.expr(args[1])
		if !types.IsOrdinal(x.Type) {
			c.fail(args[1].Pos(), source.ErrOperandTypes, "")
		}
		if set.Elem != nil {
			c.assignable(set.Elem, x, args[1])
		}
		return none
	case BAssigned:
		// Assigned(P) für Zeiger und Prozedurvariablen (TP 7, Etappe 29)
		count(1, 1)
		x := c.exprOrType(args[0])
		_, isPtr := x.Type.(*types.Pointer)
		_, isProc := x.Type.(*types.ProcType)
		if x.Mode != Variable && x.Mode != Value {
			c.fail(args[0].Pos(), c.refCode(args[0], x), "")
		}
		if !isPtr && !isProc {
			c.fail(args[0].Pos(), source.ErrProcVarExpected, "")
		}
		return val(types.Boolean)
	case BBreak, BContinue:
		if c.loops == 0 {
			c.fail(id.Pos(), source.ErrNoEnclosingLoop, "")
		}
		count(0, 0)
		return none
	case BRandomize:
		count(0, 0)
		return none

	// ---------------------------------------------------------------- Dateien
	case BAssign, BRename:
		count(2, 2)
		c.fileVar(args[0])
		c.stringExpr(args[1])
		return none
	case BReset, BRewrite:
		count(1, 2)
		f := c.fileVar(args[0])
		if len(args) == 2 {
			if f.Text || f.Elem != nil {
				c.fail(args[1].Pos(), source.ErrRParenExpected, "")
			}
			c.intExpr(args[1])
		}
		return none
	case BAppend, BFlush:
		count(1, 1)
		c.textVar(args[0])
		return none
	case BSetTextBuf:
		count(2, 3)
		c.textVar(args[0])
		x := c.varArg(args[1], paren)
		if len(args) == 3 {
			c.intExpr(args[2])
		} else if x.Type == untyped {
			// TP-ANNAHME: Ohne Typ ist die Größe unbekannt; Size ist dann Pflicht.
			c.fail(rparen, source.ErrCommaExpected, "")
		}
		return none
	case BClose, BErase:
		count(1, 1)
		c.fileVar(args[0])
		return none
	case BTruncate:
		count(1, 1)
		c.binaryFileVar(args[0])
		return none
	case BSeek:
		count(2, 2)
		c.binaryFileVar(args[0])
		c.intExpr(args[1])
		return none
	case BBlockRead, BBlockWrite:
		count(3, 4)
		if f := c.fileVar(args[0]); f.Text || f.Elem != nil {
			c.fail(args[0].Pos(), source.ErrInvalidFileType, "")
		}
		if b.ID == BBlockRead {
			c.varArg(args[1], comma)
		} else {
			c.readArg(args[1], comma)
		}
		c.intExpr(args[2])
		if len(args) == 4 {
			c.intVar(args[3], paren)
		}
		return none
	case BChDir, BMkDir, BRmDir:
		count(1, 1)
		c.stringExpr(args[0])
		return none
	case BGetDir:
		count(2, 2)
		c.intExpr(args[0])
		c.stringVar(args[1], paren)
		return none

	// ---------------------------------------------------------------- Strings
	case BDelete:
		count(3, 3)
		c.stringVar(args[0], comma)
		c.intExpr(args[1])
		c.intExpr(args[2])
		return none
	case BInsert:
		count(3, 3)
		c.stringExpr(args[0])
		c.stringVar(args[1], comma)
		c.intExpr(args[2])
		return none
	case BStr:
		count(2, 2)
		c.formatted(args[0], comma, func(x TypeAndValue, e ast.Expr) {
			if !types.IsNumeric(x.Type) {
				c.fail(e.Pos(), source.ErrNumExprExpected, "")
			}
		})
		c.stringVar(args[1], paren)
		return none
	case BVal:
		count(3, 3)
		c.stringExpr(args[0])
		if x := c.varArg(args[1], comma); !types.IsNumeric(x.Type) {
			c.fail(args[1].Pos(), source.ErrNumVarExpected, "")
		}
		c.intVar(args[2], paren)
		return none

	// ---------------------------------------------------------------- Speicher
	case BFillChar:
		count(3, 3)
		c.varArg(args[0], comma)
		c.intExpr(args[1])
		if x := c.expr(args[2]); !types.IsOrdinal(x.Type) {
			c.fail(args[2].Pos(), source.ErrOrdinalExprExpected, "")
		}
		return none
	case BMove:
		count(3, 3)
		c.readArg(args[0], comma)
		c.varArg(args[1], comma)
		c.intExpr(args[2])
		return none

	// ---------------------------------------------------------------- Arithmetik
	case BAbs, BSqr:
		count(1, 1)
		x := c.numExpr(args[0])
		if types.IsInteger(x.Type) {
			res := val(intResult(x.Type, x.Type))
			if types.IsLongWord(x.Type) {
				res = val(types.LongWord) // Etappe 27
			}
			if types.IsQWord(x.Type) {
				res = val(types.QWord) // Abs ohne Wirkung (Etappe 35)
			}
			if b.ID == BAbs && x.Mode == Constant && types.IsQWord(x.Type) {
				res.Mode, res.Val = Constant, x.Val
			} else if b.ID == BAbs && x.Mode == Constant {
				v := x.Val.Int
				if v < 0 {
					res.Mode, res.Val = Constant, c.foldInt(args[0], res.Type, lexer.Minus, 0, v)
				} else {
					res.Mode, res.Val = Constant, x.Val
				}
			}
			return res
		}
		if b.ID == BAbs && x.Mode == Constant {
			v := x.Val.Real
			if v < 0 {
				v = -v
			}
			return TypeAndValue{Mode: Constant, Type: types.Real, Val: types.RealVal(v)}
		}
		return val(types.Real)
	case BArcTan, BCos, BSin, BExp, BLn, BSqrt, BFrac, BInt:
		count(1, 1)
		c.numExpr(args[0])
		return val(types.Real)
	case BTrunc, BRound:
		count(1, 1)
		x := c.numExpr(args[0])
		if x.Mode == Constant {
			v := x.Val.AsReal()
			if b.ID == BRound {
				// Round rundet wie TP kaufmännisch (0.5 von null weg).
				if v < 0 {
					v -= 0.5
				} else {
					v += 0.5
				}
			}
			if c.layout.Integer == types.Int64 {
				if v < -(1<<63) || v >= 1<<63 {
					c.fail(args[0].Pos(), source.ErrConstOutOfRange, "")
				}
				return TypeAndValue{Mode: Constant, Type: types.Int64, Val: types.IntVal(int64(v))}
			}
			return TypeAndValue{Mode: Constant, Type: types.LongInt, Val: c.checkInt(args[0], int64(v))}
		}
		return val(c.layout.Integer) // Integer des Ziels (Etappe 35)
	case BRandom:
		count(0, 1)
		if len(args) == 1 {
			x := c.intExpr(args[0])
			if types.Is64BitInt(x.Type) {
				// Random(Range: Int64): Int64 wie Delphi
				c.assignable(types.Int64, x, args[0])
				return val(types.Int64)
			}
			return val(c.layout.Integer)
		}
		return val(types.Real)
	case BPi:
		count(0, 0)
		return val(types.Real)

	// ---------------------------------------------------------------- Ordinal (Funktionen)
	case BChr:
		count(1, 1)
		x := c.intExpr(args[0])
		if x.Mode == Constant {
			if x.Val.Int < 0 || x.Val.Int > 255 {
				c.fail(args[0].Pos(), source.ErrConstOutOfRange, "")
			}
			return TypeAndValue{Mode: Constant, Type: types.Char, Val: x.Val}
		}
		return val(types.Char)
	case BOrd:
		count(1, 1)
		x := c.ordExpr(args[0])
		t := types.Type(types.LongInt)
		if types.IsInt64(x.Type) {
			t = types.Int64
		}
		if types.IsLongWord(x.Type) {
			t = types.LongWord // Etappe 27
		}
		if types.IsQWord(x.Type) {
			t = types.QWord // Etappe 35
		}
		if x.Mode == Constant {
			return TypeAndValue{Mode: Constant, Type: t, Val: x.Val}
		}
		return val(t)
	case BOdd:
		count(1, 1)
		x := c.intExpr(args[0])
		if x.Mode == Constant {
			return TypeAndValue{Mode: Constant, Type: types.Boolean, Val: types.BoolVal(x.Val.Int%2 != 0)}
		}
		return val(types.Boolean)
	case BSucc, BPred:
		count(1, 1)
		x := c.ordExpr(args[0])
		if x.Mode == Constant {
			v := x.Val.Int + 1
			if b.ID == BPred {
				v = x.Val.Int - 1
			}
			if types.IsQWord(x.Type) { // Bitmuster: High(QWord) = -1 (Etappe 35)
				if (b.ID == BSucc && x.Val.Int == -1) || (b.ID == BPred && x.Val.Int == 0) {
					c.fail(args[0].Pos(), source.ErrConstOutOfRange, "")
				}
			} else if !types.InRange(x.Type, v) {
				c.fail(args[0].Pos(), source.ErrConstOutOfRange, "")
			}
			return TypeAndValue{Mode: Constant, Type: x.Type, Val: types.IntVal(v)}
		}
		return val(x.Type)
	case BHi, BLo:
		count(1, 1)
		x := c.intExpr(args[0])
		if x.Mode == Constant {
			v := x.Val.Int & 255
			if b.ID == BHi {
				v = (x.Val.Int >> 8) & 255
			}
			return TypeAndValue{Mode: Constant, Type: types.Byte, Val: types.IntVal(v)}
		}
		return val(types.Byte)
	case BSwap:
		count(1, 1)
		x := c.intExpr(args[0])
		t := intResult(x.Type, x.Type)
		if x.Mode == Constant {
			// TP-ANNAHME: Swap tauscht die beiden unteren Bytes, wie bei 16 Bit.
			v := x.Val.Int
			v = v&^0xFFFF | (v&0xFF)<<8 | (v>>8)&0xFF
			return TypeAndValue{Mode: Constant, Type: t, Val: types.IntVal(int64(int32(v)))}
		}
		return val(t)
	case BHigh, BLow:
		count(1, 1)
		return c.lowHigh(args[0], b.ID == BHigh)
	case BSizeOf:
		count(1, 1)
		c.noOpenStringArg(args[0])
		x := c.exprOrType(args[0])
		if x.Mode == NoValue {
			c.fail(args[0].Pos(), c.refCode(args[0], x), "")
		}
		if o, ok := x.Type.(*types.Object); ok && o.HasVMT() && x.Mode != TypeExpr {
			return val(c.layout.Cardinal) // tatsächliche Größe aus der VMT (Etappe 22)
		}
		if _, open := x.Type.(*types.OpenArray); open {
			return val(c.layout.Cardinal) // Größe des übergebenen Arrays (Etappe 46)
		}
		return TypeAndValue{Mode: Constant, Type: c.layout.Cardinal, Val: types.IntVal(x.Type.Size())}
	case BTypeOf:
		count(1, 1)
		x := c.exprOrType(args[0])
		if x.Mode != TypeExpr && x.Mode != Variable {
			c.fail(args[0].Pos(), c.refCode(args[0], x), "")
		}
		if o, ok := x.Type.(*types.Object); !ok || !o.HasVMT() {
			c.fail(args[0].Pos(), source.ErrObjectTypeExpected, "")
		}
		return val(c.layout.PointerType)
	case BFail:
		count(0, 0)
		if c.proc == nil || c.proc.Method == nil || c.proc.Method.Kind != types.MConstructor {
			c.fail(id.Pos(), source.ErrFailOutside, "")
		}
		return none
	case BUpCase:
		count(1, 1)
		x := c.expr(args[0])
		if !types.Is(x.Type, types.Char) {
			c.fail(args[0].Pos(), source.ErrCharExprExpected, "")
		}
		if x.Mode == Constant {
			v := x.Val.Int
			if v >= 'a' && v <= 'z' {
				v -= 32
			}
			return TypeAndValue{Mode: Constant, Type: types.Char, Val: types.IntVal(v)}
		}
		return val(types.Char)

	// ---------------------------------------------------------------- Strings (Funktionen)
	case BLength:
		count(1, 1)
		x := c.stringExpr(args[0])
		if x.Mode == Constant {
			return TypeAndValue{Mode: Constant, Type: c.layout.Integer, Val: types.IntVal(int64(len(strValue(x))))}
		}
		return val(c.layout.Integer) // Integer des Ziels (Etappe 35)
	case BCopy:
		count(3, 3)
		c.stringExpr(args[0])
		c.intExpr(args[1])
		c.intExpr(args[2])
		return val(types.StringType)
	case BConcat:
		if noParens || len(args) < 1 {
			count(1, 1)
		}
		var sb strings.Builder
		allConst := true
		for _, a := range args {
			x := c.stringExpr(a)
			if x.Mode == Constant {
				sb.WriteString(strValue(x))
			} else {
				allConst = false
			}
		}
		if allConst {
			return TypeAndValue{Mode: Constant, Type: types.StringType, Val: types.StrVal(sb.String())}
		}
		return val(types.StringType)
	case BPos:
		count(2, 2)
		c.stringExpr(args[0])
		c.stringExpr(args[1])
		return val(c.layout.Integer)
	case BParamStr:
		count(1, 1)
		c.intExpr(args[0])
		return val(types.StringType)

	// ---------------------------------------------------------------- Dateien (Funktionen)
	case BEof:
		count(0, 1)
		if len(args) == 1 {
			c.fileVar(args[0])
		}
		return val(types.Boolean)
	case BEoln, BSeekEof, BSeekEoln:
		count(0, 1)
		if len(args) == 1 {
			c.textVar(args[0])
		}
		return val(types.Boolean)
	case BFilePos, BFileSize:
		count(1, 1)
		c.binaryFileVar(args[0])
		return val(types.LongInt)
	case BIOResult, BParamCount:
		count(0, 0)
		return val(c.layout.Integer)
	case BMemAvail, BMaxAvail:
		count(0, 0)
		return val(c.layout.Cardinal)

	// ---------------------------------------------------------------- Intrinsics
	case BMemGrow:
		count(1, 1)
		c.intExpr(args[0])
		return val(c.layout.Integer)
	case BMemSize, BHeapBase:
		count(0, 0)
		return val(c.layout.Cardinal)
	case BGetPos:
		count(0, 0)
		return val(types.LongInt)
	case BSyscall:
		// _Syscall(Nr, A1, …, A6): Integer (Etappe 55); Zeiger als
		// Cardinal(@X) übergeben
		count(1, 7)
		for _, a := range args {
			c.intExpr(a)
		}
		return val(c.layout.Integer)
	case BRunError, BSetPos:
		count(1, 1)
		c.intExpr(args[0])
		return none
	case BRunErrorTP:
		count(0, 1)
		if len(args) == 1 {
			c.assignable(types.Byte, c.intExpr(args[0]), args[0]) // wie TP und Delphi
		}
		return none

	// ---------------------------------------------------------------- Adressen
	case BPtr:
		count(2, 2)
		c.intExpr(args[0])
		c.intExpr(args[1])
		return val(c.layout.PointerType)
	case BAddr, BOfs, BSeg:
		count(1, 1)
		if b.ID == BAddr { // Addr(Routine) und Addr(P) wie @ (TP 5.0)
			if c.routineAddr(args[0]) {
				return val(c.layout.PointerType)
			}
		}
		if x := c.info.Types[args[0]]; b.ID == BAddr && x.Mode == Value {
			if _, isProc := x.Type.(*types.ProcType); isProc {
				return val(c.layout.PointerType)
			}
		}
		x := c.refArg(args[0], paren)
		if _, isProc := x.Type.(*types.ProcType); isProc && b.ID == BAddr {
			return val(c.layout.PointerType)
		}
		switch b.ID {
		case BAddr:
			if x.ReadOnly {
				c.fail(args[0].Pos(), source.ErrInvalidAt, "")
			}
			return val(c.layout.PointerType)
		case BOfs:
			return val(c.layout.Cardinal)
		}
		// Seg ist immer 0 (PLAN.md, Adressfunktionen).
		return TypeAndValue{Mode: Constant, Type: types.Word, Val: types.IntVal(0)}
	}
	panic("check: unbekannte Standardroutine " + b.Text())
}

// varFirst sind die Routinen, deren erstes Argument eine Variable ist: Bei
// leeren Klammern fehlt sie (Error 20), sonst ein Ausdruck (42).
var varFirst = map[types.BuiltinID]bool{
	BInc: true, BDec: true, BNew: true, BGetMem: true, BMark: true, BRelease: true, BInclude: true,
	BExclude: true, BAssigned: true, BDelete: true, BFillChar: true, BMove: true, BAddr: true, BOfs: true, BSeg: true,
}

// noArgs sind die Standardfunktionen, die ohne Argumente aufgerufen werden
// können.
var noArgs = map[types.BuiltinID]bool{
	BIOResult: true, BMemAvail: true, BMaxAvail: true, BParamCount: true, BRandom: true, BPi: true,
	BEof: true, BEoln: true, BSeekEof: true, BSeekEoln: true,
}

// isStmtCall meldet, ob der Aufruf mit der schließenden Klammer rparen die
// laufende Anweisung einleitet.
func (c *checker) isStmtCall(rparen source.Pos) bool {
	return c.stmtCall != nil && c.stmtCall.Rparen == rparen
}

// newDispose prüft New und Dispose. Als Anweisung nehmen sie eine Variable:
// New(P), New(P, Konstruktor), Dispose(P), Dispose(P, Destruktor) (Etappe 22).
// Im Ausdruck nimmt New einen Zeigertyp: P := New(PTyp) (Etappe 50) und
// P := New(PTyp, Konstruktor). Ein Pointer zeigt auf 0 Bytes.
func (c *checker) newDispose(id types.BuiltinID, args []ast.Expr, rparen source.Pos) TypeAndValue {
	asFunc := id == BNew && !c.isStmtCall(rparen)
	if id == BDispose {
		c.pointerExpr(args[0])
	} else if _, ok := args[0].(*ast.BinaryExpr); ok && !asFunc {
		c.refArg(args[0], source.ErrRParenExpected) // New(P + 1)
	}
	x := c.exprOrType(args[0])
	p, isPtr := x.Type.(*types.Pointer)
	switch {
	case asFunc && x.Mode != TypeExpr:
		c.fail(args[0].Pos(), source.ErrTypeIdentExpected, "")
	case asFunc && !isPtr:
		c.fail(args[0].Pos(), source.ErrPointerTypeExpected, "")
	case asFunc:
	case x.Mode != Variable:
		c.fail(args[0].Pos(), c.refCode(args[0], x), "")
	case x.ReadOnly:
		c.fail(args[0].Pos(), source.ErrInvalidVarRef, "")
	}
	if !isPtr {
		c.fail(args[0].Pos(), source.ErrPointerVarExpected, "")
	}
	if len(args) == 2 {
		obj, ok := p.Elem.(*types.Object)
		if !ok { // nur Objekte haben einen Konstruktor
			c.fail(args[1].Pos(), source.ErrRParenExpected, "")
		}
		kind := types.MConstructor
		if id == BDispose {
			kind = types.MDestructor
		}
		c.ctorArg(args[1], obj, kind)
	}
	if asFunc {
		return TypeAndValue{Mode: Value, Type: p}
	}
	return TypeAndValue{Mode: NoValue}
}

// ---------------------------------------------------------------------------
// Argumentprüfungen

func (c *checker) intExpr(e ast.Expr) TypeAndValue {
	x := c.expr(e)
	if !types.IsInteger(x.Type) {
		c.fail(e.Pos(), source.ErrIntExprExpected, "")
	}
	return x
}

func (c *checker) numExpr(e ast.Expr) TypeAndValue {
	x := c.expr(e)
	if !types.IsNumeric(x.Type) {
		c.fail(e.Pos(), source.ErrNumExprExpected, "")
	}
	return x
}

func (c *checker) ordExpr(e ast.Expr) TypeAndValue {
	x := c.expr(e)
	if !types.IsOrdinal(x.Type) {
		c.fail(e.Pos(), source.ErrOrdinalExprExpected, "")
	}
	return x
}

func (c *checker) stringExpr(e ast.Expr) TypeAndValue {
	x := c.expr(e)
	if !isStringish(x.Type) {
		c.fail(e.Pos(), source.ErrStringExprExpected, "")
	}
	return x
}

// Bei stringVar, intVar und pointerVar ist next wie bei refArg die Nummer für
// das Zeichen hinter der Variable.

func (c *checker) stringVar(e ast.Expr, next int) {
	if x := c.varArg(e, next); !types.IsString(x.Type) {
		c.fail(e.Pos(), source.ErrStringVarExpected, "")
	}
}

func (c *checker) intVar(e ast.Expr, next int) {
	if x := c.varArg(e, next); !types.IsInteger(x.Type) {
		c.fail(e.Pos(), source.ErrIntVarExpected, "")
	}
}

// pointerExpr verlangt einen Zeiger (Dispose, FreeMem): sonst Error 78.
func (c *checker) pointerExpr(e ast.Expr) {
	x := c.exprNoCall(e)
	if _, ok := x.Type.(*types.Pointer); !ok && x.Type != types.Nil {
		c.fail(e.Pos(), source.ErrPointerExprExpected, "")
	}
}

// noOpenStringArg lehnt OpenString als Argument von SizeOf, High und Low ab.
func (c *checker) noOpenStringArg(e ast.Expr) {
	if c.namesOpenString(e) {
		c.noOpenString(types.OpenString, e.Pos(), source.ErrVarIdentExpected)
	}
}

func (c *checker) pointerVar(e ast.Expr, next int) {
	if _, ok := c.varArg(e, next).Type.(*types.Pointer); !ok {
		c.fail(e.Pos(), source.ErrPointerVarExpected, "")
	}
}

func (c *checker) fileVar(e ast.Expr) *types.File {
	x := c.expr(e)
	f, ok := x.Type.(*types.File)
	if !ok || x.Mode != Variable {
		c.fail(e.Pos(), source.ErrFileVarExpected, "")
	}
	return f
}

func (c *checker) textVar(e ast.Expr) {
	if !c.fileVar(e).Text {
		c.fail(e.Pos(), source.ErrInvalidFileType, "")
	}
}

func (c *checker) binaryFileVar(e ast.Expr) {
	if c.fileVar(e).Text {
		c.fail(e.Pos(), source.ErrInvalidFileType, "")
	}
}

// formatted prüft ein Argument mit optionaler Formatangabe x:breite:nachkomma.
// Nachkommastellen sind nur bei Real-Werten erlaubt; sonst fehlt vor dem
// zweiten Doppelpunkt das Zeichen next (Fehlernummer).
func (c *checker) formatted(e ast.Expr, next int, check func(TypeAndValue, ast.Expr)) {
	f, ok := e.(*ast.FormatArg)
	if !ok {
		check(c.expr(e), e)
		return
	}
	x := c.expr(f.X)
	c.record(f, x)
	check(x, f.X)
	c.intExpr(f.Width)
	if f.Prec != nil {
		if !types.IsReal(x.Type) {
			c.fail(f.Prec.Pos(), next, "")
		}
		c.intExpr(f.Prec)
	}
}

// fileArg erkennt eine Dateivariable als erstes Argument von Read/Write.
func (c *checker) fileArg(args []ast.Expr) (*types.File, []ast.Expr) {
	if len(args) == 0 {
		return c.layout.Text, args
	}
	if _, isFmt := args[0].(*ast.FormatArg); isFmt {
		return c.layout.Text, args
	}
	x := c.exprOrType(args[0])
	if f, ok := x.Type.(*types.File); ok {
		if x.Mode != Variable {
			c.fail(args[0].Pos(), source.ErrFileVarExpected, "")
		}
		return f, args[1:]
	}
	return c.layout.Text, args
}

func (c *checker) write(args []ast.Expr, ln bool) {
	f, rest := c.fileArg(args)
	switch {
	case f.Text:
		for _, a := range rest {
			c.formatted(a, source.ErrRParenExpected, func(x TypeAndValue, e ast.Expr) {
				switch {
				case types.IsInteger(x.Type), types.IsReal(x.Type), isStringish(x.Type), types.IsBool(x.Type),
					types.IsPChar(x.Type), types.IsZeroCharArray(x.Type), // PChar bis #0 (Etappe 19)
					types.IsPWideChar(x.Type), types.IsWideCharArray0(x.Type): // PWideChar (Etappe 27)
				default:
					c.fail(e.Pos(), source.ErrCannotReadWrite, "")
				}
			})
		}
	case ln || f.Elem == nil:
		c.fail(args[0].Pos(), source.ErrInvalidFileType, "")
	default:
		for _, a := range rest {
			x := c.expr(a)
			if types.IsString(f.Elem) && types.IsCharArray(x.Type) {
				c.fail(a.Pos(), source.ErrTypeMismatch, "") // wie TP (Etappe 54)
			}
			c.assignable(f.Elem, x, a)
		}
	}
}

func (c *checker) read(args []ast.Expr, ln bool) {
	f, rest := c.fileArg(args)
	switch {
	case f.Text:
		for _, a := range rest {
			x := c.varArg(a, source.ErrRParenExpected)
			switch {
			case types.IsInteger(x.Type), types.IsReal(x.Type), isStringish(x.Type) && !types.IsCharArray(x.Type):
			default:
				c.fail(a.Pos(), source.ErrCannotReadWrite, "")
			}
		}
	case ln || f.Elem == nil:
		c.fail(args[0].Pos(), source.ErrInvalidFileType, "")
	default:
		for _, a := range rest {
			if x := c.varArg(a, source.ErrRParenExpected); x.Type != f.Elem {
				c.fail(a.Pos(), source.ErrTypeMismatch, "")
			}
		}
	}
}

// isOpenStringVar meldet einen offenen String-Parameter (Etappe 47).
func (c *checker) isOpenStringVar(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	if !ok || c.info.Fields[id] != nil {
		return false
	}
	v, ok := c.info.Uses[id].(*types.Var)
	return ok && v.Open
}

// lowHigh wertet Low(x)/High(x) für Ordinaltypen, Arrays und Strings aus;
// das Ergebnis ist eine Konstante, außer High eines offenen Arrays oder
// offenen String-Parameters (Erweiterung aus TP 7).
func (c *checker) lowHigh(e ast.Expr, high bool) TypeAndValue {
	c.noOpenStringArg(e)
	x := c.exprOrType(e)
	pick := func(lo, hi int64) int64 {
		if high {
			return hi
		}
		return lo
	}
	switch t := x.Type.(type) {
	case *types.Array:
		return TypeAndValue{Mode: Constant, Type: t.Index, Val: types.IntVal(pick(t.Lo, t.Hi))}
	case *types.OpenArray:
		// Low ist 0, High kennt erst die Laufzeit (Etappe 46)
		if high {
			return TypeAndValue{Mode: Value, Type: c.layout.Integer}
		}
		return TypeAndValue{Mode: Constant, Type: c.layout.Integer, Val: types.IntVal(0)}
	case *types.String:
		if high && c.isOpenStringVar(e) { // Maximallänge des Arguments (Etappe 47)
			return TypeAndValue{Mode: Value, Type: c.layout.Integer}
		}
		return TypeAndValue{Mode: Constant, Type: types.LongInt, Val: types.IntVal(pick(0, t.Max))}
	}
	if !types.IsOrdinal(x.Type) || x.Mode == NoValue {
		c.fail(e.Pos(), source.ErrOrdinalTypeExpected, "")
	}
	lo, hi := types.Bounds(x.Type)
	return TypeAndValue{Mode: Constant, Type: x.Type, Val: types.IntVal(pick(lo, hi))}
}
