package check

import (
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/parser"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
	"github.com/lehrcode/tpwa/rtl"
)

// checkWithCrt prüft src mit der eingebauten Unit Crt aus rtl.FS.
func checkWithCrt(t *testing.T, src string) *Info {
	t.Helper()
	lx, err := lexer.New(source.NewLoader(rtl.FS, nil), "crt.pas", source.NewDefines())
	if err != nil {
		t.Fatal(err)
	}
	f, err := parser.Parse(lx)
	if err != nil {
		t.Fatal(err)
	}
	crt := f.(*ast.Unit)
	lx, err = lexer.New(source.NewLoader(fstest.MapFS{"t.pas": {Data: []byte(src)}}, nil), "t.pas", source.NewDefines())
	if err != nil {
		t.Fatal(err)
	}
	prog, err := parser.Parse(lx)
	if err != nil {
		t.Fatal(err)
	}
	info, err := Check(prog, Config{System: system, Units: map[string]*ast.Unit{"crt": crt},
		Embedded: map[*ast.Unit]bool{crt: true}})
	if err != nil {
		t.Fatal(err)
	}
	return info
}

// calledProcs zählt die Aufrufe je Name der gerufenen Routine.
func calledProcs(info *Info) map[string]int {
	n := map[string]int{}
	for _, call := range info.Calls {
		if call.Kind == CallProc && call.Proc != nil {
			n[call.Proc.Name()]++
		}
	}
	return n
}

// TestReadKeyWide prüft, dass ReadKey der Unit Crt dort zu _ReadKeyW wird,
// wo sein Ergebnis ein WideChar wird (Etappe 44), und sonst ReadKey bleibt.
func TestReadKeyWide(t *testing.T) {
	info := checkWithCrt(t, `uses Crt;
var W: WideChar; C: Char;
procedure Zeige(X: WideChar); begin end;
begin
  W := ReadKey;            { Zuweisung }
  W := Crt.ReadKey();      { qualifiziert, mit Klammern }
  Zeige(ReadKey);          { Wertparameter }
  if ReadKey = W then;     { Vergleich mit WideChar }
  if 'ä' = ReadKey then;   { Literal mit einem Zeichen }
  C := ReadKey;            { Char bleibt Char }
  if ReadKey = 'a' then;   { ASCII-Literal: Char }
  W := C
end.`)
	got := calledProcs(info)
	if got["_readkeyw"] != 5 || got["readkey"] != 2 {
		t.Errorf("Aufrufe: _ReadKeyW %d (erwartet 5), ReadKey %d (erwartet 2)", got["_readkeyw"], got["readkey"])
	}
	for e, tv := range info.Types {
		if call := info.Calls[e]; call != nil && call.Proc != nil && call.Proc.Name() == "_readkeyw" && tv.Type != types.WideChar {
			t.Errorf("Typ des Aufrufs von _ReadKeyW: %v", tv.Type)
		}
	}
}

// TestReadKeyWideOwn prüft, dass eine eigene Funktion ReadKey nicht ersetzt
// wird.
func TestReadKeyWideOwn(t *testing.T) {
	info := checkWithCrt(t, `uses Crt;
var W: WideChar;
function ReadKey: Char; begin ReadKey := 'x' end;
begin
  W := ReadKey
end.`)
	if got := calledProcs(info); got["_readkeyw"] != 0 || got["readkey"] != 1 {
		t.Errorf("Aufrufe: %v", got)
	}
}
