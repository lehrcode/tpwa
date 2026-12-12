package compiler

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"
)

// etappe41: Schalter {$O} (Optimierung), {$D} (Zeilennummern) und {$R}
// (Bereichsprüfung) für das ganze Programm (docs/etappen.md, Etappe 41).

// compileFiles übersetzt p.pas (und weitere Dateien) mit opts.
func compileFiles(files map[string]string, opts Options) (*Result, error) {
	fsys := fstest.MapFS{}
	for name, src := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(src)}
	}
	opts.FS = fsys
	return Compile(context.Background(), "p.pas", opts)
}

// TestSwitchConflict prüft Error 917 bei einem Schalter, der einer Option
// widerspricht, in Programm und Unit; der gleichlautende Schalter ist
// erlaubt.
func TestSwitchConflict(t *testing.T) {
	const unit = "unit U;\n%s\ninterface\nimplementation\nend.\n"
	tests := []struct {
		name  string
		files map[string]string
		opts  Options
		want  string // leer: kein Fehler
	}{
		{"noopt O+", map[string]string{"p.pas": "{$O+}\nprogram P;\nbegin end.\n"},
			Options{NoOptimize: true}, "p.pas(1,1): Error 917: Switch conflict ({$O+} contradicts -noopt)"},
		{"noopt O+ in Unit", map[string]string{"p.pas": "program P;\nuses U;\nbegin end.\n",
			"u.pas": strings.Replace(unit, "%s", "{$R-,O+}", 1)},
			Options{NoOptimize: true}, "u.pas(2,1): Error 917: Switch conflict ({$O+} contradicts -noopt)"},
		{"nolines D+", map[string]string{"p.pas": "program P;\n{$D+}\nbegin end.\n"},
			Options{NoLines: true}, "p.pas(2,1): Error 917: Switch conflict ({$D+} contradicts -nolines)"},
		{"rangechecks R-", map[string]string{"p.pas": "program P;\n{$S+,R-}\nbegin end.\n"},
			Options{RangeChecks: true}, "p.pas(2,1): Error 917: Switch conflict ({$R-} contradicts -rangechecks)"},
		{"rangechecks R- in Unit", map[string]string{"p.pas": "program P;\nuses U;\nbegin end.\n",
			"u.pas": strings.Replace(unit, "%s", "{$R-}", 1)},
			Options{RangeChecks: true}, "u.pas(2,1): Error 917: Switch conflict ({$R-} contradicts -rangechecks)"},
		{"gleichlautend", map[string]string{"p.pas": "{$O-,D-,R+}\nprogram P;\nuses U;\nbegin end.\n",
			"u.pas": strings.Replace(unit, "%s", "{$O-,D-,R+}", 1)},
			Options{NoOptimize: true, NoLines: true, RangeChecks: true}, ""},
		{"später Wechsel", map[string]string{"p.pas": "program P;\nvar I: Integer;\n{$O-}\nbegin end.\n"},
			Options{}, "p.pas(3,1): Error 917: Switch conflict ({$O-} after the program heading)"},
		{"später gleicher Stand", map[string]string{"p.pas": "{$D-}\nprogram P;\nvar I: Integer;\n{$D-,O+,R-}\nbegin end.\n"},
			Options{}, ""},
		{"Unit ändert", map[string]string{"p.pas": "program P;\nuses U;\nbegin end.\n",
			"u.pas": "unit U;\ninterface\n{$R+}\nimplementation\n{$O-,D-}\nend.\n"},
			Options{}, ""},
		{"T nach uses", map[string]string{"p.pas": "program P;\n{$T-}\nuses U;\n{$T+}\nvar I: Integer;\n{$T+}\nbegin end.\n",
			"u.pas": "unit U;\ninterface\n{$T+}\nimplementation\n{$T+}\nend.\n"},
			Options{}, ""},
		{"T im Deklarationsteil", map[string]string{"p.pas": "program P;\nvar I: Integer;\n{$T+}\nbegin end.\n"},
			Options{}, "p.pas(3,1): Error 17: Invalid compiler directive ({$T+} in or after the declaration part)"},
		{"T im Implementation-Teil", map[string]string{"p.pas": "program P;\nuses U;\nbegin end.\n",
			"u.pas": "unit U;\ninterface\nimplementation\n{$T+}\nend.\n"},
			Options{}, "u.pas(4,1): Error 17: Invalid compiler directive ({$T+} in or after the declaration part)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compileFiles(tt.files, tt.opts)
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("unerwarteter Fehler: %v", err)
			case tt.want != "" && (err == nil || err.Error() != tt.want):
				t.Errorf("Fehler %v, erwartet %s", err, tt.want)
			}
			var d *Diagnostic
			if tt.want != "" && !errors.As(err, &d) {
				t.Errorf("kein *Diagnostic: %T", err)
			}
		})
	}
}

// TestSwitchIfOpt prüft, dass {$IFOPT} die Einstellung der Optionen sieht,
// in Programm und Unit: Ein falscher Zweig ergibt einen Übersetzungsfehler.
func TestSwitchIfOpt(t *testing.T) {
	const body = "{$IFOPT O%s} {$ELSE} falsch {$ENDIF}\n{$IFOPT D%s} {$ELSE} falsch {$ENDIF}\n" +
		"{$IFOPT R%s} {$ELSE} falsch {$ENDIF}\n{$IFOPT X+} {$ELSE} falsch {$ENDIF}\n"
	for _, tt := range []struct {
		opts    Options
		o, d, r string
	}{
		{Options{}, "+", "+", "-"},
		{Options{NoOptimize: true}, "-", "+", "-"},
		{Options{NoLines: true}, "+", "-", "-"},
		{Options{RangeChecks: true}, "+", "+", "+"},
	} {
		sw := strings.NewReplacer("O%s", "O"+tt.o, "D%s", "D"+tt.d, "R%s", "R"+tt.r).Replace(body)
		files := map[string]string{
			"p.pas": "program P;\nuses U;\n" + sw + "begin end.\n",
			"u.pas": "unit U;\ninterface\n" + sw + "implementation\nend.\n",
		}
		if _, err := compileFiles(files, tt.opts); err != nil {
			t.Errorf("%+v: %v", tt.opts, err)
		}
	}
}

// TestSwitchSameAsOption prüft, dass {$O-}, {$D-} und {$R+} dieselben
// Dateien erzeugen wie -noopt, -nolines und -rangechecks (alle Ziele).
func TestSwitchSameAsOption(t *testing.T) {
	const prog = `program P;
type
  TNote = 1..6;
var
  A: array[1..10] of Integer;
  N: TNote;
  I: Integer;
  B: Byte;
begin
  for I := 1 to 10 do A[I] := I * I;
  N := A[2];
  B := A[10] + N;
  WriteLn(A[I], ' ', N, ' ', B, ' ', 100 div (I - 10));
end.
`
	cases := []struct {
		sw   string
		opts Options
	}{
		{"{$O-}", Options{NoOptimize: true}},
		{"{$D-}", Options{NoLines: true}},
		{"{$R+}", Options{RangeChecks: true}},
		{"{$O-,D-,R+}", Options{NoOptimize: true, NoLines: true, RangeChecks: true}},
	}
	for _, target := range []Target{TargetWASIP1, TargetWin32, TargetWin64} {
		for _, c := range cases {
			// gleich lange Zeile 1, damit die Stellen übereinstimmen
			blank := "{" + strings.Repeat(" ", len(c.sw)-2) + "}"
			bin := func(first string, opts Options) []byte {
				opts.Target = target
				res, err := compileFiles(map[string]string{"p.pas": first + "\n" + prog}, opts)
				if err != nil {
					t.Fatalf("Ziel %d, %s: %v", target, c.sw, err)
				}
				if target == TargetWASIP1 {
					return res.Wasm
				}
				return res.Exe
			}
			byDirective := bin(c.sw, Options{})
			byOption := bin(blank, c.opts)
			if !bytes.Equal(byDirective, byOption) {
				t.Errorf("Ziel %d, %s: %d Byte mit Direktive, %d mit Option", target, c.sw, len(byDirective), len(byOption))
			}
			if bytes.Equal(byDirective, bin(blank, Options{})) {
				t.Errorf("Ziel %d, %s: ohne Wirkung", target, c.sw)
			}
		}
	}
}

// TestRangeChecksOff prüft, dass {$R-} (und die Vorgabe) dieselben Dateien
// erzeugt wie bisher ohne Bereichsprüfung, während {$R+} Prüfungen einfügt.
func TestRangeChecksOff(t *testing.T) {
	const prog = "program P;\nvar A: array[1..3] of Byte; I: Integer;\nbegin\n  I := 2;\n  A[I] := I;\n  WriteLn(A[I])\nend.\n"
	size := func(first string) int {
		res, err := compileFiles(map[string]string{"p.pas": first + "\n" + prog}, Options{})
		if err != nil {
			t.Fatal(err)
		}
		return len(res.Wasm)
	}
	def, off, on := size("{    }"), size("{$R-}"), size("{$R+}")
	if def != off {
		t.Errorf("{$R-} %d Byte, Vorgabe %d", off, def)
	}
	if on <= off {
		t.Errorf("{$R+} %d Byte, {$R-} %d: erwartet größer", on, off)
	}
}
