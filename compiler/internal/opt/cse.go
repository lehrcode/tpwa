package opt

import (
	"fmt"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// cse eliminiert gemeinsame Teilausdrücke (Etappe 32c): Value-Numbering über
// den CFG. avail bildet einen kanonischen Schlüssel eines Ausdrucks auf die
// Variable ab, die seinen Wert hält. Ausdrücke sind seiteneffektfrei, deshalb
// genügt es, bei jeder Wertänderung (Set, Store, Aufruf) die betroffenen
// Einträge zu invalidieren. Wie foldFunc zweiphasig: erst Fixpunkt des
// Verfügbarkeitszustands, dann einmaliges Umschreiben.

// availEntry hält zu einem Ausdruck die Variable mit seinem Wert.
type availEntry struct {
	varr *ir.Var
	expr ir.Expr
}

type avail map[string]availEntry

func (a avail) clone() avail {
	c := make(avail, len(a))
	for k, v := range a {
		c[k] = v
	}
	return c
}

func availEqual(a, b avail) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		w, ok := b[k]
		if !ok || w.varr != v.varr {
			return false
		}
	}
	return true
}

// availJoin: Schnittmenge zweier Verfügbarkeiten (derselbe Schlüssel muss
// auf dieselbe Variable zeigen). nil ist UNDEF.
func availJoin(a, b avail) avail {
	if a == nil {
		return b.clone()
	}
	if b == nil {
		return a.clone()
	}
	j := avail{}
	for k, v := range a {
		if w, ok := b[k]; ok && w.varr == v.varr {
			j[k] = v
		}
	}
	return j
}

// keyOf liefert einen kanonischen Schlüssel für den Ausdruck e. Variablen
// werden über ihre Identität (%p) Schlüssel, nicht über den Namen.
func keyOf(e ir.Expr) string {
	switch v := e.(type) {
	case ir.IntConst:
		return fmt.Sprintf("i%d", v.V)
	case ir.Int64Const:
		return fmt.Sprintf("l%d", v.V)
	case ir.FloatConst:
		return fmt.Sprintf("f%v", v.V)
	case ir.FuncRef:
		return fmt.Sprintf("fn%d", v.Index)
	case ir.Get:
		return fmt.Sprintf("g%p", v.Var)
	case ir.Addr:
		return fmt.Sprintf("a%p", v.Var)
	case ir.FrameBase:
		return fmt.Sprintf("fb%p", v.F)
	case ir.HeapBase:
		return "hb"
	case ir.MemSize:
		return "ms"
	case ir.Bin:
		return "(" + v.Op.String() + " " + keyOf(v.X) + " " + keyOf(v.Y) + ")"
	case ir.Un:
		return "(" + v.Op.String() + " " + keyOf(v.X) + ")"
	case ir.Load:
		return fmt.Sprintf("(load%d %s %d)", v.Mem, keyOf(v.Addr), v.Off)
	case ir.SetCmp:
		return fmt.Sprintf("(setcmp%d %s %s)", v.Op, keyOf(v.A), keyOf(v.B))
	}
	return fmt.Sprintf("%T", e)
}

// registerable: Nur Ausdrücke mit Rechenaufwand werden übernimmt (keine
// Konstanten, Get, Adressen).
func registerable(e ir.Expr) bool {
	switch e.(type) {
	case ir.Bin, ir.Un, ir.Load, ir.SetCmp:
		return true
	}
	return false
}

// mentionsVar berichtet, ob e die Variable v liest (Get oder Addr).
func mentionsVar(e ir.Expr, v *ir.Var) bool {
	switch x := e.(type) {
	case ir.Get:
		return x.Var == v
	case ir.Addr:
		return x.Var == v
	case ir.Bin:
		return mentionsVar(x.X, v) || mentionsVar(x.Y, v)
	case ir.Un:
		return mentionsVar(x.X, v)
	case ir.Load:
		return mentionsVar(x.Addr, v)
	case ir.SetCmp:
		return mentionsVar(x.A, v) || mentionsVar(x.B, v)
	}
	return false
}

// touchesMem berichtet, ob e von Speicher oder Heap abhängt (Load, SetCmp,
// HeapBase, MemSize): nach Store/Copy/Fill/Grow/Aufruf ungültig.
func touchesMem(e ir.Expr) bool {
	switch x := e.(type) {
	case ir.Load, ir.SetCmp, ir.HeapBase, ir.MemSize:
		return true
	case ir.Bin:
		return touchesMem(x.X) || touchesMem(x.Y)
	case ir.Un:
		return touchesMem(x.X)
	}
	return false
}

// addressedVar berichtet, ob e eine Variable liest, die über ihren Zeiger
// veränderlich ist (Addressed oder Global): nach Store/Aufruf ungültig.
func addressedVar(e ir.Expr) bool {
	switch x := e.(type) {
	case ir.Get:
		return x.Var.Addressed || x.Var.Storage == ir.Global
	case ir.Addr:
		return x.Var.Addressed || x.Var.Storage == ir.Global
	case ir.Bin:
		return addressedVar(x.X) || addressedVar(x.Y)
	case ir.Un:
		return addressedVar(x.X)
	case ir.Load:
		return addressedVar(x.Addr)
	case ir.SetCmp:
		return addressedVar(x.A) || addressedVar(x.B)
	}
	return false
}

// drop löscht alle Einträge, auf die keep nicht zutrifft.
func (a avail) drop(keep func(availEntry) bool) {
	for k, v := range a {
		if !keep(v) {
			delete(a, k)
		}
	}
}

// invalidateVar entfernt alle Einträge, die v neu geschrieben bekommen
// (Wert der Variable selbst oder sie als Operand).
func (a avail) invalidateVar(v *ir.Var) {
	a.drop(func(e availEntry) bool {
		return e.varr != v && !mentionsVar(e.expr, v)
	})
}

// invalidateMem entfernt alle speicherabhängigen Einträge.
func (a avail) invalidateMem() {
	a.drop(func(e availEntry) bool { return !touchesMem(e.expr) })
}

// invalidateCall entfernt alles, was ein Aufruf zerstören kann: Speicherzugriffe
// und Variablen mit Adresszugriff (var-Parameter, Globale über Zeiger).
func (a avail) invalidateCall() {
	a.drop(func(e availEntry) bool {
		return !touchesMem(e.expr) && !addressedVar(e.expr)
	})
}

// cse führt die CSE für eine Funktion aus.
func cse(f *ir.Func) {
	in := map[*ir.Block]avail{}
	out := map[*ir.Block]avail{}
	in[f.Entry] = avail{}
	work := []*ir.Block{f.Entry}
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		av := cseTransfer(f, b, in[b], false)
		if old, ok := out[b]; ok && availEqual(old, av) {
			continue
		}
		out[b] = av
		for _, s := range b.Succs() {
			j := availJoin(in[s], av)
			if in[s] == nil || !availEqual(in[s], j) {
				in[s] = j
				work = append(work, s)
			}
		}
	}
	for _, b := range f.Blocks {
		if av, ok := in[b]; ok {
			cseTransfer(f, b, av, true)
		}
	}
}

// subst ersetzt Teilausdrücke durch Get der verfügbaren Variable (bottom-up).
func subst(av avail, e ir.Expr) ir.Expr {
	switch v := e.(type) {
	case ir.Bin:
		x, y := subst(av, v.X), subst(av, v.Y)
		e = ir.Bin{Op: v.Op, X: x, Y: y}
	case ir.Un:
		e = ir.Un{Op: v.Op, X: subst(av, v.X)}
	case ir.Load:
		e = ir.Load{Addr: subst(av, v.Addr), Off: v.Off, Mem: v.Mem}
	case ir.SetCmp:
		e = ir.SetCmp{Op: v.Op, A: subst(av, v.A), B: subst(av, v.B)}
	default:
		return e
	}
	if registerable(e) {
		if t, ok := av[keyOf(e)]; ok {
			return ir.Get{Var: t.varr}
		}
	}
	return e
}

// cseTransfer wendet die CSE auf einen Block an; bei rewrite werden die
// Anweisungen umgeschrieben, sonst nur der Ausgangszustand berechnet.
func cseTransfer(f *ir.Func, b *ir.Block, in avail, rewrite bool) avail {
	av := in.clone()
	instrs := b.Instrs
	for i, in := range instrs {
		switch s := in.(type) {
		case ir.Set:
			// RHS mit den alten Werten substituieren, dann die Zielvariable
			// invalidieren und nur registrieren, wenn der Ausdruck sie nicht
			// selbst nennt (sonst kollidiert der Schlüssel mit dem neuen Wert).
			v := subst(av, s.Val)
			av.invalidateVar(s.Var)
			if registerable(v) && !mentionsVar(v, s.Var) {
				if k := keyOf(v); k != "" {
					if t, ok := av[k]; ok {
						v = ir.Get{Var: t.varr}
					} else {
						av[k] = availEntry{varr: s.Var, expr: v}
					}
				}
			}
			if rewrite {
				instrs[i] = ir.Set{Var: s.Var, Val: v}
			}
		case ir.Store:
			av.invalidateMem()
			av.invalidateCall() // Store über Zeiger kann Addressed-Variablen ändern
			if rewrite {
				instrs[i] = ir.Store{Addr: subst(av, s.Addr), Off: s.Off, Mem: s.Mem, Val: subst(av, s.Val)}
			}
		case ir.Copy:
			av.invalidateMem()
			av.invalidateCall()
			if rewrite {
				instrs[i] = ir.Copy{Dst: subst(av, s.Dst), Src: subst(av, s.Src), N: subst(av, s.N)}
			}
		case ir.Fill:
			av.invalidateMem()
			av.invalidateCall()
			if rewrite {
				instrs[i] = ir.Fill{Dst: subst(av, s.Dst), Val: subst(av, s.Val), N: subst(av, s.N)}
			}
		case ir.SetOp:
			av.invalidateMem()
			av.invalidateCall()
			if rewrite {
				instrs[i] = ir.SetOp{Op: s.Op, Dst: subst(av, s.Dst), A: subst(av, s.A), B: subst(av, s.B)}
			}
		case ir.Grow:
			av.invalidateMem()
			av.invalidateCall()
			if rewrite {
				instrs[i] = ir.Grow{Pages: subst(av, s.Pages), Dst: s.Dst}
			}
		case ir.Call:
			av.invalidateCall()
			if rewrite {
				args := make([]ir.Expr, len(s.Args))
				for j, a := range s.Args {
					args[j] = subst(av, a)
				}
				instrs[i] = ir.Call{Fn: s.Fn, Args: args, Dst: s.Dst, Pos: s.Pos}
			}
		case ir.CallIndirect:
			av.invalidateCall()
			if rewrite {
				args := make([]ir.Expr, len(s.Args))
				for j, a := range s.Args {
					args[j] = subst(av, a)
				}
				instrs[i] = ir.CallIndirect{Sig: s.Sig, Index: subst(av, s.Index), Args: args, Dst: s.Dst, Pos: s.Pos}
			}
		case ir.HostCall:
			av.invalidateCall()
			if rewrite {
				args := make([]ir.Expr, len(s.Args))
				for j, a := range s.Args {
					args[j] = subst(av, a)
				}
				instrs[i] = ir.HostCall{Fn: s.Fn, Args: args, Dst: s.Dst}
			}
		}
	}
	if rewrite {
		if br, ok := b.Term.(ir.Branch); ok {
			b.Term = ir.Branch{Cond: subst(av, br.Cond), Then: br.Then, Else: br.Else}
		}
	}
	return av
}
