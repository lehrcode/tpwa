package tpwa_test

import (
	"bytes"
	"debug/pe"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/lehrcode/tpwa/compiler"
)

// codeSizePrograms werden für TestCodeSize übersetzt.
var codeSizePrograms = []string{
	"demos/notepad.pas",
	"demos/fenster.pas",
	"testdata/etappe14/ganzzahl16.pas",
	"testdata/etappe17/int64.pas",
	"testdata/etappe22/figuren.pas",
	"testdata/etappe33/forkonst.pas",
	"testdata/etappe33/index.pas",
	"testdata/etappe33/mult.pas",
	"testdata/etappe33/rmw.pas",
}

const codeSizeGolden = "testdata/etappe33/size.golden"

// codeSizeGolden64 ist die Datei für win64 (Etappe 37); demos/notepad.pas
// fehlt dort bis Etappe 38 (Unit Windows unter win64).
const codeSizeGolden64 = "testdata/win64/size.golden"

// TestCodeSize übersetzt einige Programme für win32 und vergleicht die
// Größe von .text mit testdata/etappe33/size.golden (Etappe 33): größer
// ist ein Fehler, kleiner nur ein Hinweis; -update schreibt die Datei neu.
// So fallen spätere Verschlechterungen des Codegenerators auf.
func TestCodeSize(t *testing.T) {
	testCodeSize(t, compiler.TargetWin32, codeSizeGolden, codeSizePrograms)
}

// TestCodeSizeWin64 ist TestCodeSize für win64 mit
// testdata/win64/size.golden (Etappe 37).
func TestCodeSizeWin64(t *testing.T) {
	var progs []string
	for _, p := range codeSizePrograms {
		if p != "demos/notepad.pas" {
			progs = append(progs, p)
		}
	}
	testCodeSize(t, compiler.TargetWin64, codeSizeGolden64, progs)
}

func testCodeSize(t *testing.T, target compiler.Target, golden string, programs []string) {
	want := map[string]int{}
	if b, err := os.ReadFile(golden); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			name, n, ok := strings.Cut(line, " ")
			if !ok {
				t.Fatalf("%s: Zeile %q", golden, line)
			}
			v, err := strconv.Atoi(n)
			if err != nil {
				t.Fatalf("%s: %v", golden, err)
			}
			want[name] = v
		}
	} else if !*update {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, p := range programs {
		res, err := compiler.Compile(t.Context(), p, compiler.Options{Target: target, FS: os.DirFS(".")})
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		got := textSize(t, res.Exe)
		fmt.Fprintf(&out, "%s %d\n", p, got)
		w, ok := want[p]
		switch {
		case *update:
		case !ok:
			t.Errorf("%s: nicht in %s (mit -update aufnehmen)", p, golden)
		case got > w:
			t.Errorf("%s: .text %d Byte, bisher %d", p, got, w)
		case got < w:
			t.Logf("%s: .text %d Byte, bisher %d (mit -update übernehmen)", p, got, w)
		}
	}
	if *update {
		if err := os.WriteFile(golden, []byte(out.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func textSize(t *testing.T, exe []byte) int {
	t.Helper()
	f, err := pe.NewFile(bytes.NewReader(exe))
	if err != nil {
		t.Fatal(err)
	}
	if s := f.Section(".text"); s != nil {
		return int(s.VirtualSize)
	}
	t.Fatal("kein Abschnitt .text")
	return 0
}
