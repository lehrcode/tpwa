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

// TestCodeSize übersetzt einige Programme für win32 und vergleicht die
// Größe von .text mit testdata/etappe33/size.golden (Etappe 33): größer
// ist ein Fehler, kleiner nur ein Hinweis; -update schreibt die Datei neu.
// So fallen spätere Verschlechterungen des Codegenerators auf.
func TestCodeSize(t *testing.T) {
	want := map[string]int{}
	if b, err := os.ReadFile(codeSizeGolden); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			name, n, ok := strings.Cut(line, " ")
			if !ok {
				t.Fatalf("%s: Zeile %q", codeSizeGolden, line)
			}
			v, err := strconv.Atoi(n)
			if err != nil {
				t.Fatalf("%s: %v", codeSizeGolden, err)
			}
			want[name] = v
		}
	} else if !*update {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, p := range codeSizePrograms {
		res, err := compiler.Compile(t.Context(), p, compiler.Options{Target: compiler.TargetWin32, FS: os.DirFS(".")})
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		got := textSize(t, res.Exe)
		fmt.Fprintf(&out, "%s %d\n", p, got)
		w, ok := want[p]
		switch {
		case *update:
		case !ok:
			t.Errorf("%s: nicht in %s (mit -update aufnehmen)", p, codeSizeGolden)
		case got > w:
			t.Errorf("%s: .text %d Byte, bisher %d", p, got, w)
		case got < w:
			t.Logf("%s: .text %d Byte, bisher %d (mit -update übernehmen)", p, got, w)
		}
	}
	if *update {
		if err := os.WriteFile(codeSizeGolden, []byte(out.String()), 0o644); err != nil {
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
