package ir

import (
	"math"
	"strings"
	"testing"
)

// switchFunc baut eine Routine, deren Eintritt mit Switch über sel endet:
// drei Zweige für 10, 11 und 13, Default für den Rest.
func switchFunc(sel func(p *Var) Expr) (f *Func, p *Var, arms [3]*Block, def *Block) {
	f, p = newTestFunc("f")
	f.Entry = f.NewBlock()
	for i := range arms {
		arms[i] = f.NewBlock()
		arms[i].Instrs = []Instr{line(10 + i), unsafeStore(p)}
		arms[i].Term = Return{}
	}
	def = f.NewBlock()
	def.Term = Return{}
	f.Entry.Term = Switch{Sel: sel(p), Lo: 10, Targets: []*Block{arms[0], arms[1], def, arms[2]}, Default: def}
	return f, p, arms, def
}

func getVar(p *Var) Expr { return Get{Var: p} }

func TestSwitchSuccs(t *testing.T) {
	f, _, arms, def := switchFunc(getVar)
	got := f.Entry.Succs()
	want := []*Block{arms[0], arms[1], arms[2], def}
	if len(got) != len(want) {
		t.Fatalf("%d Nachfolger, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Nachfolger %d: b%d, want b%d", i, got[i].ID, want[i].ID)
		}
	}
	if s := f.Entry.Term.String(); !strings.HasSuffix(s, " 10:b1 11:b2 13:b3 else b4") {
		t.Errorf("String: %q", s)
	}
}

func TestSimplifySwitchThread(t *testing.T) {
	f, p, arms, def := switchFunc(getVar)
	// Zweig 1 ist leer und springt zu Zweig 2, der Default zu einem Block
	arms[0].Instrs, arms[0].Term = []Instr{line(3)}, Jump{To: arms[1]}
	end := f.NewBlock()
	end.Instrs = []Instr{unsafeStore(p)}
	end.Term = Return{}
	def.Term = Jump{To: end}
	Simplify(f)
	sw, ok := f.Entry.Term.(Switch)
	if !ok {
		t.Fatalf("kein Switch:\n%s", f)
	}
	for i, want := range []*Block{arms[1], arms[1], end, arms[2]} {
		if sw.Targets[i] != want {
			t.Errorf("Ziel %d: b%d, want b%d", i, sw.Targets[i].ID, want.ID)
		}
	}
	if sw.Default != end || len(f.Blocks) != 4 {
		t.Errorf("Default b%d, %d Blöcke:\n%s", sw.Default.ID, len(f.Blocks), f)
	}
}

// Führen alle Ziele zum selben Block, wird Switch zu Jump, außer der
// Selektor kann abbrechen.
func TestSimplifySwitchSame(t *testing.T) {
	for _, tt := range []struct {
		sel  func(p *Var) Expr
		keep bool
	}{
		{getVar, false},
		{func(p *Var) Expr { return Load{Addr: Get{Var: p}, Mem: MemI32} }, true},
	} {
		f, _, arms, def := switchFunc(tt.sel)
		for _, a := range arms {
			a.Instrs, a.Term = nil, Jump{To: def}
		}
		Simplify(f)
		if _, ok := f.Entry.Term.(Switch); ok != tt.keep {
			t.Errorf("Switch geblieben: %v, want %v\n%s", ok, tt.keep, f)
		}
	}
}

// Der Selektor braucht nur dann eine Stelle, wenn er abbrechen kann; jedes
// Ziel bekommt seine eigene.
func TestPlacePosSwitch(t *testing.T) {
	for _, tt := range []struct {
		sel  func(p *Var) Expr
		want []int
	}{
		{getVar, nil},
		{func(p *Var) Expr { return Bin{Op: DivI, X: IntConst{V: 1}, Y: Get{Var: p}} }, []int{2}},
	} {
		f, _, arms, _ := switchFunc(tt.sel)
		f.Entry.Instrs = []Instr{line(2)}
		m := &Module{Funcs: []*Func{f}}
		PlacePos(m, keepsAll, PosOptions{Optimize: true})
		if got := setPosLines(m, f.Entry); !equalInts(got, tt.want) {
			t.Errorf("Eintritt: SetPos in Zeilen %v, want %v\n%s", got, tt.want, f)
		}
		for i, a := range arms {
			if got := setPosLines(m, a); !equalInts(got, []int{10 + i}) {
				t.Errorf("Zweig %d: SetPos in Zeilen %v\n%s", i, got, f)
			}
		}
	}
}

func TestPlanSwitch(t *testing.T) {
	// key wie für LongInt: Vorzeichenbit gekippt
	rng := func(arm int, lo, hi int64) caseRange {
		return caseRange{arm: arm, lo: lo, key: uint64(lo) ^ 1<<63, keyHi: uint64(hi) ^ 1<<63}
	}
	for _, tt := range []struct {
		name string
		ls   []caseRange
		lo   int64
		arms []int // nil: Vergleichskette
	}{
		{"leer", nil, 0, nil},
		{"drei", []caseRange{rng(0, 1, 1), rng(1, 2, 2), rng(2, 3, 3)}, 0, nil},
		{"vier", []caseRange{rng(0, 4, 4), rng(1, 2, 2), rng(2, 3, 3), rng(3, -1, -1)}, -1, []int{3, -1, -1, 1, 2, 0}},
		{"erster Zweig gewinnt", []caseRange{rng(0, 2, 3), rng(1, 1, 4), rng(2, 4, 4), rng(3, 5, 5)}, 1, []int{1, 0, 0, 1, 3}},
		{"zu verstreut", []caseRange{rng(0, 0, 0), rng(1, 1, 1), rng(2, 2, 2), rng(3, 16, 16)}, 0, nil},
		{"mehrfach zählt einmal", []caseRange{rng(0, 0, 0), rng(1, 0, 0), rng(2, 0, 0), rng(3, 8, 8)}, 0, nil},
		{"breit", []caseRange{rng(0, 0, 100), rng(1, 101, 200), rng(2, 201, 256), rng(3, 257, 257)}, 0, nil},
		{"ganzer Wertebereich", []caseRange{rng(0, math.MinInt64, math.MaxInt64), rng(1, 1, 1), rng(2, 2, 2), rng(3, 3, 3)}, 0, nil},
	} {
		p, ok := planSwitch(tt.ls)
		if ok != (tt.arms != nil) {
			t.Errorf("%s: Tabelle %v", tt.name, ok)
			continue
		}
		if ok && (p.lo != tt.lo || !equalInts(p.arms, tt.arms)) {
			t.Errorf("%s: ab %d %v, want ab %d %v", tt.name, p.lo, p.arms, tt.lo, tt.arms)
		}
	}
}
