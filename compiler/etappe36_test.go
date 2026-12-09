package compiler

import (
	"context"
	stdpe "debug/pe"
	"encoding/binary"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler/internal/pe"
)

// etappe36: Ziel win64 – Gerüst, 64-Bit-Laufzeit, Encoder, PE32+ mit .pdata,
// erstes .exe (PLAN.md, Etappe 36).

func buildWin64(t *testing.T, src string) ([]byte, error) {
	t.Helper()
	res, err := Compile(context.Background(), "p.pas", Options{
		Target: TargetWin64,
		FS:     fstest.MapFS{"p.pas": {Data: []byte(src)}},
	})
	if err != nil {
		return nil, err
	}
	return res.Exe, nil
}

// TestWin64PEAndPData prüft PE32+-Kopf, Symbole, Importe, {$APPTYPE}, {$M}
// sowie dass .pdata sortiert und lückenlos ganz .text abdeckt.
func TestWin64PEAndPData(t *testing.T) {
	src := `program P;
{$M 2097152}
{$IFNDEF WIN64} FEHLER {$ENDIF}
{$IFNDEF MSWINDOWS} FEHLER {$ENDIF}
{$IFNDEF CPU64} FEHLER {$ENDIF}
{$IFNDEF CPUX64} FEHLER {$ENDIF}
{$IFNDEF CPUX86_64} FEHLER {$ENDIF}
{$IFDEF WIN32} FEHLER {$ENDIF}
{$IFDEF CPUX86} FEHLER {$ENDIF}
var
  I, S: Integer;
begin
  S := 0;
  for I := 1 to 10 do
    if I mod 2 = 0 then
      S := S + I;
  WriteLn(S);
  Halt(3)
end.
`
	exe, err := buildWin64(t, src)
	if err != nil {
		t.Fatal(err)
	}
	f := parsePE(t, exe)
	if f.Machine != stdpe.IMAGE_FILE_MACHINE_AMD64 {
		t.Errorf("Machine %x, want %x", f.Machine, stdpe.IMAGE_FILE_MACHINE_AMD64)
	}
	oh, ok := f.OptionalHeader.(*stdpe.OptionalHeader64)
	if !ok {
		t.Fatalf("OptionalHeader %T, want *OptionalHeader64", f.OptionalHeader)
	}
	if oh.Magic != 0x20B || oh.ImageBase != pe.ImageBase64 || oh.SizeOfStackReserve != 2097152 {
		t.Errorf("Magic=%x ImageBase=%x Stack=%d", oh.Magic, oh.ImageBase, oh.SizeOfStackReserve)
	}
	if oh.Subsystem != pe.SubsystemConsole {
		t.Errorf("Subsystem=%d, want %d", oh.Subsystem, pe.SubsystemConsole)
	}
	syms, err := f.ImportedSymbols()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ExitProcess:kernel32.dll", "WriteFile:kernel32.dll", "GetStdHandle:kernel32.dll", "VirtualAlloc:kernel32.dll"} {
		if !slices.Contains(syms, want) {
			t.Errorf("Import %s fehlt (%v)", want, syms)
		}
	}
	// .pdata sortiert und lückenlos von Anfang bis Ende von .text
	text := f.Section(".text")
	pdata := f.Section(".pdata")
	if pdata == nil {
		t.Fatal("Abschnitt .pdata fehlt")
	}
	ex := oh.DataDirectory[stdpe.IMAGE_DIRECTORY_ENTRY_EXCEPTION]
	if ex.VirtualAddress != pdata.VirtualAddress || ex.Size != pdata.VirtualSize {
		t.Errorf("EXCEPTION-Verzeichnis %+v != .pdata (%x, %x)", ex, pdata.VirtualAddress, pdata.VirtualSize)
	}
	pd, err := pdata.Data()
	if err != nil {
		t.Fatal(err)
	}
	if int(ex.Size)%12 != 0 || ex.Size == 0 {
		t.Fatalf(".pdata-Größe %d ungültig", ex.Size)
	}
	cur := text.VirtualAddress
	for off := uint32(0); off < ex.Size; off += 12 {
		begin := binary.LittleEndian.Uint32(pd[off:])
		end := binary.LittleEndian.Uint32(pd[off+4:])
		if begin != cur || end <= begin {
			t.Fatalf(".pdata[%d]: [%x..%x), erwartet Beginn %x", off/12, begin, end, cur)
		}
		cur = end
	}
	if cur != text.VirtualAddress+text.VirtualSize {
		t.Errorf(".pdata endet bei %x, .text endet bei %x", cur, text.VirtualAddress+text.VirtualSize)
	}
}

func TestWin64AppTypeAndLibrary(t *testing.T) {
	exe, err := buildWin64(t, "program P; {$APPTYPE GUI}\nbegin end.\n")
	if err != nil {
		t.Fatal(err)
	}
	oh := parsePE(t, exe).OptionalHeader.(*stdpe.OptionalHeader64)
	if oh.Subsystem != pe.SubsystemGUI {
		t.Errorf("Subsystem %d, want GUI (2)", oh.Subsystem)
	}
	// library unter win64 ist Error 902
	_, err = buildWin64(t, "library L;\nprocedure P; begin end;\nexports P;\nbegin end.\n")
	var d *Diagnostic
	if !errors.As(err, &d) || d.Code != 902 {
		t.Errorf("library win64: err = %v, want Error 902", err)
	}
}

// Nicht umgesetzte Sprachmittel der Teilmenge (Gleitkomma, Mengen) liefern
// in Etappe 36 Error 902 („ab Etappe 37“).
func TestWin64SubsetErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"float", "program P; var R: Real; begin R := 1.5; R := R + 2.0 end."},
		{"set", "program P; var A, B: set of Byte; begin A := [1]; B := A + [2] end."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildWin64(t, tc.src)
			var d *Diagnostic
			if !errors.As(err, &d) || d.Code != 902 || !strings.Contains(d.Msg, "Etappe 37") {
				t.Errorf("%s: err = %v, want Error 902 mit Etappe 37", tc.name, err)
			}
		})
	}
}

// external unter win64: 64-Bit-Ganzzahlen, Zeiger, Windows-Unit und stdcall/cdecl.
func TestWin64ExternalAndWindowsUnit(t *testing.T) {
	src := `program Ext64;
uses Windows;
function LLAbs(X: Int64): Int64; cdecl; external 'msvcrt' name '_abs64';
var
  A: Int64;
  V: DWORD;
begin
  A := LLAbs(-5000000000);
  V := GetVersion;
  if (A > 0) and (V <> 0) and (SizeOf(LONG_PTR) = 8) then
    Halt(0)
end.
`
	exe, err := buildWin64(t, src)
	if err != nil {
		t.Fatal(err)
	}
	syms, err := parsePE(t, exe).ImportedSymbols()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(syms, "_abs64:msvcrt.dll") {
		t.Errorf("Import _abs64:msvcrt.dll fehlt (%v)", syms)
	}
}
