package tpwa_test

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"io/fs"
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler"
)

// TestUnwindWin64 (Etappe 39) prüft für jede Routine in .pdata, dass die
// Unwind-Codes in .xdata zu ihrem Prolog passen: Windows wickelt nach einer
// Ausnahme in fremdem Code über diese Daten bis zum Filter für unbehandelte
// Ausnahmen ab. Mit Prolog (push rbp; mov rbp, rsp; sub rsp, n) erwartet
// der Test genau UWOP_PUSH_NONVOL rbp, UWOP_SET_FPREG (rbp, Versatz 0) und
// die Allokation von n Byte an den Befehlsenden, dazu die Länge des Prologs
// und mindestens ein erkennbares Epilog (lea rsp, [rbp+0]; pop rbp; ret).
// Routinen ohne Unwind-Codes (Hilfsroutinen, Sprünge zu Importen) dürfen
// den Stack nicht verändern, beginnen also nicht mit push rbp.
func TestUnwindWin64(t *testing.T) {
	// ein Frame über 512 KB für UWOP_ALLOC_LARGE mit 32-Bit-Größe
	big := fstest.MapFS{"gross.pas": {Data: []byte(`program Gross;
procedure Viel;
var A: array[0..149999] of LongInt;
begin
  A[0] := 1; A[149999] := 2; WriteLn(A[0] + A[149999])
end;
begin Viel end.
`)}}
	cases := []struct {
		name string
		fsys fs.FS // nil: das Projektverzeichnis
	}{
		{"demos/notepad.pas", nil},
		{"demos/fenster.pas", nil},
		{"testdata/etappe39/rekursion202.pas", nil},
		{"testdata/etappe33/rmw.pas", nil},
		{"testdata/etappe22/figuren.pas", nil},
		{"testdata/win64/argumente.pas", nil},
		{"gross.pas", big},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := compiler.Options{Target: compiler.TargetWin64, FS: os.DirFS(".")}
			if c.fsys != nil {
				opts.FS = c.fsys
			}
			for _, noOpt := range []bool{false, true} {
				opts.NoOptimize = noOpt
				res, err := compiler.Compile(t.Context(), c.name, opts)
				if err != nil {
					t.Fatal(err)
				}
				checkUnwind(t, res.Exe)
			}
		})
	}
}

// checkUnwind prüft .pdata und .xdata einer PE32+-Datei gegen den Code.
func checkUnwind(t *testing.T, exe []byte) {
	t.Helper()
	f, err := pe.NewFile(bytes.NewReader(exe))
	if err != nil {
		t.Fatal(err)
	}
	text, pdata := f.Section(".text"), f.Section(".pdata")
	if text == nil || pdata == nil {
		t.Fatal(".text oder .pdata fehlt")
	}
	code, err := text.Data()
	if err != nil {
		t.Fatal(err)
	}
	pd, err := pdata.Data()
	if err != nil {
		t.Fatal(err)
	}
	pd = pd[:pdata.VirtualSize]
	// Inhalt an einer RVA aus einem beliebigen Abschnitt
	at := func(rva uint32, n int) []byte {
		for _, s := range f.Sections {
			if rva >= s.VirtualAddress && rva+uint32(n) <= s.VirtualAddress+s.VirtualSize {
				d, err := s.Data()
				if err == nil {
					return d[rva-s.VirtualAddress : rva-s.VirtualAddress+uint32(n)]
				}
			}
		}
		t.Fatalf("RVA %#x außerhalb der Abschnitte", rva)
		return nil
	}
	epilog := []byte{0x48, 0x8D, 0x65, 0x00, 0x5D, 0xC3}
	framed, leaf := 0, 0
	for i := 0; i+12 <= len(pd); i += 12 {
		begin := binary.LittleEndian.Uint32(pd[i:])
		end := binary.LittleEndian.Uint32(pd[i+4:])
		info := binary.LittleEndian.Uint32(pd[i+8:])
		if begin < text.VirtualAddress || end > text.VirtualAddress+text.VirtualSize || begin >= end {
			t.Fatalf("Eintrag %d: [%#x, %#x) außerhalb von .text", i/12, begin, end)
		}
		fn := code[begin-text.VirtualAddress : end-text.VirtualAddress]
		head := at(info, 4)
		if head[0] != 0x01 {
			t.Fatalf("Routine %#x: Version/Flags %#x, erwartet 1/0", begin, head[0])
		}
		prolog, count, frame := int(head[1]), int(head[2]), head[3]
		raw := at(info+4, 2*count)
		slots := make([]uint16, count)
		for k := range slots {
			slots[k] = binary.LittleEndian.Uint16(raw[2*k:])
		}
		if count == 0 {
			leaf++
			if fn[0] == 0x55 {
				t.Errorf("Routine %#x: push rbp ohne Unwind-Codes", begin)
			}
			continue
		}
		framed++
		if frame != 0x05 {
			t.Errorf("Routine %#x: Frame-Register %#x, erwartet rbp mit Versatz 0", begin, frame)
		}
		// Prolog aus dem Code
		if fn[0] != 0x55 || !bytes.Equal(fn[1:4], []byte{0x48, 0x89, 0xE5}) && !bytes.Equal(fn[1:4], []byte{0x48, 0x8B, 0xEC}) {
			t.Errorf("Routine %#x: Prolog % x, erwartet push rbp; mov rbp, rsp", begin, fn[:4])
			continue
		}
		var size uint32
		var subEnd int
		switch {
		case bytes.Equal(fn[4:7], []byte{0x48, 0x83, 0xEC}):
			size, subEnd = uint32(fn[7]), 8
		case bytes.Equal(fn[4:7], []byte{0x48, 0x81, 0xEC}):
			size, subEnd = binary.LittleEndian.Uint32(fn[7:]), 11
		default:
			t.Errorf("Routine %#x: sub rsp fehlt (% x)", begin, fn[4:11])
			continue
		}
		// erwartete Codes, absteigend nach Versatz
		var want []uint16
		if size > 0 {
			switch {
			case size <= 128:
				want = append(want, uint16(subEnd)|uint16(2|((size-8)/8)<<4)<<8)
			case size <= 512*1024-8:
				want = append(want, uint16(subEnd)|uint16(1)<<8, uint16(size/8))
			default:
				want = append(want, uint16(subEnd)|uint16(1|1<<4)<<8, uint16(size), uint16(size>>16))
			}
		}
		want = append(want, 4|uint16(3)<<8, 1|uint16(0|5<<4)<<8)
		if !slices.Equal(slots, want) {
			t.Errorf("Routine %#x (Frame %d Byte): Unwind-Codes %04x, erwartet %04x", begin, size, slots, want)
		}
		if size > 0 && prolog != subEnd {
			t.Errorf("Routine %#x: Prolog %d Byte, erwartet %d", begin, prolog, subEnd)
		}
		if !bytes.Contains(fn, epilog) {
			t.Errorf("Routine %#x: kein Epilog lea rsp, [rbp+0]; pop rbp; ret", begin)
		}
	}
	if framed == 0 || leaf == 0 {
		t.Errorf("%d Routinen mit Frame, %d ohne: erwartet beide Arten", framed, leaf)
	}
}
