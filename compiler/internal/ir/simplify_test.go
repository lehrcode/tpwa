package ir

import "testing"

func TestSimplifyChain(t *testing.T) {
	// b0 → b1 (leer, nur Line) → b2 (leer) → b3 (Befehl, Return)
	f, p := newTestFunc("f")
	f.Entry = f.NewBlock()
	b1, b2, b3 := f.NewBlock(), f.NewBlock(), f.NewBlock()
	f.Entry.Instrs = []Instr{unsafeStore(p)}
	f.Entry.Term = Branch{Cond: Get{Var: p}, Then: b1, Else: b3}
	b1.Instrs = []Instr{line(4)}
	b1.Term = Jump{To: b2}
	b2.Term = Jump{To: b3}
	b3.Instrs = []Instr{unsafeStore(p)}
	b3.Term = Return{}
	Simplify(f)
	// beide Zweige führen nach b3, die Bedingung kann nicht abbrechen
	if len(f.Blocks) != 1 {
		t.Fatalf("%d Blöcke, want 1:\n%s", len(f.Blocks), f)
	}
	if len(f.Entry.Instrs) != 2 || f.Entry.Term != (Return{}) {
		t.Errorf("nicht zusammengefasst:\n%s", f)
	}
}

// Gleiche Ziele, aber die Bedingung kann abbrechen: Branch bleibt.
func TestSimplifySameTargetNeedsPos(t *testing.T) {
	f, p := newTestFunc("f")
	f.Entry = f.NewBlock()
	b1 := f.NewBlock()
	f.Entry.Term = Branch{Cond: Load{Addr: Get{Var: p}, Mem: MemI32}, Then: b1, Else: b1}
	b1.Term = Return{}
	Simplify(f)
	if _, ok := f.Entry.Term.(Branch); !ok {
		t.Errorf("Branch entfernt:\n%s", f)
	}
}

func TestSimplifyConstBranch(t *testing.T) {
	for _, tt := range []struct {
		cond Expr
		then bool
	}{
		{IntConst{V: 1}, true},
		{IntConst{V: 0}, false},
		{Bin{Op: LeI, X: IntConst{V: 1}, Y: IntConst{V: 10}}, true},
		{Bin{Op: GeI, X: IntConst{V: -1}, Y: IntConst{V: 0}}, false},
		{Bin{Op: GeU, X: IntConst{V: -1}, Y: IntConst{V: 0}}, true},
		{Bin{Op: LtL, X: Int64Const{V: -5}, Y: Int64Const{V: 3}}, true},
		{Bin{Op: LtUL, X: Int64Const{V: -5}, Y: Int64Const{V: 3}}, false},
	} {
		f, p := newTestFunc("f")
		f.Entry = f.NewBlock()
		then, els := f.NewBlock(), f.NewBlock()
		f.Entry.Term = Branch{Cond: tt.cond, Then: then, Else: els}
		then.Instrs = []Instr{Set{Var: p, Val: IntConst{V: 1}}}
		then.Term = Return{}
		els.Instrs = []Instr{Set{Var: p, Val: IntConst{V: 2}}}
		els.Term = Return{}
		Simplify(f)
		want := 2
		if tt.then {
			want = 1
		}
		if len(f.Blocks) != 1 || len(f.Entry.Instrs) != 1 || f.Entry.Instrs[0].(Set).Val.(IntConst).V != int32(want) {
			t.Errorf("%s: falscher Zweig:\n%s", tt.cond, f)
		}
	}
}

// Ein Zyklus aus leeren Blöcken (goto-Endlosschleife) bleibt stehen.
func TestSimplifyEmptyCycle(t *testing.T) {
	f, _ := newTestFunc("f")
	f.Entry = f.NewBlock()
	a, b := f.NewBlock(), f.NewBlock()
	f.Entry.Term = Jump{To: a}
	a.Term = Jump{To: b}
	b.Term = Jump{To: a}
	Simplify(f)
	seen := map[*Block]bool{}
	for b := f.Entry; !seen[b]; {
		seen[b] = true
		j, ok := b.Term.(Jump)
		if !ok {
			t.Fatalf("Zyklus aufgelöst:\n%s", f)
		}
		b = j.To
	}
}

// Schleife: Kopf mit Bedingung, Rumpf, Rücksprung; nichts darf verloren
// gehen, der Rumpf wird nicht an den Kopf gehängt (zwei Vorgänger).
func TestSimplifyLoop(t *testing.T) {
	f, p := newTestFunc("f")
	f.Entry = f.NewBlock()
	head, body, exit := f.NewBlock(), f.NewBlock(), f.NewBlock()
	f.Entry.Term = Jump{To: head}
	head.Term = Branch{Cond: Get{Var: p}, Then: body, Else: exit}
	body.Instrs = []Instr{Set{Var: p, Val: IntConst{V: 0}}}
	body.Term = Jump{To: head}
	exit.Term = Return{}
	Simplify(f)
	if len(f.Blocks) != 4 {
		t.Errorf("%d Blöcke, want 4:\n%s", len(f.Blocks), f)
	}
	for i, b := range f.Blocks {
		if b.ID != i {
			t.Errorf("Block %d hat ID %d", i, b.ID)
		}
	}
}

// Unerreichbare Blöcke fallen weg.
func TestSimplifyUnreachable(t *testing.T) {
	f, p := newTestFunc("f")
	f.Entry = f.NewBlock()
	dead := f.NewBlock()
	f.Entry.Term = Return{}
	dead.Instrs = []Instr{Set{Var: p, Val: IntConst{V: 0}}}
	dead.Term = Return{}
	Simplify(f)
	if len(f.Blocks) != 1 {
		t.Errorf("%d Blöcke:\n%s", len(f.Blocks), f)
	}
}
