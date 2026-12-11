package ir

// Simplify räumt den Kontrollfluss einer Routine auf (Etappe 33):
//
//   - Branch mit konstanter Bedingung oder gleichem Ziel in beiden Zweigen
//     und Switch mit lauter gleichen Zielen werden Jump (bei gleichen Zielen
//     nur, wenn die Bedingung nicht abbrechen kann);
//   - Sprünge auf leere Blöcke (nur Markierungen Line, Abschluss Jump) gehen
//     direkt ans Ziel; Zyklen aus leeren Blöcken bleiben stehen;
//   - ein Block mit genau einem Vorgänger, der unbedingt zu ihm springt,
//     wird an diesen angehängt;
//   - unerreichbare Blöcke fallen weg, die übrigen werden neu nummeriert.
//
// Simplify läuft nach PlacePos: Line erzeugt dann keinen Code mehr und darf
// mit ihrem Block verschwinden. Der Eintrittsblock bleibt derselbe.
func Simplify(fn *Func) {
	if fn.Entry == nil {
		return
	}
	for changed := true; changed; {
		changed = false
		for _, b := range fn.Blocks {
			if foldBranch(b) {
				changed = true
			}
		}
		if threadJumps(fn) {
			changed = true
		}
		if mergeBlocks(fn) {
			changed = true
		}
	}
	removeUnreachable(fn)
}

// foldBranch macht aus einem Branch oder Switch mit feststehendem Ziel
// einen Jump.
func foldBranch(b *Block) bool {
	if sw, ok := b.Term.(Switch); ok {
		for _, t := range sw.Targets {
			if t != sw.Default {
				return false
			}
		}
		if exprNeedsPos(sw.Sel) {
			return false
		}
		b.Term = Jump{To: sw.Default}
		return true
	}
	br, ok := b.Term.(Branch)
	if !ok {
		return false
	}
	switch {
	case br.Then == br.Else && !exprNeedsPos(br.Cond):
		b.Term = Jump{To: br.Then}
	default:
		c, ok := constCond(br.Cond)
		if !ok {
			return false
		}
		if c {
			b.Term = Jump{To: br.Then}
		} else {
			b.Term = Jump{To: br.Else}
		}
	}
	return true
}

// emptyJump meldet, ob b nur aus Markierungen und einem Jump besteht.
func emptyJump(b *Block) (*Block, bool) {
	j, ok := b.Term.(Jump)
	if !ok {
		return nil, false
	}
	for _, in := range b.Instrs {
		if _, isLine := in.(Line); !isLine {
			return nil, false
		}
	}
	return j.To, true
}

// final folgt einer Kette leerer Blöcke bis zum ersten nicht leeren (oder
// bis ein Zyklus erreicht ist).
func final(b *Block) *Block {
	seen := map[*Block]bool{}
	for !seen[b] {
		seen[b] = true
		to, ok := emptyJump(b)
		if !ok {
			return b
		}
		b = to
	}
	return b // Zyklus aus leeren Blöcken
}

// threadJumps lenkt Sprünge auf leere Blöcke direkt ans Ziel.
func threadJumps(fn *Func) bool {
	changed := false
	for _, b := range fn.Blocks {
		switch t := b.Term.(type) {
		case Jump:
			if to := final(t.To); to != t.To {
				b.Term = Jump{To: to}
				changed = true
			}
		case Branch:
			then, els := final(t.Then), final(t.Else)
			if then != t.Then || els != t.Else {
				t.Then, t.Else = then, els
				b.Term = t
				changed = true
			}
		case Switch:
			threaded := false
			to := map[*Block]*Block{}
			thread := func(x *Block) *Block {
				f, ok := to[x]
				if !ok {
					f = final(x)
					to[x] = f
				}
				threaded = threaded || f != x
				return f
			}
			for i, x := range t.Targets {
				t.Targets[i] = thread(x)
			}
			t.Default = thread(t.Default)
			if threaded {
				b.Term = t
				changed = true
			}
		}
	}
	return changed
}

// mergeBlocks hängt Blöcke an ihren einzigen Vorgänger an, wenn dieser
// unbedingt zu ihnen springt.
func mergeBlocks(fn *Func) bool {
	changed := false
	reach := reachableBlocks(fn)
	preds := map[*Block][]*Block{}
	for _, b := range fn.Blocks {
		if !reach[b] {
			continue
		}
		for _, s := range b.Succs() {
			preds[s] = append(preds[s], b)
		}
	}
	for _, b := range fn.Blocks {
		if !reach[b] || b == fn.Entry || len(preds[b]) != 1 {
			continue
		}
		p := preds[b][0]
		j, ok := p.Term.(Jump)
		if !ok || j.To != b || p == b {
			continue
		}
		p.Instrs = append(p.Instrs, b.Instrs...)
		p.Term = b.Term
		b.Instrs, b.Term = nil, Unreachable{}
		reach[b] = false
		// Nachfolger von b haben jetzt p als Vorgänger
		for _, s := range p.Succs() {
			for i, q := range preds[s] {
				if q == b {
					preds[s][i] = p
				}
			}
		}
		changed = true
	}
	return changed
}

func reachableBlocks(fn *Func) map[*Block]bool {
	seen := map[*Block]bool{}
	work := []*Block{fn.Entry}
	seen[fn.Entry] = true
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		for _, s := range b.Succs() {
			if !seen[s] {
				seen[s] = true
				work = append(work, s)
			}
		}
	}
	return seen
}

// removeUnreachable entfernt unerreichbare Blöcke und nummeriert neu.
func removeUnreachable(fn *Func) {
	reach := reachableBlocks(fn)
	out := fn.Blocks[:0]
	for _, b := range fn.Blocks {
		if reach[b] {
			b.ID = len(out)
			out = append(out, b)
		}
	}
	for i := len(out); i < len(fn.Blocks); i++ {
		fn.Blocks[i] = nil
	}
	fn.Blocks = out
}

// constCond wertet eine Bedingung aus Konstanten aus: eine Konstante oder
// ein Vergleich zweier Konstanten.
func constCond(e Expr) (val, ok bool) {
	switch e := e.(type) {
	case IntConst:
		return e.V != 0, true
	case Bin:
		x, y, ok := constPair(e.X, e.Y)
		if !ok {
			return false, false
		}
		ux, uy := uint64(x), uint64(y)
		if e.Op >= EqI && e.Op <= GeI || e.Op >= LtU && e.Op <= GeU {
			// 32 Bit: Werte wie in WASM als i32 vergleichen
			x, y = int64(int32(x)), int64(int32(y))
			ux, uy = uint64(uint32(ux)), uint64(uint32(uy))
		}
		switch e.Op {
		case EqI, EqL:
			return x == y, true
		case NeI, NeL:
			return x != y, true
		case LtI, LtL:
			return x < y, true
		case LeI, LeL:
			return x <= y, true
		case GtI, GtL:
			return x > y, true
		case GeI, GeL:
			return x >= y, true
		case LtU, LtUL:
			return ux < uy, true
		case LeU, LeUL:
			return ux <= uy, true
		case GtU, GtUL:
			return ux > uy, true
		case GeU, GeUL:
			return ux >= uy, true
		}
	}
	return false, false
}

func constPair(x, y Expr) (a, b int64, ok bool) {
	switch x := x.(type) {
	case IntConst:
		if y, ok := y.(IntConst); ok {
			return int64(x.V), int64(y.V), true
		}
	case Int64Const:
		if y, ok := y.(Int64Const); ok {
			return x.V, y.V, true
		}
	}
	return 0, 0, false
}
