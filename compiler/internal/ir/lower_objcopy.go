package ir

import (
	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/check"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Kopien von Objekten mit VMT-Feld (Etappe 49). Es gilt: Das VMT-Feld eines
// Objekts beschreibt nie einen größeren Typ als den Speicher, in dem das
// Objekt liegt. Eine Zuweisung kopiert deshalb nur die Felder des Zieltyps
// und lässt das VMT-Feld des Ziels stehen (wie TP 7.0); Wertparameter und
// Funktionsergebnisse bekommen die VMT ihres statischen Typs. Damit ein nie
// konstruiertes Objekt überall am VMT-Feld 0 zu erkennen ist (Runtime error
// 210), setzt der Compiler das Feld in lokalen Variablen, Funktionsergebnissen
// und neuen Heap-Blöcken auf 0. Records und Arrays mit Objekten werden als
// Ganzes kopiert, samt VMT-Feldern.

// vmtObject liefert t als Objekttyp mit VMT-Feld, sonst nil.
func vmtObject(t types.Type) *types.Object {
	if o, ok := t.(*types.Object); ok && o.HasVMT() {
		return o
	}
	return nil
}

// copyFields kopiert die Felder eines Objekts vom Typ t (mit VMT-Feld) von
// src nach dst, ohne das VMT-Feld. dst und src dürfen mehrfach vorkommen
// (keep oder Adresse einer Variable).
func (s *fnState) copyFields(t *types.Object, dst, src Expr) {
	part := func(from, to int64) {
		if to > from {
			s.emit(Copy{Dst: s.l.addrAddConst(dst, from), Src: s.l.addrAddConst(src, from), N: s.l.addrConst(to - from)})
		}
	}
	lo, hi := int64(0), int64(0) // Ende der Felder vor bzw. hinter dem VMT-Feld
	for _, f := range t.Fields {
		if end := f.Offset + f.Type.Size(); f.Offset < t.VMTOffset {
			lo = max(lo, end)
		} else {
			hi = max(hi, end)
		}
	}
	part(0, lo)
	part(t.VMTOffset+s.l.m.PtrSize, hi)
}

// keepAddr ist keep; die Adresse einer Variable bleibt, wie sie ist.
func (s *fnState) keepAddr(a Expr) Expr {
	if _, ok := a.(Addr); ok {
		return a
	}
	return s.keep(a)
}

// setVMT setzt das VMT-Feld des Objekts an der Adresse a auf die VMT von t.
func (s *fnState) setVMT(a Expr, t *types.Object) {
	s.emit(Store{Addr: a, Off: t.VMTOffset, Mem: s.l.m.AddrMem, Val: s.l.addrConst(s.l.vmtAddr(t))})
}

// assignObject weist rhs an ein vorhandenes Objekt vom Typ t an der Adresse
// dst zu. Ein Funktionsergebnis macht ein noch nie konstruiertes Ziel zu
// einem Objekt seines statischen Typs, sofern das Ergebnis eines ist: So ist
// A := Erzeuge(…) ohne A.Init benutzbar.
func (s *fnState) assignObject(t *types.Object, dst Expr, rhs ast.Expr) {
	dst = s.keepAddr(dst)
	src := s.keepAddr(s.addr(rhs))
	s.copyFields(t, dst, src)
	if s.l.info.Types[rhs].Mode == check.Variable {
		return
	}
	vmt := func(a Expr) Expr { return Load{Addr: a, Off: t.VMTOffset, Mem: s.l.m.AddrMem} }
	s.ifElse(s.l.addrEqz(vmt(dst)), func() {
		s.ifElse(s.l.addrNeZero(vmt(src)), func() { s.setVMT(dst, t) }, func() {})
	}, func() {})
}

// newInstance füllt eine neue Instanz vom Typ t an der Adresse dst
// (Wertparameter, Funktionsergebnis): Felder aus src, dazu die VMT von t,
// auch wenn die Quelle nie konstruiert wurde.
func (s *fnState) newInstance(t *types.Object, dst, src Expr) {
	dst, src = s.keepAddr(dst), s.keepAddr(src)
	s.copyFields(t, dst, src)
	s.setVMT(dst, t)
}

// isResult meldet, ob e die Ergebnisvariable Result bezeichnet.
func (s *fnState) isResult(e ast.Expr) bool {
	v, _, ok := s.varSym(e)
	return ok && v.Kind == types.ResultVar
}

// maxVMTStores ist die Zahl der VMT-Felder, ab der zeroVMTs statt einzelner
// Befehle den Bereich bis zum letzten Feld ganz löscht.
const maxVMTStores = 4

// vmtFields hängt die Offsets der VMT-Felder in einem Wert vom Typ t an off
// an, höchstens maxVMTStores+1 (mehr zählt zeroVMTs nicht).
func vmtFields(off []int64, t types.Type, at int64) []int64 {
	var fields []*types.Field
	switch t := t.(type) {
	case *types.Record:
		fields = t.Fields
	case *types.Object:
		fields = t.Fields
		if t.HasVMT() {
			off = append(off, at+t.VMTOffset)
		}
	case *types.Array:
		for i := int64(0); i < t.Len() && len(off) <= maxVMTStores; i++ {
			n := len(off)
			if off = vmtFields(off, t.Elem, at+i*t.Elem.Size()); len(off) == n {
				break // Elemente ohne VMT-Feld
			}
		}
	}
	for _, f := range fields {
		if len(off) > maxVMTStores {
			break
		}
		off = vmtFields(off, f.Type, at+f.Offset)
	}
	return off
}

// zeroVMTs setzt die VMT-Felder im Wert vom Typ t an der Adresse a auf 0, auch
// die von Objekten in Records und Arrays. Der Inhalt ist dabei noch
// unbestimmt, es dürfen also auch andere Bytes gelöscht werden. Mit ctor
// folgt ein Konstruktor für t selbst, er setzt dessen VMT-Feld.
func (s *fnState) zeroVMTs(t types.Type, a Expr, ctor bool) {
	off := vmtFields(nil, t, 0)
	if len(off) > maxVMTStores {
		s.emit(Fill{Dst: a, Val: IntConst{V: 0}, N: s.l.addrConst(t.Size())})
		return
	}
	for _, o := range off {
		if obj := vmtObject(t); ctor && obj != nil && o == obj.VMTOffset {
			continue
		}
		s.emit(Store{Addr: a, Off: o, Mem: s.l.m.AddrMem, Val: s.l.addrConst(0)})
	}
}

// zeroLocals setzt die VMT-Felder der lokalen Variablen und des Ergebnisses
// der Routine p auf 0, bevor sie benutzt werden. Variablen mit Anfangswert
// bekommen ihr VMT-Feld aus der Vorlage (localInits).
func (s *fnState) zeroLocals(p *types.Proc) {
	if p == nil {
		return
	}
	if p.Result != nil && !s.l.vars[p.Result].Scalar {
		s.zeroVMTs(p.Result.Type, s.l.addrOf(s.l.vars[p.Result]), false)
	}
	if p.Scope == nil {
		return
	}
	for _, sym := range p.Scope.Order {
		if v, ok := sym.(*types.Var); ok && v.Kind == types.LocalVar && v.Absolute == nil && v.Val == nil {
			s.zeroVMTs(v.Type, s.l.addrOf(s.l.vars[v]), false)
		}
	}
}
