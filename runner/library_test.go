package runner_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler"
	"github.com/lehrcode/tpwa/runner"
)

func compileTest(t *testing.T, name, src string) *compiler.Result {
	t.Helper()
	res, err := compiler.Compile(context.Background(), name, compiler.Options{
		FS: fstest.MapFS{name: {Data: []byte(src)}},
	})
	if err != nil {
		t.Fatalf("Compile(%s): %v", name, err)
	}
	return res
}

func TestLibraryLoadAndRunMismatch(t *testing.T) {
	prog := compileTest(t, "p.pas", "program P; begin end.\n")
	lib := compileTest(t, "l.pas", "library L; procedure F; begin end; exports F; begin end.\n")

	if _, err := runner.Load(context.Background(), prog.Wasm, runner.Options{}); err == nil {
		t.Error("Load mit Programm lieferte keinen Fehler")
	}
	if _, err := runner.Run(context.Background(), lib.Wasm, runner.Options{}); err == nil {
		t.Error("Run mit Bibliothek lieferte keinen Fehler")
	}
}

func TestLibraryCallErrors(t *testing.T) {
	res := compileTest(t, "l.pas", `library L;
function Add(A, B: LongInt): LongInt;
begin
  Add := A + B
end;
exports
  Add;
begin
end.
`)
	lib, err := runner.Load(context.Background(), res.Wasm, runner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close(context.Background())

	for _, name := range []string{"Unbekannt", "_initialize", "_exit", "__rt_code"} {
		if _, err := lib.Call(context.Background(), name); err == nil {
			t.Errorf("Call(%q) lieferte keinen Fehler", name)
		}
	}
	if _, err := lib.Call(context.Background(), "Add", runner.EncodeI32(1)); err == nil {
		t.Error("Call mit zu wenig Argumenten lieferte keinen Fehler")
	}
	if _, err := lib.Call(context.Background(), "Add", runner.EncodeI32(1), runner.EncodeI32(2), runner.EncodeI32(3)); err == nil {
		t.Error("Call mit zu vielen Argumenten lieferte keinen Fehler")
	}

	// Close ist idempotent; Call danach liefert einen Fehler.
	if err := lib.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(context.Background()); err != nil {
		t.Errorf("zweites Close: %v", err)
	}
	if _, err := lib.Call(context.Background(), "Add", runner.EncodeI32(1), runner.EncodeI32(2)); err == nil {
		t.Error("Call nach Close lieferte keinen Fehler")
	}
}

// TestLibraryLoadContextCancel prüft, dass ein nach erfolgreichem Load
// abgebrochener Load-Context die geladene Bibliothek nicht schließt.
func TestLibraryLoadContextCancel(t *testing.T) {
	res := compileTest(t, "l.pas", `library L;
function Eins: LongInt;
begin
  Eins := 1
end;
exports Eins;
begin
end.
`)
	loadCtx, cancel := context.WithCancel(context.Background())
	lib, err := runner.Load(loadCtx, res.Wasm, runner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close(context.Background())
	cancel()

	r, err := lib.Call(context.Background(), "Eins")
	if err != nil || runner.DecodeI32(r[0]) != 1 {
		t.Errorf("Call nach cancel(loadCtx) = %v, %v", r, err)
	}
}

// TestLibraryHaltZeroAndSuppressedError prüft Halt(0) und einen durch ExitProc
// unterdrückten Laufzeitfehler (ErrorAddr := nil): beide liefern *ExitError
// und beenden die Instanz.
func TestLibraryHaltZeroAndSuppressedError(t *testing.T) {
	t.Run("HaltZero", func(t *testing.T) {
		res := compileTest(t, "h.pas", `library H;
procedure Stop;
begin
  Halt(0)
end;
exports Stop;
begin
end.
`)
		lib, err := runner.Load(context.Background(), res.Wasm, runner.Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer lib.Close(context.Background())
		_, err = lib.Call(context.Background(), "Stop")
		var ee *runner.ExitError
		if !errors.As(err, &ee) || ee.Code != 0 {
			t.Fatalf("got %v, want *ExitError{Code: 0}", err)
		}
		if _, err := lib.Call(context.Background(), "Stop"); err == nil {
			t.Error("Folgeaufruf nach Halt(0) lieferte keinen Fehler")
		}
	})

	t.Run("SuppressedRuntimeError", func(t *testing.T) {
		res := compileTest(t, "s.pas", `library S;
var
  AltExit: Pointer;
procedure Catch;
begin
  WriteLn('abgefangen: ', ExitCode);
  ErrorAddr := nil;
  ExitCode := 5;
  ExitProc := AltExit
end;
procedure Boom;
var
  X: LongInt;
begin
  X := 0;
  WriteLn(1 div X)
end;
exports Boom;
begin
  AltExit := ExitProc;
  ExitProc := @Catch
end.
`)
		var out bytes.Buffer
		lib, err := runner.Load(context.Background(), res.Wasm, runner.Options{Stdout: &out})
		if err != nil {
			t.Fatal(err)
		}
		defer lib.Close(context.Background())
		_, err = lib.Call(context.Background(), "Boom")
		var ee *runner.ExitError
		if !errors.As(err, &ee) || ee.Code != 5 {
			t.Fatalf("got %v, want *ExitError{Code: 5}", err)
		}
		if !strings.Contains(out.String(), "abgefangen: 200") {
			t.Errorf("stdout = %q", out.String())
		}
		if _, err := lib.Call(context.Background(), "Boom"); err == nil {
			t.Error("Folgeaufruf nach unterdrücktem Fehler lieferte keinen Fehler")
		}
	})
}

func TestEncodeDecodeHelpers(t *testing.T) {
	if got := runner.DecodeI32(runner.EncodeI32(-42)); got != -42 {
		t.Errorf("I32: got %d", got)
	}
	if got := runner.DecodeU32(runner.EncodeU32(3000000000)); got != 3000000000 {
		t.Errorf("U32: got %d", got)
	}
	if got := runner.DecodeI64(runner.EncodeI64(-9000000000000)); got != -9000000000000 {
		t.Errorf("I64: got %d", got)
	}
	if got := runner.DecodeF32(runner.EncodeF32(-3.25)); got != -3.25 {
		t.Errorf("F32: got %g", got)
	}
	if got := runner.DecodeF64(runner.EncodeF64(1.25e100)); got != 1.25e100 {
		t.Errorf("F64: got %g", got)
	}
}
