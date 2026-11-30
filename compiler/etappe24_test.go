package compiler

import (
	"encoding/binary"
	"testing"
)

// etappe24: Ziel win32 – vollständiger Codegenerator (docs/etappen.md,
// Etappe 24). Die Ausgabe der Programme prüft TestProgramsWin32 im
// Wurzelverzeichnis (mit Windows oder Wine).

// Real, Int64, Comp, Single und Mengen übersetzt der Codegenerator jetzt.
func TestWin32Complete(t *testing.T) {
	_, err := buildWin32(t, `program P;
var R: Real; S: Single; C: Comp; L: Int64; M: set of Byte;
begin
  R := 1.5; S := R; C := R * 2; L := Trunc(R) * L shl 40 div 3;
  M := [1, 2] + [200] - [2];
  if (R > 1) and (L >= 0) and (M <= [1, 200]) then Halt(1)
end.
`)
	if err != nil {
		t.Fatal(err)
	}
}

// Prozedurale Werte in typisierten Konstanten und VMTs sind unter win32
// Code-Adressen: Im Datenabschnitt stehen Adressen aus .text statt
// Tabellenindizes.
func TestWin32ProcValues(t *testing.T) {
	exe, err := buildWin32(t, `program P;
type
  TProc = procedure;
  PObj = ^TObj;
  TObj = object
    constructor Init;
    procedure Run; virtual;
  end;
procedure A; begin end;
procedure B; begin end;
constructor TObj.Init; begin end;
procedure TObj.Run; begin end;
const Ops: array[1..2] of TProc = (A, B);
var O: TObj;
begin
  O.Init; O.Run; Ops[1]; Ops[2]
end.
`)
	if err != nil {
		t.Fatal(err)
	}
	f := parsePE(t, exe)
	text, data := f.Section(".text"), f.Section(".data")
	if text == nil || data == nil {
		t.Fatal("Abschnitte .text/.data fehlen")
	}
	b, err := data.Data()
	if err != nil {
		t.Fatal(err)
	}
	const base = 0x400000
	lo, hi := uint32(base)+text.VirtualAddress, uint32(base)+text.VirtualAddress+text.VirtualSize
	n := 0
	for i := 0; i+4 <= len(b); i += 4 {
		if v := binary.LittleEndian.Uint32(b[i:]); v >= lo && v < hi {
			n++
		}
	}
	// zwei Einträge in Ops, ein Slot in der VMT von TObj
	if n < 3 {
		t.Errorf("%d Code-Adressen in .data, want mindestens 3", n)
	}
}
