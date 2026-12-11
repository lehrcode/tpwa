package codegen

import (
	"fmt"
	"sort"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/wasm"
)

// Strukturierter Kontrollfluss nach N. Ramsey, "Beyond Relooper: Recursive
// Translation of Unstructured Control Flow to Structured Control Flow"
// (ICFP 2022). Voraussetzung ist ein reduzierbarer Graph; das gilt für alle
// Prozeduren ohne goto. Prozeduren mit goto bekommen eine Dispatch-Schleife
// (dispatch.go).

type cfg struct {
	order    []*ir.Block       // umgekehrte Postordnung der erreichbaren Blöcke
	rpo      map[*ir.Block]int // Position in order
	idom     map[*ir.Block]*ir.Block
	children map[*ir.Block][]*ir.Block // Dominatorbaum
	header   map[*ir.Block]bool        // Ziel einer Rückwärtskante
	// merge: braucht einen umschließenden block als Sprungziel (mindestens
	// zwei Vorwärtskanten oder Vorwärtsziel eines Switch)
	merge map[*ir.Block]bool
}

func analyze(entry *ir.Block) *cfg {
	g := &cfg{
		rpo:      map[*ir.Block]int{},
		idom:     map[*ir.Block]*ir.Block{},
		children: map[*ir.Block][]*ir.Block{},
		header:   map[*ir.Block]bool{},
		merge:    map[*ir.Block]bool{},
	}
	// Postordnung per Tiefensuche
	seen := map[*ir.Block]bool{}
	var post []*ir.Block
	var dfs func(b *ir.Block)
	dfs = func(b *ir.Block) {
		seen[b] = true
		for _, s := range b.Succs() {
			if !seen[s] {
				dfs(s)
			}
		}
		post = append(post, b)
	}
	dfs(entry)
	for i := len(post) - 1; i >= 0; i-- {
		g.rpo[post[i]] = len(g.order)
		g.order = append(g.order, post[i])
	}
	preds := map[*ir.Block][]*ir.Block{}
	for _, b := range g.order {
		for _, s := range b.Succs() {
			preds[s] = append(preds[s], b)
		}
	}
	// Dominatoren nach Cooper, Harvey, Kennedy
	g.idom[entry] = entry
	intersect := func(a, b *ir.Block) *ir.Block {
		for a != b {
			for g.rpo[a] > g.rpo[b] {
				a = g.idom[a]
			}
			for g.rpo[b] > g.rpo[a] {
				b = g.idom[b]
			}
		}
		return a
	}
	for changed := true; changed; {
		changed = false
		for _, b := range g.order[1:] {
			var nd *ir.Block
			for _, p := range preds[b] {
				if g.idom[p] == nil {
					continue
				}
				if nd == nil {
					nd = p
				} else {
					nd = intersect(p, nd)
				}
			}
			if g.idom[b] != nd {
				g.idom[b] = nd
				changed = true
			}
		}
	}
	for _, b := range g.order[1:] {
		g.children[g.idom[b]] = append(g.children[g.idom[b]], b)
	}
	// Rückwärtskanten und Zusammenführungen
	for _, b := range g.order {
		forward := 0
		for _, p := range preds[b] {
			if g.rpo[b] <= g.rpo[p] {
				if !g.dominates(b, p) {
					panic(fmt.Sprintf("codegen: irreduzibler Kontrollfluss bei Block %d", b.ID))
				}
				g.header[b] = true
			} else {
				forward++
			}
		}
		g.merge[b] = forward >= 2
	}
	// br_table kennt nur Sprungtiefen: Alle Vorwärtsziele eines Switch
	// brauchen einen block, auch mit nur einem Vorgänger (Etappe 45).
	for _, b := range g.order {
		if _, ok := b.Term.(ir.Switch); ok {
			for _, t := range b.Succs() {
				if g.rpo[t] > g.rpo[b] {
					g.merge[t] = true
				}
			}
		}
	}
	return g
}

func (g *cfg) dominates(a, b *ir.Block) bool {
	for {
		if a == b {
			return true
		}
		if b == g.idom[b] {
			return false
		}
		b = g.idom[b]
	}
}

// Kontexteinträge: umschließende WASM-Konstrukte von innen nach außen.
type ctxKind int

const (
	ctxIf     ctxKind = iota
	ctxLoop           // loop mit Kopf block (Ziel für Rückwärtssprünge)
	ctxBlockF         // block, auf den block folgt (Ziel für Vorwärtssprünge)
)

type ctxEntry struct {
	kind  ctxKind
	block *ir.Block
}

type structurer struct {
	g    *cfg
	code *wasm.Code
	fg   *funcGen
}

func (s *structurer) depth(ctx []ctxEntry, kind ctxKind, b *ir.Block) uint32 {
	for i := len(ctx) - 1; i >= 0; i-- {
		if ctx[i].kind == kind && ctx[i].block == b {
			return uint32(len(ctx) - 1 - i)
		}
	}
	panic("codegen: Sprungziel nicht im Kontext")
}

func push(ctx []ctxEntry, e ctxEntry) []ctxEntry {
	out := make([]ctxEntry, len(ctx)+1)
	copy(out, ctx)
	out[len(ctx)] = e
	return out
}

func (s *structurer) doTree(x *ir.Block, ctx []ctxEntry) {
	var merges []*ir.Block
	for _, c := range s.g.children[x] {
		if s.g.merge[c] {
			merges = append(merges, c)
		}
	}
	sort.Slice(merges, func(i, j int) bool { return s.g.rpo[merges[i]] > s.g.rpo[merges[j]] })
	if s.g.header[x] {
		s.code.Block(wasm.OpLoop, wasm.BlockEmpty)
		s.nodeWithin(x, merges, push(ctx, ctxEntry{ctxLoop, x}))
		s.code.Op(wasm.OpEnd)
		return
	}
	s.nodeWithin(x, merges, ctx)
}

func (s *structurer) nodeWithin(x *ir.Block, merges []*ir.Block, ctx []ctxEntry) {
	if len(merges) > 0 {
		y := merges[0]
		s.code.Block(wasm.OpBlock, wasm.BlockEmpty)
		s.nodeWithin(x, merges[1:], push(ctx, ctxEntry{ctxBlockF, y}))
		s.code.Op(wasm.OpEnd)
		s.doTree(y, ctx)
		return
	}
	for _, in := range x.Instrs {
		s.fg.instr(in)
	}
	switch t := x.Term.(type) {
	case ir.Jump:
		s.doBranch(x, t.To, ctx)
	case ir.Branch:
		s.fg.expr(t.Cond)
		s.code.Block(wasm.OpIf, wasm.BlockEmpty)
		inner := push(ctx, ctxEntry{kind: ctxIf})
		s.doBranch(x, t.Then, inner)
		s.code.Op(wasm.OpElse)
		s.doBranch(x, t.Else, inner)
		s.code.Op(wasm.OpEnd)
	case ir.Switch:
		s.fg.switchTable(t, func(to *ir.Block) uint32 { return s.brDepth(x, to, ctx) })
	case ir.Return:
		s.fg.ret()
	case ir.Unreachable:
		s.code.Op(wasm.OpUnreachable)
	case ir.Trap:
		s.fg.trap(t)
	default:
		panic(fmt.Sprintf("codegen: Block %d ohne Abschluss", x.ID))
	}
}

func (s *structurer) doBranch(from, to *ir.Block, ctx []ctxEntry) {
	if s.g.rpo[to] <= s.g.rpo[from] || s.g.merge[to] {
		s.code.Index(wasm.OpBr, s.brDepth(from, to, ctx))
		return
	}
	s.doTree(to, ctx)
}

// brDepth liefert die Sprungtiefe von from nach to: bei einer
// Rückwärtskante die der loop, sonst die des umschließenden block.
func (s *structurer) brDepth(from, to *ir.Block, ctx []ctxEntry) uint32 {
	if s.g.rpo[to] <= s.g.rpo[from] {
		return s.depth(ctx, ctxLoop, to)
	}
	return s.depth(ctx, ctxBlockF, to)
}

// switchTable übersetzt den Abschluss Switch (Etappe 45) mit br_table;
// depth liefert die Sprungtiefe eines Ziels.
func (fg *funcGen) switchTable(t ir.Switch, depth func(*ir.Block) uint32) {
	c := &fg.code
	if t.Sel.VT() == ir.I64 {
		// br_table nimmt nur i32: erst mit 64 Bit prüfen, dann den
		// Selektor (ein Get ohne Nebenwirkung) noch einmal laden
		sel := func() {
			fg.expr(t.Sel)
			if t.Lo != 0 {
				c.I64Const(t.Lo)
				c.Op(wasm.OpI64Sub)
			}
		}
		sel()
		c.I64Const(int64(len(t.Targets)))
		c.Op(wasm.OpI64GeU)
		c.Index(wasm.OpBrIf, depth(t.Default))
		sel()
		c.Op(wasm.OpI32WrapI64)
	} else {
		fg.expr(t.Sel)
		if t.Lo != 0 {
			c.I32Const(int32(t.Lo))
			c.Op(wasm.OpI32Sub)
		}
	}
	known := map[*ir.Block]uint32{}
	targets := make([]uint32, len(t.Targets))
	for i, b := range t.Targets {
		d, ok := known[b]
		if !ok {
			d = depth(b)
			known[b] = d
		}
		targets[i] = d
	}
	c.BrTable(targets, depth(t.Default))
}
