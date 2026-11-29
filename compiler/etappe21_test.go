package compiler

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/runner"
)

// etappe21: Der Scheduler ist entfernt (docs/etappen.md, Etappe 21).

// modExports liest die Namen der Export-Section eines WASM-Moduls.
func modExports(t *testing.T, wasm []byte) []string {
	t.Helper()
	if len(wasm) < 8 || string(wasm[:4]) != "\x00asm" {
		t.Fatal("kein WASM-Modul")
	}
	i := 8
	leb := func() int {
		var r, s int
		for {
			x := wasm[i]
			i++
			r |= int(x&0x7f) << s
			if x&0x80 == 0 {
				return r
			}
			s += 7
		}
	}
	var names []string
	for i < len(wasm) {
		id := wasm[i]
		i++
		end := i + leb()
		if id == 7 { // Export
			for n := leb(); n > 0; n-- {
				l := leb()
				names = append(names, string(wasm[i:i+l]))
				i += l + 1 // Name, Art
				leb()      // Index
			}
		}
		i = end
	}
	return names
}

const schedSrc = `program P;
uses Crt;

procedure Ablauf(N: Integer);
var
  S: string;
  I, K: Integer;
begin
  K := 0;
  for I := 1 to N do
  begin
    WriteLn(I);
    K := K + I
  end;
  ReadLn(S);
  Delay(1);
  Halt(K)
end;

begin
  Ablauf(3)
end.
`

// Ein Programm mit allen früheren Anhaltepunkten exportiert nur noch
// memory, _start, _exit und die Globalen __rt_*.
func TestNoSchedulerExports(t *testing.T) {
	got := modExports(t, compilePascal(t, schedSrc))
	slices.Sort(got)
	want := []string{"__rt_code", "__rt_file", "__rt_func", "__rt_line", "_exit", "_start", "memory"}
	if !slices.Equal(got, want) {
		t.Errorf("Exporte %v, want %v", got, want)
	}
}

// Ohne goto wird eine Routine strukturiert übersetzt, und ihre skalaren
// Parameter und Variablen liegen in WASM-Locals, auch mit WriteLn, ReadLn,
// Delay und Halt (bis Etappe 20: Dispatch-Schleife, alles im Frame).
func TestLocalsWithoutScheduler(t *testing.T) {
	var fn *ir.Func
	_, err := Compile(context.Background(), "p.pas", Options{
		FS: fstest.MapFS{"p.pas": {Data: []byte(schedSrc)}},
		inspect: func(m *ir.Module) {
			for _, f := range m.Funcs {
				if strings.EqualFold(f.Name, "Ablauf") {
					fn = f
				}
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if fn == nil {
		t.Fatal("Routine Ablauf fehlt")
	}
	if fn.HasGoto {
		t.Error("Routine ohne goto hat HasGoto")
	}
	locals := 0
	for _, v := range fn.Vars {
		if v.Scalar && !v.Addressed && v.Mem != ir.MemComp {
			if v.Storage != ir.Local {
				t.Errorf("Variable %s: Ablage %v, want Local", v.Name, v.Storage)
			}
			locals++
		}
	}
	if locals < 3 { // N, I, K
		t.Errorf("nur %d skalare Variablen geprüft", locals)
	}
}

// Abbruch über ctx braucht keinen Anhaltepunkt: Eine Endlosschleife ohne
// Ausgabe endet, wenn ctx abläuft (wazero, WithCloseOnContextDone).
func TestEndlessLoopCancel(t *testing.T) {
	wasm := compilePascal(t, "program P;\nvar I: LongInt;\nbegin\n  I := 0;\n  while True do\n    Inc(I)\nend.\n")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := runner.Run(ctx, wasm, runner.Options{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Run = %v, want DeadlineExceeded", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("Abbruch dauerte %v", d)
	}
}

// Den Intrinsic _Suspend gibt es nicht mehr; ein Aufruf ist ein unbekannter
// Bezeichner.
func TestNoSuspendIntrinsic(t *testing.T) {
	_, err := Compile(context.Background(), "p.pas", Options{
		FS: fstest.MapFS{"p.pas": {Data: []byte("program P;\nbegin\n  if _Suspend(1, 0) <> 0 then\nend.\n")}},
	})
	var d *Diagnostic
	if !errors.As(err, &d) || !strings.Contains(d.Msg, "Unknown identifier") {
		t.Errorf("Compile = %v, want Unknown identifier", err)
	}
}
