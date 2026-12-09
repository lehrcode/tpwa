package x86

import "github.com/lehrcode/tpwa/compiler/internal/ir"

// Werte im Block merken (Etappe 34): Nach dem Speichern in eine Variable
// (und nach dem Lesen, solange der Wert unverändert bleibt) weiß der
// Codegenerator, welches freie Register noch ihren Wert hält. Ein weiteres
// Lesen nimmt dann das Register statt des Speichers (gcache für Ganzzahlen
// mit 32 Bit, xcache für Double). Ein Eintrag gilt nur, solange das
// Register frei ist (own/ownX löschen ihn) und nichts die Variable ändern
// kann: kein Speichern in sie, kein Aufruf, kein Schreiben über eine
// Adresse, wenn ihre Adresse genommen wird oder sie global ist. Am Anfang
// eines Blocks gilt der Stand am Ende seines einzigen Vorgängers, sonst
// nichts.
//
// Ein Wert trägt in src die Variable, deren Wert sein Register hält; wer
// das Register verändern darf (toReg, toX, fix …), löscht src. Beim
// Freigeben eines Werts mit src entsteht der Eintrag.

// cacheState ist der Stand der gemerkten Register.
type cacheState struct {
	g, x [8]*ir.Var
}

// cacheable meldet, ob sich der Wert von v in einem Register merken lässt:
// 32-Bit-Ganzzahl oder Double im vollen Speichertyp, im eigenen Frame oder
// global, nicht über einen var-Parameter, keine Registervariable.
func (g *gen) cacheable(v *ir.Var) bool {
	if g.opts.NoOptimize || !v.Scalar || v.Storage == ir.Indirect || g.fr.reg[v] != 0 || g.fr.forward[v] {
		return false
	}
	if v.Storage != ir.Global && v.Owner != g.fn {
		return false
	}
	return v.VT == ir.I32 && v.Mem == ir.MemI32 || v.VT == ir.F64 && v.Mem == ir.MemF64
}

// cached liefert für v ein gemerktes freies Register als neuen Wert (oder
// nil).
func (g *gen) cached(v *ir.Var) *val {
	switch v.VT {
	case ir.I32:
		for r, w := range g.cache.g {
			if w == v && g.regs[r] == nil && g.avail&bit(Reg(r)) != 0 {
				res := g.regVal(Reg(r))
				res.src = v
				return res
			}
		}
	case ir.F64:
		for x, w := range g.cache.x {
			if w == v && g.xregs[x] == nil {
				res := g.newX(XReg(x), ir.F64)
				res.src = v
				return res
			}
		}
	}
	return nil
}

// forget löscht die Einträge für v.
func (g *gen) forget(v *ir.Var) {
	for i := range g.cache.g {
		if g.cache.g[i] == v {
			g.cache.g[i] = nil
		}
		if g.cache.x[i] == v {
			g.cache.x[i] = nil
		}
	}
}

// forgetAll löscht alle Einträge (Aufrufe, Hilfsroutinen).
func (g *gen) forgetAll() { g.cache = cacheState{} }

// forgetAliased löscht die Einträge der Variablen, die ein Schreiben über
// eine Adresse ändern kann: globale und solche, deren Adresse genommen
// wird.
func (g *gen) forgetAliased() {
	for i := range g.cache.g {
		if v := g.cache.g[i]; v != nil && g.aliased(v) {
			g.cache.g[i] = nil
		}
		if v := g.cache.x[i]; v != nil && g.aliased(v) {
			g.cache.x[i] = nil
		}
	}
}

func (g *gen) aliased(v *ir.Var) bool {
	return v.Storage == ir.Global || v.Addressed || g.regs32.AddrTaken(v)
}

// remember merkt beim Freigeben, dass das Register von v den Wert von v.src
// hält.
func (g *gen) remember(v *val) {
	if v.src == nil || v.loc != lReg {
		return
	}
	switch {
	case v.vt == ir.I32 && v.src.VT == ir.I32:
		g.forgetReg(v.r)
		g.cache.g[v.r] = v.src
	case v.vt == ir.F64 && v.src.VT == ir.F64:
		g.cache.x[v.x] = v.src
	}
}

func (g *gen) forgetReg(r Reg) { g.cache.g[r] = nil }

// startCache setzt den Stand am Anfang von b: der am Ende des einzigen
// Vorgängers, wenn dieser schon übersetzt ist, sonst leer.
func (g *gen) startCache(b *ir.Block, ends map[*ir.Block]cacheState, preds map[*ir.Block]int) {
	g.cache = cacheState{}
	if preds[b] != 1 || b == g.fn.Entry {
		return
	}
	for p, st := range ends {
		for _, s := range p.Succs() {
			if s == b {
				g.cache = st
				return
			}
		}
	}
}

// callHelper ruft eine Hilfsroutine; sie verändert Register ohne Besitzer.
func (g *gen) callHelper(name string) {
	g.a.Call(g.helper(name))
	g.forgetAll()
}
