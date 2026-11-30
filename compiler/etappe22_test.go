package compiler

import (
	"slices"
	"testing"
)

// etappe22: Objekte (docs/etappen.md, Etappe 22).

// Die VMT eines Typs wird erst gefüllt, wenn ein Konstruktor sie benutzt;
// vorher sind seine virtuellen Methoden keine Wurzeln der Erreichbarkeit
// (Etappe 18). Statische Methoden zählen nur, wenn sie aufgerufen werden.
func TestObjectReachability(t *testing.T) {
	src := `program P;
type
  TBenutzt = object
    constructor Init;
    procedure Virt; virtual;
    procedure Statisch;
  end;
  TNie = object
    constructor Init;
    procedure Virt; virtual;
  end;
constructor TBenutzt.Init; begin end;
procedure TBenutzt.Virt; begin WriteLn('v') end;
procedure TBenutzt.Statisch; begin end;
constructor TNie.Init; begin end;
procedure TNie.Virt; begin WriteLn('n') end;
var B: TBenutzt;
begin
  B.Init;
  B.Virt
end.
`
	_, names := modSections(t, compilePascal(t, src))
	for _, n := range []string{"TBenutzt.Init", "TBenutzt.Virt"} {
		if !slices.Contains(names, n) {
			t.Errorf("%s fehlt im Modul (Funktionen: %v)", n, names)
		}
	}
	for _, n := range []string{"TBenutzt.Statisch", "TNie.Init", "TNie.Virt"} {
		if slices.Contains(names, n) {
			t.Errorf("%s ist im Modul, obwohl unerreichbar", n)
		}
	}
}
