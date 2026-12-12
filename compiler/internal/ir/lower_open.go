package ir

import (
	"unicode/utf16"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/check"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Offene Array-Parameter (array of T, TP 7, Etappe 46): Übergeben werden
// zwei Werte, die Adresse des ersten Elements und High als Integer. Im Rumpf
// ist der Parameter eine Variable wie ein var-Parameter (Indirect), High eine
// gewöhnliche Wertvariable (lowerer.highs). Wertparameter kopiert der
// Aufgerufene als Erstes auf den Stack (StackCopy).

// openCopies kopiert die offenen Array-Wertparameter der Routine p.
func (s *fnState) openCopies(p *types.Proc) {
	if p == nil {
		return
	}
	for _, prm := range p.Sig.Params {
		oa, open := prm.Type.(*types.OpenArray)
		if !open || prm.Mode != types.ByValue {
			continue
		}
		s.fn.HasStackCopy = true
		s.emit(StackCopy{Var: s.l.vars[prm.Var], N: s.openSize(Get{Var: s.l.highs[prm.Var]}, oa)})
	}
}

// openArg liefert Adresse und High für ein Argument eines offenen
// Array-Parameters (check.openArg).
func (s *fnState) openArg(a ast.Expr, want *types.OpenArray) []Expr {
	n := int64(1)
	if lit, ok := s.l.info.PCharLits[a]; ok { // je Byte ein Element, '' ist #0
		n = int64(len(lit))
		return []Expr{s.l.addrConst(s.l.pchars[lit]), s.l.addrConst(max(n, 1) - 1)}
	}
	if lit, ok := s.l.info.PWideLits[a]; ok { // je UTF-16-Einheit
		n = int64(len(utf16.Encode([]rune(lit))))
		return []Expr{s.l.addrConst(s.l.pwides[lit]), s.l.addrConst(max(n, 1) - 1)}
	}
	tv := s.l.info.Types[a]
	if tv.Type != want.Elem || tv.Mode != check.Variable {
		switch t := tv.Type.(type) {
		case *types.OpenArray: // weiterreichen
			return []Expr{s.place(a), s.openHigh(a)}
		case *types.Array:
			return []Expr{s.designator(a), s.l.addrConst(t.Len() - 1)}
		}
	}
	return []Expr{s.place(a), s.l.addrConst(0)} // ein Element
}

// openHigh liefert High des offenen Array-Parameters a.
func (s *fnState) openHigh(a ast.Expr) Expr {
	v, pos, _ := s.varSym(a)
	s.variable(v, pos)
	h := s.l.highs[v]
	if h.Owner != s.fn {
		h.Addressed = true // Zugriff aus einer inneren Prozedur
	}
	return Get{Var: h}
}

// openSize liefert die Größe eines offenen Arrays in Byte.
func (s *fnState) openSize(high Expr, oa *types.OpenArray) Expr {
	return s.l.addrMulConst(s.l.addrAddConst(high, 1), oa.Elem.Size())
}

// openIndex liefert den Index e in das offene Array a als Integer, mit {$R+}
// gegen High geprüft: ein Vergleich ohne Vorzeichen deckt beide Grenzen ab.
func (s *fnState) openIndex(e, a ast.Expr) Expr {
	want := s.l.m.Layout.Integer
	if !s.rangeChecks() {
		return s.value(e, want)
	}
	from := s.typeOf(e)
	x := s.keep(s.expr(e))
	high := s.openHigh(a)
	op, cmp := GtU, x
	if x.VT() == I64 || high.VT() == I64 {
		op = GtUL
		if x.VT() == I32 {
			ext := ExtS64
			if types.IsLongWord(from) {
				ext = ExtU64
			}
			cmp = Un{Op: ext, X: x}
		}
		if high.VT() == I32 {
			high = Un{Op: ExtS64, X: high}
		}
	}
	s.check(Bin{Op: op, X: cmp, Y: high}, ErrRange)
	return s.coerce(x, from, want)
}
