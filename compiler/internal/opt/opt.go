// Package opt wendet Optimierungen auf der IR an (Etappe 32): Konstanten-
// faltung und -ausbreitung \u00fcber den Kontrollflussgraphen jeder Funktion,
// dazu Faltung von Verzweigungen mit konstanter Bedingung, algebraische
// Identitäten und Stärkereduzierung (Etappe 32b), Entfernen toter
// Set-Anweisungen und toter Blöcke. Der Pass arbeitet
// nach dem Lowering und vor der Codegenerierung, wirkt also f\u00fcr beide Ziele
// (wasip1 und win32) gleich.
//
// Semantik: Die Faltung bildet die WASM-Ausf\u00fchrung exakt nach (Wrapping bei
// Ganzzahlen, Shift-Z\u00e4hler modulo Wortbreite, Gleitkomma wie IEEE-754).
// Operationen, die in WASM einen Trap ausl\u00f6sen (Division durch 0, MinInt/-1,
// FToInt au\u00dferhalb des Bereichs), werden nicht gefaltet, damit das
// Laufzeitfehler-Verhalten gleich bleibt.
//
// Ausbreitung: Nur skalare Variablen der Funktion selbst, deren Adresse nie
// gebraucht wird (nicht Addressed, nicht Global/Indirect). Solche Variablen
// liegen sp\u00e4testens als WASM-Local vor und sind au\u00dferhalb der Funktion
// (auch \u00fcber Aufrufe, Store oder innere Prozeduren) nicht erreichbar, deshalb
// gen\u00fcgt es, sie bei jeder Set-Anweisung neu zu bewerten.
package opt

import (
	"math"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Optimize faltet Konstanten in allen Funktionen des Moduls. Host-Importe
// (ohne Rumpf) werden \u00fcbersprungen.
func Optimize(m *ir.Module) {
	for _, f := range m.Funcs {
		if len(f.Blocks) == 0 {
			continue
		}
		foldFunc(f)
		cse(f)
		dce(f)
		pruneBlocks(f)
	}
}

// dce entfernt Set-Anweisungen, deren Variable in der Funktion nirgends
// gelesen wird (Get oder Addr; das Ergebnis f.Result gilt als gelesen).
// Ausdrücke sind seiteneffektfrei, das Entfernen ist daher sicher. Läuft bis
// zum Fixpunkt, weil ein entferntes Set ein weiteres Get eliminieren kann.
func dce(f *ir.Func) {
	for changed := true; changed; {
		changed = false
		read := map[*ir.Var]bool{}
		if f.Result != nil {
			read[f.Result] = true
		}
		var walk func(e ir.Expr)
		walk = func(e ir.Expr) {
			switch v := e.(type) {
			case ir.Get:
				read[v.Var] = true
			case ir.Addr:
				read[v.Var] = true
			case ir.Bin:
				walk(v.X)
				walk(v.Y)
			case ir.Un:
				walk(v.X)
			case ir.Load:
				walk(v.Addr)
			case ir.SetCmp:
				walk(v.A)
				walk(v.B)
			}
		}
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				switch s := in.(type) {
				case ir.Set:
					walk(s.Val)
				case ir.Store:
					walk(s.Addr)
					walk(s.Val)
				case ir.Copy:
					walk(s.Dst)
					walk(s.Src)
					walk(s.N)
				case ir.Fill:
					walk(s.Dst)
					walk(s.Val)
					walk(s.N)
				case ir.SetOp:
					walk(s.Dst)
					walk(s.A)
					walk(s.B)
				case ir.Grow:
					walk(s.Pages)
				case ir.Call:
					for _, a := range s.Args {
						walk(a)
					}
				case ir.CallIndirect:
					walk(s.Index)
					for _, a := range s.Args {
						walk(a)
					}
				case ir.HostCall:
					for _, a := range s.Args {
						walk(a)
					}
				}
			}
			switch t := b.Term.(type) {
			case ir.Branch:
				walk(t.Cond)
			case ir.Trap:
				if t.CodeVar != nil {
					read[t.CodeVar] = true
				}
			}
		}
		for _, b := range f.Blocks {
			keep := b.Instrs[:0]
			for _, in := range b.Instrs {
				if s, ok := in.(ir.Set); ok && !read[s.Var] && localTo(f, s.Var) {
					changed = true
					continue
				}
				keep = append(keep, in)
			}
			b.Instrs = keep
		}
	}
}

// localTo berichtet, ob v eine echte Local der Funktion f ist: dort liegen
// nur Variablen, die außer über Get/Set in f nicht erreichbar sind (Globale
// und Addressed werden von anderen Funktionen bzw. über Zeiger gelesen).
func localTo(f *ir.Func, v *ir.Var) bool {
	return v != nil && v.Owner == f && !v.Addressed &&
		v.Storage != ir.Global && v.Storage != ir.Indirect
}

// pruneBlocks entfernt Blöcke, die vom Entry aus nicht erreichbar sind (nach
// der Branch-Faltung können welche übrig bleiben).
func pruneBlocks(f *ir.Func) {
	reach := map[*ir.Block]bool{}
	work := []*ir.Block{f.Entry}
	reach[f.Entry] = true
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		for _, s := range b.Succs() {
			if !reach[s] {
				reach[s] = true
				work = append(work, s)
			}
		}
	}
	blocks := f.Blocks[:0]
	for _, b := range f.Blocks {
		if reach[b] {
			blocks = append(blocks, b)
		}
	}
	f.Blocks = blocks
}

// env ist der bekannte konstante Zustand am Anfang eines Blocks: consts h\u00e4lt
// die Variablen mit bekanntem konstanten Wert, nac die als nicht konstant
// erkannten (Join-Konflikt in Schleifen).
type env struct {
	consts map[*ir.Var]ir.Expr
	nac    map[*ir.Var]bool
}

func newEnv() *env {
	return &env{consts: map[*ir.Var]ir.Expr{}, nac: map[*ir.Var]bool{}}
}

func (e *env) clone() *env {
	c := newEnv()
	for k, v := range e.consts {
		c.consts[k] = v
	}
	for k := range e.nac {
		c.nac[k] = true
	}
	return c
}

func (e *env) equal(o *env) bool {
	if len(e.consts) != len(o.consts) || len(e.nac) != len(o.nac) {
		return false
	}
	for k, v := range e.consts {
		if w, ok := o.consts[k]; !ok || w != v {
			return false
		}
	}
	for k := range e.nac {
		if !o.nac[k] {
			return false
		}
	}
	return true
}

// join vereinigt zwei Zust\u00e4nde (lattice: UNDEF > const > NAC). nil ist UNDEF.
func join(a, b *env) *env {
	if a == nil {
		return b.clone()
	}
	if b == nil {
		return a.clone()
	}
	j := newEnv()
	for k, v := range a.consts {
		if a.nac[k] || b.nac[k] {
			j.nac[k] = true
			continue
		}
		if w, ok := b.consts[k]; ok && w == v {
			j.consts[k] = v
		} else if _, ok := b.consts[k]; !ok {
			j.consts[k] = v // in b UNDEF
		} else {
			j.nac[k] = true
		}
	}
	for k := range a.nac {
		j.nac[k] = true
	}
	for k, v := range b.consts {
		if j.nac[k] {
			continue
		}
		if _, ok := j.consts[k]; !ok {
			j.consts[k] = v // in a UNDEF
		}
	}
	for k := range b.nac {
		j.nac[k] = true
	}
	return j
}

// trackable berichtet, ob die Variable v in der Funktion f konstant
// weiterverfolgt werden darf.
func trackable(f *ir.Func, v *ir.Var) bool {
	return v != nil && v.Scalar && !v.Addressed &&
		v.Storage != ir.Global && v.Storage != ir.Indirect && v.Owner == f
}

// foldFunc faltet eine Funktion in zwei Phasen: Zuerst wird per Worklist der
// konstante Eingangszustand jedes Blocks berechnet (ohne die Anweisungen zu
// ver\u00e4ndern), dann werden die Bl\u00f6cke einmalig mit dem endg\u00fcltigen Zustand
// umgeschrieben. Zweiphasig, weil der Zustand in Schleifen erst NAC werden kann,
// nachdem ein Block bereits besucht wurde.
func foldFunc(f *ir.Func) {
	// Am Funktionsanfang ist jede weiterverfolgte Variable NAC (definiert,
	// aber unbekannter Wert): Parameter kommen vom Aufrufer, Locals sind zu
	// diesem Zeitpunkt noch unbelegt. Erst dadurch wird der Join korrekt.
	entry := newEnv()
	for _, v := range f.Vars {
		if trackable(f, v) {
			entry.nac[v] = true
		}
	}
	in := map[*ir.Block]*env{}
	out := map[*ir.Block]*env{}
	in[f.Entry] = entry
	work := []*ir.Block{f.Entry}
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		e := transfer(f, b, in[b])
		if old := out[b]; old != nil && old.equal(e) {
			continue
		}
		out[b] = e
		for _, s := range b.Succs() {
			j := join(in[s], e)
			if in[s] == nil || !in[s].equal(j) {
				in[s] = j
				work = append(work, s)
			}
		}
	}
	for _, b := range f.Blocks {
		if e, ok := in[b]; ok {
			foldBlock(f, b, e)
		}
	}
}

// transfer berechnet den Ausgangszustand des Blocks, ohne ihn zu ver\u00e4ndern.
func transfer(f *ir.Func, b *ir.Block, in *env) *env {
	e := in.clone()
	for _, in := range b.Instrs {
		if s, ok := in.(ir.Set); ok && trackable(f, s.Var) {
			if c, ok := constOf(foldExpr(f, e, s.Val)); ok {
				e.consts[s.Var] = c
				delete(e.nac, s.Var)
			} else {
				delete(e.consts, s.Var)
				e.nac[s.Var] = true
			}
		}
	}
	return e
}

// foldBlock faltet die Anweisungen des Blocks b und liefert den Zustand am
// Blockende. env ist der Eingangszustand (wird kopiert).
func foldBlock(f *ir.Func, b *ir.Block, in *env) *env {
	e := in.clone()
	instrs := b.Instrs
	for i, in := range instrs {
		switch s := in.(type) {
		case ir.Set:
			v := foldExpr(f, e, s.Val)
			if trackable(f, s.Var) {
				if c, ok := constOf(v); ok {
					e.consts[s.Var] = c
					delete(e.nac, s.Var)
				} else {
					delete(e.consts, s.Var)
					e.nac[s.Var] = true
				}
			}
			instrs[i] = ir.Set{Var: s.Var, Val: v}
		case ir.Store:
			instrs[i] = ir.Store{Addr: foldExpr(f, e, s.Addr), Off: s.Off, Mem: s.Mem, Val: foldExpr(f, e, s.Val)}
		case ir.Copy:
			instrs[i] = ir.Copy{Dst: foldExpr(f, e, s.Dst), Src: foldExpr(f, e, s.Src), N: foldExpr(f, e, s.N)}
		case ir.Fill:
			instrs[i] = ir.Fill{Dst: foldExpr(f, e, s.Dst), Val: foldExpr(f, e, s.Val), N: foldExpr(f, e, s.N)}
		case ir.SetOp:
			instrs[i] = ir.SetOp{Op: s.Op, Dst: foldExpr(f, e, s.Dst), A: foldExpr(f, e, s.A), B: foldExpr(f, e, s.B)}
		case ir.Grow:
			instrs[i] = ir.Grow{Pages: foldExpr(f, e, s.Pages), Dst: s.Dst}
		case ir.Call:
			instrs[i] = ir.Call{Fn: s.Fn, Args: foldExprs(f, e, s.Args), Dst: s.Dst, Pos: s.Pos}
		case ir.CallIndirect:
			instrs[i] = ir.CallIndirect{Sig: s.Sig, Index: foldExpr(f, e, s.Index), Args: foldExprs(f, e, s.Args), Dst: s.Dst, Pos: s.Pos}
		case ir.HostCall:
			instrs[i] = ir.HostCall{Fn: s.Fn, Args: foldExprs(f, e, s.Args), Dst: s.Dst}
		}
	}
	if br, ok := b.Term.(ir.Branch); ok {
		c := foldExpr(f, e, br.Cond)
		if ic, ok := c.(ir.IntConst); ok {
			if ic.V != 0 {
				b.Term = ir.Jump{To: br.Then}
			} else {
				b.Term = ir.Jump{To: br.Else}
			}
		} else {
			b.Term = ir.Branch{Cond: c, Then: br.Then, Else: br.Else}
		}
	}
	return e
}

func foldExprs(f *ir.Func, e *env, xs []ir.Expr) []ir.Expr {
	if len(xs) == 0 {
		return xs
	}
	out := make([]ir.Expr, len(xs))
	for i, x := range xs {
		out[i] = foldExpr(f, e, x)
	}
	return out
}

// constOf liefert die Konstante, wenn e ein konstantes Datum ist.
func constOf(e ir.Expr) (ir.Expr, bool) {
	switch e.(type) {
	case ir.IntConst, ir.Int64Const, ir.FloatConst:
		return e, true
	}
	return nil, false
}

// foldExpr faltet den Ausdruck e mit dem bekannten Zustand e (rekursiv).
func foldExpr(f *ir.Func, e *env, x ir.Expr) ir.Expr {
	switch v := x.(type) {
	case ir.Get:
		if c, ok := e.consts[v.Var]; ok && trackable(f, v.Var) {
			return c
		}
	case ir.Bin:
		a, b := foldExpr(f, e, v.X), foldExpr(f, e, v.Y)
		if c, ok := foldBin(v.Op, a, b); ok {
			return c
		}
		return ir.Bin{Op: v.Op, X: a, Y: b}
	case ir.Un:
		a := foldExpr(f, e, v.X)
		if c, ok := foldUn(v.Op, a); ok {
			return c
		}
		return ir.Un{Op: v.Op, X: a}
	case ir.Load:
		return ir.Load{Addr: foldExpr(f, e, v.Addr), Off: v.Off, Mem: v.Mem}
	}
	return x
}

// pow2k liefert k, wenn v eine Zweierpotenz 2^k ist (v > 0), sonst -1.
func pow2k(v int64) int {
	if v <= 0 || v&(v-1) != 0 {
		return -1
	}
	k := 0
	for 1<<k < v {
		k++
	}
	return k
}

// reduceBin wendet algebraische Identitäten und Stärkereduzierung an
// (x*1 = x, x+0 = x, x*2^k = x shl k, divu 2^k = shr, ...). Liefert false,
// wenn keine Regel greift.
func reduceBin(op ir.Op, x, y ir.Expr) (ir.Expr, bool) {
	b, ok := y.(ir.IntConst)
	if !ok {
		// kommutative Fälle mit konstantem x: x*2^k, x*1
		if a, ok := x.(ir.IntConst); ok {
			switch op {
			case ir.MulI:
				if k := pow2k(int64(a.V)); k >= 0 {
					return ir.Bin{Op: ir.ShlI, X: y, Y: ir.IntConst{V: int32(k)}}, true
				}
				if a.V == 1 {
					return y, true
				}
			}
		}
		return nil, false
	}
	switch op {
	case ir.AddI, ir.OrI, ir.XorI:
		if b.V == 0 {
			return x, true
		}
	case ir.SubI:
		if b.V == 0 {
			return x, true
		}
	case ir.AndI:
		if b.V == 0 {
			return ir.IntConst{V: 0}, true
		}
		if b.V == -1 {
			return x, true
		}
	case ir.MulI:
		if b.V == 0 {
			return ir.IntConst{V: 0}, true
		}
		if b.V == 1 {
			return x, true
		}
		if k := pow2k(int64(b.V)); k >= 0 {
			return ir.Bin{Op: ir.ShlI, X: x, Y: ir.IntConst{V: int32(k)}}, true
		}
	case ir.DivI, ir.DivL:
		if b.V == 1 {
			return x, true
		}
	case ir.DivU:
		if b.V == 1 {
			return x, true
		}
		if k := pow2k(int64(b.V)); k >= 0 { // vorzeichenlos: shr korrekt
			return ir.Bin{Op: ir.ShrI, X: x, Y: ir.IntConst{V: int32(k)}}, true
		}
	case ir.RemI, ir.RemL, ir.RemU:
		if b.V == 1 {
			return ir.IntConst{V: 0}, true
		}
	case ir.MulL:
		if b.V == 1 {
			return x, true
		}
		if k := pow2k(int64(b.V)); k >= 0 {
			return ir.Bin{Op: ir.ShlL, X: x, Y: ir.IntConst{V: int32(k)}}, true
		}
	}
	return nil, false
}

// foldBin faltet einen zweistelligen Operator: erst Identitäten/Stärkereduzierung,
// dann Faltung konstanter Operanden.
func foldBin(op ir.Op, x, y ir.Expr) (ir.Expr, bool) {
	// Sind beide Operanden konstant, zuerst falten (5*4 = 20, nicht shl);
	// sonst Identitäten/Stärkereduzierung.
	if _, ok := constOf(x); !ok {
		if r, ok := reduceBin(op, x, y); ok {
			return r, true
		}
	} else if _, ok := constOf(y); !ok {
		if r, ok := reduceBin(op, x, y); ok {
			return r, true
		}
	}
	switch a := x.(type) {
	case ir.IntConst:
		b, ok := y.(ir.IntConst)
		if !ok {
			return nil, false
		}
		c, ok := foldI32(op, a.V, b.V)
		return ir.IntConst{V: c}, ok
	case ir.Int64Const:
		b, ok := y.(ir.Int64Const)
		if !ok {
			return nil, false
		}
		c, ok := foldI64(op, a.V, b.V)
		if !ok {
			return nil, false
		}
		if op >= ir.EqL && op <= ir.GeL { // Vergleiche liefern i32
			return ir.IntConst{V: int32(c)}, true
		}
		return ir.Int64Const{V: c}, true
	case ir.FloatConst:
		b, ok := y.(ir.FloatConst)
		if !ok {
			return nil, false
		}
		c, ok := foldF64(op, a.V, b.V)
		if !ok {
			return nil, false
		}
		if op >= ir.EqF && op <= ir.GeF { // Vergleiche liefern i32
			return ir.IntConst{V: int32(c)}, true
		}
		return ir.FloatConst{V: c}, true
	}
	return nil, false
}

func b2i(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

// foldI32 faltet eine 32-Bit-Ganzzahloperation mit WASM-Semantik.
func foldI32(op ir.Op, x, y int32) (int32, bool) {
	switch op {
	case ir.AddI:
		return x + y, true
	case ir.SubI:
		return x - y, true
	case ir.MulI:
		return x * y, true
	case ir.DivI:
		if y == 0 || (x == math.MinInt32 && y == -1) {
			return 0, false // Trap in WASM
		}
		return x / y, true
	case ir.RemI:
		if y == 0 || (x == math.MinInt32 && y == -1) {
			return 0, false
		}
		return x % y, true
	case ir.AndI:
		return x & y, true
	case ir.OrI:
		return x | y, true
	case ir.XorI:
		return x ^ y, true
	case ir.ShlI:
		return int32(uint32(x) << (uint32(y) & 31)), true
	case ir.ShrI:
		return int32(uint32(x) >> (uint32(y) & 31)), true
	case ir.EqI:
		return b2i(x == y), true
	case ir.NeI:
		return b2i(x != y), true
	case ir.LtI:
		return b2i(x < y), true
	case ir.LeI:
		return b2i(x <= y), true
	case ir.GtI:
		return b2i(x > y), true
	case ir.GeI:
		return b2i(x >= y), true
	case ir.LtU:
		return b2i(uint32(x) < uint32(y)), true
	case ir.LeU:
		return b2i(uint32(x) <= uint32(y)), true
	case ir.GtU:
		return b2i(uint32(x) > uint32(y)), true
	case ir.GeU:
		return b2i(uint32(x) >= uint32(y)), true
	case ir.DivU:
		if y == 0 {
			return 0, false
		}
		return int32(uint32(x) / uint32(y)), true
	case ir.RemU:
		if y == 0 {
			return 0, false
		}
		return int32(uint32(x) % uint32(y)), true
	}
	return 0, false
}

// foldI64 faltet eine 64-Bit-Ganzzahloperation mit WASM-Semantik.
func foldI64(op ir.Op, x, y int64) (int64, bool) {
	switch op {
	case ir.AddL:
		return x + y, true
	case ir.SubL:
		return x - y, true
	case ir.MulL:
		return x * y, true
	case ir.DivL:
		if y == 0 || (x == math.MinInt64 && y == -1) {
			return 0, false
		}
		return x / y, true
	case ir.RemL:
		if y == 0 || (x == math.MinInt64 && y == -1) {
			return 0, false
		}
		return x % y, true
	case ir.AndL:
		return x & y, true
	case ir.OrL:
		return x | y, true
	case ir.XorL:
		return x ^ y, true
	case ir.ShlL:
		return int64(uint64(x) << (uint64(y) & 63)), true
	case ir.ShrL:
		return int64(uint64(x) >> (uint64(y) & 63)), true
	case ir.EqL:
		return int64(b2i(x == y)), true
	case ir.NeL:
		return int64(b2i(x != y)), true
	case ir.LtL:
		return int64(b2i(x < y)), true
	case ir.LeL:
		return int64(b2i(x <= y)), true
	case ir.GtL:
		return int64(b2i(x > y)), true
	case ir.GeL:
		return int64(b2i(x >= y)), true
	}
	return 0, false
}

// foldF64 faltet eine Gleitkommaoperation (f64) mit IEEE-754-Semantik.
func foldF64(op ir.Op, x, y float64) (float64, bool) {
	switch op {
	case ir.AddF:
		return x + y, true
	case ir.SubF:
		return x - y, true
	case ir.MulF:
		return x * y, true
	case ir.DivF:
		return x / y, true
	case ir.EqF:
		return float64(b2i(x == y)), true
	case ir.NeF:
		return float64(b2i(x != y)), true
	case ir.LtF:
		return float64(b2i(x < y)), true
	case ir.LeF:
		return float64(b2i(x <= y)), true
	case ir.GtF:
		return float64(b2i(x > y)), true
	case ir.GeF:
		return float64(b2i(x >= y)), true
	}
	return 0, false
}

// foldUn faltet einen einstelligen Operator mit konstantem Operanden.
func foldUn(op ir.Op, x ir.Expr) (ir.Expr, bool) {
	switch a := x.(type) {
	case ir.IntConst:
		switch op {
		case ir.EqzI:
			return ir.IntConst{V: b2i(a.V == 0)}, true
		case ir.Ext8:
			return ir.IntConst{V: int32(int8(a.V))}, true
		case ir.Ext16:
			return ir.IntConst{V: int32(int16(a.V))}, true
		case ir.IntToF:
			return ir.FloatConst{V: float64(a.V)}, true
		case ir.ExtS64:
			return ir.Int64Const{V: int64(a.V)}, true
		case ir.ExtU64:
			return ir.Int64Const{V: int64(uint32(a.V))}, true
		}
	case ir.Int64Const:
		switch op {
		case ir.EqzL:
			return ir.IntConst{V: b2i(a.V == 0)}, true
		case ir.WrapL:
			return ir.IntConst{V: int32(a.V)}, true
		case ir.LToF:
			return ir.FloatConst{V: float64(a.V)}, true
		}
	case ir.FloatConst:
		switch op {
		case ir.NegF:
			return ir.FloatConst{V: -a.V}, true
		case ir.AbsF:
			return ir.FloatConst{V: math.Abs(a.V)}, true
		case ir.SqrtF:
			return ir.FloatConst{V: math.Sqrt(a.V)}, true
		case ir.TruncF:
			return ir.FloatConst{V: math.Trunc(a.V)}, true
		case ir.RoundF32:
			return ir.FloatConst{V: float64(float32(a.V))}, true
		case ir.FToInt:
			t := math.Trunc(a.V)
			if math.IsNaN(a.V) || t < math.MinInt32 || t >= 2147483648.0 {
				return nil, false // Trap in WASM
			}
			return ir.IntConst{V: int32(t)}, true
		case ir.FToL:
			t := math.Trunc(a.V)
			if math.IsNaN(a.V) || t < -9223372036854775808.0 || t >= 9223372036854775808.0 {
				return nil, false
			}
			return ir.Int64Const{V: int64(t)}, true
		}
	}
	return nil, false
}
