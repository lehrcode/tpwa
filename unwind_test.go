package tpwa_test

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"io/fs"
	"os"
	"slices"
	"strings"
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
// Sichert der Prolog danach Register (Registervariablen, Etappe 40: mov
// [rbp-k], r bzw. movapd [rbp-k], xmm), gibt es kein Frame-Register, und
// statt UWOP_SET_FPREG folgen je Sicherung UWOP_SAVE_NONVOL bzw.
// UWOP_SAVE_XMM128 mit dem Versatz ab rsp nach sub rsp, n. Blätter ohne
// Locals und Ausgabebereich haben kein sub rsp (Etappe 40).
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
	// eine Routine mit allen sieben Ganzzahl- und zehn Double-Registern
	// (Etappe 40)
	regs := fstest.MapFS{"regs.pas": {Data: []byte(`program Regs;
function Alle(N: Integer): Double;
var
  I, A, B, C, D, E, F: Integer;
  X0, X1, X2, X3, X4, X5, X6, X7, X8, X9: Double;
begin
  A := 0; B := 0; C := 0; D := 0; E := 0; F := 0;
  X0 := 0; X1 := 0; X2 := 0; X3 := 0; X4 := 0; X5 := 0; X6 := 0; X7 := 0; X8 := 0; X9 := 0;
  for I := 1 to N do
  begin
    A := A + I; B := B + A; C := C + B; D := D + C; E := E + D; F := F + E;
    X0 := X0 + 1; X1 := X1 + X0; X2 := X2 + X1; X3 := X3 + X2; X4 := X4 + X3;
    X5 := X5 + X4; X6 := X6 + X5; X7 := X7 + X6; X8 := X8 + X7; X9 := X9 + X8
  end;
  Alle := A + B + C + D + E + F + X0 + X1 + X2 + X3 + X4 + X5 + X6 + X7 + X8 + X9
end;
begin WriteLn(Alle(10):0:0) end.
`)}}
	cases := []struct {
		name     string
		fsys     fs.FS // nil: das Projektverzeichnis
		maxSaves int   // mit Optimierung: so viele gesicherte Register in einer Routine
	}{
		{"demos/notepad.pas", nil, 0},
		{"demos/fenster.pas", nil, 0},
		{"testdata/etappe39/rekursion202.pas", nil, 0},
		{"testdata/etappe33/rmw.pas", nil, 0},
		{"testdata/etappe22/figuren.pas", nil, 0},
		{"testdata/win64/argumente.pas", nil, 0},
		{"gross.pas", big, 0},
		{"regs.pas", regs, 17},
		{"testdata/etappe46/offen_register.pas", nil, 0},
		{"testdata/etappe46/offen.pas", nil, 0},
		{"testdata/etappe49/heaperror_fehler.pas", nil, 0},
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
				n, copies := checkUnwind(t, res.Exe)
				if want := strings.Contains(c.name, "offen"); want != (copies > 0) {
					t.Errorf("%d Routinen mit Kopie auf dem Stack", copies)
				}
				if !noOpt && c.maxSaves > 0 && n != c.maxSaves {
					t.Errorf("höchstens %d gesicherte Register in einer Routine, erwartet %d", n, c.maxSaves)
				}
			}
		})
	}
}

// checkUnwind prüft .pdata und .xdata einer PE32+-Datei gegen den Code.
// Geliefert werden die größte Zahl gesicherter Register einer Routine und die
// Zahl der Routinen, die Kopien offener Arrays auf den Stack legen (sub rsp,
// rax; Etappe 46): Sie brauchen rbp als Frame-Register und dürfen deshalb
// keine Register sichern.
func checkUnwind(t *testing.T, exe []byte) (maxSaves, copies int) {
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
			// Blatt ohne Locals (Etappe 40): kein sub rsp, danach die
			// Stackprüfung cmp rsp,[rip+…]
			if !bytes.Equal(fn[4:7], []byte{0x48, 0x3B, 0x25}) {
				t.Errorf("Routine %#x: sub rsp fehlt (% x)", begin, fn[4:11])
				continue
			}
			subEnd = 4
		}
		// gesicherte Register hinter sub rsp
		saves, savesEnd := prologSaves(fn, subEnd, size)
		maxSaves = max(maxSaves, len(saves))
		if bytes.Contains(fn, []byte{0x48, 0x29, 0xC4}) {
			copies++
			if len(saves) > 0 {
				t.Errorf("Routine %#x: Kopie auf dem Stack und %d gesicherte Register", begin, len(saves))
			}
		}
		wantFrame := byte(0x05)
		if len(saves) > 0 {
			wantFrame = 0
		}
		if frame != wantFrame {
			t.Errorf("Routine %#x: Frame-Register %#x, erwartet %#x", begin, frame, wantFrame)
		}
		// erwartete Codes, absteigend nach Versatz
		var want []uint16
		for k := len(saves) - 1; k >= 0; k-- {
			want = append(want, saves[k]...)
		}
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
		if len(saves) == 0 {
			want = append(want, 4|uint16(3)<<8)
		}
		want = append(want, 1|uint16(0|5<<4)<<8)
		if !slices.Equal(slots, want) {
			t.Errorf("Routine %#x (Frame %d Byte): Unwind-Codes %04x, erwartet %04x", begin, size, slots, want)
		}
		if prolog != savesEnd {
			t.Errorf("Routine %#x: Prolog %d Byte, erwartet %d", begin, prolog, savesEnd)
		}
		if !bytes.Contains(fn, epilog) {
			t.Errorf("Routine %#x: kein Epilog lea rsp, [rbp+0]; pop rbp; ret", begin)
		}
	}
	if framed == 0 || leaf == 0 {
		t.Errorf("%d Routinen mit Frame, %d ohne: erwartet beide Arten", framed, leaf)
	}
	return maxSaves, copies
}

// prologSaves liest die Sicherungen hinter sub rsp (ab at): mov [rbp+d],
// r64 und movapd [rbp+d], xmm mit d als disp8 oder disp32. Geliefert werden
// je Sicherung die erwarteten Unwind-Codes (Versatz ab rsp nach sub rsp, n
// = size) und das Ende der letzten.
func prologSaves(fn []byte, at int, size uint32) (saves [][]uint16, end int) {
	end = at
	for {
		p := at
		x := false
		if fn[p] == 0x66 {
			x = true
			p++
		}
		rex := byte(0)
		if fn[p]&0xF0 == 0x40 {
			rex = fn[p]
			p++
		}
		switch {
		case x && fn[p] == 0x0F && fn[p+1] == 0x29:
			p += 2
		case !x && rex&0x08 != 0 && fn[p] == 0x89:
			p++
		default:
			return saves, end
		}
		modrm := fn[p]
		p++
		if modrm&7 != 5 || rex&1 != 0 {
			return saves, end // nicht [rbp+d]
		}
		var d int32
		switch modrm >> 6 {
		case 1:
			d = int32(int8(fn[p]))
			p++
		case 2:
			d = int32(binary.LittleEndian.Uint32(fn[p:]))
			p += 4
		default:
			return saves, end
		}
		reg := uint16(modrm>>3&7) | uint16(rex>>2&1)<<3
		off := uint32(int32(size) + d)
		var codes []uint16
		switch {
		case x && off/16 <= 0xFFFF:
			codes = []uint16{uint16(p) | (8|reg<<4)<<8, uint16(off / 16)}
		case x:
			codes = []uint16{uint16(p) | (9|reg<<4)<<8, uint16(off), uint16(off >> 16)}
		case off/8 <= 0xFFFF:
			codes = []uint16{uint16(p) | (4|reg<<4)<<8, uint16(off / 8)}
		default:
			codes = []uint16{uint16(p) | (5|reg<<4)<<8, uint16(off), uint16(off >> 16)}
		}
		saves = append(saves, codes)
		at, end = p, p
	}
}
