package tpwa_test

import (
	"bufio"
	"bytes"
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
func TestPCTable(t *testing.T) {
	objdump, _ := exec.LookPath("objdump")
	for _, p := range []string{
		"testdata/etappe34/regvar.pas",
		"testdata/etappe34/schleifen.pas",
		"testdata/bench/bubble.pas",
		"demos/notepad.pas",
	} {
		t.Run(p, func(t *testing.T) {
			res, err := compiler.Compile(t.Context(), p, compiler.Options{Target: compiler.TargetWin32, FS: os.DirFS(".")})
			if err != nil {
				t.Fatal(err)
			}
			f, err := pe.NewFile(bytes.NewReader(res.Exe))
			if err != nil {
				t.Fatal(err)
			}
			base := f.OptionalHeader.(*pe.OptionalHeader32).ImageBase
			text, rdata := f.Section(".text"), f.Section(".rdata")
			if text == nil || rdata == nil {
				t.Fatal(".text oder .rdata fehlt")
			}
			rd, err := rdata.Data()
			if err != nil {
				t.Fatal(err)
			}
			u32 := func(at int) uint32 { return binary.LittleEndian.Uint32(rd[at:]) }
			inRdata := func(va uint32) (int, bool) {
				off := int(va) - int(base+rdata.VirtualAddress)
				return off, off >= 0 && off < len(rd)
			}
			// Kopf: Dateien, Routinen, Stellen, Stellen-Zeiger, Tabellen-Zeiger,
			// Einträge, Anfang und Größe von .text (gen.names)
			head := -1
			for at := 0; at+32 <= len(rd); at += 4 {
				if u32(at+24) == base+text.VirtualAddress && u32(at+28) == text.VirtualSize {
					if _, ok := inRdata(u32(at + 16)); ok {
						head = at
						break
					}
				}
			}
			if head < 0 {
				t.Fatal("Kopf der Namentabelle nicht gefunden")
			}
			nPos, n := int32(u32(head+8)), int(u32(head+20))
			tab, ok := inRdata(u32(head + 16))
			if !ok || tab+8*n > len(rd) {
				t.Fatalf("Tabelle außerhalb von .rdata (%#x, %d Einträge)", u32(head+16), n)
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
				if e.off >= text.VirtualSize {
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
			textVA := base + text.VirtualAddress
			for i, e := range entries {
				if !starts[textVA+e.off] {
					t.Errorf("Eintrag %d: %#x ist kein Befehlsanfang", i, textVA+e.off)
				}
			}
		})
	}
}

// instrStarts disassembliert .text von exe mit objdump und liefert die
// Adressen der Befehlsanfänge.
func instrStarts(t *testing.T, objdump string, exe []byte) map[uint32]bool {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.exe")
	if err := os.WriteFile(path, exe, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(objdump, "-d", "-j", ".text", path).Output()
	if err != nil {
		t.Skipf("objdump: %v", err)
	}
	starts := map[uint32]bool{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		// "  402000:\t55                   \tpush   %ebp"; Fortsetzungszeilen
		// langer Befehle haben keine dritte Spalte
		fields := strings.Split(sc.Text(), "\t")
		if len(fields) < 3 || !strings.HasSuffix(fields[0], ":") {
			continue
		}
		a, err := strconv.ParseUint(strings.TrimSpace(strings.TrimSuffix(fields[0], ":")), 16, 32)
		if err == nil {
			starts[uint32(a)] = true
		}
	}
	if len(starts) == 0 {
		t.Skip("objdump lieferte keine Befehle (kein PE-Support?)")
	}
	return starts
}
