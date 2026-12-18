package ir

import (
	"math"
	"strings"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/check"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Laufzeitfehler aus der Mathematik.
const errInvalidFloat = 207

// pointee liefert die Größe des Typs, auf den ein Zeiger zeigt.
func pointee(t types.Type) int64 {
	if p, ok := t.(*types.Pointer); ok && p.Elem != nil {
		return p.Elem.Size()
	}
	return 0
}

// sysVar liefert die Adresse einer Variable der System-Unit (Input, Output).
func (s *fnState) sysVar(name string) Expr {
	v := s.l.info.SystemIntf.Syms[strings.ToLower(name)].(*types.Var)
	return s.l.addrOf(s.l.vars[v])
}

// ioCheck prüft nach einer E/A-Routine unter {$I+} das Ergebnis und bricht
// gegebenenfalls mit dessen Nummer ab (wie TP).
func (s *fnState) ioCheck() {
	if !s.io || s.rtl {
		return
	}
	r := s.temp(types.LongInt)
	s.callRtl("_IOResult", r)
	trap, ok := s.fn.NewBlock(), s.fn.NewBlock()
	trap.Term = Trap{CodeVar: r, Pos: s.at}
	s.branch(Get{Var: r}, trap, ok)
	s.cur = ok
}

// rtlValue ruft eine Laufzeitfunktion mit skalarem Ergebnis auf.
func (s *fnState) rtlValue(name string, t types.Type, args ...Expr) Expr {
	r := s.temp(t)
	s.callRtl(name, r, args...)
	return Get{Var: r}
}

// rtlString ruft eine Laufzeitfunktion mit String-Ergebnis auf und liefert
// die Adresse des Ergebnisses.
func (s *fnState) rtlString(name string, args ...Expr) Expr {
	t := s.temp(types.StringType)
	s.callRtl(name, nil, append([]Expr{s.l.addrOf(t)}, args...)...)
	return s.l.addrOf(t)
}

// pathAddr ist strAddr für einen Datei- oder Verzeichnisnamen: Ein Char-Array
// zählt nur bis #0, wie bei TP unter DOS (Etappe 54).
func (s *fnState) pathAddr(e ast.Expr) Expr {
	a := s.strAddr(e)
	if types.IsCharArray(s.typeOf(e)) {
		return s.rtlString("_UpToZero", a)
	}
	return a
}

// fileArg liefert die Datei eines E/A-Aufrufs (Adresse, Typ) und die übrigen
// Argumente; ohne Dateiargument die Standarddatei def.
func (s *fnState) fileArg(args []ast.Expr, def string) (Expr, *types.File, []ast.Expr) {
	if len(args) > 0 {
		if _, isFmt := args[0].(*ast.FormatArg); !isFmt {
			if f, ok := s.typeOf(args[0]).(*types.File); ok {
				return s.keep(s.designator(args[0])), f, args[1:]
			}
		}
	}
	return s.sysVar(def), s.l.m.Layout.Text, args
}

// valueAddr liefert die Adresse eines Werts vom Typ t (für Write auf
// typisierte Dateien); Ausdrücke landen in einer Hilfsvariable.
func (s *fnState) valueAddr(e ast.Expr, t types.Type) Expr {
	if _, _, ok := s.l.scalar(t); ok {
		tmp := s.temp(t)
		tmp.Temp = false // braucht eine Adresse
		tmp.Addressed = true
		s.emit(Set{Var: tmp, Val: s.checkedValue(e, t)})
		return s.l.addrOf(tmp)
	}
	return s.addr(e)
}

// builtin übersetzt eine Standardroutine und liefert gegebenenfalls ihr Ergebnis.
func (s *fnState) builtin(at ast.Node, b *types.Builtin, args []ast.Expr) Expr {
	// arg liefert ein 32-Bit-Argument; sizeArg liefert ein Cardinal-Argument.
	arg := func(i int) Expr { return s.i32(args[i]) }
	sizeArg := func(i int) Expr { return s.value(args[i], s.l.m.Layout.Cardinal) }
	wide := func(i int) bool { return types.Is64BitInt(s.typeOf(args[i])) }
	switch b.ID {
	// ------------------------------------------------------------ E/A
	case check.BWrite, check.BWriteLn:
		s.write(args, b.ID == check.BWriteLn)
		return nil
	case check.BRead, check.BReadLn:
		s.read(args, b.ID == check.BReadLn)
		return nil
	case check.BAssign:
		name := "_Assign"
		if s.typeOf(args[0]).(*types.File).Text {
			name = "_AssignText" // mit eingebautem Puffer (Etappe 22a)
		}
		s.callRtl(name, nil, s.designator(args[0]), s.pathAddr(args[1]))
		return nil
	case check.BSetTextBuf:
		var size Expr
		if len(args) == 3 {
			size = sizeArg(2)
		} else {
			size = s.l.addrConst(s.typeOf(args[1]).Size())
		}
		s.callRtl("_SetTextBuf", nil, s.designator(args[0]), s.arg(args[1], types.ByVar, nil), size)
		return nil
	case check.BReset, check.BRewrite:
		f := s.typeOf(args[0]).(*types.File)
		fa := s.designator(args[0])
		switch {
		case f.Text && b.ID == check.BReset:
			s.callRtl("_ResetText", nil, fa)
		case f.Text:
			s.callRtl("_RewriteText", nil, fa)
		default:
			size := s.l.addrConst(128) // untypisiert: Satzgröße 128 wie TP
			if f.Elem != nil {
				size = s.l.addrConst(f.Elem.Size())
			} else if len(args) == 2 {
				size = sizeArg(1)
			}
			name := "_ResetFile"
			if b.ID == check.BRewrite {
				name = "_RewriteFile"
			}
			s.callRtl(name, nil, fa, size)
		}
		s.ioCheck()
		return nil
	case check.BAppend:
		s.callRtl("_AppendText", nil, s.designator(args[0]))
		s.ioCheck()
		return nil
	case check.BClose:
		name := "_CloseFile"
		if s.typeOf(args[0]).(*types.File).Text {
			name = "_CloseText"
		}
		s.callRtl(name, nil, s.designator(args[0]))
		s.ioCheck()
		return nil
	case check.BFlush:
		s.callRtl("_Flush", nil, s.designator(args[0]))
		s.ioCheck()
		return nil
	case check.BErase:
		s.callRtl("_Erase", nil, s.designator(args[0]))
		s.ioCheck()
		return nil
	case check.BRename:
		s.callRtl("_Rename", nil, s.designator(args[0]), s.pathAddr(args[1]))
		s.ioCheck()
		return nil
	case check.BSeek:
		s.callRtl("_Seek", nil, s.designator(args[0]), arg(1))
		s.ioCheck()
		return nil
	case check.BTruncate:
		s.callRtl("_Truncate", nil, s.designator(args[0]))
		s.ioCheck()
		return nil
	case check.BFilePos, check.BFileSize:
		name := "_FilePos"
		if b.ID == check.BFileSize {
			name = "_FileSize"
		}
		r := s.rtlValue(name, types.LongInt, s.designator(args[0]))
		s.ioCheck()
		return r
	case check.BEof, check.BEoln, check.BSeekEof, check.BSeekEoln:
		f, ft, _ := s.fileArg(args, "Input")
		name := map[types.BuiltinID]string{check.BEof: "_EofText", check.BEoln: "_Eoln",
			check.BSeekEof: "_SeekEof", check.BSeekEoln: "_SeekEoln"}[b.ID]
		if !ft.Text {
			name = "_EofFile"
		}
		r := s.rtlValue(name, types.Boolean, f)
		s.ioCheck()
		return r
	case check.BBlockRead, check.BBlockWrite:
		name := "_BlockRead"
		if b.ID == check.BBlockWrite {
			name = "_BlockWrite"
		}
		want := IntConst{V: 0}
		if len(args) == 4 {
			want = IntConst{V: 1}
		}
		f, buf, n := s.designator(args[0]), s.designator(args[1]), Expr(nil)
		if s.untypedDeref(args[1]) { // der Zeiger ist noch nicht geprüft
			f, buf, n = s.keep(f), s.keep(buf), s.keep(sizeArg(2))
			if b.ID == check.BBlockRead {
				s.checkRange(buf, n)
			} else {
				s.checkSource(args[1], buf, n)
			}
		} else {
			n = sizeArg(2)
		}
		r := s.rtlValue(name, s.l.m.Layout.Cardinal, f, buf, n, want)
		if len(args) == 4 {
			s.storeTo(args[3], s.coerce(r, s.l.m.Layout.Cardinal, s.typeOf(args[3])))
		}
		s.ioCheck()
		return nil
	case check.BIOResult:
		return s.coerce(s.rtlValue("_IOResult", types.LongInt), types.LongInt, s.l.m.Layout.Integer)
	case check.BChDir, check.BMkDir, check.BRmDir:
		name := map[types.BuiltinID]string{check.BChDir: "_ChDir", check.BMkDir: "_MkDir", check.BRmDir: "_RmDir"}[b.ID]
		s.callRtl(name, nil, s.pathAddr(args[0]))
		s.ioCheck()
		return nil
	case check.BGetDir:
		dir := s.rtlString("_GetDir", arg(0))
		s.assignString(args[1], dir)
		s.ioCheck()
		return nil

	// ------------------------------------------------------------ Str, Val
	case check.BStr:
		x, width, prec := args[0], Expr(IntConst{V: 0}), Expr(IntConst{V: -1})
		if f, ok := x.(*ast.FormatArg); ok {
			x, width = f.X, s.expr(f.Width)
			if f.Prec != nil {
				prec = s.expr(f.Prec)
			}
		} else if types.IsReal(s.typeOf(x)) {
			width = IntConst{V: -1}
		}
		var str Expr
		switch {
		case types.IsReal(s.typeOf(x)):
			str = s.rtlString("_RealStr", s.value(x, types.Real), width, prec)
		case types.IsQWord(s.typeOf(x)): // Etappe 35
			str = s.rtlString("_StrQWord", s.value(x, types.QWord), width)
		default:
			str = s.rtlString("_IntStr", s.value(x, types.Int64), width)
		}
		s.assignString(args[1], str)
		return nil
	case check.BVal:
		code := s.temp(s.l.m.Layout.Integer) // var Code: Integer (Etappe 35)
		code.Temp, code.Addressed = false, true
		t := s.typeOf(args[1])
		// Ein null-basiertes Char-Array liest TP hier wie einen PChar bis #0
		str := s.strAddr(args[0])
		if el, _ := types.CharPtrElem(s.typeOf(args[0])); el != nil {
			str = s.rtlString("_UpToZero", str)
		}
		var r Expr
		from := types.Type(types.LongInt)
		switch {
		case types.IsReal(t):
			r = s.rtlValue("_ValReal", types.Real, str, s.l.addrOf(code))
			from = types.Real
		case types.IsQWord(t): // Etappe 35
			r = s.rtlValue("_ValQWord", types.QWord, str, s.l.addrOf(code))
			from = types.QWord
		case types.Is64BitInt(t):
			r = s.rtlValue("_ValInt64", types.Int64, str, s.l.addrOf(code))
			from = types.Int64
		case types.IsLongWord(t): // 0..4294967295 (Etappe 27)
			r = s.rtlValue("_ValLongWord", types.LongWord, str, s.l.addrOf(code))
			from = types.LongWord
		default:
			r = s.rtlValue("_ValInt", types.LongInt, str, s.l.addrOf(code))
		}
		s.storeTo(args[1], s.coerce(r, from, t))
		s.storeTo(args[2], s.coerce(Get{Var: code}, s.l.m.Layout.Integer, s.typeOf(args[2])))
		return nil

	// ------------------------------------------------------------ Ablauf
	case check.BInc, check.BDec:
		op := AddI
		if b.ID == check.BDec {
			op = SubI
		}
		t := s.typeOf(args[0])
		vt, _, _ := s.l.scalar(t)
		var n Expr
		if vt == I64 {
			op = Long(op)
			n = Int64Const{V: 1}
			if len(args) == 2 {
				n = s.value(args[1], types.Int64)
			}
			if types.IsPWideChar(t) {
				n = Bin{Op: MulL, X: n, Y: Int64Const{V: 2}}
			}
		} else {
			n = IntConst{V: 1}
			if len(args) == 2 {
				n = arg(1)
			}
			if types.IsPWideChar(t) {
				n = Bin{Op: MulI, X: n, Y: IntConst{V: 2}} // Elemente zu 2 Byte (Etappe 25)
			}
		}
		if v, ok := s.directVar(args[0]); ok && v.Scalar {
			var r Expr = Bin{Op: op, X: Get{Var: v}, Y: n}
			if s.rangedType(t) {
				r = s.checkedStep(r, t)
			}
			s.emit(Set{Var: v, Val: s.l.narrow(r, t)})
			return nil
		}
		a := s.keep(s.target(args[0]))
		mem := s.l.memOf(t)
		var r Expr = Bin{Op: op, X: Load{Addr: a, Mem: mem}, Y: n}
		if s.rangedType(t) {
			r = s.checkedStep(r, t)
		}
		s.emit(Store{Addr: a, Mem: mem, Val: r})
		return nil
	case check.BHalt:
		var code Expr = IntConst{V: 0}
		if len(args) == 1 {
			code = s.checkedValue(args[0], types.LongInt)
		}
		s.callRtl("_Halt", nil, code)
		s.terminate(Unreachable{})
		return nil
	case check.BExit:
		if len(args) == 1 { // Exit(Wert): Ergebnis setzen (Etappe 29)
			r := s.variable(s.fn.Proc.Result, at.Pos())
			s.assignTo(r.Type, s.l.addrOf(r), r, args[0])
		}
		s.jump(s.exit)
		return nil
	case check.BInclude, check.BExclude:
		// ein Bit der Menge setzen bzw. löschen; außerhalb 0..255 nichts
		// (wie S := S + [X], Etappe 29)
		set := s.keep(s.target(args[0]))
		ex := s.keep(s.expr(args[1]))
		then, join := s.fn.NewBlock(), s.fn.NewBlock()
		var x Expr = ex
		if ex.VT() == I64 {
			s.branch(Un{Op: EqzL, X: Bin{Op: AndL, X: ex, Y: Int64Const{V: ^255}}}, then, join)
			x = Un{Op: WrapL, X: ex}
		} else {
			s.branch(Un{Op: EqzI, X: Bin{Op: AndI, X: ex, Y: IntConst{V: ^255}}}, then, join)
		}
		s.cur = then
		x = s.keep(x)
		off := s.l.addrOffset(Bin{Op: ShrI, X: x, Y: IntConst{V: 3}})
		byteAddr := s.keep(s.l.addrAdd(set, off))
		bit := Bin{Op: ShlI, X: IntConst{V: 1}, Y: Bin{Op: AndI, X: x, Y: IntConst{V: 7}}}
		var v Expr = Bin{Op: OrI, X: Load{Addr: byteAddr, Mem: MemU8}, Y: bit}
		if b.ID == check.BExclude {
			v = Bin{Op: AndI, X: Load{Addr: byteAddr, Mem: MemU8}, Y: Bin{Op: XorI, X: bit, Y: IntConst{V: -1}}}
		}
		s.emit(Store{Addr: byteAddr, Mem: MemU8, Val: v})
		s.jump(join)
		s.cur = join
		return nil
	case check.BAssigned:
		if _, ok := s.typeOf(args[0]).(*types.ProcType); ok {
			return s.l.addrNeZero(s.procValue(args[0]))
		}
		return s.l.addrNeZero(s.expr(args[0]))
	case check.BBreak:
		s.jump(s.breaks[len(s.breaks)-1])
		return nil
	case check.BContinue:
		s.jump(s.continues[len(s.continues)-1])
		return nil
	case check.BRunError:
		code := s.temp(types.LongInt)
		s.emit(Set{Var: code, Val: arg(0)})
		s.terminate(Trap{CodeVar: code, Pos: s.at, KeepPos: s.rtl})
		return nil
	case check.BRunErrorTP:
		// RunError(Code: Byte): Bit 16 kennzeichnet die Nummer als gesetzt,
		// damit auch RunError(0) kein „echter“ WASM-Trap (Nummer 0) ist;
		// der Host nimmt nur die unteren 16 Bit.
		var n Expr = IntConst{V: 0}
		if len(args) == 1 {
			n = s.checkedValue(args[0], types.Byte)
		}
		code := s.temp(types.LongInt)
		s.emit(Set{Var: code, Val: Bin{Op: OrI, X: n, Y: IntConst{V: 0x10000}}})
		s.terminate(Trap{CodeVar: code, Pos: s.at, KeepPos: s.rtl})
		return nil
	case check.BParamCount:
		return s.rtlValue("_ParamCount", s.l.m.Layout.Integer)
	case check.BParamStr:
		return s.rtlString("_ParamStr", arg(0))
	case check.BRandomize:
		s.callRtl("_Randomize", nil)
		return nil
	case check.BRandom:
		if len(args) == 0 {
			return s.rtlValue("_RandomReal", types.Real)
		}
		if types.Is64BitInt(s.typeOf(args[0])) {
			return s.rtlValue("_Random64", types.Int64, s.checkedValue(args[0], types.Int64))
		}
		return s.coerce(s.rtlValue("_Random", types.LongInt, arg(0)), types.LongInt, s.l.m.Layout.Integer)

	// ------------------------------------------------------------ Heap
	case check.BNew:
		return s.newObject(args) // auch ohne Objekte (Etappe 22)
	case check.BDispose:
		s.disposeObject(args)
		return nil
	case check.BHigh: // nur bei offenen Arrays und Strings nicht konstant
		return s.openHigh(args[0])
	case check.BSizeOf: // nur bei Objekten mit VMT und offenen Arrays nicht konstant
		if oa, open := s.typeOf(args[0]).(*types.OpenArray); open {
			return s.openSize(s.openHigh(args[0]), oa)
		}
		obj := s.typeOf(args[0]).(*types.Object)
		return s.dynSize(s.keep(s.designator(args[0])), obj)
	case check.BTypeOf:
		return s.typeOfObject(args[0])
	case check.BFail:
		s.emit(Set{Var: s.fn.Result, Val: IntConst{V: 0}})
		s.jump(s.exit)
		return nil
	case check.BGetMem:
		n := sizeArg(1)
		p := s.tempAddr()
		s.callRtl("_NewMem", p, n) // nil nur bei Größe 0 oder über HeapError
		s.storeTo(args[0], Get{Var: p})
		return nil
	case check.BFreeMem:
		n := sizeArg(1)
		// nil und fremde Adressen meldet _FreeMem (204), Größe 0 tut nichts
		s.callRtl("_FreeMem", nil, s.expr(args[0]), n)
		return nil
	case check.BMark:
		s.callRtl("_Mark", nil, s.designator(args[0]))
		return nil
	case check.BRelease:
		s.callRtl("_Release", nil, s.expr(args[0]))
		return nil
	case check.BMemAvail:
		return s.rtlValue("_MemAvail", s.l.m.Layout.Cardinal)
	case check.BMaxAvail:
		return s.rtlValue("_MaxAvail", s.l.m.Layout.Cardinal)

	// ------------------------------------------------------------ Speicher
	case check.BFillChar:
		dst, n := s.keep(s.designator(args[0])), s.keep(sizeArg(1))
		s.checkRange(dst, n)
		s.emit(Fill{Dst: dst, Val: arg(2), N: n})
		return nil
	case check.BMove:
		src := s.keep(s.designator(args[0]))
		dst, n := s.keep(s.designator(args[1])), s.keep(sizeArg(2))
		s.checkSource(args[0], src, n)
		s.checkRange(dst, n)
		s.emit(Copy{Dst: dst, Src: src, N: n})
		return nil
	case check.BAddr, check.BOfs:
		if p := s.l.info.ProcRefs[args[0]]; p != nil {
			return s.l.funcRef(p)
		}
		if _, ok := s.typeOf(args[0]).(*types.ProcType); ok && b.ID == check.BAddr {
			return s.procValue(args[0])
		}
		return s.place(args[0])
	case check.BPtr:
		return sizeArg(1)
	case check.BMemGrow:
		r := s.temp(s.l.m.Layout.Integer)
		s.emit(Grow{Pages: sizeArg(0), Dst: r})
		return Get{Var: r}
	case check.BMemSize:
		return MemSize{Wide: s.l.wide()}
	case check.BSyscall:
		if !s.l.opts.Linux {
			unsupported(at.Pos(), "_Syscall outside Linux")
		}
		var as []Expr
		for i := range args {
			as = append(as, s.value(args[i], s.l.m.Layout.Integer))
		}
		r := s.temp(s.l.m.Layout.Integer)
		s.emit(Syscall{Nr: as[0], Args: as[1:], Dst: r})
		return Get{Var: r}
	case check.BGetPos:
		if rp := s.l.m.RtPos; rp != nil {
			return Load{Addr: s.l.addrOf(rp), Mem: MemI32}
		}
		return GetPos{}
	case check.BSetPos:
		if rp := s.l.m.RtPos; rp != nil {
			s.emit(Store{Addr: s.l.addrOf(rp), Mem: MemI32, Val: arg(0)})
		} else {
			s.emit(RestorePos{Val: arg(0)})
		}
		return nil
	case check.BHeapBase:
		return HeapBase{Wide: s.l.wide()}

	// ------------------------------------------------------------ Strings
	case check.BLength:
		if types.Is(s.typeOf(args[0]), types.Char) {
			return s.coerce(IntConst{V: 1}, types.LongInt, s.l.m.Layout.Integer)
		}
		return s.coerce(Load{Addr: s.strAddr(args[0]), Mem: MemU8}, types.LongInt, s.l.m.Layout.Integer)
	case check.BPos:
		return s.rtlValue("_StrPos", s.l.m.Layout.Integer, s.strAddr(args[0]), s.strAddr(args[1]))
	case check.BDelete:
		s.callRtl("_StrDelete", nil, s.target(args[0]), arg(1), arg(2))
		return nil
	case check.BInsert:
		s.callRtl("_StrInsert", nil, s.strAddr(args[0]), s.target(args[1]), arg(2), s.strLimit(args[1]))
		return nil
	case check.BUpCase:
		return s.rtlValue("_UpCase", types.Char, arg(0))

	// ------------------------------------------------------------ Ordinal
	case check.BOrd:
		return s.expr(args[0])
	case check.BChr:
		if from := s.typeOf(args[0]); s.rangeChecks() && s.l.info.Types[args[0]].Mode != check.Constant &&
			s.needsRangeCheck(from, 0, 255, false) {
			// TP-ANNAHME: Chr prüft mit {$R+} auf 0..255 wie eine Zuweisung an Char
			return wrap(s.checkBounds(s.expr(args[0]), from, 0, 255, false))
		}
		return Bin{Op: AndI, X: arg(0), Y: IntConst{V: 255}}
	case check.BSucc, check.BPred:
		op := AddI
		if b.ID == check.BPred {
			op = SubI
		}
		if wide(0) {
			return Bin{Op: Long(op), X: s.expr(args[0]), Y: Int64Const{V: 1}}
		}
		if t := s.typeOf(args[0]); s.rangedType(t) {
			return s.checkedStep(Bin{Op: op, X: arg(0), Y: IntConst{V: 1}}, t)
		}
		return Bin{Op: op, X: arg(0), Y: IntConst{V: 1}}
	case check.BOdd:
		return Bin{Op: AndI, X: arg(0), Y: IntConst{V: 1}}
	case check.BHi:
		return Bin{Op: AndI, X: Bin{Op: ShrI, X: arg(0), Y: IntConst{V: 8}}, Y: IntConst{V: 255}}
	case check.BLo:
		return Bin{Op: AndI, X: arg(0), Y: IntConst{V: 255}}
	case check.BSwap:
		// TP-ANNAHME: Swap tauscht nur die beiden unteren Bytes, wie bei
		// 16 Bit; bei Int64 wird in 32 Bit gerechnet und wieder erweitert.
		g := s.keep(arg(0))
		var r Expr = Bin{Op: OrI,
			X: Bin{Op: AndI, X: g, Y: IntConst{V: ^0xFFFF}},
			Y: Bin{Op: OrI,
				X: Bin{Op: ShlI, X: Bin{Op: AndI, X: g, Y: IntConst{V: 255}}, Y: IntConst{V: 8}},
				Y: Bin{Op: AndI, X: Bin{Op: ShrI, X: g, Y: IntConst{V: 8}}, Y: IntConst{V: 255}}}}
		if wide(0) {
			r = widen(r)
		}
		return r

	// ------------------------------------------------------------ Arithmetik
	case check.BSqr:
		if wide(0) {
			x := s.keep(s.expr(args[0]))
			return Bin{Op: MulL, X: x, Y: x}
		}
		x := s.keep(s.expr(args[0]))
		if types.IsReal(s.typeOf(args[0])) {
			return Bin{Op: MulF, X: x, Y: x}
		}
		return Bin{Op: MulI, X: x, Y: x}
	case check.BAbs:
		at := s.typeOf(args[0])
		if types.IsReal(at) {
			return Un{Op: AbsF, X: s.expr(args[0])}
		}
		if types.IsLongWord(at) || types.IsQWord(at) {
			return s.expr(args[0])
		}
		lt, sub, t := LtI, SubI, types.Type(types.LongInt)
		var zero Expr = IntConst{V: 0}
		if wide(0) {
			lt, sub, t, zero = LtL, SubL, types.Int64, Int64Const{V: 0}
		}
		x := s.temp(t)
		s.emit(Set{Var: x, Val: s.expr(args[0])})
		s.ifElse(Bin{Op: lt, X: Get{Var: x}, Y: zero},
			func() { s.emit(Set{Var: x, Val: Bin{Op: sub, X: zero, Y: Get{Var: x}}}) },
			func() {})
		return Get{Var: x}
	case check.BSqrt:
		x := s.keep(s.value(args[0], types.Real))
		s.check(Bin{Op: LtF, X: x, Y: FloatConst{V: 0}}, errInvalidFloat)
		return Un{Op: SqrtF, X: x}
	case check.BInt:
		return Un{Op: TruncF, X: s.value(args[0], types.Real)}
	case check.BFrac:
		x := s.keep(s.value(args[0], types.Real))
		return Bin{Op: SubF, X: x, Y: Un{Op: TruncF, X: x}}
	case check.BTrunc:
		return Un{Op: s.ftoInt(), X: s.value(args[0], types.Real)}
	case check.BRound:
		// Round rundet wie TP halbe Werte von null weg.
		x := s.temp(types.Real)
		s.emit(Set{Var: x, Val: s.value(args[0], types.Real)})
		r := s.temp(s.l.m.Layout.Integer)
		s.ifElse(Bin{Op: LtF, X: Get{Var: x}, Y: FloatConst{V: 0}},
			func() {
				s.emit(Set{Var: r, Val: Un{Op: s.ftoInt(), X: Bin{Op: SubF, X: Get{Var: x}, Y: FloatConst{V: 0.5}}}})
			},
			func() {
				s.emit(Set{Var: r, Val: Un{Op: s.ftoInt(), X: Bin{Op: AddF, X: Get{Var: x}, Y: FloatConst{V: 0.5}}}})
			})
		return Get{Var: r}
	case check.BPi:
		return FloatConst{V: math.Pi}
	case check.BSin, check.BCos, check.BArcTan, check.BExp, check.BLn:
		name := map[types.BuiltinID]string{check.BSin: "_Sin", check.BCos: "_Cos", check.BArcTan: "_ArcTan",
			check.BExp: "_Exp", check.BLn: "_Ln"}[b.ID]
		return s.rtlValue(name, types.Real, s.value(args[0], types.Real))
	}
	panic("ir: Standardroutine " + b.Text() + " nicht übersetzt")
}

// ftoInt ist die Umwandlung für Trunc und Round: nach Integer des Ziels
// (Etappe 35).
func (s *fnState) ftoInt() Op {
	if types.Is64BitInt(s.l.m.Layout.Integer) {
		return FToIntL // abschneiden wie FToInt (Etappe 37; FToL rundet)
	}
	return FToInt
}

// checkRange prüft das Ziel von FillChar und Move: Bei Länge > 0 darf es
// nicht im schreibgeschützten Bereich liegen (PChar-Literale, Etappe 19;
// Runtime error 216).
func (s *fnState) checkRange(dst, n Expr) {
	s.check(Bin{Op: AndI,
		X: s.l.addrNeZero(n),
		Y: s.readOnly(dst)}, ErrNilPointer)
}

// checkSource prüft die Quelle e von Move und BlockWrite mit der Adresse src:
// P^ mit P: Pointer darf bei Länge > 0 nicht nil sein (Etappe 50); sonst hat
// der Ausdruck selbst schon geprüft.
func (s *fnState) checkSource(e ast.Expr, src, n Expr) {
	if s.untypedDeref(e) {
		s.check(Bin{Op: AndI, X: s.l.addrNeZero(n), Y: s.l.addrEqz(src)}, ErrNilPointer)
	}
}

// assignString weist die String-Adresse src der String-Variable dst zu.
func (s *fnState) assignString(dst ast.Expr, src Expr) {
	s.callRtl("_StrAssign", nil, s.target(dst), src, s.strLimit(dst))
}

// storeTo schreibt einen skalaren Wert in die Variable oder das Element e.
func (s *fnState) storeTo(e ast.Expr, val Expr) {
	if v, ok := s.directVar(e); ok && v.Scalar {
		s.emit(Set{Var: v, Val: val})
		return
	}
	s.emit(Store{Addr: s.target(e), Mem: s.l.memOf(s.typeOf(e)), Val: val})
}

// write übersetzt Write/WriteLn auf Text- oder typisierte Dateien.
func (s *fnState) write(args []ast.Expr, ln bool) {
	f, ft, rest := s.fileArg(args, "Output")
	if !ft.Text {
		for _, a := range rest {
			s.callRtl("_WriteRec", nil, f, s.valueAddr(a, ft.Elem))
		}
		s.ioCheck()
		return
	}
	for _, a := range rest {
		var width, prec Expr = IntConst{V: 0}, IntConst{V: -1}
		x := a
		fa, isFmt := a.(*ast.FormatArg)
		if isFmt {
			x = fa.X
			width = s.expr(fa.Width)
			if fa.Prec != nil {
				prec = s.expr(fa.Prec)
			}
		}
		t := s.typeOf(x)
		switch {
		case types.IsString(t):
			s.callRtl("_WriteStr", nil, f, s.strAddr(x), width)
		case types.IsReal(t):
			if !isFmt {
				width = IntConst{V: -1}
			}
			s.callRtl("_WriteReal", nil, f, s.value(x, types.Real), width, prec)
		case types.IsPChar(t), types.IsZeroCharArray(t):
			s.callRtl("_WritePChar", nil, f, s.pcharOperand(x), width)
		case types.IsCharPtr(t), types.IsWideCharArray0(t): // PWideChar (Etappe 27)
			s.callRtl("_WritePWideChar", nil, f, s.pcharOperand(x), width)
		case types.IsCharArray(t): // nicht null-basiert: alle Elemente (Etappe 54)
			s.callRtl("_WriteStr", nil, f, s.strAddr(x), width)
		case types.Is(t, types.Char):
			s.callRtl("_WriteChar", nil, f, s.expr(x), width)
		case types.Is(t, types.WideChar):
			s.callRtl("_WriteWideChar", nil, f, s.expr(x), width)
		case types.IsBool(t):
			s.callRtl("_WriteBool", nil, f, s.expr(x), width)
		case types.IsQWord(t): // Etappe 35
			s.callRtl("_WriteQWord", nil, f, s.value(x, types.QWord), width)
		default:
			s.callRtl("_WriteInt", nil, f, s.value(x, types.Int64), width)
		}
	}
	if ln {
		s.callRtl("_WriteLn", nil, f)
	}
	s.callRtl("_WriteEnd", nil, f)
	s.ioCheck()
}

// read übersetzt Read/ReadLn von Text- oder typisierten Dateien.
func (s *fnState) read(args []ast.Expr, ln bool) {
	f, ft, rest := s.fileArg(args, "Input")
	if !ft.Text {
		for _, a := range rest {
			s.callRtl("_ReadRec", nil, f, s.designator(a))
		}
		s.ioCheck()
		return
	}
	for _, a := range rest {
		t := s.typeOf(a)
		switch {
		case types.IsString(t):
			s.callRtl("_ReadStr", nil, f, s.target(a), s.strLimit(a))
		case types.IsReal(t):
			s.storeTo(a, s.rtlValue("_ReadReal", types.Real, f))
		case types.Is(t, types.Char):
			s.storeTo(a, s.checkedConv(s.rtlValue("_ReadChar", types.Char, f), types.Char, t))
		case types.Is(t, types.WideChar):
			s.storeTo(a, s.checkedConv(s.rtlValue("_ReadWideChar", types.LongInt, f), types.LongInt, t))
		case types.IsQWord(t): // Etappe 35
			s.storeTo(a, s.rtlValue("_ReadQWord", types.QWord, f))
		case types.Is64BitInt(t), types.IsLongWord(t): // LongWord: untere 32 Bit (Etappe 27)
			s.storeTo(a, s.checkedConv(s.rtlValue("_ReadInt64", types.Int64, f), types.Int64, t))
		default:
			s.storeTo(a, s.checkedConv(s.rtlValue("_ReadInt", types.LongInt, f), types.LongInt, t))
		}
	}
	if ln {
		s.callRtl("_ReadLn", nil, f)
	}
	s.ioCheck()
}
