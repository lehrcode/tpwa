package compiler

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Etappe 45: case mit Sprungtabellen (docs/etappen.md, Etappe 45).

// switchesOf übersetzt src und liefert je Routine (Anzeigename) die Zahl
// der Sprungtabellen und die Längen ihrer Tabellen.
func switchesOf(t *testing.T, src string, opts Options) map[string][]int {
	t.Helper()
	out := map[string][]int{}
	opts.FS = fstest.MapFS{"p.pas": {Data: []byte(src)}}
	opts.inspect = func(m *ir.Module) {
		for _, f := range m.Funcs {
			if f.RTL {
				continue
			}
			for _, b := range f.Blocks {
				if sw, ok := b.Term.(ir.Switch); ok {
					out[f.Display] = append(out[f.Display], len(sw.Targets))
				}
			}
		}
	}
	if _, err := Compile(context.Background(), "p.pas", opts); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestSwitchThresholds prüft an testdata/etappe45/schwellen.pas, welche
// case-Anweisung eine Sprungtabelle bekommt und wie lang sie ist: überall
// gleich, auch mit -noopt.
func TestSwitchThresholds(t *testing.T) {
	src, err := os.ReadFile("../testdata/etappe45/schwellen.pas")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{
		"VierMarken":   4,
		"VierBereiche": 50,
		"Dicht":        16,
		"BreitTabelle": 256,
		"Spanne4096":   4096,
	}
	for _, target := range []Target{TargetWASIP1, TargetWin32, TargetWin64} {
		for _, noopt := range []bool{false, true} {
			got := switchesOf(t, string(src), Options{Target: target, NoOptimize: noopt})
			for name, n := range want {
				if g := got[name]; len(g) != 1 || g[0] != n {
					t.Errorf("%v noopt=%v: %s: Tabellen %v, want [%d]", target, noopt, name, g, n)
				}
			}
			for name, g := range got {
				if _, ok := want[name]; !ok {
					t.Errorf("%v noopt=%v: %s: Tabellen %v, want Vergleichskette", target, noopt, name, g)
				}
			}
		}
	}
}

// TestSwitchSelectorTypes: Jeder Ordinaltyp bekommt eine Tabelle, auch mit
// 64 Bit und nahe den Grenzen des Typs.
func TestSwitchSelectorTypes(t *testing.T) {
	for _, tt := range []struct{ typ, labels string }{
		{"Byte", "250, 251, 254, 255"},
		{"ShortInt", "-128, -127, -126, -125"},
		{"Char", "'a', 'b', 'c', 'f'..'z'"},
		{"WideChar", "#$20AC, #$20AD, #$20AE, #$20B0"},
		{"Word", "65532, 65533, 65534, 65535"},
		{"LongInt", "Low(LongInt), -2147483647, -2147483646, -2147483645"},
		{"LongWord", "2147483647, 2147483648, 2147483649, 2147483650"},
		{"Int64", "Low(Int64), Low(Int64) + 1, Low(Int64) + 2, Low(Int64) + 3"},
		{"QWord", "18446744073709551612, 18446744073709551613, 18446744073709551614, 18446744073709551615"},
		{"Integer", "-2, -1, 0, 1"},
	} {
		for _, target := range []Target{TargetWASIP1, TargetWin32, TargetWin64} {
			src := fmt.Sprintf("program P;\nprocedure Q(X: %s);\nbegin\n  case X of\n    %s: WriteLn('ja');\n  else\n    WriteLn('nein');\n  end;\nend;\nvar V: %s;\nbegin\n  Q(V);\nend.\n", tt.typ, tt.labels, tt.typ)
			if got := switchesOf(t, src, Options{Target: target}); len(got["Q"]) != 1 {
				t.Errorf("%v %s: Tabellen %v, want eine", target, tt.typ, got["Q"])
			}
		}
	}
}

// TestSwitchGoto: Auch die Dispatch-Schleife (goto) übersetzt Switch.
func TestSwitchGoto(t *testing.T) {
	const src = `program P;
procedure Q(X: LongInt);
label L;
begin
L:
  case X of
    0: WriteLn('a');
    1: begin X := 0; goto L; end;
    2: begin X := 1; goto L; end;
    3: WriteLn('d');
  end;
end;
begin
  Q(2);
end.
`
	if got := switchesOf(t, src, Options{}); len(got["Q"]) != 1 {
		t.Errorf("Tabellen %v, want eine", got["Q"])
	}
}

// TestSwitchManyTargets: Tausende verschiedene Ziele lassen sich für alle
// Ziele übersetzen (Schachtelung der Blöcke unter WASM).
func TestSwitchManyTargets(t *testing.T) {
	var b strings.Builder
	b.WriteString("program P;\nvar X, S: LongInt;\nbegin\n  case X of\n")
	for i := range 3000 {
		fmt.Fprintf(&b, "    %d: S := S + %d;\n", i, i*7)
	}
	b.WriteString("  end;\n  WriteLn(S);\nend.\n")
	for _, target := range []Target{TargetWASIP1, TargetWin32, TargetWin64} {
		for _, noopt := range []bool{false, true} {
			n := 0
			for _, g := range switchesOf(t, b.String(), Options{Target: target, NoOptimize: noopt}) {
				n += len(g)
			}
			if n != 1 {
				t.Errorf("%v noopt=%v: %d Tabellen, want 1", target, noopt, n)
			}
		}
	}
}
