package compiler

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/runner"
)

// etappe32: {$M} mit einer bis drei Zahlen, heapmax ohne feste Grenze
// (PLAN.md, Etappe 32). Der Lexer liest die Werte als uint64, der Compiler
// prüft sie gegen die Breite von Cardinal des Ziels.
func TestHeapSizeLimit(t *testing.T) {
	for _, target := range []Target{TargetWASIP1, TargetWin32} {
		for src, want := range map[string]string{
			"program P;\n{$M 65536,4294967295}\nbegin end.":            "",
			"program P;\n{$M 65536,0,4294967295}\nbegin end.":          "",
			"program P;\n{$M 65536,4294967295,4294967295}\nbegin end.": "",
			"program P;\n  {$M 65536,4294967296}\nbegin end.":          "p.pas(2,3): Error 17: Invalid compiler directive (heap size above 4294967295)",
			"program P;\n{$M 65536,0,4294967296}\nbegin end.":          "p.pas(2,1): Error 17: Invalid compiler directive (heap size above 4294967295)",
			"program P;\n{$M 65536,4294967296,4294967296}\nbegin end.": "p.pas(2,1): Error 17: Invalid compiler directive (heap size above 4294967295)",
		} {
			_, err := Compile(context.Background(), "p.pas", Options{Target: target, FS: fstest.MapFS{"p.pas": {Data: []byte(src)}}})
			got := ""
			if err != nil {
				got = err.Error()
				var d *Diagnostic
				if !errors.As(err, &d) {
					t.Errorf("%q: kein *Diagnostic: %v", src, err)
				}
			}
			if got != want {
				t.Errorf("Ziel %d, %q:\n got %q\nwant %q", target, src, got, want)
			}
		}
	}
}

// Ein heapmin, der nicht zu bekommen ist, beendet das Programm vor der ersten
// Anweisung mit Runtime error 203 ohne Stelle und Exit-Code 203.
func TestHeapMinStartupError(t *testing.T) {
	res, err := Compile(context.Background(), "etappe32/zuviel.pas", Options{FS: os.DirFS("../testdata")})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code, err := runner.Run(context.Background(), res.Wasm, runner.Options{Stdout: &out})
	var rte *runner.RuntimeError
	if !errors.As(err, &rte) || rte.Code != 203 || rte.Line != 0 || code != 203 {
		t.Fatalf("code %d, err %v, want Runtime error 203 ohne Stelle", code, err)
	}
	if out.Len() != 0 {
		t.Errorf("Ausgabe %q, want keine", out.String())
	}
}
