package tpwa_test

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler"
)

// Sprungstellen in der Ausgabe von objdump: jmp über eine absolute Adresse
// bzw. (win64, Daten nicht sicher unter 2 GB) über lea reg,[rip+Tabelle].
var (
	jmpAbs   = regexp.MustCompile(`jmp\s+\*0x([0-9a-f]+)\(,%\w+,[48]\)`)
	jmpBase  = regexp.MustCompile(`jmp\s+\*\(%(\w+),%\w+,8\)`)
	leaTable = regexp.MustCompile(`lea\s+0x[0-9a-f]+\(%rip\),%(\w+)\s+# (?:0x)?([0-9a-f]+)`)
	cmpLast  = regexp.MustCompile(`cmp[lq]?\s+\$0x([0-9a-f]+),`)
)

// TestJumpTables (Etappe 45): Jeder Eintrag jeder Sprungtabelle einer .exe
// (und seit Etappe 55 bzw. 57 eines ELF-Programms für linux64 und linux32)
// zeigt auf einen
// Befehlsanfang. Die Tabellen findet der Test über die
// Sprünge in der Ausgabe von objdump; ihre Länge steht im cmp davor. Mit
// Daten knapp unter und über 2 GB greift win64 über lea statt über eine
// absolute Adresse zu.
func TestJumpTables(t *testing.T) {
	objdump, err := exec.LookPath("objdump")
	if err != nil {
		t.Skip("objdump fehlt")
	}
	type program struct {
		name    string
		file    string
		fsys    fs.FS
		min     int  // mindestens so viele Tabellen
		viaBase bool // win64: alle Sprünge über lea
		only64  bool
	}
	here := os.DirFS(".")
	progs := []program{
		{name: "typen", file: "testdata/etappe45/typen.pas", fsys: here, min: 18},
		{name: "ablauf", file: "testdata/etappe45/ablauf.pas", fsys: here, min: 12},
		{name: "schwellen", file: "testdata/etappe45/schwellen.pas", fsys: here, min: 5},
	}
	for _, size := range []int64{2_000_000_000, 4_000_000_000} {
		src := fmt.Sprintf("program P;\nvar A, B: array[1..%d] of Byte;\n  I: Integer;\nbegin\n  I := 3;\n  A[I] := 2; B[I] := 1;\n  case A[I] + B[I] of\n    0: WriteLn('a');\n    1: WriteLn('b');\n    2: WriteLn('c');\n    3: WriteLn('d');\n  end;\nend.\n", size/2)
		progs = append(progs, program{name: fmt.Sprintf("daten%d", size), file: "p.pas",
			fsys: fstest.MapFS{"p.pas": {Data: []byte(src)}}, min: 1, viaBase: true, only64: true})
	}
	for _, target := range []compiler.Target{compiler.TargetWin32, compiler.TargetWin64, compiler.TargetLinux64, compiler.TargetLinux32} {
		for _, noopt := range []bool{false, true} {
			for _, p := range progs {
				x86 := target == compiler.TargetWin32 || target == compiler.TargetLinux32
				if p.only64 && x86 {
					continue
				}
				t.Run(fmt.Sprintf("%v/%s/noopt=%v", target, p.name, noopt), func(t *testing.T) {
					res, err := compiler.Compile(t.Context(), p.file, compiler.Options{Target: target, FS: p.fsys,
						NoOptimize: noopt, Limits: compiler.Limits{MaxStaticData: 8 << 30}})
					if err != nil {
						t.Fatal(err)
					}
					abs, base := checkJumpTables(t, objdump, res.Exe)
					if abs+base < p.min {
						t.Errorf("%d Tabellen, want mindestens %d", abs+base, p.min)
					}
					wantBase := !x86 && (noopt || p.viaBase)
					if wantBase && abs > 0 || !wantBase && base > 0 {
						t.Errorf("%d Sprünge absolut, %d über lea", abs, base)
					}
				})
			}
		}
	}
}

// checkJumpTables prüft alle Sprungtabellen von exe und liefert die Zahl
// der Sprünge über absolute Adressen und über lea.
func checkJumpTables(t *testing.T, objdump string, exe []byte) (abs, base int) {
	t.Helper()
	im := nativeImage(t, exe)
	width, rd, rdataVA := im.ptr, im.rdata, im.rdataVA

	path := filepath.Join(t.TempDir(), "p.exe")
	if err := os.WriteFile(path, exe, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(objdump, "-d", "-j", ".text", path).Output()
	if err != nil {
		t.Skipf("objdump: %v", err)
	}
	starts := instrStarts(t, objdump, exe)
	last := int64(-1)             // Wert des letzten cmp
	tables := map[string]uint64{} // lea: Register → Adresse
	hex := func(s string) uint64 {
		v, _ := strconv.ParseUint(s, 16, 64)
		return v
	}
	check := func(at uint64) {
		if at < rdataVA || int(at-rdataVA)+width*int(last+1) > len(rd) || last < 0 {
			t.Errorf("Tabelle %#x mit %d Einträgen liegt nicht in .rdata", at, last+1)
			return
		}
		for i := range int(last + 1) {
			b := rd[int(at-rdataVA)+width*i:]
			target := uint64(binary.LittleEndian.Uint32(b))
			if width == 8 {
				target = binary.LittleEndian.Uint64(b)
			}
			if !starts[target] {
				t.Errorf("Tabelle %#x, Eintrag %d: %#x ist kein Befehlsanfang", at, i, target)
			}
		}
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		if m := cmpLast.FindStringSubmatch(line); m != nil {
			last = int64(hex(m[1]))
		} else if m := leaTable.FindStringSubmatch(line); m != nil {
			tables[m[1]] = hex(m[2])
		} else if m := jmpAbs.FindStringSubmatch(line); m != nil {
			abs++
			check(hex(m[1]))
		} else if m := jmpBase.FindStringSubmatch(line); m != nil {
			base++
			check(tables[m[1]])
		}
	}
	if abs+base == 0 && !strings.Contains(string(out), "jmp") {
		t.Skip("objdump lieferte keine Befehle (kein PE-Support?)")
	}
	return abs, base
}
