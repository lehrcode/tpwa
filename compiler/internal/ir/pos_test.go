package ir

import (
	"strings"
	"testing"
)

// Bausteine für kleine Graphen

func line(n int) Line { return Line{Pos: Pos{Line: n}} }

// unsafeStore schreibt über einen Zeiger (braucht eine Stelle).
func unsafeStore(p *Var) Store {
	return Store{Addr: Get{Var: p}, Mem: MemI32, Val: IntConst{V: 1}}
}

func newTestFunc(name string) (*Func, *Var) {
	f := &Func{Name: name, Pos: Pos{Line: 1}}
	p := f.NewVar(&Var{Name: "p", Scalar: true, VT: I32, Mem: MemI32, Param: -1})
	return f, p
}

func rtlFunc(name string) *Func {
	f := &Func{Name: name, RTL: true}
	f.Entry = f.NewBlock()
	f.Entry.Term = Return{}
	return f
}

// setPosLines liefert die Zeilen der SetPos-Befehle von b, zur Prüfung.
func setPosLines(m *Module, b *Block) []int {
	var out []int
	for _, in := range b.Instrs {
		if sp, ok := in.(SetPos); ok {
			out = append(out, m.Positions[sp.ID-1].Pos.Line)
		}
	}
	return out
}

func keepsAll(f *Func) bool  { return true }
func keepsNone(f *Func) bool { return false }

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestPlacePosStraight(t *testing.T) {
	rtl := rtlFunc("rtl")
	tests := []struct {
		name  string
		build func(p *Var, own *Func) []Instr
		keeps func(*Func) bool
		want  []int
	}{
		{"ohne Bedarf", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Set{Var: p, Val: IntConst{V: 1}}}
		}, keepsAll, nil},
		{"zwei Anweisungen in einer Zeile", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), unsafeStore(p), line(2), unsafeStore(p)}
		}, keepsAll, []int{2}},
		{"zwei Zeilen", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), unsafeStore(p), line(3), unsafeStore(p)}
		}, keepsAll, []int{2, 3}},
		{"Bedarf erst in der zweiten Zeile", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Set{Var: p, Val: IntConst{V: 1}}, line(3), unsafeStore(p)}
		}, keepsAll, []int{3}},
		{"eigene Routine", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Call{Fn: own, Pos: Pos{Line: 2}}, unsafeStore(p)}
		}, keepsAll, []int{2, 2}},
		{"Laufzeit ohne Änderung der Stelle", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Call{Fn: rtl, Pos: Pos{Line: 2}}, unsafeStore(p)}
		}, keepsAll, []int{2}},
		{"Laufzeit mit Änderung der Stelle", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Call{Fn: rtl, Pos: Pos{Line: 2}}, unsafeStore(p)}
		}, keepsNone, []int{2, 2}},
		{"Aufruf ohne folgenden Bedarf", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Call{Fn: own, Pos: Pos{Line: 2}}, line(3), Set{Var: p, Val: IntConst{V: 1}}}
		}, keepsAll, []int{2}},
		{"ruhiger Import", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), HostCall{Fn: &Host{Quiet: true}}, unsafeStore(p)}
		}, keepsAll, []int{2}},
		{"Import mit Rückruf", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), HostCall{Fn: &Host{}}, unsafeStore(p)}
		}, keepsAll, []int{2, 2}},
		{"Division", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Set{Var: p, Val: Bin{Op: DivI, X: Get{Var: p}, Y: Get{Var: p}}}}
		}, keepsAll, []int{2}},
		{"Division durch eine Konstante", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Set{Var: p, Val: Bin{Op: DivI, X: Get{Var: p}, Y: IntConst{V: 3}}},
				line(3), Set{Var: p, Val: Bin{Op: RemL, X: Get{Var: p}, Y: Int64Const{V: 100000}}},
				line(4), Set{Var: p, Val: Bin{Op: DivUL, X: Get{Var: p}, Y: Int64Const{V: -1}}}}
		}, keepsAll, nil},
		{"Division durch -1 und 0", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Set{Var: p, Val: Bin{Op: DivI, X: Get{Var: p}, Y: IntConst{V: -1}}},
				line(3), Set{Var: p, Val: Bin{Op: RemU, X: Get{Var: p}, Y: IntConst{V: 0}}}}
		}, keepsAll, []int{2, 3}},
		{"Zugriff auf eine Variable mit festem Versatz", func(p *Var, own *Func) []Instr {
			return []Instr{line(2), Store{Addr: Bin{Op: AddI, X: Addr{Var: p}, Y: IntConst{V: 4}}, Mem: MemI32, Val: IntConst{V: 1}}}
		}, keepsAll, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, p := newTestFunc("f")
			own, _ := newTestFunc("own")
			own.Entry = own.NewBlock()
			own.Entry.Term = Return{}
			f.Entry = f.NewBlock()
			f.Entry.Instrs = tt.build(p, own)
			f.Entry.Term = Return{}
			m := &Module{Funcs: []*Func{f}}
			PlacePos(m, tt.keeps, PosOptions{Optimize: true})
			if got := setPosLines(m, f.Entry); !equalInts(got, tt.want) {
				t.Errorf("SetPos in Zeilen %v, want %v\n%s", got, tt.want, f)
			}
		})
	}
}

// Wege mit verschiedenen Stellen treffen sich vor einem Bedarf: Die Stelle
// wird am Ende der Vorgänger gesetzt.
func TestPlacePosMergeConflict(t *testing.T) {
	f, p := newTestFunc("f")
	f.Entry = f.NewBlock()
	a, b, c := f.NewBlock(), f.NewBlock(), f.NewBlock()
	f.Entry.Term = Branch{Cond: Get{Var: p}, Then: a, Else: b}
	own, _ := newTestFunc("own")
	a.Instrs = []Instr{line(2), Call{Fn: own, Pos: Pos{Line: 2}}}
	a.Term = Jump{To: c}
	b.Instrs = []Instr{line(3), Call{Fn: own, Pos: Pos{Line: 3}}}
	b.Term = Jump{To: c}
	c.Instrs = []Instr{unsafeStore(p)}
	c.Term = Return{}
	m := &Module{Funcs: []*Func{f}}
	PlacePos(m, keepsAll, PosOptions{Optimize: true})
	for _, tt := range []struct {
		b    *Block
		want []int
	}{{a, []int{2, 2}}, {b, []int{3, 3}}, {c, nil}} {
		if got := setPosLines(m, tt.b); !equalInts(got, tt.want) {
			t.Errorf("b%d: SetPos in Zeilen %v, want %v\n%s", tt.b.ID, got, tt.want, f)
		}
	}
	// Die Stelle wird vor dem Sprung gesetzt, nach dem Aufruf.
	if _, ok := a.Instrs[len(a.Instrs)-1].(SetPos); !ok {
		t.Errorf("b%d endet nicht mit SetPos:\n%s", a.ID, f)
	}
}

// Gleiche Stelle auf beiden Wegen: nichts zu setzen.
func TestPlacePosMergeSame(t *testing.T) {
	f, p := newTestFunc("f")
	f.Entry = f.NewBlock()
	a, b, c := f.NewBlock(), f.NewBlock(), f.NewBlock()
	f.Entry.Instrs = []Instr{line(2), unsafeStore(p)}
	f.Entry.Term = Branch{Cond: Get{Var: p}, Then: a, Else: b}
	a.Term = Jump{To: c}
	b.Term = Jump{To: c}
	c.Instrs = []Instr{unsafeStore(p)}
	c.Term = Return{}
	m := &Module{Funcs: []*Func{f}}
	PlacePos(m, keepsAll, PosOptions{Optimize: true})
	if got := setPosLines(m, f.Entry); !equalInts(got, []int{2}) {
		t.Errorf("Eintritt: %v\n%s", got, f)
	}
	for _, blk := range []*Block{a, b, c} {
		if got := setPosLines(m, blk); got != nil {
			t.Errorf("b%d: unerwartet %v\n%s", blk.ID, got, f)
		}
	}
}

// Schleifenkopf mit eigener Markierung: Die Bedingung braucht die Stelle des
// Kopfs, auch wenn der Rumpf mit einem Aufruf endet.
func TestPlacePosLoopHead(t *testing.T) {
	f, p := newTestFunc("f")
	own, _ := newTestFunc("own")
	f.Entry = f.NewBlock()
	head, body, exit := f.NewBlock(), f.NewBlock(), f.NewBlock()
	f.Entry.Instrs = []Instr{line(2)}
	f.Entry.Term = Jump{To: head}
	head.Instrs = []Instr{line(2)}
	head.Term = Branch{Cond: Load{Addr: Get{Var: p}, Mem: MemI32}, Then: body, Else: exit}
	body.Instrs = []Instr{line(3), Call{Fn: own, Pos: Pos{Line: 3}}}
	body.Term = Jump{To: head}
	exit.Term = Return{}
	m := &Module{Funcs: []*Func{f}}
	PlacePos(m, keepsAll, PosOptions{Optimize: true})
	if got := setPosLines(m, head); !equalInts(got, []int{2}) {
		t.Errorf("Kopf: %v\n%s", got, f)
	}
	if got := setPosLines(m, body); !equalInts(got, []int{3}) {
		t.Errorf("Rumpf: %v\n%s", got, f)
	}
}

// Ohne Optimierung: an jeder Anweisung und nach jedem Aufruf.
func TestPlacePosNoOptimize(t *testing.T) {
	f, p := newTestFunc("f")
	own, _ := newTestFunc("own")
	f.Entry = f.NewBlock()
	f.Entry.Instrs = []Instr{line(2), Set{Var: p, Val: IntConst{V: 1}}, line(3), Call{Fn: own, Pos: Pos{Line: 3}},
		HostCall{Fn: &Host{Quiet: true}, Pos: Pos{Line: 3}}}
	f.Entry.Term = Return{}
	m := &Module{Funcs: []*Func{f}}
	PlacePos(m, keepsAll, PosOptions{})
	if got := setPosLines(m, f.Entry); !equalInts(got, []int{2, 3, 3, 3}) {
		t.Errorf("SetPos in Zeilen %v\n%s", got, f)
	}
}

// Nummern in der Reihenfolge des ersten Auftretens, Trap und Deklaration
// bekommen eigene.
func TestPlacePosIDs(t *testing.T) {
	f, p := newTestFunc("f")
	f.Entry = f.NewBlock()
	trap, ok := f.NewBlock(), f.NewBlock()
	f.Entry.Instrs = []Instr{line(5), unsafeStore(p)}
	f.Entry.Term = Branch{Cond: Get{Var: p}, Then: trap, Else: ok}
	trap.Term = Trap{Code: 200, Pos: Pos{Line: 5}}
	ok.Instrs = []Instr{line(6), unsafeStore(p)}
	ok.Term = Return{}
	rtl := rtlFunc("rtl")
	rtlTrap := rtl.NewBlock()
	rtlTrap.Term = Trap{Code: 203, KeepPos: true}
	m := &Module{Funcs: []*Func{f, rtl}}
	PlacePos(m, keepsAll, PosOptions{Optimize: true})
	if f.PosID != 1 || rtl.PosID != 0 {
		t.Errorf("PosID f %d, rtl %d", f.PosID, rtl.PosID)
	}
	if got := trap.Term.(Trap).PosID; got != 2 {
		t.Errorf("Trap.PosID %d, want 2 (gleich der Stelle von Zeile 5)", got)
	}
	if rtlTrap.Term.(Trap).PosID != 0 {
		t.Error("Trap der Laufzeit mit Stellennummer")
	}
	var lines []string
	for _, e := range m.Positions {
		lines = append(lines, e.Func.Name+":"+itoa(e.Pos.Line))
	}
	if got := strings.Join(lines, " "); got != "f:1 f:5 f:6" {
		t.Errorf("Stellen %s", got)
	}
}

// Mit HardwarePC braucht die 64-Bit-Division eine vorgemerkte Stelle nur
// ohne InlineDiv64 (Hilfsroutine unter win32) und nur, wenn sie abbrechen
// kann (Etappe 40).
func TestPlacePosDiv64(t *testing.T) {
	for _, tt := range []struct {
		name   string
		inline bool
		y      Expr
		want   []int
	}{
		{"win32 Variable", false, Get{}, []int{2}},
		{"win32 Konstante", false, Int64Const{V: 7}, nil},
		{"win32 -1", false, Int64Const{V: -1}, []int{2}},
		{"win64 Variable", true, Get{}, nil},
		{"win64 -1", true, Int64Const{V: -1}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f, p := newTestFunc("f")
			y := tt.y
			if g, ok := y.(Get); ok && g.Var == nil {
				y = Get{Var: p}
			}
			f.Entry = f.NewBlock()
			f.Entry.Instrs = []Instr{line(2), Set{Var: p, Val: Bin{Op: DivL, X: Get{Var: p}, Y: y}}}
			f.Entry.Term = Return{}
			m := &Module{Funcs: []*Func{f}}
			PlacePos(m, keepsAll, PosOptions{Optimize: true, HardwarePC: true, InlineDiv64: tt.inline})
			if got := setPosLines(m, f.Entry); !equalInts(got, tt.want) {
				t.Errorf("SetPos in Zeilen %v, want %v\n%s", got, tt.want, f)
			}
		})
	}
}
