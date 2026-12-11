package codegen

import (
	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/wasm"
)

// Dispatch-Schleife für Prozeduren mit goto (PLAN.md, goto und label): Der
// Rumpf wird nicht strukturiert, sondern als loop mit br_table über eine
// Zustandsvariable $st erzeugt. Jeder Basisblock ist ein Segment; ein
// Sprung setzt $st und springt an den Schleifenkopf. So geht auch
// irreduzibler Kontrollfluss. Die Variablen bleiben, wo layout sie ablegt.
// Bis Etappe 20 übersetzte der Scheduler auch anhaltefähige Prozeduren so
// (docs/etappen.md, Etappe 8 und 21).

// isDispatch meldet, ob eine Funktion als Dispatch-Schleife übersetzt wird.
func isDispatch(f *ir.Func) bool { return f.HasGoto }

// segments liefert die erreichbaren Blöcke als Segmente in Tiefensuche;
// first ordnet jedem Block sein Segment zu. Der Eintrittsblock ist Segment 0.
func segments(f *ir.Func) (segs []*ir.Block, first map[*ir.Block]int) {
	first = map[*ir.Block]int{}
	var visit func(b *ir.Block)
	visit = func(b *ir.Block) {
		first[b] = len(segs)
		segs = append(segs, b)
		for _, s := range b.Succs() {
			if _, ok := first[s]; !ok {
				visit(s)
			}
		}
	}
	visit(f.Entry)
	return segs, first
}

// dispatch erzeugt den Rumpf als Dispatch-Schleife.
func (fg *funcGen) dispatch() {
	c := &fg.code
	segs, first := segments(fg.fn)
	n := len(segs)

	c.I32Const(0)
	c.Index(wasm.OpLocalSet, fg.st)
	c.Block(wasm.OpLoop, wasm.BlockEmpty)
	for i := 0; i < n; i++ {
		c.Block(wasm.OpBlock, wasm.BlockEmpty)
	}
	c.Index(wasm.OpLocalGet, fg.st)
	depths := make([]uint32, n)
	for i := range depths {
		depths[i] = uint32(i)
	}
	c.BrTable(depths, uint32(n-1))

	for k, seg := range segs {
		c.Op(wasm.OpEnd) // schließt Block k; dahinter steht Segment k
		fg.loopDepth = uint32(n - 1 - k)
		fg.segment(seg, first)
	}
	c.Op(wasm.OpEnd) // loop
}

// goSeg springt zum Segment j über den Schleifenkopf.
func (fg *funcGen) goSeg(j int, extra uint32) {
	c := &fg.code
	c.I32Const(int32(j))
	c.Index(wasm.OpLocalSet, fg.st)
	c.Index(wasm.OpBr, fg.loopDepth+extra)
}

func (fg *funcGen) segment(b *ir.Block, first map[*ir.Block]int) {
	c := &fg.code
	for _, in := range b.Instrs {
		fg.instr(in)
	}
	switch t := b.Term.(type) {
	case ir.Jump:
		fg.goSeg(first[t.To], 0)
	case ir.Branch:
		fg.expr(t.Cond)
		c.Block(wasm.OpIf, wasm.BlockEmpty)
		fg.goSeg(first[t.Then], 1)
		c.Op(wasm.OpElse)
		fg.goSeg(first[t.Else], 1)
		c.Op(wasm.OpEnd)
		c.Op(wasm.OpUnreachable)
	case ir.Switch:
		// je Ziel ein kleiner Block, hinter dem der Sprung zum Segment steht
		succs := b.Succs()
		idx := map[*ir.Block]uint32{}
		for i, s := range succs {
			idx[s] = uint32(i)
			c.Block(wasm.OpBlock, wasm.BlockEmpty)
		}
		fg.switchTable(t, func(to *ir.Block) uint32 { return idx[to] })
		for i, s := range succs {
			c.Op(wasm.OpEnd)
			fg.goSeg(first[s], uint32(len(succs)-1-i))
		}
	case ir.Return:
		fg.ret()
	case ir.Trap:
		fg.trap(t)
	default:
		c.Op(wasm.OpUnreachable)
	}
}
