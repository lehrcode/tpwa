package tpwa_test

import (
	"bufio"
	"bytes"
	"debug/elf"
	"debug/pe"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/lehrcode/tpwa/compiler"
)

// TestPCTable (Etappe 34): Die Tabelle der Code-Adressen in .rdata ist nach
// Versatz streng aufsteigend, benachbarte Einträge haben verschiedene
// Stellen, jede Stelle ist gültig (-2, -1, 0 oder eine Nummer der
// Stellentabelle), und jeder Versatz zeigt nach der Relaxation auf einen
// Befehlsanfang. Die Befehlsanfänge liefert objdump; ohne objdump prüft der
// Test nur die Tabelle selbst.
func TestPCTable(t *testing.T) { testPCTable(t, compiler.TargetWin32) }

// TestPCTableWin64 ist TestPCTable für win64 (Etappe 39), mit dem Kopf
// der Namentabelle mit 8-Byte-Zeigern.
func TestPCTableWin64(t *testing.T) { testPCTable(t, compiler.TargetWin64) }

// TestPCTableLinux64 ist TestPCTable für linux64 (ELF, Etappe 55).
func TestPCTableLinux64(t *testing.T) { testPCTable(t, compiler.TargetLinux64) }

// TestPCTableLinux32 ist TestPCTable für linux32 (ELF32, Etappe 57).
func TestPCTableLinux32(t *testing.T) { testPCTable(t, compiler.TargetLinux32) }

// image sind die Abschnitte .text und .rdata (unter ELF .rodata) eines
// nativen Programms mit ihren Adressen; ptr ist die Zeigergröße.
type image struct {
	textVA   uint64
	textSize uint32
	rdataVA  uint64
	rdata    []byte
	ptr      int
}

// nativeImage liest .text und .rdata aus einer .exe (PE32/PE32+) oder
// einem ELF-Programm.
func nativeImage(t *testing.T, exe []byte) image {
	t.Helper()
	if bytes.HasPrefix(exe, []byte("\x7fELF")) {
		f, err := elf.NewFile(bytes.NewReader(exe))
		if err != nil {
			t.Fatal(err)
		}
		text, rdata := f.Section(".text"), f.Section(".rodata")
		if text == nil || rdata == nil {
			t.Fatal(".text oder .rodata fehlt")
		}
		rd, err := rdata.Data()
		if err != nil {
			t.Fatal(err)
		}
		im := image{textVA: text.Addr, textSize: uint32(text.Size), rdataVA: rdata.Addr, rdata: rd, ptr: 4}
		if f.Class == elf.ELFCLASS64 {
			im.ptr = 8
		}
		return im
	}
	f, err := pe.NewFile(bytes.NewReader(exe))
	if err != nil {
		t.Fatal(err)
	}
	var base uint64
	ptr := 4
	switch oh := f.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		base = uint64(oh.ImageBase)
	case *pe.OptionalHeader64:
		base, ptr = oh.ImageBase, 8
	}
	text, rdata := f.Section(".text"), f.Section(".rdata")
	if text == nil || rdata == nil {
		t.Fatal(".text oder .rdata fehlt")
	}
	rd, err := rdata.Data()
	if err != nil {
		t.Fatal(err)
	}
	return image{textVA: base + uint64(text.VirtualAddress), textSize: text.VirtualSize,
		rdataVA: base + uint64(rdata.VirtualAddress), rdata: rd, ptr: ptr}
}

// pcHead beschreibt den Kopf der Namentabelle (gen.names in x86 bzw.
// amd64): Versätze der Felder Zahl der Stellen, Zeiger auf die Tabelle der
// Code-Adressen, Zahl ihrer Einträge, Anfang und Größe von .text.
type pcHead struct{ nPos, tab, n, textVA, textSize, ptr int }

var (
	pcHead32 = pcHead{nPos: 8, tab: 16, n: 20, textVA: 24, textSize: 28, ptr: 4}
	pcHead64 = pcHead{nPos: 8, tab: 24, n: 32, textVA: 40, textSize: 48, ptr: 8}
)

func testPCTable(t *testing.T, target compiler.Target) {
	objdump, _ := exec.LookPath("objdump")
	for _, p := range []string{
		"testdata/etappe34/regvar.pas",
		"testdata/etappe34/schleifen.pas",
		"testdata/bench/bubble.pas",
		"demos/notepad.pas",
	} {
		if (target == compiler.TargetLinux64 || target == compiler.TargetLinux32) && strings.HasPrefix(p, "demos/") {
			continue // Programm für Windows
		}
		t.Run(p, func(t *testing.T) {
			res, err := compiler.Compile(t.Context(), p, compiler.Options{Target: target, FS: os.DirFS(".")})
			if err != nil {
				t.Fatal(err)
			}
			im := nativeImage(t, res.Exe)
			h, rd := pcHead32, im.rdata
			if im.ptr == 8 {
				h = pcHead64
			}
			u32 := func(at int) uint32 { return binary.LittleEndian.Uint32(rd[at:]) }
			ptr := func(at int) uint64 {
				if h.ptr == 8 {
					return binary.LittleEndian.Uint64(rd[at:])
				}
				return uint64(u32(at))
			}
			inRdata := func(va uint64) (int, bool) {
				off := int(int64(va) - int64(im.rdataVA))
				return off, off >= 0 && off < len(rd)
			}
			textVA := im.textVA
			head := -1
			for at := 0; at+h.textSize+4 <= len(rd); at += 4 {
				if ptr(at+h.textVA) == textVA && u32(at+h.textSize) == im.textSize {
					if _, ok := inRdata(ptr(at + h.tab)); ok {
						head = at
						break
					}
				}
			}
			if head < 0 {
				t.Fatal("Kopf der Namentabelle nicht gefunden")
			}
			nPos, n := int32(u32(head+h.nPos)), int(u32(head+h.n))
			tab, ok := inRdata(ptr(head + h.tab))
			if !ok || tab+8*n > len(rd) {
				t.Fatalf("Tabelle außerhalb von .rdata (%#x, %d Einträge)", ptr(head+h.tab), n)
			}
			if n == 0 {
				t.Fatal("Tabelle leer")
			}
			t.Logf("%d Einträge, %d Byte", n, 8*n)
			type entry struct {
				off uint32
				id  int32
			}
			entries := make([]entry, n)
			for i := range entries {
				entries[i] = entry{u32(tab + 8*i), int32(u32(tab + 8*i + 4))}
			}
			for i, e := range entries {
				if e.off >= im.textSize {
					t.Errorf("Eintrag %d: Versatz %#x hinter .text", i, e.off)
				}
				if e.id < -2 || e.id > nPos {
					t.Errorf("Eintrag %d: Stelle %d ungültig (%d Stellen)", i, e.id, nPos)
				}
				if i > 0 && entries[i-1].off >= e.off {
					t.Errorf("Eintrag %d: Versatz %#x nicht aufsteigend (vorher %#x)", i, e.off, entries[i-1].off)
				}
				if i > 0 && entries[i-1].id == e.id {
					t.Errorf("Eintrag %d: Stelle %d wie der vorige", i, e.id)
				}
			}
			if objdump == "" {
				t.Skip("objdump fehlt: Befehlsanfänge nicht geprüft")
			}
			starts := instrStarts(t, objdump, res.Exe)
			for i, e := range entries {
				if !starts[textVA+uint64(e.off)] {
					t.Errorf("Eintrag %d: %#x ist kein Befehlsanfang", i, textVA+uint64(e.off))
				}
			}
		})
	}
}

// instrStarts disassembliert .text von exe mit objdump und liefert die
// Adressen der Befehlsanfänge.
func instrStarts(t *testing.T, objdump string, exe []byte) map[uint64]bool {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.exe")
	if err := os.WriteFile(path, exe, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(objdump, "-d", "-j", ".text", path).Output()
	if err != nil {
		t.Skipf("objdump: %v", err)
	}
	starts := map[uint64]bool{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		// "  402000:\t55                   \tpush   %ebp"; Fortsetzungszeilen
		// langer Befehle haben keine dritte Spalte
		fields := strings.Split(sc.Text(), "\t")
		if len(fields) < 3 || !strings.HasSuffix(fields[0], ":") {
			continue
		}
		a, err := strconv.ParseUint(strings.TrimSpace(strings.TrimSuffix(fields[0], ":")), 16, 64)
		if err == nil {
			starts[a] = true
		}
	}
	if len(starts) == 0 {
		t.Skip("objdump lieferte keine Befehle (kein PE-Support?)")
	}
	return starts
}
