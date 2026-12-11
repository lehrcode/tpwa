package native

import (
	"encoding/binary"
	"encoding/hex"
	"testing"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

func TestBufRelaxAndReserve(t *testing.T) {
	var b Buf
	b.Relax = true
	start := b.NewLabel()
	end := b.NewLabel()
	b.Bind(start)
	r := b.Reserve(6)
	b.JccByte(0x4, end) // je end -> wird kurz (74 xx)
	b.Emit(0x90)
	b.Jmp(start) // jmp start -> wird kurz (EB xx)
	b.Bind(end)
	b.FillReserve(r, []byte{0x81, 0xEC, 16, 0, 0, 0}, []byte{0x83, 0xEC, 16})
	if err := b.Finish(); err != nil {
		t.Fatal(err)
	}
	// 83 ec 10 (3B) | 74 03 (2B, Ziel=8) | 90 (1B) | eb f8 (2B, Ziel=0)
	want := "83ec10740390ebf8"
	if got := hex.EncodeToString(b.B); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if b.Offset(start) != 0 || b.Offset(end) != 8 {
		t.Errorf("Offsets start=%d end=%d", b.Offset(start), b.Offset(end))
	}
}

func TestBufLongJumpAndRelocShift(t *testing.T) {
	var b Buf
	b.Relax = true
	far := b.NewLabel()
	r := b.Reserve(5)
	b.Jmp(far)
	relocAt := len(b.B)
	b.AddReloc(relocAt, Rel32, "foo")
	b.Imm32(0)
	for range 200 {
		b.Emit(0x90)
	}
	b.Bind(far)
	b.FillReserve(r, []byte{1, 2, 3, 4, 5}, nil)
	if err := b.Finish(); err != nil {
		t.Fatal(err)
	}
	// Reserve (5B) entfällt komplett; Jmp bleibt lang (5B); Reloc wandert auf Offset 5.
	if b.B[0] != 0xE9 {
		t.Fatalf("erwartet langes jmp (0xE9), got %x", b.B[0])
	}
	if d := int32(binary.LittleEndian.Uint32(b.B[1:])); d != 204 {
		t.Errorf("Abstand %d, want 204", d)
	}
	if len(b.Relocs) != 1 || b.Relocs[0].Off != 5 {
		t.Errorf("Relocs %+v", b.Relocs)
	}
}

func TestBufUnboundLabel(t *testing.T) {
	for _, relax := range []bool{false, true} {
		var b Buf
		b.Relax = relax
		b.Jmp(b.NewLabel())
		if b.Finish() == nil {
			t.Errorf("Relax=%v: offene Marke ohne Fehler", relax)
		}
	}
}

// Nach einer Prüfung mit Abbruch (IOResult) fällt der Normalfall durch; der
// seltene Block steht am Ende, vor den Blöcken, die nur abbrechen (Etappe
// 40).
func TestBlockOrderRare(t *testing.T) {
	fn := &ir.Func{Name: "f"}
	v := fn.NewVar(&ir.Var{Name: "t", Scalar: true, VT: ir.I32, Mem: ir.MemI32, Param: -1})
	entry, rare1, mid, rare2, work, abort, exit := fn.NewBlock(), fn.NewBlock(), fn.NewBlock(), fn.NewBlock(), fn.NewBlock(), fn.NewBlock(), fn.NewBlock()
	fn.Entry = entry
	entry.Term = ir.Branch{Cond: ir.Get{Var: v}, Then: rare1, Else: mid}
	rare1.Instrs = []ir.Instr{ir.SetPos{ID: 1}}
	rare1.Term = ir.Trap{CodeVar: v}
	mid.Term = ir.Branch{Cond: ir.Get{Var: v}, Then: work, Else: rare2}
	rare2.Instrs = []ir.Instr{ir.Call{}}
	rare2.Term = ir.Unreachable{}
	work.Term = ir.Branch{Cond: ir.Get{Var: v}, Then: abort, Else: exit}
	abort.Instrs = []ir.Instr{ir.Line{}}
	abort.Term = ir.Trap{Code: 201}
	exit.Term = ir.Return{}
	got := BlockOrder(fn, true)
	want := []*ir.Block{entry, mid, work, exit, rare1, rare2, abort}
	if len(got) != len(want) {
		t.Fatalf("%d Blöcke, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Block %d: B%d, want B%d", i, got[i].ID, want[i].ID)
		}
	}
}

// Nach Switch folgt ein Ziel, das in der Schleife bleibt, sonst das erste
// in IR-Reihenfolge; seltene Ziele kommen ans Ende (Etappe 45).
func TestBlockOrderSwitch(t *testing.T) {
	fn := &ir.Func{Name: "f"}
	v := fn.NewVar(&ir.Var{Name: "t", Scalar: true, VT: ir.I32, Mem: ir.MemI32, Param: -1})
	head, leave, rare, a, b, exit := fn.NewBlock(), fn.NewBlock(), fn.NewBlock(), fn.NewBlock(), fn.NewBlock(), fn.NewBlock()
	fn.Entry = head
	// Tabelle in der Reihenfolge der Werte, nicht des Quelltexts
	head.Term = ir.Switch{Sel: ir.Get{Var: v}, Targets: []*ir.Block{rare, leave, b, a}, Default: rare}
	leave.Term = ir.Jump{To: exit}
	rare.Instrs = []ir.Instr{ir.Call{}}
	rare.Term = ir.Unreachable{}
	a.Instrs = []ir.Instr{ir.Call{}}
	a.Term = ir.Jump{To: head}
	b.Instrs = []ir.Instr{ir.Call{}}
	b.Term = ir.Jump{To: head}
	exit.Term = ir.Return{}
	got := BlockOrder(fn, true)
	want := []*ir.Block{head, a, leave, exit, b, rare}
	if len(got) != len(want) {
		t.Fatalf("%d Blöcke, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Block %d: B%d, want B%d", i, got[i].ID, want[i].ID)
		}
	}
}

// Ein Aufrufergebnis, das nur der Selektor liest, wird weitergereicht.
func TestForwardTempsSwitch(t *testing.T) {
	fn := &ir.Func{Name: "f"}
	v := fn.NewVar(&ir.Var{Name: "t", Scalar: true, Temp: true, VT: ir.I32, Mem: ir.MemI32, Param: -1, Owner: fn})
	fn.Entry = fn.NewBlock()
	exit := fn.NewBlock()
	exit.Term = ir.Return{}
	fn.Entry.Instrs = []ir.Instr{ir.Call{Dst: v}}
	fn.Entry.Term = ir.Switch{Sel: ir.Get{Var: v}, Targets: []*ir.Block{exit}, Default: exit}
	if !ForwardTemps(fn, false)[v] {
		t.Error("Ergebnis nicht weitergereicht")
	}
}
