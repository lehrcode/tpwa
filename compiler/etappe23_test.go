package compiler

import (
	"bytes"
	"context"
	stdpe "debug/pe"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// etappe23: Ziel win32 – Backend-Gerüst (docs/etappen.md, Etappe 23).

func buildWin32(t *testing.T, src string) ([]byte, error) {
	t.Helper()
	res, err := Compile(context.Background(), "p.pas", Options{Target: TargetWin32,
		FS: fstest.MapFS{"p.pas": {Data: []byte(src)}}})
	if err != nil {
		return nil, err
	}
	return res.Exe, nil
}

func parsePE(t *testing.T, exe []byte) *stdpe.File {
	t.Helper()
	f, err := stdpe.NewFile(bytes.NewReader(exe))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// {$APPTYPE} setzt das Subsystem: ohne Direktive und mit CONSOLE die
// Konsole (3), mit GUI 2.
func TestAppType(t *testing.T) {
	for _, c := range []struct {
		dir  string
		want uint16
	}{{"", 3}, {"{$APPTYPE CONSOLE}", 3}, {"{$apptype gui}", 2}} {
		exe, err := buildWin32(t, "program P; "+c.dir+"\nbegin end.\n")
		if err != nil {
			t.Fatal(err)
		}
		f := parsePE(t, exe)
		if got := f.OptionalHeader.(*stdpe.OptionalHeader32).Subsystem; got != c.want {
			t.Errorf("%q: Subsystem %d, want %d", c.dir, got, c.want)
		}
	}
	// ein anderer Wert ist Error 17, auch unter wasip1
	for _, target := range []Target{TargetWin32, TargetWASIP1} {
		_, err := Compile(context.Background(), "p.pas", Options{Target: target,
			FS: fstest.MapFS{"p.pas": {Data: []byte("program P; {$APPTYPE WINDOW}\nbegin end.\n")}}})
		var d *Diagnostic
		if !errors.As(err, &d) || d.Code != 17 {
			t.Errorf("Ziel %d: err = %v, want Error 17", target, err)
		}
	}
	// unter wasip1 ohne Wirkung: dasselbe Modul
	a := compilePascal(t, "program P;\nbegin WriteLn('x') end.\n")
	b := compilePascal(t, "program P; {$APPTYPE GUI}\nbegin WriteLn('x') end.\n")
	if !bytes.Equal(a, b) {
		t.Error("{$APPTYPE GUI} ändert das Modul unter wasip1")
	}
}

// Unter win32 ist WIN32 definiert (WASIP1 nicht); die Laufzeit importiert
// ihre Dienste aus kernel32.dll.
func TestWin32SymbolAndImports(t *testing.T) {
	exe, err := buildWin32(t, "program P;\n{$IFNDEF WIN32} fehler {$ENDIF}\n{$IFDEF WASIP1} fehler {$ENDIF}\nbegin WriteLn('x'); Halt(1) end.\n")
	if err != nil {
		t.Fatal(err)
	}
	f := parsePE(t, exe)
	syms, err := f.ImportedSymbols()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ExitProcess:kernel32.dll", "WriteFile:kernel32.dll", "GetStdHandle:kernel32.dll", "VirtualAlloc:kernel32.dll"} {
		if !slices.Contains(syms, want) {
			t.Errorf("Import %s fehlt (%v)", want, syms)
		}
	}
	if f.Machine != stdpe.IMAGE_FILE_MACHINE_I386 {
		t.Errorf("Machine %x", f.Machine)
	}
}

// Was die Teilmenge noch nicht kann (hier Real), ergibt Error 902 mit
// Verweis auf Etappe 24.
func TestWin32Unsupported(t *testing.T) {
	_, err := buildWin32(t, "program P;\nvar R: Real;\nbegin R := 1.5; if R > 1 then Halt(1) end.\n")
	var d *Diagnostic
	if !errors.As(err, &d) || d.Code != 902 || !strings.Contains(d.Msg, "Etappe 24") {
		t.Errorf("err = %v, want Error 902 mit Etappe 24", err)
	}
}
