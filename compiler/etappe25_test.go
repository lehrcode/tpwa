package compiler

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/fstest"
)

// etappe25: Windows-Schicht der Laufzeit, stdcall/cdecl, PWideChar
// (docs/etappen.md, Etappe 25). Die Programme selbst prüft
// TestProgramsWin32 (testdata/windows/).

func compileErr(t *testing.T, target Target, src string) *Diagnostic {
	t.Helper()
	_, err := Compile(context.Background(), "p.pas", Options{Target: target,
		FS: fstest.MapFS{"p.pas": {Data: []byte(src)}}})
	var d *Diagnostic
	if err != nil && !errors.As(err, &d) {
		t.Fatalf("%v", err)
	}
	return d
}

// stdcall/cdecl: an der Grenze nur einfache Typen (909), nur auf oberster
// Ebene (902), prozedurale Werte nur bei gleicher Konvention zuweisbar
// (26), Kopf und Definition gleich (131) – unter beiden Zielen.
func TestCallConvChecks(t *testing.T) {
	cases := []struct {
		name, src string
		code      int
	}{
		{"string-Parameter", "program P; procedure Q(S: string); stdcall; begin end; begin end.", 909},
		{"Record-Ergebnis", "program P; type R = record A: Integer end; function F: R; cdecl; begin end; begin end.", 909},
		{"Comp-Ergebnis", "program P; function F: Comp; stdcall; begin F := 1 end; begin end.", 909},
		{"Typ mit string", "program P; type T = procedure(S: string); stdcall; begin end.", 909},
		{"verschachtelt", "program P; procedure A; procedure B; stdcall; begin end; begin end; begin end.", 902},
		{"Rückruf ohne Konvention", "program P; type T = procedure; procedure E(F: T); stdcall; external 'x.dll'; begin end.", 909},
		{"andere Konvention", "program P; type T = procedure; cdecl; procedure Q; stdcall; begin end; var V: T; begin V := Q end.", 26},
		{"ohne Konvention", "program P; type T = procedure; stdcall; procedure Q; begin end; var V: T; begin V := Q end.", 26},
		{"forward", "program P; procedure Q; stdcall; forward; procedure Q; cdecl; begin end; begin end.", 131},
	}
	for _, c := range cases {
		for _, target := range []Target{TargetWASIP1, TargetWin32} {
			d := compileErr(t, target, c.src)
			if d == nil || d.Code != c.code {
				t.Errorf("%s (Ziel %d): %v, want Error %d", c.name, target, d, c.code)
			}
		}
	}
	// erlaubt: einfache Typen, var-Parameter, Rückruf mit Konvention,
	// Wiederholung der Konvention bei der Definition, beide Schreibweisen
	// im Typ
	ok := `program P;
type
  T = function(A: LongInt; var B: Real; C: Single; D: Int64; E: Pointer): Double; stdcall;
  U = procedure cdecl;
procedure E(F: T; G: U); stdcall; external 'x.dll';
function F(A: LongInt; var B: Real; C: Single; D: Int64; E: Pointer): Double; stdcall; forward;
function F(A: LongInt; var B: Real; C: Single; D: Int64; E: Pointer): Double; stdcall;
begin F := A + C end;
procedure G; cdecl; begin end;
var V: T; W: U;
begin V := F; W := G; E(V, W) end.
`
	for _, target := range []Target{TargetWASIP1, TargetWin32} {
		if d := compileErr(t, target, ok); d != nil {
			t.Errorf("Ziel %d: %v", target, d)
		}
	}
}

// Unter win32 bekommt ein Modulname ohne Endung ".dll"; ein Import aus
// wasi_snapshot_preview1 ist Error 902.
func TestWin32DllImports(t *testing.T) {
	exe, err := buildWin32(t, `program P;
procedure MessageBeep(T: LongInt); stdcall; external 'user32' name 'MessageBeep';
function StrLen(P: PChar): LongInt; cdecl; external 'msvcrt.dll' name 'strlen';
begin MessageBeep(0); Halt(StrLen('abc')) end.
`)
	if err != nil {
		t.Fatal(err)
	}
	syms, err := parsePE(t, exe).ImportedSymbols()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"MessageBeep:user32.dll", "strlen:msvcrt.dll"} {
		if !slices.Contains(syms, want) {
			t.Errorf("Import %s fehlt (%v)", want, syms)
		}
	}
	d := compileErr(t, TargetWin32, "program P;\nprocedure X(C: LongInt); external 'wasi_snapshot_preview1' name 'proc_exit';\nbegin X(0) end.\n")
	if d == nil || d.Code != 902 {
		t.Errorf("WASI-Import unter win32: %v, want Error 902", d)
	}
}
