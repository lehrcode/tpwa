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
// virtueller Methode ein Index in die Funktionstabelle bzw. Code-Adresse
// (jeweils PtrSize Byte).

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
	s.ifElse(s.l.addrNeZero(Get{Var: vmt}),
		func() {
			s.emit(Store{Addr: s.l.addrOf(self), Off: obj.VMTOffset, Mem: s.l.m.AddrMem, Val: Get{Var: vmt}})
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
	s.methodArgs(call, recv, args, dst)()
}

// methodArgs wertet für methodInvoke die Argumente aus; den Aufruf selbst
// erzeugt die gelieferte Funktion.
func (s *fnState) methodArgs(call *check.Call, recv Expr, args []ast.Expr, dst *Var) func() {
	m := call.Method
	p := m.Proc
	f := s.l.funcs[p]
	var in []Expr
	if f.Result != nil && !f.Result.Scalar {
		if dst == nil {
			dst = s.temp(p.Sig.Result)
		}
		in = append(in, s.l.addrOf(dst))
		dst = nil
	}
	in = append(in, recv)
	if m.Kind == types.MConstructor {
		vmt := s.l.addrConst(0)
		if call.VMT != nil && call.VMT.HasVMT() {
			vmt = s.l.addrConst(s.l.vmtAddr(call.VMT))
		}
		in = append(in, vmt)
	}
	for i, prm := range p.Sig.Params {
		if prm.HasHigh() {
			in = append(in, s.openParam(args[i], prm)...)
			continue
		}
		in = append(in, s.arg(args[i], prm.Mode, prm.Type))
	}
	if !m.Virtual || call.Static {
		return func() { s.emit(Call{Fn: f, Args: in, Dst: dst, Pos: s.at}) }
	}
	return func() {
		vmt := s.keep(Load{Addr: recv, Off: m.Owner.VMTOffset, Mem: s.l.m.AddrMem})
		s.check(s.l.addrEqz(vmt), ErrObjNotInit)
		idx := s.tempAddr()
		ps := s.l.m.PtrSize
		s.emit(Set{Var: idx, Val: Load{Addr: vmt, Off: 2*ps + ps*int64(m.Slot), Mem: s.l.m.AddrMem}})
		params, results := s.l.m.WasmSig(f)
		s.emit(CallIndirect{Sig: s.l.sig(params, results), Index: Get{Var: idx}, Args: in, Dst: dst, Pos: s.at})
	}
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
	size := s.l.addrConst(pointee(s.typeOf(args[0])))
	p := s.tempAddr()
	s.callRtl("_NewMem", p, size)
	elem := s.typeOf(args[0]).(*types.Pointer).Elem
	if len(args) == 2 {
		// Liefert HeapError 1, bleibt p nil: Die Argumente sind dann
		// ausgewertet, der Rumpf des Konstruktors läuft nicht (wie TP).
		call, cargs := s.ctorCall(args[1])
		ok := s.temp(types.Boolean)
		invoke := s.methodArgs(call, Get{Var: p}, cargs, ok)
		s.ifElse(s.l.addrNeZero(Get{Var: p}), func() {
			s.zeroVMTs(elem, Get{Var: p}, true)
			invoke()
			s.ifElse(Un{Op: EqzI, X: Get{Var: ok}},
				func() {
					s.callRtl("_FreeMem", nil, Get{Var: p}, size)
					s.emit(Set{Var: p, Val: s.l.addrConst(0)})
				},
				func() {})
		}, func() {})
	} else if vmtFields(nil, elem, 0) != nil {
		s.ifElse(s.l.addrNeZero(Get{Var: p}), func() { s.zeroVMTs(elem, Get{Var: p}, false) }, func() {})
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
	if len(args) == 1 { // nil meldet _FreeMem (204)
		s.callRtl("_FreeMem", nil, s.expr(args[0]), s.l.addrConst(pointee(t)))
		return
	}
	p := s.keep(s.expr(args[0]))
	s.check(s.l.addrEqz(p), ErrInvalidPtr)
	call, cargs := s.ctorCall(args[1])
	s.methodInvoke(call, p, cargs, nil)
	size := s.l.addrConst(pointee(t))
	if obj := objectOf(t); obj.HasVMT() {
		size = s.dynSize(p, obj)
	}
	s.callRtl("_FreeMem", nil, p, size)
}

// dynSize liefert die Größe des Objekts an der Adresse obj aus seiner VMT;
// ohne gesetztes VMT-Feld die Größe des statischen Typs t.
func (s *fnState) dynSize(obj Expr, t *types.Object) Expr {
	vmt := s.keep(Load{Addr: obj, Off: t.VMTOffset, Mem: s.l.m.AddrMem})
	r := s.temp(s.l.m.Layout.Cardinal)
	s.emit(Set{Var: r, Val: s.l.addrConst(t.Size())})
	s.ifElse(s.l.addrNeZero(vmt),
		func() { s.emit(Set{Var: r, Val: Load{Addr: vmt, Mem: s.l.m.AddrMem}}) },
		func() {})
	return Get{Var: r}
}

// typeOf übersetzt TypeOf: bei einem Typ die Adresse seiner VMT, bei einer
// Variable den Inhalt ihres VMT-Felds.
func (s *fnState) typeOfObject(e ast.Expr) Expr {
	tv := s.l.info.Types[e]
	obj := tv.Type.(*types.Object)
	if tv.Mode == check.TypeExpr {
		return s.l.addrConst(s.l.vmts[obj])
	}
	return Load{Addr: s.designator(e), Off: obj.VMTOffset, Mem: s.l.m.AddrMem}
}
