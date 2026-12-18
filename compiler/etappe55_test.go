package compiler

import (
	"bytes"
	"context"
	stdelf "debug/elf"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler/internal/elf"
)

// etappe55: Ziel linux64 – ELF, Systemaufrufe, Laufzeit über eine
// WASI-Schicht (PLAN.md, Etappe 55).

func buildLinux64(t *testing.T, files fstest.MapFS) ([]byte, error) {
	t.Helper()
	res, err := Compile(context.Background(), "p.pas", Options{Target: TargetLinux64, FS: files})
	if err != nil {
		return nil, err
	}
	return res.Exe, nil
}

func src(s string) fstest.MapFS { return fstest.MapFS{"p.pas": {Data: []byte(s)}} }

// TestLinux64ELF prüft Symbole des Ziels, Layout64, den ELF-Kopf, die
// Lage von .data an elf.FirstSectionVA, den Einsprung _start und die
// Symboltabelle.
func TestLinux64ELF(t *testing.T) {
	exe, err := buildLinux64(t, src(`program P;
{$IFNDEF GNULINUX} FEHLER {$ENDIF}
{$IFNDEF LINUX64} FEHLER {$ENDIF}
{$IFNDEF CPU64} FEHLER {$ENDIF}
{$IFNDEF CPUX64} FEHLER {$ENDIF}
{$IFNDEF CPUX86_64} FEHLER {$ENDIF}
{$IFDEF MSWINDOWS} FEHLER {$ENDIF}
{$IFDEF WASIP1} FEHLER {$ENDIF}
{$IFDEF UNIX} FEHLER {$ENDIF}
{$IFDEF CPU32} FEHLER {$ENDIF}
{$R nichtda.res} {$ICON nichtda.ico} {$APPTYPE GUI}
type
  Acht = array[0..SizeOf(Integer) - 8] of Byte; { Layout64 }
var
  I: Integer;
begin
  for I := 1 to 3 do
    WriteLn(I)
end.
`))
	if err != nil {
		t.Fatal(err)
	}
	f, err := stdelf.NewFile(bytes.NewReader(exe))
	if err != nil {
		t.Fatal(err)
	}
	if f.Class != stdelf.ELFCLASS64 || f.Machine != stdelf.EM_X86_64 || f.Type != stdelf.ET_EXEC {
		t.Errorf("Kopf %v %v %v", f.Class, f.Machine, f.Type)
	}
	if d := f.Section(".data"); d == nil || d.Addr != elf.FirstSectionVA {
		t.Errorf(".data %+v", d)
	}
	syms, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]uint64{}
	for _, s := range syms {
		names[s.Name] = s.Value
	}
	if names["_start"] != f.Entry || names["main"] == 0 || names["System._ErrorTrap"] == 0 {
		t.Errorf("Einsprung %#x, Symbole _start %#x, main %#x", f.Entry, names["_start"], names["main"])
	}
	for _, s := range f.Sections {
		if s.Name == ".pdata" || s.Name == ".idata" {
			t.Errorf("Abschnitt %s unter Linux", s.Name)
		}
	}
}

// TestLinux64Errors: external ist unter linux64 Error 902, _Syscall gibt
// es nur in der Laufzeit (Error 3 wie unbekannt, auch unter wasip1), die
// Unit Windows fehlt (Error 15).
func TestLinux64Errors(t *testing.T) {
	cases := []struct {
		name   string
		target Target
		src    string
		code   int
		msg    string
	}{
		{"external", TargetLinux64, "program P;\nprocedure X; external 'libc' name 'x';\nbegin end.", 902, "external under linux64"},
		{"syscall", TargetLinux64, "program P;\nbegin\n  WriteLn(_Syscall(39))\nend.", 3, "_Syscall"},
		{"syscallQualified", TargetLinux64, "program P;\nbegin\n  WriteLn(System._Syscall(39))\nend.", 3, "_Syscall"},
		{"syscallWasi", TargetWASIP1, "program P;\nbegin\n  _Syscall(60, 0)\nend.", 3, "_Syscall"},
		{"windows", TargetLinux64, "program P;\nuses Windows;\nbegin end.", 15, "Windows.pas"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Compile(context.Background(), "p.pas", Options{Target: c.target, FS: src(c.src)})
			var d *Diagnostic
			if !errors.As(err, &d) || d.Code != c.code || !strings.Contains(d.Msg, c.msg) {
				t.Errorf("err = %v, want Error %d mit %q", err, c.code, c.msg)
			}
		})
	}
	// eigene Routine namens _Syscall ist erlaubt
	if _, err := buildLinux64(t, src("program P;\nfunction _Syscall(N: Integer): Integer; begin _Syscall := N end;\nbegin WriteLn(_Syscall(1)) end.")); err != nil {
		t.Errorf("eigenes _Syscall: %v", err)
	}
}
