package compiler

import (
	"bytes"
	"context"
	"os"
	"testing"
	"testing/fstest"
)

// etappe26: Laufzeitfehler unter win32 (docs/etappen.md, Etappe 26). Die
// Meldungen prüft TestProgramsWin32 mit denselben *.out wie unter wasip1.

// Das GUI-Beispiel demos/fenster.pas bleibt übersetzbar.
func TestWin32FensterBeispiel(t *testing.T) {
	res, err := Compile(context.Background(), "fenster.pas", Options{Target: TargetWin32, FS: os.DirFS("../demos")})
	if err != nil {
		t.Fatal(err)
	}
	f := parsePE(t, res.Exe)
	syms, err := f.ImportedSymbols()
	if err != nil {
		t.Fatal(err)
	}
	if len(syms) == 0 {
		t.Error("keine Importe")
	}
}

// Das Editor-Beispiel demos/notepad.pas bleibt übersetzbar.
func TestWin32NotepadBeispiel(t *testing.T) {
	res, err := Compile(context.Background(), "notepad.pas", Options{Target: TargetWin32, FS: os.DirFS("../demos")})
	if err != nil {
		t.Fatal(err)
	}
	f := parsePE(t, res.Exe)
	syms, err := f.ImportedSymbols()
	if err != nil {
		t.Fatal(err)
	}
	if len(syms) == 0 {
		t.Error("keine Importe")
	}
}

// Ohne Zeilentabelle (-nolines) fehlen die Namen der Dateien und Routinen
// in der .exe; mit ihr stehen sie in .rdata (win32 und, seit Etappe 39,
// win64).
func TestWin32NoLines(t *testing.T) {
	src := "program Zeilen;\nprocedure Teile;\nvar N: Integer;\nbegin N := 0; N := 1 div N end;\nbegin Teile end.\n"
	for _, target := range []Target{TargetWin32, TargetWin64} {
		build := func(noLines bool) []byte {
			res, err := Compile(context.Background(), "zeilen.pas", Options{Target: target, NoLines: noLines,
				FS: fstest.MapFS{"zeilen.pas": {Data: []byte(src)}}})
			if err != nil {
				t.Fatal(err)
			}
			return res.Exe
		}
		with, without := build(false), build(true)
		if !bytes.Contains(with, []byte("\x0Azeilen.pas")) || !bytes.Contains(with, []byte("\x05Teile")) {
			t.Errorf("Ziel %d: Namen fehlen mit Zeilentabelle", target)
		}
		if bytes.Contains(without, []byte("\x0Azeilen.pas")) || bytes.Contains(without, []byte("\x05Teile")) {
			t.Errorf("Ziel %d: Namen trotz -nolines", target)
		}
	}
}
