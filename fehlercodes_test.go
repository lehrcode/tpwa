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
		{902, `var A, B: Integer absolute 5; begin end.`},
		{902, `var A, B: Integer absolute $40:$49; begin end.`},
		{902, `var A: Integer absolute (5); begin end.`},
		{902, `var X: Byte; A: Byte absolute (X); begin end.`},
		{902, `label 1; var A: Integer absolute 1; begin end.`},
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
		{91, `var P: Pointer; begin for P^ := 1 to 2 do end.`},
		{91, `var P: Pointer; begin P^ = 1 end.`},
		{88, `type P = ^Integer; var Q: P; begin Q := Dispose(P) end.`},
		{85, `type F = function(X: Integer): Integer; var G: F; I: Integer; begin I := (G)(1) end.`},
		{85, `function H(X: Integer): Integer; begin H := 1 end; var I: Integer; begin I := (H)(1) end.`},
		{91, `procedure H(X: Byte); begin end; begin (H)(1) end.`},
		{91, `var P: procedure(X: Byte); begin (P)(1) end.`},
		{2, `var I: Integer; begin goto (1) end.`},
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
		{0, `const C: Word = SizeOf(Pointer); var P: Pointer; const D: Word = SizeOf(P^); begin end.`},
		{0, `var P: Pointer; const D = SizeOf(P^); begin end.`},
		{61, `var P: ^Byte; begin P := Pointer('a') end.`},
		{0, `const C = 'abc'; begin WriteLn((C)[1]) end.`},
	}},
	{"@ auf Umwandlungen und const-Parameter gibt es in TPWA nicht", []tp70Fall{
		{122, `var I: Integer; begin WriteLn(@Byte(I) = nil) end.`},
		{83, `procedure P(const A: Integer); begin if @A = nil then end; begin end.`},
		{113, `type T = procedure; var P: Pointer; begin @T(P^) := nil end.`},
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
	{"@ auf Variablen ohne Typ ist in TPWA auch mit {$T+} ein Pointer", []tp70Fall{
		{0, `{$T+} var P: Pointer; Q: ^Byte; begin Q := @P^ end.`},
	}},
	{"Zeigertypen mit gleichem Basistyp sind in TPWA verträglich", []tp70Fall{
		{0, `type P = ^Integer; var Q: ^Integer; begin Q := New(P) end.`},
	}},
	{"New verlangt in TPWA einen Typnamen in Klammern, with nimmt auch Funktionsergebnisse", []tp70Fall{
		{42, `type P = ^Integer; var Q: ^Integer; begin Q := New(^Integer) end.`},
		{85, `type P = ^Integer; var Q: P; begin Q := New P end.`},
		{0, `type R = record A: Byte end; P = ^R; begin with New(P)^ do A := 1 end.`},
	}},
	{"jeder String belegt in TPWA 256 Byte", []tp70Fall{
		{0, `var S: string[5]; begin string(S) := 'a' end.`},
		{0, `var S: string[5]; T: string; begin T := string(S) end.`},
	}},
	{"virtual ist in TPWA eine Direktive hinter dem Semikolon und braucht selbst eines", []tp70Fall{
		{85, `type T = object procedure M; virtual end; procedure T.M; begin end; begin end.`},
	}},
	{"hinter nil liest TPWA keinen Selektor, (nil)^ geht", []tp70Fall{
		{121, `begin FillChar(nil^, 1, 0) end.`},
		{121, `begin WriteLn(nil^) end.`},
	}},
	{"TPWA unterscheidet bei prozeduralen Werten nicht, ob sie in Klammern stehen", []tp70Fall{
		{0, `type F = function: Integer; var G: F; P: Pointer; begin P := @(G) end.`},
		{0, `var P: procedure; procedure Q(var X); begin end; begin Q((P)) end.`},
	}},
	{"P.Name und with P ohne ^ sind eine Erweiterung von TPWA", []tp70Fall{
		{0, `type T = object X: Integer; end; PT = ^T; var P: PT; begin (P).X := 1 end.`},
		{0, `type T = record X: Integer end; PT = ^T; var P: PT; begin WriteLn((P).X) end.`},
		{0, `type T = record X: Integer end; PT = ^T; var P: PT; begin with (P) do X := 1 end.`},
		{0, `type T = record X: Integer end; PT = ^T; var P: PT; begin WriteLn(PT(P).X) end.`},
	}},
	{"der Aufruf über eine Umwandlung geht in TPWA auch mit leeren Klammern und mit einem Selektor für String-Ergebnisse", []tp70Fall{
		{0, `type T = procedure; var P: Pointer; begin T(P^)() end.`},
		{0, `type T = function: Integer; var P: Pointer; I: Integer; begin I := T(P)() end.`},
		{0, `type T = function: string; var P: Pointer; begin WriteLn(T(P)[1]) end.`},
		{0, `function F: string; begin F := 'a' end; begin WriteLn((F)[1]) end.`},
		{0, `type T = function: Integer; var P: Pointer; begin WriteLn(SizeOf(T(P))) end.`},
	}},
	{"hinter der Umwandlung einer Prozedur meldet TPWA den fehlenden Wert statt des Anweisungsendes", []tp70Fall{
		{143, `type T = procedure; var P: Pointer; begin T(P)^ end.`},
		{143, `type T = procedure; var P: Pointer; begin T(P).X end.`},
	}},
	{"Prozedurvariablen lassen sich in TPWA in Zeiger umwandeln", []tp70Fall{
		{0, `type T = procedure; var G: T; P: Pointer; begin P := Pointer(G) end.`},
		{0, `type T = procedure; var G: T; L: LongInt; begin L := LongInt(G) end.`},
		{0, `type T = procedure; var G: T; begin Pointer(G) := nil end.`},
		{0, `var P: function(X: Byte): Byte; X: Pointer; begin X := Pointer(P) end.`},
	}},
	{"Integer hat in TPWA 4 Byte wie ein Zeiger", []tp70Fall{
		{0, `type T = procedure; var I: Integer; begin T(I) end.`},
		{122, `var I: Integer; begin (Word(I)) := 1 end.`},
		{0, `type R = record X: Integer end; T = function: Integer; var P: Pointer; begin with R(T(P)) do end.`},
	}},
	{"typisierte Konstanten sind in TPWA schreibgeschützt", []tp70Fall{
		{43, `const C: Integer = 5; begin (C) := 1 end.`},
		{43, `const C: Integer = 5; var A, B: Integer absolute C; begin A := 1 end.`},
	}},
	{"Funktionsaufrufe als Anweisung sind in TPWA immer erlaubt, {$X-} wirkt nicht", []tp70Fall{
		{0, `{$X-} type T = function: Integer; var P: Pointer; begin T(P) end.`},
	}},
	{"das Ziel von absolute wird in TPWA aufgelöst, bevor der neue Name gilt", []tp70Fall{
		{3, `var A, B: Integer absolute A; begin end.`},
		{3, `var A, B: Integer absolute B; begin end.`},
		{3, `var A: Integer absolute A; begin end.`},
		{3, `var A: Integer absolute A.X; begin end.`},
		{0, `var A: Integer; procedure P; var A: Byte absolute A; begin end; begin end.`},
		{0, `var A: Integer; procedure P; var B, A: Byte absolute A; begin end; begin end.`},
	}},
	{"hinter absolute nimmt TPWA nur Variablen, keine Felder über Self", []tp70Fall{
		{20, `var A: Integer absolute System; begin end.`},
		{42, `var A: Integer absolute string; begin end.`},
		{20, `type O = object X: Byte; procedure M; end; procedure O.M; var A: Byte absolute X; begin end; begin end.`},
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
	if n < 1600 {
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
