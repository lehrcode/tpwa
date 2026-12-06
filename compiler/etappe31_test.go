package compiler

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/internal/wasmtest"
	"github.com/lehrcode/tpwa/runner"
)

// TestLibraryReachability prüft Etappe 18 + 31: eine ungenutzte, nicht
// exportierte Routine fehlt im Modul; eine nur über exports erreichte Routine
// bleibt drin.
func TestLibraryReachability(t *testing.T) {
	src := fstest.MapFS{"lib.pas": {Data: []byte(`library Lib;

function Exportiert(X: LongInt): LongInt;
begin
  Exportiert := X + 1
end;

function Tot(X: LongInt): LongInt;
begin
  Tot := X + 2
end;

exports
  Exportiert;

begin
end.
`)}}
	var funcs []string
	res, err := Compile(context.Background(), "lib.pas", Options{
		FS: src,
		inspect: func(m *ir.Module) {
			for _, f := range m.Funcs {
				funcs = append(funcs, f.Name)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Library {
		t.Fatal("Result.Library = false, want true")
	}
	has := func(name string) bool {
		for _, f := range funcs {
			if f == name {
				return true
			}
		}
		return false
	}
	if !has("Exportiert") {
		t.Errorf("exportierte Routine fehlt in ir.Module.Funcs: %v", funcs)
	}
	if has("Tot") {
		t.Errorf("ungenutzte Routine Tot sollte entfernt worden sein: %v", funcs)
	}
	if bytes.Contains(res.Wasm, []byte("Tot")) {
		t.Errorf("ungenutzte Routine Tot steht noch in der Name Section")
	}
}

// TestLibraryWin32Rejected prüft, dass library unter TargetWin32 sowohl in
// Compile als auch in Check Error 902 liefert.
func TestLibraryWin32Rejected(t *testing.T) {
	src := fstest.MapFS{"lib.pas": {Data: []byte("library L; begin end.\n")}}
	for _, tc := range []struct {
		name string
		fn   func() error
	}{
		{"Compile", func() error {
			_, err := Compile(context.Background(), "lib.pas", Options{Target: TargetWin32, FS: src})
			return err
		}},
		{"Check", func() error { return Check(context.Background(), "lib.pas", Options{Target: TargetWin32, FS: src}) }},
	} {
		err := tc.fn()
		var d *Diagnostic
		if !errors.As(err, &d) || d.Code != 902 {
			t.Errorf("%s: got %v, want *Diagnostic with Code 902", tc.name, err)
		}
	}
}

// TestLibraryForceFrame prüft, dass eine Bibliothek mit allen erlaubten Typen
// auch mit forceFrame (alle Variablen im Frame auf dem Schatten-Stack) läuft.
func TestLibraryForceFrame(t *testing.T) {
	res, err := Compile(context.Background(), "etappe31/mathe.pas", Options{
		FS:         os.DirFS("../testdata"),
		forceFrame: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Library {
		t.Fatal("Result.Library = false")
	}
	var out bytes.Buffer
	lib, err := runner.Load(context.Background(), res.Wasm, runner.Options{
		Stdout:  &out,
		Imports: wasmtest.Imports(&out),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close(context.Background())

	r, err := lib.Call(context.Background(), "square", runner.EncodeI32(7))
	if err != nil || runner.DecodeI32(r[0]) != 49 {
		t.Errorf("square(7) = %v, %v", r, err)
	}
	r, err = lib.Call(context.Background(), "HalbSingle", runner.EncodeF32(5.5))
	if err != nil || runner.DecodeF32(r[0]) != 2.75 {
		t.Errorf("HalbSingle(5.5) = %v, %v", r, err)
	}
	r, err = lib.Call(context.Background(), "CompPlus", runner.EncodeI64(1000000000000), runner.EncodeI64(234567890123))
	if err != nil || runner.DecodeI64(r[0]) != 1234567890123 {
		t.Errorf("CompPlus = %v, %v", r, err)
	}
	r, err = lib.Call(context.Background(), "NichtBool", runner.EncodeI32(42))
	if err != nil || runner.DecodeI32(r[0]) != 0 {
		t.Errorf("NichtBool(42) = %v, %v", r, err)
	}
}
