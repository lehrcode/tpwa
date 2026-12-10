package ir

import (
	"math"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/check"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// Bereichsprüfung ({$R+} bzw. -rangechecks, Etappe 41): für das ganze
// Programm und seine Units, nicht für die Laufzeit (Func.RTL). Geprüft
// werden Array- und String-Indizes sowie Zuweisungen von Ordinalwerten an
// Variablen, Parameter und Ergebnisse, deren Typ den Wert nicht fassen muss
// (Teilbereiche, Aufzählungen, Char, kleinere Ganzzahltypen). Ein Verstoß
// ist Runtime error 201 an der Stelle.

// ErrRange ist der Laufzeitfehler einer Bereichsprüfung.
const ErrRange = 201

// rangeChecks meldet, ob die aktuelle Routine Bereiche prüft.
func (s *fnState) rangeChecks() bool { return s.l.opts.RangeChecks && !s.rtl }

// checkedValue ist value mit Bereichsprüfung für eine Zuweisung an ein Ziel
// vom Typ want: Liegt der Wert von e außerhalb von want, bricht das Programm
// mit 201 ab. Boolesche Typen und Konstanten (die prüft check) bleiben
// ungeprüft.
func (s *fnState) checkedValue(e ast.Expr, want types.Type) Expr {
	from := s.typeOf(e)
	if !s.rangeChecks() || !types.IsOrdinal(want) || !types.IsOrdinal(from) ||
		types.IsBool(want) || types.IsBool(from) || s.l.info.Types[e].Mode == check.Constant {
		return s.value(e, want)
	}
	lo, hi := types.Bounds(want)
	if !s.needsRangeCheck(from, lo, hi, types.IsQWord(want)) {
		return s.value(e, want)
	}
	x := s.checkBounds(s.expr(e), from, lo, hi, types.IsQWord(want))
	return s.coerce(x, from, want)
}

// checkedIndex liefert den Index e eines Arrays mit den Grenzen lo..hi bzw.
// eines Strings (0..Max) als Integer, mit {$R+} geprüft.
func (s *fnState) checkedIndex(e ast.Expr, lo, hi int64) Expr {
	want := s.l.m.Layout.Integer
	if !s.rangeChecks() || s.l.info.Types[e].Mode == check.Constant {
		return s.value(e, want)
	}
	from := s.typeOf(e)
	if !s.needsRangeCheck(from, lo, hi, false) {
		return s.value(e, want)
	}
	x := s.checkBounds(s.expr(e), from, lo, hi, false)
	return s.coerce(x, from, want)
}

// checkedConv prüft einen schon übersetzten Ordinalwert x vom Typ from vor
// der Umwandlung in den Typ want (Read in einen Teilbereich, Chr).
func (s *fnState) checkedConv(x Expr, from, want types.Type) Expr {
	if s.rangeChecks() && types.IsOrdinal(want) && !types.IsBool(want) {
		lo, hi := types.Bounds(want)
		if s.needsRangeCheck(from, lo, hi, types.IsQWord(want)) {
			x = s.checkBounds(x, from, lo, hi, types.IsQWord(want))
		}
	}
	return s.coerce(x, from, want)
}

// needsRangeCheck meldet, ob ein Wert vom Typ from außerhalb von lo..hi
// liegen kann (toQ: das Ziel ist QWord, 0..2⁶⁴−1).
func (s *fnState) needsRangeCheck(from types.Type, lo, hi int64, toQ bool) bool {
	fromQ := types.IsQWord(from)
	flo, fhi := types.Bounds(from)
	switch {
	case toQ:
		return !fromQ && flo < 0
	case fromQ:
		return true // hi < 2⁶⁴−1
	}
	return flo < lo || fhi > hi
}

// checkBounds bricht mit 201 ab, wenn x (vom Typ from) außerhalb von lo..hi
// liegt, und liefert x (in einer Hilfsvariable, falls nötig). Ein Vergleich
// ohne Vorzeichen deckt beide Grenzen ab: x − lo > hi − lo.
func (s *fnState) checkBounds(x Expr, from types.Type, lo, hi int64, toQ bool) Expr {
	x = s.keep(x)
	fromQ := types.IsQWord(from)
	small := x.VT() == I32 && !types.IsLongWord(from) && lo >= math.MinInt32 && hi <= math.MaxInt32
	var fail Expr
	switch {
	case small:
		fail = Bin{Op: GtU, X: Bin{Op: SubI, X: x, Y: IntConst{V: int32(lo)}}, Y: IntConst{V: int32(hi - lo)}}
	default:
		x64 := x
		if x.VT() == I32 {
			if types.IsLongWord(from) {
				x64 = Un{Op: ExtU64, X: x}
			} else {
				x64 = Un{Op: ExtS64, X: x}
			}
		}
		switch {
		case toQ: // aus einem Typ mit Vorzeichen: nur negative Werte fehlen
			fail = Bin{Op: LtL, X: x64, Y: Int64Const{V: 0}}
		case fromQ && lo <= 0: // ohne Vorzeichen: nur die obere Grenze
			fail = Bin{Op: GtUL, X: x64, Y: Int64Const{V: hi}}
		default:
			fail = Bin{Op: GtUL, X: Bin{Op: SubL, X: x64, Y: Int64Const{V: lo}}, Y: Int64Const{V: hi - lo}}
		}
	}
	s.check(fail, ErrRange)
	return x
}

// rangedType meldet Teilbereiche und Aufzählungen: Für sie prüfen Succ,
// Pred, Inc und Dec mit {$R+} das Ergebnis (TP-ANNAHME: TP 6.0 prüft hier
// wie bei einer Zuweisung; bei Ganzzahltypen wäre es ein Überlauf, den erst
// {$Q} aus TP 7 prüft).
func (s *fnState) rangedType(t types.Type) bool {
	if !s.rangeChecks() || types.IsBool(t) || types.Is64BitInt(t) {
		return false
	}
	switch t.(type) {
	case *types.Subrange, *types.Enum:
		return true
	}
	return false
}

// checkedStep prüft das Ergebnis x von Succ, Pred, Inc oder Dec gegen den
// Typ t (nur für rangedType).
func (s *fnState) checkedStep(x Expr, t types.Type) Expr {
	lo, hi := types.Bounds(t)
	return s.checkBounds(x, types.Underlying(t), lo, hi, false)
}
