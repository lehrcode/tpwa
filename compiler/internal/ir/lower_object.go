package ir

import (
	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/check"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Objekte (Etappe 22). Eine Methode bekommt Self als Adresse, ein
// Konstruktor zusätzlich die VMT des gewünschten Typs (0: VMT-Feld nicht
// ändern) und liefert Boolean (False nach Fail). Eine VMT liegt im
// schreibgeschützten Anfang des Datensegments: Größe, negierte Größe, je
// virtueller Methode ein Index in die Funktionstabelle.

const vmtSlots = 8 // Offset des ersten Slots in der VMT

// ctorPrologue setzt zu Beginn eines Konstruktors das Ergebnis auf True und,
// falls eine VMT übergeben wurde, das VMT-Feld (vor dem Rumpf, wie TP).
func (s *fnState) ctorPrologue(p *types.Proc) {
	s.emit(Set{Var: s.fn.Result, Val: IntConst{V: 1}})
	obj := p.Method.Owner
	if !obj.HasVMT() {
		return
	}
	vmt := s.l.ctorVMT[s.fn]
	self := s.l.vars[p.Self]
	s.ifElse(Bin{Op: NeI, X: Get{Var: vmt}, Y: IntConst{V: 0}},
		func() {
			s.emit(Store{Addr: Addr{Var: self}, Off: obj.VMTOffset, Mem: MemI32, Val: Get{Var: vmt}})
		},
		func() {})
}

// recvAddr liefert die Adresse des Objekts bzw. Records r: aus einer offenen
// with-Anweisung oder über den Ausdruck selbst (auch Self).
func (s *fnState) recvAddr(r ast.Expr) Expr {
	if a, ok := s.withs[r]; ok {
		return Get{Var: a}
	}
	return s.designator(r)
}

// emitMethod ruft eine Methode über ihren Empfänger auf.
func (s *fnState) emitMethod(call *check.Call, args []ast.Expr, dst *Var) {
	recv := s.keep(s.recvAddr(call.Recv))
	s.methodInvoke(call, recv, args, dst)
}

// methodInvoke ruft die Methode call.Method für das Objekt an der Adresse
// recv auf: virtuelle Methoden über die VMT (VMT-Feld 0 ist Runtime error
// 210, immer geprüft), statische, inherited und Vorfahr.Methode direkt.
func (s *fnState) methodInvoke(call *check.Call, recv Expr, args []ast.Expr, dst *Var) {
	m := call.Method
	p := m.Proc
	f := s.l.funcs[p]
	var in []Expr
	if f.Result != nil && !f.Result.Scalar {
		if dst == nil {
			dst = s.temp(p.Sig.Result)
		}
		in = append(in, Addr{Var: dst})
		dst = nil
	}
	in = append(in, recv)
	if m.Kind == types.MConstructor {
		var vmt Expr = IntConst{V: 0}
		if call.VMT != nil && call.VMT.HasVMT() {
			vmt = IntConst{V: int32(s.l.vmtAddr(call.VMT))}
		}
		in = append(in, vmt)
	}
	for i, prm := range p.Sig.Params {
		in = append(in, s.arg(args[i], prm.Mode, prm.Type))
	}
	if !m.Virtual || call.Static {
		s.emit(Call{Fn: f, Args: in, Dst: dst, Pos: s.at})
		return
	}
	vmt := s.keep(Load{Addr: recv, Off: m.Owner.VMTOffset, Mem: MemI32})
	s.check(Un{Op: EqzI, X: vmt}, ErrObjNotInit)
	idx := s.temp(types.LongInt)
	s.emit(Set{Var: idx, Val: Load{Addr: vmt, Off: vmtSlots + 4*int64(m.Slot), Mem: MemI32}})
	params, results := f.WasmSig()
	s.emit(CallIndirect{Sig: s.l.sig(params, results), Index: Get{Var: idx}, Args: in, Dst: dst, Pos: s.at})
}

// objectOf liefert den Objekttyp, auf den ein Zeigertyp zeigt.
func objectOf(t types.Type) *types.Object {
	if p, ok := t.(*types.Pointer); ok {
		o, _ := p.Elem.(*types.Object)
		return o
	}
	return nil
}

// ctorCall liefert den Aufruf im zweiten Argument von New bzw. Dispose und
// seine Argumente.
func (s *fnState) ctorCall(e ast.Expr) (*check.Call, []ast.Expr) {
	if c, ok := e.(*ast.CallExpr); ok {
		return s.l.info.Calls[c], c.Args
	}
	return s.l.info.Calls[e], nil
}

// newObject übersetzt New(P), New(P, Konstruktor) und New(PTyp,
// Konstruktor): Speicher holen, Konstruktor mit der VMT des Zieltyps
// aufrufen, nach Fail den Speicher freigeben und nil liefern. Als Funktion
// kommt der Zeiger zurück, sonst landet er in P.
func (s *fnState) newObject(args []ast.Expr) Expr {
	size := IntConst{V: int32(pointee(s.typeOf(args[0])))}
	p := s.temp(types.LongInt)
	s.callRtl("_GetMem", p, size)
	s.check(Un{Op: EqzI, X: Get{Var: p}}, ErrHeapOver)
	if len(args) == 2 {
		call, cargs := s.ctorCall(args[1])
		ok := s.temp(types.Boolean)
		s.methodInvoke(call, Get{Var: p}, cargs, ok)
		s.ifElse(Un{Op: EqzI, X: Get{Var: ok}},
			func() {
				s.callRtl("_FreeMem", nil, Get{Var: p}, size)
				s.emit(Set{Var: p, Val: IntConst{V: 0}})
			},
			func() {})
	}
	if s.l.info.Types[args[0]].Mode == check.TypeExpr {
		return Get{Var: p}
	}
	s.storeTo(args[0], Get{Var: p})
	return nil
}

// disposeObject übersetzt Dispose(P) und Dispose(P, Destruktor): erst der
// Destruktor (virtuell über die VMT, falls er virtuell ist), dann wird so
// viel Speicher frei, wie die VMT des tatsächlichen Typs angibt; ohne VMT
// (oder mit VMT-Feld 0) die Größe des statischen Typs.
func (s *fnState) disposeObject(args []ast.Expr) {
	t := s.typeOf(args[0])
	p := s.keep(s.i32(args[0]))
	s.check(Un{Op: EqzI, X: p}, ErrInvalidPtr)
	var size Expr = IntConst{V: int32(pointee(t))}
	if len(args) == 2 {
		call, cargs := s.ctorCall(args[1])
		s.methodInvoke(call, p, cargs, nil)
		if obj := objectOf(t); obj.HasVMT() {
			size = s.dynSize(p, obj)
		}
	}
	s.callRtl("_FreeMem", nil, p, size)
}

// dynSize liefert die Größe des Objekts an der Adresse obj aus seiner VMT;
// ohne gesetztes VMT-Feld die Größe des statischen Typs t.
func (s *fnState) dynSize(obj Expr, t *types.Object) Expr {
	vmt := s.keep(Load{Addr: obj, Off: t.VMTOffset, Mem: MemI32})
	r := s.temp(types.LongInt)
	s.emit(Set{Var: r, Val: IntConst{V: int32(t.Size())}})
	s.ifElse(Bin{Op: NeI, X: vmt, Y: IntConst{V: 0}},
		func() { s.emit(Set{Var: r, Val: Load{Addr: vmt, Mem: MemI32}}) },
		func() {})
	return Get{Var: r}
}

// typeOf übersetzt TypeOf: bei einem Typ die Adresse seiner VMT, bei einer
// Variable den Inhalt ihres VMT-Felds.
func (s *fnState) typeOfObject(e ast.Expr) Expr {
	tv := s.l.info.Types[e]
	obj := tv.Type.(*types.Object)
	if tv.Mode == check.TypeExpr {
		return IntConst{V: int32(s.l.vmts[obj])}
	}
	return Load{Addr: s.designator(e), Off: obj.VMTOffset, Mem: MemI32}
}
