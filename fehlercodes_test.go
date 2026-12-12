package tpwa_test

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler"
)

// tp70Ausnahmen sind die Programme aus testdata/etappe49/tp70_fehler.tsv, bei
// denen TPWA bewusst eine andere Nummer als TP 7.0 meldet, nach Gründen.
var tp70Ausnahmen = []struct {
	grund  string
	faelle []tp70Fall
}{
	{"ein zweites $ELSE ist in TPWA ein Fehler", []tp70Fall{
		{128, `{$IFDEF X} {$ELSE} {$ELSE} {$ENDIF} begin end.`},
	}},
	{"ein unvollständiger Exponent ist in TPWA ein Fehler", []tp70Fall{
		{6, `begin WriteLn(1e) end.`},
	}},
	{"Laufvariablen sind in TPWA einfache Variablen des eigenen Blocks", []tp70Fall{
		{91, `var R: record X: Integer end; begin for R.X := 1 to 2 do end.`},
		{97, `var B: LongBool; begin for B := False to True do end.`},
		{91, `var A: array[1..2] of Byte; begin for A[1] := 1 to 2 do end.`},
		{97, `var I: Integer; procedure P; begin for I := 1 to 2 do end; begin end.`},
		{97, `const C: Integer = 1; begin for C := 1 to 2 do end.`},
	}},
	{"TPWA hat Int64", []tp70Fall{
		{0, `begin WriteLn($1FFFFFFFF) end.`},
	}},
	{"TPWA überliest unbekannte Schalter und kennt größere und kürzere $M", []tp70Fall{
		{0, `{$Z+} begin end.`},
		{0, `{$M 1} begin end.`},
		{0, `{$M 99999999,0,0} begin end.`},
	}},
	{"TPWA nimmt hier auch Ausdrücke an", []tp70Fall{
		{0, `var F: file of Byte; begin Write(F, 5) end.`},
		{0, `begin WriteLn(SizeOf(5)) end.`},
		{0, `begin WriteLn(High(5)) end.`},
		{0, `function F: Pointer; begin F := nil end; begin if Assigned(F) then end.`},
		{0, `function F: Integer; begin F := 1 end; begin WriteLn(SizeOf(F)) end.`},
		{0, `var I: Integer; begin WriteLn(SizeOf(I + 1)) end.`},
		{29, `begin WriteLn(High(1.5)) end.`},
	}},
	{"TPWA erlaubt Strukturen über 64 KB", []tp70Fall{
		{0, `var X: array[0..40000] of Integer; begin end.`},
	}},
	{"TPWA hat strukturierte Funktionsergebnisse", []tp70Fall{
		{0, `type T = record X: Integer end; function F: T; begin end; begin end.`},
	}},
	{"Name() ist in TPWA auch ohne Parameter gültig, also fehlt die Klammer zu", []tp70Fall{
		{89, `procedure P; begin end; begin P(1) end.`},
		{89, `begin Exit(5) end.`},
		{89, `procedure Q; begin end; begin Q(1) := 2 end.`},
		{89, `function F: Integer; begin F := 1 end; begin F(1) := 2 end.`},
		{89, `type T = object procedure M; end; var O: T; procedure T.M; begin end; begin O.M(1) end.`},
		{89, `function F: Integer; begin F := 1 end; begin WriteLn(@F(1) = nil) end.`},
	}},
	{"feste Adressen gibt es in TPWA nicht", []tp70Fall{
		{902, `var A: Byte absolute 5; begin end.`},
	}},
	{"Pointer hat in TPWA keinen Wert hinter ^, und New und Dispose brauchen einen Typ: immer Error 65", []tp70Fall{
		{65, `var P: Pointer; begin New(P) end.`},
		{65, `var P: Pointer; begin Dispose(P) end.`},
		{65, `var P: Pointer; I: Integer; begin I := P^ end.`},
		{65, `var P: Pointer; begin WriteLn(P^) end.`},
		{65, `var P: Pointer; procedure Q(X: Integer); begin end; begin Q(P^) end.`},
		{65, `var P: Pointer; B: Byte; begin Move(P^, B, 1) end.`},
		{65, `var P: Pointer; begin FillChar(P^, 1, 0) end.`},
		{65, `var P: Pointer; procedure Q(var X); begin end; begin Q(P^) end.`},
		{65, `var P: Pointer; procedure Q(var X: Byte); begin end; begin Q(P^) end.`},
		{65, `var P: Pointer; B: Byte; begin B := Byte(P^) end.`},
		{65, `var P: Pointer; begin Byte(P^) := 1 end.`},
		{65, `var P: Pointer; begin Inc(P^) end.`},
		{65, `var P: Pointer; begin P^.X := 1 end.`},
		{65, `var P: Pointer; begin P^[1] := 1 end.`},
		{65, `var P: Pointer; begin P^ end.`},
		{65, `var P: Pointer; begin WriteLn(SizeOf(P^)) end.`},
		{65, `var P: Pointer; begin if P^ = nil then end.`},
		{65, `var P: Pointer; begin with P^ do end.`},
	}},
	{"eine Anweisung beginnt in TPWA nie mit einer Klammer", []tp70Fall{
		{113, `begin (1) := 1 end.`},
	}},
	{"TP liest I und vermisst das Zeichen, das im Zusammenhang folgt; TPWA meldet immer 142", []tp70Fall{
		{142, `var I: Integer; J: Integer; begin J := I(1) end.`},
		{142, `var I: Integer; begin WriteLn(I(1)) end.`},
		{142, `var I: Integer; begin if I(1) then end.`},
		{142, `var I: Integer; begin while I(1) do end.`},
		{142, `var I: Integer; begin I := I(1) + 2 end.`},
		{142, `var I: Integer; begin I := (I(1)) end.`},
		{142, `var I: Integer; begin repeat until I(1) end.`},
	}},
	{"Dateien in Komponenten sind in TPWA immer ein Fehler, Objekte nie", []tp70Fall{
		{63, `type T = file of record F: Text end; begin end.`},
		{0, `type O = object end; T = file of O; begin end.`},
		{63, `type T = file of array[1..2] of file; begin end.`},
	}},
	{"TPWA liest die ganze Anweisung, bevor es die Namen auflöst", []tp70Fall{
		{91, `procedure Q; begin end; begin Q = 1 end.`},
		{91, `procedure Q; begin end; begin Q + 1 end.`},
		{91, `begin WriteLn = 1 end.`},
		{85, `var I: Integer; begin I 1 end.`},
		{3, `var I: Integer; begin I: 1 end.`},
		{91, `function F: Integer; begin F := 1 end; begin F = 1 end.`},
	}},
	{"ebenso bei einer Konstante: in TPWA 143", []tp70Fall{
		{143, `const C = 5; var I: Integer; begin I := C(1) end.`},
	}},
	{"TPWA ist bei Konstanten teils großzügiger, teils strenger", []tp70Fall{
		{0, `const C = 'abc'; var D: Char; begin D := C[1] end.`},
		{100, `const C: array[1..2] of Char = 'a'; begin end.`},
		{0, `const C: array[1..2] of Char = ('ab'); begin end.`},
		{0, `const C: array[1..1] of Integer = 5; begin end.`},
		{42, `const C: record X: Integer end = (); begin end.`},
	}},
	{"@ auf Umwandlungen und const-Parameter gibt es in TPWA nicht", []tp70Fall{
		{122, `var I: Integer; begin WriteLn(@Byte(I) = nil) end.`},
		{83, `procedure P(const A: Integer); begin if @A = nil then end; begin end.`},
	}},
	{"fehlender Dateiname: in TPWA ein eigener Fehler", []tp70Fall{
		{14, `{$I} begin end.`},
	}},
	{"TPWA liest nach \"end.\" nicht weiter", []tp70Fall{
		{0, `{$IFDEF X} {$ELSE} begin end.`},
	}},
	{"TPWA unterscheidet hier keine Funktionen mit Parametern", []tp70Fall{
		{21, `var X: Length; begin end.`},
	}},
	{"New als Funktion braucht in TPWA einen Konstruktor", []tp70Fall{
		{20, `type P = ^Integer; begin New(P) end.`},
		{20, `type P = ^Integer; var Q: P; begin Q := New(P) end.`},
		{42, `type P = ^Integer; var Q: P; begin Q := New(Q) end.`},
	}},
}

// tp70Fall ist ein Programm mit der Nummer, die TPWA meldet (0 = keine).
type tp70Fall struct {
	code int
	src  string
}

// TestErrorCodesTP70 vergleicht die Nummern der Compilerfehler mit dem echten
// TP 7.0 (Etappe 49, gemessen am 12. 12. 2026).
func TestErrorCodesTP70(t *testing.T) {
	data, err := os.ReadFile("testdata/etappe49/tp70_fehler.tsv")
	if err != nil {
		t.Fatal(err)
	}
	exceptions := map[string]int{}
	for _, a := range tp70Ausnahmen {
		for _, f := range a.faelle {
			if _, dup := exceptions[f.src]; dup {
				t.Errorf("Ausnahme doppelt: %s", f.src)
			}
			exceptions[f.src] = f.code
		}
	}
	n := 0
	for i, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 4 {
			t.Fatalf("Zeile %d: %d Spalten", i+1, len(f))
		}
		want, err := strconv.Atoi(f[0])
		if err != nil {
			t.Fatal(err)
		}
		n++
		src := f[3]
		if code, ok := exceptions[src]; ok {
			if code == want {
				t.Errorf("Ausnahme überflüssig: %s", src)
			}
			want = code
			delete(exceptions, src)
		}
		if got, msg := errorCode(t, src); got != want {
			t.Errorf("%s\n\terwartet Error %d (TP: %s %s)\n\terhalten Error %d %s", src, want, f[0], f[1], got, msg)
		}
	}
	if n < 1000 {
		t.Errorf("nur %d Fälle", n)
	}
	for src := range exceptions {
		t.Errorf("Ausnahme ohne Fall in der Tabelle: %s", src)
	}
}

// errorCode übersetzt src und liefert die Nummer des Compilerfehlers (0 = keiner).
func errorCode(t *testing.T, src string) (int, string) {
	t.Helper()
	fsys := fstest.MapFS{"t.pas": {Data: []byte(src + "\n")}}
	_, err := compiler.Compile(t.Context(), "t.pas", compiler.Options{FS: fsys})
	if err == nil {
		return 0, ""
	}
	var ce *compiler.Diagnostic
	if !errors.As(err, &ce) {
		t.Fatalf("%s: kein Compilerfehler: %v", src, err)
	}
	return ce.Code, ce.Msg
}
