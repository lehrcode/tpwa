package native

import (
	"cmp"
	"slices"

	"github.com/lehrcode/tpwa/compiler/internal/analysis"
	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Reachable liefert alle vom Eingang von fn aus erreichbaren Blöcke.
func Reachable(fn *ir.Func) map[*ir.Block]bool {
	seen := map[*ir.Block]bool{}
	var visit func(b *ir.Block)
	visit = func(b *ir.Block) {
		if b == nil || seen[b] {
			return
		}
		seen[b] = true
		for _, s := range b.Succs() {
			visit(s)
		}
	}
	visit(fn.Entry)
	return seen
}

// OnlyMarks meldet, ob b außer Markierungen (Line) keine Befehle hat.
func OnlyMarks(b *ir.Block) bool {
	for _, in := range b.Instrs {
		if _, ok := in.(ir.Line); !ok {
			return false
		}
	}
	return true
}

// Rare meldet, ob b selten durchlaufen wird (Etappe 40): Er endet mit einem
// Abbruch (Trap, Unreachable), etwa nach einer Prüfung von IOResult oder
// vor Halt.
func Rare(b *ir.Block) bool {
	switch b.Term.(type) {
	case ir.Trap, ir.Unreachable:
		return true
	}
	return false
}

// RotateLoops dreht Schleifen in der Reihenfolge order so, dass ein
// Durchlauf nur einen Sprung kostet (Etappe 34): Liegt eine Schleife ab
// ihrem Kopf zusammenhängend und endet sie mit dem Sprung zurück zum Kopf,
// kommt der Block mit der Abbruchbedingung (bei while der Kopf, bei for der
// Endvergleich) ans Ende; sein bedingter Sprung führt zurück an den Anfang,
// der Sprung zum Kopf fällt weg. Hinein geht es einmal mit einem Sprung.
// Innere Schleifen zuerst.
func RotateLoops(order []*ir.Block, loops map[*ir.Block]map[*ir.Block]bool, cold func(*ir.Block) bool) {
	heads := make([]*ir.Block, 0, len(loops))
	for h := range loops {
		heads = append(heads, h)
	}
	slices.SortFunc(heads, func(x, y *ir.Block) int { // innere (kleinere) zuerst
		return cmp.Or(cmp.Compare(len(loops[x]), len(loops[y])), cmp.Compare(x.ID, y.ID))
	})
	for _, h := range heads {
		body := loops[h]
		i := slices.Index(order, h)
		if i < 0 {
			continue
		}
		j := i
		for j+1 < len(order) && body[order[j+1]] {
			j++
		}
		if t, ok := order[j].Term.(ir.Jump); !ok || t.To != h || j == i {
			continue
		}
		// Block mit Ausgang aus der Schleife, dessen anderer Nachfolger
		// direkt folgt: der Kopf, sonst der letzte
		k := -1
		for x := i; x < j; x++ {
			br, ok := order[x].Term.(ir.Branch)
			if !ok {
				continue
			}
			next := order[x+1]
			exitsTo := func(out, in *ir.Block) bool { return in == next && !body[out] && !cold(out) }
			if exitsTo(br.Then, br.Else) || exitsTo(br.Else, br.Then) {
				k = x
				if x == i {
					break
				}
			}
		}
		if k < 0 {
			continue
		}
		seg := slices.Concat(order[k+1:j+1], order[i:k+1])
		copy(order[i:], seg)
	}
}

// BlockOrder legt die Reihenfolge der erreichbaren Blöcke fest. Ohne
// Optimierung ist es die der IR; mit Optimierung folgt auf jeden Block
// möglichst ein noch nicht platzierter Nachfolger, damit der Sprung dorthin
// entfällt (Etappe 33). Bei Branch zuerst einer, der in der Schleife bleibt
// (größere Schleifentiefe: das Weiterzählen von for vor dem Ausgang), dann
// einer, der nicht abbricht, dann Then. Nach Switch (Etappe 45) fällt nichts
// durch; es folgt ein Ziel, das in der Schleife bleibt, sonst das erste in
// IR-Reihenfolge (Quelltext). Seltene Blöcke (Rare) kommen in der
// Reihenfolge ihres ersten Auftretens als Nachfolger ans Ende (Etappe 40),
// damit der Normalfall nach einer Prüfung durchfällt.
func BlockOrder(fn *ir.Func, optimize bool) []*ir.Block {
	reach := Reachable(fn)
	var order []*ir.Block
	if !optimize {
		for _, b := range fn.Blocks {
			if reach[b] {
				order = append(order, b)
			}
		}
		return order
	}
	cold := func(b *ir.Block) bool {
		switch b.Term.(type) {
		case ir.Trap, ir.Unreachable:
			return OnlyMarks(b)
		}
		return false
	}
	depth := analysis.LoopDepth(fn)
	placed := map[*ir.Block]bool{}
	free := func(b *ir.Block) bool { return reach[b] && !placed[b] }
	var rare []*ir.Block // seltene Blöcke in der Reihenfolge des Auftretens
	seenRare := map[*ir.Block]bool{}
	noteRare := func(c *ir.Block) {
		if free(c) && Rare(c) && !cold(c) && !seenRare[c] {
			seenRare[c] = true
			rare = append(rare, c)
		}
	}
	index := map[*ir.Block]int{} // Stelle in fn.Blocks
	for i, b := range fn.Blocks {
		index[b] = i
	}
	next := 0 // nächster Kandidat in IR-Reihenfolge
	for b := fn.Entry; b != nil; {
		placed[b] = true
		order = append(order, b)
		var succ *ir.Block
		switch t := b.Term.(type) {
		case ir.Jump:
			// auch zu einem seltenen Block: Der Sprung dorthin entfällt
			if free(t.To) {
				succ = t.To
			}
		case ir.Branch:
			for _, c := range []*ir.Block{t.Then, t.Else} {
				if free(c) && !Rare(c) && (succ == nil || depth[c] > depth[succ]) {
					succ = c
				}
				noteRare(c)
			}
		case ir.Switch:
			succs := b.Succs()
			slices.SortFunc(succs, func(x, y *ir.Block) int { return cmp.Compare(index[x], index[y]) })
			for _, c := range succs {
				if free(c) && !Rare(c) && (succ == nil || depth[c] > depth[succ]) {
					succ = c
				}
				noteRare(c)
			}
		}
		if succ == nil {
			for ; next < len(fn.Blocks); next++ {
				if c := fn.Blocks[next]; free(c) && !Rare(c) {
					succ = c
					break
				}
			}
		}
		b = succ
	}
	for _, b := range rare {
		if free(b) {
			placed[b] = true
			order = append(order, b)
		}
	}
	for _, b := range fn.Blocks {
		if free(b) {
			order = append(order, b)
		}
	}
	RotateLoops(order, analysis.NaturalLoops(fn), cold)
	return order
}
