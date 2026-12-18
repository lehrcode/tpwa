package compiler

import (
	"bytes"
	"context"
	stdelf "debug/elf"
	"errors"
	"strings"
	"testing"

	"github.com/lehrcode/tpwa/compiler/internal/elf"
)

// etappe57: Ziel linux32 – i386 mit dem Codegenerator x86 (PLAN.md,
// Etappe 57).

// TestLinux32ELF prüft Symbole des Ziels, Layout32, den ELF32-Kopf für
// i386, die Lage von .data an elf.FirstSectionVA, den Einsprung _start
// und die Symboltabelle.
func TestLinux32ELF(t *testing.T) {
	res, err := Compile(context.Background(), "p.pas", Options{Target: TargetLinux32, FS: src(`program P;
{$IFNDEF GNULINUX} FEHLER {$ENDIF}
{$IFNDEF LINUX32} FEHLER {$ENDIF}
{$IFNDEF CPU32} FEHLER {$ENDIF}
{$IFNDEF CPUX86} FEHLER {$ENDIF}
{$IFDEF LINUX64} FEHLER {$ENDIF}
{$IFDEF CPU64} FEHLER {$ENDIF}
{$IFDEF CPUX64} FEHLER {$ENDIF}
{$IFDEF MSWINDOWS} FEHLER {$ENDIF}
{$IFDEF WIN32} FEHLER {$ENDIF}
{$IFDEF WASIP1} FEHLER {$ENDIF}
{$R nichtda.res} {$ICON nichtda.ico} {$APPTYPE GUI}
type
  Vier = array[0..SizeOf(Integer) - 4] of Byte;  { Layout32 }
  Zeiger = array[0..SizeOf(Pointer) - 4] of Byte;
var
  I: Integer;
begin
  for I := 1 to 3 do
    WriteLn(I)
end.
`)})
	if err != nil {
		t.Fatal(err)
	}
	f, err := stdelf.NewFile(bytes.NewReader(res.Exe))
	if err != nil {
		t.Fatal(err)
	}
	if f.Class != stdelf.ELFCLASS32 || f.Machine != stdelf.EM_386 || f.Type != stdelf.ET_EXEC {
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
	if names["_start"] != f.Entry || names["main"] == 0 || names["System._ErrorTrap"] == 0 || names["System.SigHandler"] == 0 {
		t.Errorf("Einsprung %#x, Symbole _start %#x, main %#x", f.Entry, names["_start"], names["main"])
	}
	for _, s := range f.Sections {
		if s.Name == ".idata" || s.Name == ".pdata" {
			t.Errorf("Abschnitt %s unter Linux", s.Name)
		}
	}
}

// TestLinux32Errors: external ist unter linux32 Error 902, _Syscall gibt
// es nur in der Laufzeit, die Unit Windows fehlt.
func TestLinux32Errors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		code int
		msg  string
	}{
		{"external", "program P;\nprocedure X; external 'libc' name 'x';\nbegin end.", 902, "external under linux32"},
		{"syscall", "program P;\nbegin\n  WriteLn(_Syscall(20))\nend.", 3, "_Syscall"},
		{"windows", "program P;\nuses Windows;\nbegin end.", 15, "Windows.pas"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Compile(context.Background(), "p.pas", Options{Target: TargetLinux32, FS: src(c.src)})
			var d *Diagnostic
			if !errors.As(err, &d) || d.Code != c.code || !strings.Contains(d.Msg, c.msg) {
				t.Errorf("err = %v, want Error %d mit %q", err, c.code, c.msg)
			}
		})
	}
}
