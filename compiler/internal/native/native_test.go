package native

import (
	"encoding/binary"
	"encoding/hex"
	"testing"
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
