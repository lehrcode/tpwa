# Sprache und Units von TPWA

Diese Referenz beschreibt, was ein Programm in TPWA benutzen kann: die Typen
und Sprachmittel, auch über Turbo Pascal 7.0 hinaus, Objekte, externe Routinen,
die Direktiven, die mitgelieferten Units mit allen Typen,
Konstanten, Variablen und Routinen sowie alle Fehlermeldungen. Abweichungen
von Turbo Pascal 7.0 sind mit **Abweichung** markiert und in
[abweichungen.md](abweichungen.md) begründet.

Was hier „unter `win32`“ steht, gilt ebenso für `win64`, wenn nicht
ausdrücklich anders vermerkt; „unter Windows“ meint beide Ziele. Das Ziel
`linux64` (statisches ELF für GNU/Linux auf x86-64, seit Etappe 55) hat
Typen und Größen wie `win64` (`Integer` und `Cardinal` 64 Bit, Zeiger
8 Byte) und die Laufzeit wie `wasip1`; Abweichungen davon stehen jeweils
dabei. Das Ziel `linux32` (statisches ELF für i386, seit Etappe 57) hat
Typen und Größen wie `win32` und `wasip1` (32 Bit) und sonst alles wie
`linux64`: Was hier „unter `linux64`“ steht, gilt ebenso für `linux32`,
wenn nicht ausdrücklich anders vermerkt. Auf 64-Bit-Linux laufen
`linux32`-Programme über die IA32-Emulation des Kernels; ist sie
abgeschaltet (`ia32_emulation=0`, seit Kernel 6.7 möglich), starten sie
nicht. Wie unter `win32` wird SSE2 vorausgesetzt. Zum Lesen
der Signaturen: `var` heißt, dass eine Variable übergeben werden muss; Teile
in `[ ]` sind optional.

**Inhalt:** [Typen](#typen) · [Objekte](#objekte) ·
[Externe Routinen](#externe-routinen) ·
[Direktiven](#direktiven) ([Schalter](#schalter),
[Bedingte Übersetzung](#bedingte-übersetzung),
[Vordefinierte Symbole](#vordefinierte-symbole),
[Ressourcen](#ressourcen)) · [Units](#units): [System](#system),
[Crt](#crt), [Dos](#dos), [WinDos](#windos), [Strings](#strings),
[WideStrUtils](#widestrutils), [Windows](#windows), [CommDlg](#commdlg) ·
[Fehlermeldungen](#fehlermeldungen) ([Compilerfehler](#compilerfehler),
[Laufzeitfehler](#laufzeitfehler))

## Typen

| Typ | Wertebereich | Größe |
| --- | --- | --- |
| `Boolean` | `False`, `True` | 1 Byte |
| `LongBool` | `False`, `True`; jeder Wert ungleich 0 ist `True` (wie in TP 7, für `BOOL` der Windows-API, siehe unten) | 4 Byte |
| `Char` | ein Byte, `#0`..`#255` | 1 Byte |
| `WideChar` | ein Unicode-Zeichen, `#0`..`#$FFFF` (siehe unten; aus Delphi) | 2 Byte |
| `ShortInt` | −128..127 | 1 Byte |
| `Byte` | 0..255 | 1 Byte |
| `SmallInt` | −32768..32767 (aus Delphi) | 2 Byte |
| `LongInt` | −2147483648..2147483647 | 4 Byte |
| `Integer` | plattformabhängig: auf 32-Bit-Zielen derselbe Typ wie `LongInt` (wie Delphi, **Abweichung:** TP: `Integer` 16 Bit), unter `win64` derselbe wie `Int64` (Delphi: immer 32 Bit) | 4 Byte (`win64`: 8) |
| `Int64` | −9223372036854775808..9223372036854775807 (aus Delphi 4) | 8 Byte |
| `Word` | 0..65535 | 2 Byte |
| `LongWord` | 0..4294967295 (aus Delphi, siehe unten) | 4 Byte |
| `Cardinal` | plattformabhängig: auf 32-Bit-Zielen derselbe Typ wie `LongWord`, unter `win64` derselbe wie `QWord`; Typ von `SizeOf`, `Ofs`, `MemAvail` und Größen | 4 Byte (`win64`: 8) |
| `QWord` | 0..18446744073709551615 (aus Free Pascal, siehe unten) | 8 Byte |
| `Real`, `Double`, `Extended` | Gleitkomma doppelter Genauigkeit (**Abweichung:** alle gleich) | 8 Byte |
| `Comp` | Real-Typ, gespeichert als 64-Bit-Ganzzahl wie in TP (siehe unten) | 8 Byte |
| `Single` | Gleitkomma einfacher Genauigkeit | 4 Byte |
| `Pointer` | untypisierter Zeiger, `nil` | 4 Byte (`win64`: 8) |
| `PChar` | `^Char`: nullterminierter String wie in TP 7 (siehe unten) | 4 Byte (`win64`: 8) |
| `PWideChar` | `^WideChar`: nullterminierter UTF-16-String wie in Delphi, für die Windows-API (siehe unten) | 4 Byte (`win64`: 8) |
| `Text` | Textdatei (Aufbau: `TextRec` in der Unit Dos) | 536 Byte (`win64`: 560) |

Dazu die Typkonstruktoren der Sprache: `string` und `string[n]` (immer
256 Byte, höchstens 255 Bytes Text), `array`, `record`, `set of`, `file`,
`file of T`, `^T`, Aufzählungen, Teilbereiche und prozedurale Typen
(`procedure(…)`, `function(…): T`, so groß wie ein Zeiger; siehe unten).
Aufzählungen und Teilbereiche belegen wie in TP 1, 2 oder 4 Byte, je nach Wertebereich.
Dateivariablen (`file`, `file of T`) belegen 272 Byte (`win64`: 288).

**Aufzählungen mit festen Werten** (Delphi 6):
`type TFarbe = (Rot = 1, Gruen, Blau = 4, Weiss = 7);` – ohne Angabe gilt
Vorgänger + 1 (`Gruen` = 2), der erste Name ohne Angabe ist 0. Werte dürfen
negativ sein, sich wiederholen oder einen früheren Namen nennen
(`(X = 5, Y = X)`). `Low`/`High` sind der kleinste und größte Wert, auch
Werte dazwischen ohne Namen gehören zum Typ (`TFarbe(3)`); `Succ`/`Pred`,
`Inc`/`Dec` und `for` laufen über alle Ordinalwerte. Größe nach dem
Wertebereich, Mengen nur, wenn er in 0..255 liegt.

**`LongBool`** ist ein Wahrheitswert mit 4 Byte wie `BOOL` der
Windows-API: Jeder Wert ungleich 0 gilt als `True`; beim Lesen wird
normalisiert, danach verhält er sich wie `Boolean` (`Ord` 0 oder 1,
`Write` `TRUE`/`FALSE`, `not`, `and`, `or`, `xor`, Vergleiche auch
gemischt). `True` wird als 1 gespeichert. `Boolean` und `LongBool` sind in
beide Richtungen zuweisbar; `var`-Parameter verlangen den gleichen Typ.
`LongBool(x)` wandelt einen Ordinalwert um (ungleich 0 → `True`). Nicht als
Mengenbasis, Array-Index, `for`-Laufvariable oder `case`-Selektor.
Faustregel an DLL-Grenzen: `LongBool` für `BOOL` der Windows-API,
`Boolean` für `bool` aus C – bei `Boolean`-Ergebnissen externer Funktionen
und `Boolean`-Parametern eigener `stdcall`/`cdecl`-Routinen zählt nur das
unterste Byte.

Jede Zuweisung an eine Variable mit 1 oder 2 Byte kürzt den Wert auf diese
Breite, wie in TP: `Byte` 255 + 1 ergibt 0, `Word` 65535 + 1 ergibt 0,
`SmallInt` 32767 + 1 ergibt −32768. Gerechnet wird in 32 Bit.

**`LongWord` (`Cardinal`)** rechnet ohne Vorzeichen in 32 Bit (Überlauf
modulo 2³²; Vergleiche, `div`, `mod` und `shr` ohne Vorzeichen). Gemischte
Ausdrücke folgen Delphi:

- `LongWord` mit `LongWord`, `Byte`, `Word`, einem Teilbereich ab 0 oder
  einer nicht-negativen Konstante ergibt `LongWord`: `W + 1`, `W and $FF`
  und `W > 0` bleiben in 32 Bit.
- `LongWord` mit einem Typ mit Vorzeichen (`Integer`, `SmallInt`,
  `ShortInt`), einer negativen Konstante oder `Int64` rechnet in `Int64`:
  `W + I` kann negativ werden. `-W` ist `Int64`.
- Konstanten: `$80000000`..`$FFFFFFFF` sind sonst wie in TP negative
  `LongInt`-Werte, im `LongWord`-Zusammenhang (Zuweisung, Parameter,
  Vergleich, `case`-Marke, typisierte Konstante, auch in gefalteten
  Ausdrücken wie `$80000000 or $40000000`) aber positiv: `W := $FFFFFFFF`
  ist 4294967295, `$FFFFFFFF = High(LongWord)` ist `True`, `$FFFFFFFF < 0`
  ebenfalls. Eine Konstante außerhalb 0..4294967295 als `LongWord`-Wert ist
  Error 76 (`W := -1`); Variablen werden ohne Prüfung abgeschnitten.
- Ein Teilbereich mit Obergrenze über `MaxLongInt` (`0..$FFFFFFFF`,
  `3000000000..4000000000`) hat den Basistyp `LongWord`. `set of LongWord`
  und `array[LongWord]` gehen nicht (zu groß).
- `Ord`, `Succ`, `Pred`, `Abs`, `Sqr`, `Low`, `High` liefern `LongWord`;
  `Trunc` und `Round` liefern `Integer`. `Write`, `Read`, `Str` und
  `Val` arbeiten ohne Vorzeichen.

**`QWord`** rechnet ohne Vorzeichen in 64 Bit (Überlauf modulo
2⁶⁴; Vergleiche, `div`, `mod` und `shr` ohne Vorzeichen). Einen zweiten
Namen `UInt64` gibt es nicht. Gemischte Ausdrücke:

- `QWord` mit `QWord`, `LongWord`, `Word`, `Byte`, einem Teilbereich ab 0
  oder einer nicht-negativen Konstante ergibt `QWord`.
- `QWord` mit einem Typ mit Vorzeichen (`ShortInt` … `Int64`) oder einer
  negativen Konstante ergibt `Int64` (dieselben Bits bei `+`, `-`, `*`;
  `div`/`mod` mit Vorzeichen). Wer ohne Vorzeichen rechnen will, wandelt
  mit `QWord(…)` um. Vergleiche sind trotzdem mathematisch richtig:
  `High(QWord) > -1` ist `True`. `-Q` ist `Int64`.
- Mit `Real`, `Double` oder `Single` wird exakt gerundet nach `Double`
  umgewandelt (`High(QWord)` ergibt 1.8446744074E+19).
- Konstanten: Dezimalzahlen von 9223372036854775808 bis
  18446744073709551615 sind `QWord`-Konstanten, größere Error 76.
  `$8000000000000000`..`$FFFFFFFFFFFFFFFF` sind `Int64` (negativ), gelten
  aber im `QWord`-Zusammenhang ohne Vorzeichen: `Q := $FFFFFFFFFFFFFFFF`
  ist `High(QWord)`. Konstantenausdrücke rechnen ohne Vorzeichen, Überlauf
  ist Error 76 (`High(QWord) + 1`, `Q := -1`).
- `Ord`, `Succ`, `Pred`, `Inc`, `Dec`, `Odd`, `Abs` (ohne Wirkung), `Low`,
  `High`, `for` (auch bis `High(QWord)`) und `case` gehen; als Index von
  Arrays und Basis von Mengen nicht (wie `Int64`).
  `Write`, `Read`, `Str` und `Val` arbeiten ohne Vorzeichen (`Val` meldet
  negative Werte als Fehler).
- An der Grenze zu `external`-Routinen wie `Int64`.

**`Integer` und `Cardinal`** sind je nach Ziel zweite Namen:
auf `wasip1` und `win32` für `LongInt` und `LongWord`, unter `win64` für
`Int64` und `QWord`. Meldungen nennen den festen Typ (`LongInt`). Wo die
Breite fest sein muss (Dateiformate, typisierte Dateien, Strukturen des
Betriebssystems), `LongInt`/`LongWord` nehmen. Bei `external`-Routinen
entspricht C-`int` `LongInt`, `unsigned`/`DWORD` `LongWord`,
`INT_PTR`/`SSIZE_T` `Integer` und `UINT_PTR`/`SIZE_T` `Cardinal`; ein als
`Integer` deklariertes Ergebnis einer C-Funktion mit `int` ist unter
`win64` falsch. `Length`, `Pos`, `IOResult`, `ParamCount`, `Random(n)` (mit
`Int64`), `Trunc`, `Round` und `P - Q` liefern `Integer`, `SizeOf`, `Ofs`,
`MemAvail` und `MaxAvail` `Cardinal`. `MaxInt` ist `High(Integer)`.
`$FFFFFFFF` ist neben `Cardinal` 4294967295, sonst −1.

**`Int64`** rechnet in 64 Bit, sobald ein Operand `Int64` ist; sonst
bleibt es bei 32 Bit (`MaxLongInt + 1` als `LongInt`-Ausdruck läuft also
über, `Int64(MaxLongInt) + 1` nicht). Zuweisungen an kleinere Ganzzahltypen
schneiden ab. `Int64` geht in `Write`, `Read`, `Str`, `Val`, `Inc`, `Dec`,
`Abs`, `Sqr`, `Odd`, `Succ`, `Pred`, `Ord`, `Low`, `High` und als
`for`-Laufvariable und als `case`-Selektor, aber nicht als
Array-Index, Mengen- oder Teilbereichs-Basistyp. Als Grenze eines
Teilbereichs ist eine Konstante vom Typ `Int64` oder `QWord` erlaubt, wenn ihr
Wert in `LongInt` bzw. `LongWord` passt; `array[1..SizeOf(Pointer)]` und
`1..Length('abc')` gehen also auf allen Zielen. Dezimalkonstanten über
`MaxLongInt` (bis `High(Int64)`) und Hexkonstanten mit 9 bis 16 Ziffern
sind `Int64`. `Trunc` und `Round` liefern `Integer` (auf 32-Bit-Zielen
`LongInt`).

**`Comp`** ist ein Real-Typ: Ausdrücke rechnen in Gleitkomma, `Write` gibt
Exponentialschreibweise aus. Gespeichert wird aber wie in TP eine
64-Bit-Ganzzahl: `C := 2.5` ergibt 2 (Gleichstand zur geraden Zahl), Werte
außerhalb ergeben `$8000000000000000`. Zwischen `Int64` und
`Comp`-Variablen wird exakt kopiert.

Texte sind UTF-8: Ein Umlaut belegt zwei Bytes, `'ä'` ist deshalb ein
String und kein `Char`, und `Length('Größe')` ist 7.

### WideChar

Ein `WideChar` ist ein einzelnes Unicode-Zeichen bis U+FFFF (Zeichen wie
Emojis darüber passen nicht hinein). Es ist ein Ordinaltyp wie `Char`:
`Ord`, `Succ`, `Pred`, `Inc`, `Dec`, `Low`, `High`, Vergleiche, `case`,
Array-Index und `for`-Schleifen gehen, Arithmetik nicht (`w + 1` ist ein
Fehler, `Ord(w) + 1` geht).

```pascal
var W: WideChar; S: string;
begin
  W := 'ä';                  { ein Literal mit einem Zeichen }
  W := #$20AC;               { '€' als Codepoint }
  if W = '€' then WriteLn('Euro: ', W, ' = ', Ord(W));   { Euro: € = 8364 }
  case W of
    'a'..'z': WriteLn('klein');
    'ä', 'ö', 'ü': WriteLn('Umlaut')
  end;
  S := 'Preis: ' + W;        { als String wird es UTF-8 }
  WriteLn(Length(S))         { 10: Length zählt Bytes }
end.
```

- **Konstanten:** Ein Literal mit genau einem Zeichen (`'ä'`, `'€'`) ist dort
  ein `WideChar`, wo eines erwartet wird; sonst bleibt es ein String.
  `#n` von 256 bis 65535 ist ein `WideChar`, `#n` bis 255 bleibt ein Byte
  (`#$E9` ist also **nicht** `'é'`). Zeichen ab U+10000, Surrogate und
  Noncharacters (`#$FFFE`, `#$FFFF`, `#$FDD0`..`#$FDEF`) ergeben als
  Konstante Error 76.
- **Umwandlungen:** Ein `Char` wird automatisch zum `WideChar` (über seinen
  Code, Bytes 128..255 werden also U+0080..U+00FF); umgekehrt nur mit
  `Char(w)`. Wo ein String erwartet wird (Zuweisung, `+`, Vergleich mit
  einem String, `Length`, `Pos`, `Assign`, …), wird ein `WideChar` als UTF-8
  eingesetzt; `Length(w)` liefert also 1 bis 3. `WideChar(n)` und `Word(w)`
  wandeln wie bei anderen Ordinaltypen.
- **Ausgabe und Eingabe:** `Write(w)` schreibt UTF-8, die Breite in `w:n`
  zählt Zeichen. `Read(F, w)` liest ein UTF-8-Zeichen; ungültige Bytes und
  Zeichen ab U+10000 ergeben `#$FFFD`, das Zeilenende `#10`, das Dateiende
  `#26`. `file of WideChar` speichert 2 Byte je Zeichen.
- **Vorsicht bei `s[i]`:** `s[i]` ist ein **Byte**. `w := s[1]` mit
  `s = 'ä'` ergibt `'Ã'` (das erste UTF-8-Byte). Die Zeichen eines Strings
  liefern `UTF8Next` und `for w in s do` (siehe [Pascal Strings](#pascal-strings)).

### Auswahl mit `case`

Als Selektor geht jeder Ordinaltyp, auch `Int64` und `QWord`. Trifft eine
Marke mehrfach zu, gilt der erste Zweig. Leere Bereiche (`9..5`) sind
erlaubt und treffen nie zu. Marken außerhalb des Selektortyps sind bei
`LongWord` und `QWord` Error 76; sonst werden sie auf 32 Bit gekürzt, so
dass `$FFFFFFFF` bei `LongInt` den Wert −1 trifft und `300` bei `Byte` nie.

Ab vier Marken, die dicht beieinander liegen, übersetzt TPWA `case` mit
einer Sprungtabelle: Der passende Zweig ist dann unabhängig von der Zahl
der Marken gleich schnell erreicht. Ein Bereich `a..b` zählt als eine
Marke. Tabellen haben höchstens 4096 Einträge, höchstens 64 je Marke, und
mindestens jeder vierte muss belegt sein; sonst vergleicht das Programm
die Marken der Reihe nach, häufige gehören dann nach vorn. Die Bedeutung
ist in beiden Fällen gleich.

### Prozedurale Typen

Wie in TP kann eine Variable eine Prozedur oder Funktion aufnehmen:

```pascal
type
  TFunc = function(X: Real): Real;

function Quadrat(X: Real): Real;
begin
  Quadrat := X * X
end;

function Summe(F: TFunc; N: Integer): Real;   { Funktionsparameter }
var I: Integer; S: Real;
begin
  S := 0;
  for I := 1 to N do S := S + F(I);
  Summe := S
end;

var F: TFunc;
begin
  F := Quadrat;              { Zuweisung ohne Aufruf }
  WriteLn(F(3):0:1);         { 9.0 }
  WriteLn(Summe(Quadrat, 3):0:1)   { 14.0 }
end.
```

- Zuweisen lassen sich nur Prozeduren und Funktionen, die auf oberster
  Ebene eines Programms oder einer Unit stehen; verschachtelte Routinen
  ergeben Error 143, Standardroutinen wie `WriteLn` Error 20. Parameter
  (Anzahl, Art, Typen) und Ergebnistyp müssen übereinstimmen, die Namen nicht.
- Eine parameterlose Funktionsvariable `F` ruft im Ausdruck auf (`I := F`);
  nur bei der Zuweisung an eine andere Prozedurvariable (`G := F`) wird
  kopiert. Eine parameterlose Prozedurvariable ist als Anweisung ein Aufruf
  (`P;`, auch `A[1];` oder `R.P;`).
- `nil` ist erlaubt; geprüft wird mit `@P = nil`, denn `@P` liefert den Wert
  als `Pointer`. `@Name` ist ein `Pointer` auf die Routine, `TProc(Ptr)`
  wandelt zurück. Ein Aufruf über `nil` ergibt Laufzeitfehler 216. Die
  Adresse der Variable `P` selbst liefert `@@P` (TP 7), ebenfalls als
  `Pointer`.
- **Aufruf über eine Umwandlung** wie in TP: `TProc(X)` verhält sich wie eine
  Prozedurvariable. `TProc(X);` ruft auf, `I := TFunc(X) + 1` ebenso, mit
  Parametern `TBinOp(X)(1, 2)`; `F := TFunc(X)` und `@TFunc(X)` rufen nicht
  auf. Ohne Klammern aufrufen lässt sich nur die Umwandlung einer Variable
  (`TProc(nil)` ist Error 20, `TProc(Suche('x'))` Error 122; dafür
  `TProc(Suche('x'))()` schreiben).
- `LongInt(F)` und `Pointer(F)` rufen eine Funktionsvariable `F` ohne Parameter
  auf und wandeln ihr Ergebnis um; ihren Wert liefert `@F`.
- **Adressen von Methoden und verschachtelten Routinen** wie in TP 7:
  `@Typ.Methode` (auch `@Unit.Typ.Methode` und `Addr(…)`) und `@Innen` mit
  einer verschachtelten Routine `Innen` sind immer ein `Pointer`, auch mit
  `{$T+}` und in typisierten Konstanten. `@Typ.Methode` nennt den Typ, nicht
  eine Instanz (`@Obj.Methode` und in einer Methode `@Methode` sind Error
  143), und meint genau die Methode dieses Typs, auch wenn sie virtuell ist;
  Konstruktoren und Destruktoren gehen ebenso. Die Werte taugen zum
  Vergleichen und Eintragen in Tabellen, **nicht zum Aufrufen**: Die Routinen
  erwarten einen versteckten ersten Parameter (`Self` bzw. den Rahmen der
  äußeren Routine). Mit `TProc(P)` umgewandelt und gerufen, ist das Verhalten
  undefiniert, unter `wasip1` meist Laufzeitfehler 216.
- Typisierte Konstanten dürfen Routinen enthalten:
  `const Ops: array[1..2] of TBinOp = (Plus, Minus);`.
- **Leere Klammern** (wie in Delphi): Routinen ohne Parameter
  dürfen mit `()` deklariert und aufgerufen werden – `procedure P();`,
  `function F(): Integer;`, `P()`, `X := F()`, `Obj.M()`,
  `New(P, Init())`, `inherited M()`, `WriteLn()`, `Random()`, auch in
  prozeduralen Typen (`procedure()`, `function(): Integer`). Kopf und
  Definition passen mit und ohne `()` zueinander. Mit `()` wird **immer
  aufgerufen**: `PV := Waehle()` weist das Ergebnis der Funktion `Waehle`
  zu, `PV := Waehle` die Funktion selbst (Error 26, wenn sie nicht zum Typ
  passt), `PV := Proc()` mit einer Prozedur ist Error 143.

### Untypisierte Zeiger: `P^` mit `Pointer`

`P^` mit `P: Pointer` ist wie in TP eine Variable ohne Typ, wie ein
untypisierter Parameter. Sie steht dort, wo es auf den Typ nicht ankommt:

```pascal
var
  P: Pointer;
  B: array[1..4] of Byte;
begin
  GetMem(P, 4);
  FillChar(P^, 4, 1);
  Byte(P^) := 7;           { Umwandlung in einen beliebigen Typ }
  Move(P^, B, 4);
  WriteLn(B[1], B[2]);     { 71 }
  FreeMem(P, 4)
end.
```

- Erlaubt in `FillChar`, `Move`, `BlockRead`, `BlockWrite` und `SetTextBuf`,
  als Argument für untypisierte `var`- und `const`-Parameter, hinter `@` und
  in Umwandlungen (`TRec(P^).Feld`, `string(P^)`). Eine Zuweisung an `P^` ist
  Error 43, als Wert passt es nirgends (meist Error 26).
- `SizeOf(P^)` ist 0, ebenso bei einem untypisierten Parameter:
  `FillChar(P^, SizeOf(P^), 0)` löscht also nichts. Auch `New(P)` und
  `Dispose(P)` arbeiten mit Größe 0: `P` wird `nil` bzw. bleibt, wie es ist.
  Für Speicher ohne Typ sind `GetMem` und `FreeMem` gedacht.
- Mit `nil` ist ein Zugriff Laufzeitfehler 216, außer bei der Länge 0
  (`GetMem(P, 0)` liefert `nil`).

### Klammern um Variablen

Klammern ändern an einer Variable nichts, und hinter einer Klammer sind
Selektoren erlaubt, wie in TP:

```pascal
var
  P: PChar;
  I: Integer;
  Z: array[0..3] of Char;
begin
  Z[0] := 'a'; Z[1] := 'b'; Z[2] := 'c'; Z[3] := #0;
  P := Z;
  (P + 1)^ := 'X';              { auch am Anfang einer Anweisung }
  WriteLn(P, (P + 1)[1]);       { aXcc }
  (I) := 5;
  WriteLn(Integer((@I)^))       { 5 }
end.
```

`(@I)^` hat ohne `{$T+}` keinen Typ, daher die Umwandlung. Der Ausdruck in der
Klammer muss den Selektor erlauben: `(I + 1)^`,
`(S + 'a')[1]` und `('abc')[1]` sind Error 121. Eine Zuweisung an einen Wert
in Klammern ist Error 122 (`(I + 1) := 1`), ein Aufruf in Klammern als
Anweisung Error 122 oder 143 (`(P);`).

### Automatische Dereferenzierung

Ist `P` ein typisierter Zeiger auf einen Record oder ein [Objekt](#objekte),
geht `P.Name` auch ohne `^`, wie in Delphi und Go (Erweiterung, immer an):

```pascal
type
  PKnoten = ^TKnoten;
  TKnoten = record
    Wert: Integer;
    Next: PKnoten
  end;
var
  K: PKnoten;
begin
  New(K);
  New(K.Next);
  K.Wert := 1;             { = K^.Wert }
  K.Next.Wert := 2;        { = K^.Next^.Wert }
  with K.Next do           { = with K^.Next^ do }
    WriteLn(Wert)
end.
```

- Gilt für Felder, Methoden (statisch und virtuell, mit und ohne Klammern),
  `with` und Funktionsergebnisse vom Zeigertyp. `nil` ergibt wie mit `^`
  Laufzeitfehler 216.
- Nur **eine Ebene**: Bei einem Zeiger auf einen Zeiger, `Pointer`, `PChar`
  und Zeigern auf andere Typen bleibt `P.Name` Error 121 und `with P do`
  Error 75. Arrays brauchen das `^` weiterhin (`P^[1]`).

### PChar

Ein `PChar` zeigt auf Bytes, die mit `#0` enden (TP 7, erweiterte Syntax
immer an). Damit lassen sich Texte über 255 Bytes verarbeiten; die
Routinen dazu stehen in der Unit [Strings](#strings).

```pascal
uses Strings;
var
  Buf: array[0..79] of Char;
  P: PChar;
begin
  P := 'Hallo';             { Literal: liegt nullterminiert im Speicher }
  StrCopy(Buf, P);          { null-basiertes Char-Array als PChar }
  StrCat(Buf, ', Welt');
  WriteLn(Buf, ' ', StrLen(Buf));   { Hallo, Welt 11 }
  P := Buf + 7;             { Zeigerarithmetik in Bytes }
  WriteLn(P, ' ', P - Buf, ' ', P[0])   { Welt 7 W }
end.
```

- **Verträglich mit `PChar`:** konstante Strings (Literale, `#`-Folgen,
  `Char`-Konstanten, benannte String-Konstanten; eine `WideChar`-Konstante
  als UTF-8) und null-basierte `Char`-Arrays (`array[0..N] of Char`). Ein
  `string` nicht: dafür `StrPCopy` und `StrPas`.
- **`P[I]`** ist das Byte an Versatz `I` (lesen und schreiben, ohne
  Bereichsprüfung). `P + N`, `N + P`, `P - N` ergeben `PChar`
  (auch mit einem null-basierten `Char`-Array als `P`: `Buf + 7`), `P - Q`
  den Abstand in Bytes (**Abweichung:** `Integer` statt `Word`),
  `Inc(P[, N])` und `Dec(P[, N])` verschieben. Das gilt für jeden Zeiger auf `Char`, nicht
  für andere Zeigertypen.
- **Konstanten und Anfangswerte:** `const P: PChar = Buf;`, auch `Buf + 7`,
  `M[2]`, `R.Name + 1` und in Arrays und Records. `Buf` muss eine globale
  Variable oder eine typisierte Konstante sein, Index und Summand konstant
  (sonst Error 133).
- **`Write`** schreibt bis `#0`, Breite in Bytes; `nil` schreibt nichts.
  `Read` in ein `PChar` gibt es nicht.
- **Literale sind schreibgeschützt:** `P := 'abc'; P[0] := 'x'` ergibt
  Laufzeitfehler 216, ebenso `StrCopy`, `Move` oder `FillChar` auf ein
  Literal. Für veränderbare Texte ein `Char`-Array oder Speicher vom Heap
  nehmen. (**Abweichung:** Schreiben über einen `var`-Parameter, dem `P^`
  übergeben wurde, über untypisierte Parameter wie bei `BlockRead` und über
  Felder in `with P^ do` wird nicht geprüft.)

### Char-Arrays als String

Ein `Char`-Array mit höchstens 255 Elementen gilt überall, wo ein String als
Wert steht, als String: in Zuweisungen, Verkettungen, Vergleichen, als Wert-
und `const`-Parameter und in `Length`, `Copy`, `Pos`, `Concat`, `Val` usw.
Der Index darf bei jedem Wert beginnen, `packed` ist nicht nötig (nur für
`E := 'abcd'`, die Zuweisung eines konstanten Strings).

```pascal
var
  E: packed array[1..4] of Char;
  Z: packed array[0..5] of Char;
  S: string;
begin
  E := 'abcd';
  Z := 'Text'#0#0;
  S := E + '!';             { 'abcd!' }
  WriteLn(S, ' ', E = 'abcd', ' ', Length(Z + 'x'))   { abcd! TRUE 7 }
end.
```

- Es zählen immer **alle** Elemente, auch `#0` und was dahinter steht. Den
  Text bis `#0` liefert `StrPas(Z)`.
- Nur bis `#0` lesen `Write(Z)` und `Val(Z, …)` bei einem Array ab Index 0
  sowie Datei- und Verzeichnisnamen (`Assign`, `Rename`, `ChDir`, `MkDir`,
  `RmDir`).
- Längere Arrays, offene Array-Parameter und `var`-Parameter vom Typ `string`
  sind ausgenommen (Error 26), ebenso ein `PChar` in einer Verkettung.
- `WideChar`-Arrays gelten ebenso, als UTF-8 und nach 255 Bytes abgeschnitten
  (eigene Erweiterung).

### PWideChar

`PWideChar` zeigt auf `WideChar`-Elemente (UTF-16), die mit `#0` enden, wie
in Delphi. Gedacht ist es für die `…W`-Funktionen der Windows-API;
es gibt es unter allen Zielen. Die erweiterte Syntax gilt wie
bei `PChar`, aber in Elementen zu 2 Byte: null-basierte `WideChar`-Arrays
sind verträglich, `P[I]` ist das `I`-te Element, `P ± N` und `Inc`/`Dec`
verschieben um Elemente, `P - Q` ist der Abstand in Elementen.

Wie bei `PChar`:

- **Literale:** Ein konstanter String oder ein Zeichen ist mit `PWideChar`
  verträglich, als Wert, Parameter, typisierte Konstante oder Anfangswert:
  `MessageBoxW(0, 'Text', 'Titel', 0)`, `T: PWideChar = 'Grüße';`. Der
  Compiler legt ihn als UTF-16 mit `#0` schreibgeschützt ab (Zeichen ab
  U+10000 als Surrogatpaar); Schreiben darüber ergibt Laufzeitfehler 216.
  Ein `string`-Wert dagegen nicht (dafür `StringToWideChar` bzw.
  `WStrPCopy`).
- **Konstanten und Anfangswerte:** `const P: PWideChar = W;`, `W + 1` usw.;
  der Summand zählt Elemente.
- **`WideChar`-Arrays:** `A: array[0..4] of WideChar = 'Hallo';` – die
  Länge in UTF-16-Elementen muss genau passen (sonst Error 26).
- **`Write`** schreibt bis `#0` als UTF-8; die Breite zählt **Zeichen**
  (wie bei `WideChar`, bei `PChar` dagegen Bytes); `nil` schreibt nichts.
- **Routinen** in der Unit [WideStrUtils](#widestrutils).

| Signatur | Beschreibung |
| --- | --- |
| `StringToWideChar(const Source: string; Dest: PWideChar; DestSize: Cardinal): PWideChar` | `Source` (UTF-8) als UTF-16 nach `Dest`, mit `#0`, höchstens `DestSize` Elemente samt `#0`; Zeichen ab U+10000 als Surrogatpaar (nie halb). Liefert `Dest`. |
| `WideCharToString(Source: PWideChar): string` | UTF-16 bis `#0` als UTF-8; Surrogatpaare werden zusammengesetzt, einzelne Surrogate zu U+FFFD; nach 255 Bytes abgeschnitten (nur ganze Zeichen). `nil` ergibt `''`. |

```pascal
function SetEnvironmentVariableW(Name, Value: PWideChar): LongInt; stdcall;
  external 'kernel32' name 'SetEnvironmentVariableW';
var
  N, V: array[0..99] of WideChar;
begin
  SetEnvironmentVariableW(StringToWideChar('GRUSS', N, 100), StringToWideChar('Grüße', V, 100))
end.
```

### Initialisierte Variablen

Variablen dürfen wie typisierte Konstanten einen Anfangswert haben (je
Deklaration ein Name, sonst Error 911):

```pascal
var
  Zaehler: Integer = 5;                     { global: wie Delphi }
  Punkt: record X, Y: Integer end = (X: 1; Y: 2);
  Puffer: array[0..5] of Char = 'Hallo'#0;  { Länge muss genau passen }

procedure P;
var
  I: Integer = 10;                          { lokal: bei jedem Aufruf neu }
begin
  Inc(I);
  WriteLn(I)                                { immer 11 }
end;
```

Globale Variablen stehen mit ihrem Wert schon vor allen
Initialisierungsteilen der Units fest und sind normal beschreibbar. Lokale
Variablen bekommen ihren Wert bei **jedem** Aufruf, auch bei Rekursion und
in verschachtelten Routinen (eigene Erweiterung). Werte müssen konstant
sein (bei `PChar` auch die Adresse eines globalen `Char`-Arrays, siehe
[PChar](#pchar)); Dateivariablen haben keinen Anfangswert. Ein lokales `PChar` mit
Literal setzt nur den Zeiger; der Text bleibt schreibgeschützt.

### Variablen überlagern: `absolute`

`absolute` legt eine Variable auf den Speicher einer anderen, wie in TP:

```pascal
program StringAbsolutBeispiel;
var
  Text   : string[20];
  Laenge : Byte absolute Text;                  { Text[0] }
  Bytes  : array[0..20] of Byte absolute Text;
begin
  Text := 'Hallo';
  WriteLn(Laenge, ' ', Bytes[1]);               { 5 72 }
  Laenge := 2;
  WriteLn(Text)                                 { Ha }
end.
```

- **Form:** `Name, …: Typ absolute [Unit.]Variable;`, global, im `interface`
  und lokal, ohne Anfangswert (sonst Error 85). Mehrere Namen
  (`A, B: Word absolute X`) liegen alle auf derselben Variable, nicht
  hintereinander. `absolute` bleibt ein gewöhnlicher Bezeichner.
- **Ziel** ist eine Variable, ein Parameter jeder Art, `Result`, `Self`,
  eine typisierte Konstante oder eine andere Überlagerung. Alles andere ist
  ein Fehler, mit den Nummern von TP: Felder und Elemente 85, Konstanten 86
  oder 30, Typen 88, Routinen 143, 133 oder 88. Das Ziel wird aufgelöst,
  bevor der neue Name gilt.
- Bei `var`- und untypisierten Parametern liegt die Überlagerung auf der
  übergebenen Variable, nicht auf der Adresse:
  `procedure Null(var X); var B: array[0..1000] of Byte absolute X;`.
- **Schreibschutz:** Auf einer typisierten Konstante oder einem
  `const`-Parameter ist auch die Überlagerung schreibgeschützt.
- **Größe:** Ist die Überlagerung größer als ihr Ziel, bekommt das Ziel
  entsprechend mehr Platz; andere Variablen sind also nie betroffen. `SizeOf`
  des Ziels ändert sich nicht. Das geht nicht, wo das Ziel anderswo liegt
  (per Adresse übergebene Parameter, `Self`, strukturiertes `Result`): Dort
  darf das Programm nur so weit schreiben, wie die Variable reicht.
- Was man über eine Überlagerung sieht, folgt dem Speicherlayout von TPWA:
  Größen und Ausrichtung wie oben, jeder `string[n]` hat 256 Byte, jede Menge
  32 Byte, die Bytes liegen mit dem niederwertigen zuerst. **Abweichung:**
  Nebeneinander deklarierte Variablen müssen nicht nebeneinander liegen.
- Feste Adressen (`absolute $0040:$0049`) sind Error 902
  (**Abweichung:** es gibt keinen DOS-Speicher).

### Offene String-Parameter

Ein `var`-Parameter vom Typ `string` nimmt jede String-Variable und übernimmt
ihre Maximallänge, wie in TP 7 mit `OpenString` oder `{$P+}`:

```pascal
procedure Setze(var S: string);       { oder: var S: OpenString }
begin
  S := '0123456789ABCDEF'
end;

var
  A: string[10];
  B: string[20];
begin
  Setze(A);      { A = '0123456789' }
  Setze(B)       { B = '0123456789ABCDEF' }
end.
```

- **Immer an**, ohne Schalter; `{$P-}` ändert nichts. `OpenString` und
  `string` bedeuten hier dasselbe, ebenso ein Typname für `string`
  (`type TName = string`). Ein eigener Typ wie `string[20]` verlangt
  weiterhin genau diesen Typ (Error 26, außer mit `{$V-}`).
- **Im Rumpf** ist `Low(S)` 0 und `High(S)` die Maximallänge des Arguments.
  `High(S)` steht erst zur Laufzeit fest (`Integer`) und ist als Konstante
  Error 133. Zuweisung, `Insert`, `Str` und `ReadLn` kürzen auf `High(S)`,
  mit `{$R+}` prüft `S[I]` dagegen. `SizeOf(S)` ist wie bei jedem String 256.
- **Weitergabe:** an einen anderen offenen String-Parameter mit gleicher
  Maximallänge.
- **Wert- und `const`-Parameter** sind nicht offen, auch nicht mit
  `OpenString`: `High` ist dort 255.
- **`OpenString`** steht nur in Parameterlisten (sonst Error 21, als
  Funktionsergebnis Error 12) und ist kein
  reserviertes Wort, ein eigener Bezeichner darf so heißen.
- **`external`, `stdcall`, `cdecl`:** `var S: string` ist dort eine einfache
  Adresse und verlangt den Typ `string`; `OpenString` ist Error 909.

### Offene Array-Parameter

Ein Parameter `array of T` nimmt Arrays jeder Länge an, wie in TP 7:

```pascal
function Summe(const A: array of Real): Real;
var
  I: Integer;
  S: Real;
begin
  S := 0;
  for I := 0 to High(A) do S := S + A[I];
  Summe := S
end;

var
  Liste: array[1..7] of Real;
  X: Real;
begin
  WriteLn(Summe(Liste):0:2);      { alle sieben Elemente }
  WriteLn(Summe(X):0:2)           { eine Variable vom Typ T: ein Element }
end.
```

- **Formaler Parameter:** `[var|const] Name: array of T`, `T` ist ein
  Typbezeichner oder `string` (sonst Error 12; `array of const` gibt es
  nicht). Erlaubt in Routinen, Methoden und prozeduralen Typen, nicht bei
  `external`, `stdcall` und `cdecl` (Error 909). Elemente mit Dateien nur
  mit `var` (Error 126).
- **Im Rumpf** läuft der Index von 0 bis `High(A)`, gleich wie das
  übergebene Array deklariert ist. `Low(A)` ist die Konstante 0; `High(A)`
  (`Integer`) und `SizeOf(A)` (`Cardinal`) stehen erst zur Laufzeit fest und
  sind als Konstante Error 133. Erlaubt sind außerdem `for … in`, `@A`,
  `absolute A`, `FillChar(A, SizeOf(A), 0)` und die Weitergabe als offenes
  Array. Als Ganzes lässt sich `A` nicht zuweisen und nicht als gewöhnliches
  Array übergeben (Error 26).
- **Aktueller Parameter:** ein Array mit Elementtyp `T` (derselbe Typ, sonst
  Error 26), eine einzelne Variable vom Typ `T` oder ein offener
  Array-Parameter. Ist `T` selbst ein Array, zählt eine Variable vom Typ `T`
  als ein Element. Andere Ausdrücke vom Typ `T` (`Summe(5)`) sind Error 122.
  Ohne `var` geht auch das Array-Ergebnis einer Funktion.
- **Zeichenkettenkonstanten** passen ohne `var` zu `array of Char` (ein
  Element je Byte) und zu `array of WideChar` (eigene Erweiterung; ein
  Element je UTF-16-Einheit: `'Größe'` sind 5, ein Zeichen ab U+10000 sind
  2). Ein Nullzeichen am Ende zählt nicht mit; `''` ist ein Element `#0`.
  Eine `string`-Variable passt nicht (Error 26).
- **Wertparameter** kopiert die aufgerufene Routine bei jedem Aufruf auf den
  Stack. Reicht er nicht, ist das Laufzeitfehler 202 mit der Zeile der
  Deklaration. Große Arrays besser mit `const` übergeben.
- **Index:** Eine Konstante unter 0 ist Error 76. Mit `{$R+}` ist jeder
  Zugriff außerhalb 0..`High(A)` Laufzeitfehler 201, ohne `{$R+}` prüft wie
  in TP nichts. `{$P}` bleibt ohne Wirkung, offene Arrays gelten immer.

### Ausrichtung von Records: `packed` und `{$A n}`

Felder von Records und Objekten liegen wie bei MSVC und Delphi: jedes Feld
an einem Vielfachen seiner Ausrichtung, der Record an der seines größten
Felds, seine Größe aufgerundet darauf. Die Ausrichtung eines Felds ist die
Größe seines Typs (`Byte` 1, `Word` 2, `LongInt` 4, `Int64`/`Double`/`Comp` 8,
Zeiger 4 bzw. 8), bei Arrays die des Elements, bei Records die ermittelte;
`string[n]` hat 1, Mengen haben 4.

- **`{$A1}`, `{$A2}`, `{$A4}`, `{$A8}`** (auch `{$ALIGN 1|2|4|8}`, Delphi)
  begrenzen die Ausrichtung in danach deklarierten Records und Objekten: ein
  Feld liegt an `min(Ausrichtung, n)`, der Record an `min(größtes Feld, n)`.
  Das entspricht `#pragma pack(n)` in C. `{$A+}` ist `{$A8}` (Vorgabe),
  `{$A-}` ist `{$A1}`. Der Schalter gilt ab der Stelle, an der er steht, bis
  zum nächsten, je Programm bzw. Unit; maßgeblich ist der Stand beim Wort
  `record` bzw. `object`. `{$IFOPT A+}` ist wahr, solange `n` größer als 1 ist.
  Andere Werte sind Error 17.
- **`packed record`** und **`packed object`** haben keine Füllbytes und die
  Ausrichtung 1, unabhängig von `{$A}`. `packed array`, `packed set` und
  `packed file` bleiben wie ohne `packed`.
- Ein Record behält in einem anderen seine eigene Anordnung; nur seine Lage
  folgt dem Schalter des äußeren. Varianten beginnen alle an derselben Stelle.
- Das VMT-Feld eines Objekts liegt wie ein Zeigerfeld.

```pascal
type
  TPaar = packed record   { 5 Byte: B @0, L @1 }
    B: Byte;
    L: LongInt
  end;
{$A2}
  TKopf = record          { 12 Byte: W @0, L @2, D @6, Z @8 }
    W: Word;
    L: LongInt;
    D: Word;
    Z: LongInt            { mit $A+ wären es 16 Byte }
  end;
{$A+}
```

Unausgerichtete Felder lesen und schreiben alle Ziele direkt, auch über
`var`-Parameter, `with`, Zeiger und in typisierten Dateien. TP 7.0 hat
keine Füllbytes in Records (dort richtet `{$A+}` nur Variablen aus); ein
Programm, das Records wie TP anordnen will, schreibt `{$A-}` oder `packed`.

## Objekte

TPWA kennt die objektorientierte Programmierung von Turbo Pascal 7.0: die
Objekte aus TP 5.5 mit `inherited`, `private`, `public` und `Fail`, aber ohne
dynamische Methoden (`virtual 100`). Objekte sind Werttypen wie Records: Sie
liegen als Variable im Speicher oder über einen Zeiger auf dem Heap. Es
gibt keine Klassen im Stil von Delphi.

### Beispiel

```pascal
program Figuren;
type
  PFigur = ^TFigur;
  TFigur = object
    X, Y: Integer;
    constructor Init(AX, AY: Integer);
    destructor Done; virtual;
    procedure Zeige; virtual;
  end;

  PKreis = ^TKreis;
  TKreis = object(TFigur)
    R: Integer;
    constructor Init(AX, AY, AR: Integer);
    procedure Zeige; virtual;
  end;

constructor TFigur.Init(AX, AY: Integer);
begin
  X := AX;
  Y := AY
end;

destructor TFigur.Done;
begin
end;

procedure TFigur.Zeige;
begin
  WriteLn('Figur bei ', X, ',', Y)
end;

constructor TKreis.Init(AX, AY, AR: Integer);
begin
  inherited Init(AX, AY);
  R := AR
end;

procedure TKreis.Zeige;
begin
  inherited Zeige;
  WriteLn('  Radius ', R)
end;

var
  F: PFigur;
begin
  F := New(PKreis, Init(1, 2, 3));
  F^.Zeige;            { ruft TKreis.Zeige }
  Dispose(F, Done)
end.
```

### Objekttypen

- `object [(Vorfahr)] … end` steht nur in einer Typdeklaration auf
  oberster Ebene eines Programms oder einer Unit, nicht lokal in einer
  Routine (Error 148).
- Erst die Felder, dann die Köpfe der Methoden (`procedure`, `function`,
  `constructor`, `destructor`). Ein Feld nach einer Methode desselben
  Abschnitts ist Error 37.
- Ein Nachfahr erbt alle Felder und Methoden. Felder des Vorfahren dürfen
  nicht neu deklariert werden (Error 4), Methoden dürfen überdeckt werden.
- Methoden werden als `procedure Typ.Name(…)` implementiert, in einer Unit
  im Implementation-Teil. Die Parameterliste darf bei der Implementierung
  fehlen; steht sie da, muss sie mit dem Kopf übereinstimmen (Error 131).
  Eine Methode ohne Implementierung ist Error 59.
- Über einen Zeiger geht `P.X` und `P.Zeige` auch ohne `^`
  ([automatische Dereferenzierung](#automatische-dereferenzierung)).
- Im Rumpf einer Methode sind Felder und Methoden ohne Präfix sichtbar,
  nach den lokalen Bezeichnern der Methode. `Self` ist der implizite
  `var`-Parameter mit dem Objekt; `with Self do` und `Self` als Argument
  gehen. Parameter und lokale Bezeichner dürfen nicht wie ein Feld oder eine
  Methode heißen (Error 4).

### Virtuelle Methoden

- `virtual` hinter dem Kopf macht eine Methode virtuell: Der Aufruf geht
  über die VMT des tatsächlichen Typs. Eine virtuelle Methode bleibt in
  allen Nachfahren virtuell; dort muss sie mit gleicher Art und Signatur
  und wieder `virtual` überschrieben werden (Error 131 bzw. 149).
- Ein Objekttyp mit virtuellen Methoden braucht keinen eigenen Konstruktor;
  oft führen ihn erst die Nachfahren ein. Virtuell rufen lässt sich eine
  Instanz aber erst, wenn ein Konstruktor gelaufen ist. Konstruktoren sind
  nie virtuell (Error 151), Destruktoren dürfen es sein.
- Ein virtueller Aufruf auf einem Objekt, dessen Konstruktor nie lief,
  ergibt **Laufzeitfehler 210** (immer geprüft; TP nur mit `{$R+}`). Damit
  das verlässlich ist, setzt TPWA das VMT-Feld globaler und lokaler Variablen
  und neuer Blöcke aus `New` auf 0 (TP lässt dort alten Speicherinhalt
  stehen). `GetMem` liefert rohen Speicher.
- Statisch (ohne VMT) rufen `inherited Name(…)` (die Methode des direkten
  Vorfahren) und `Vorfahr.Name(…)` (Schreibweise von TP 5.5) auf.

### Konstruktoren und Destruktoren

- Ein Konstruktor setzt das VMT-Feld, bevor sein Rumpf läuft. Als Funktion
  liefert er `Boolean`: `True`, außer nach `Fail`.
- `X.Init(…)` gibt dem Objekt die VMT des statischen Typs von `X`.
  `inherited Init` und ein Aufruf ohne Präfix in einer Methode lassen das
  VMT-Feld unverändert.
- `Fail` (nur in Konstruktoren, sonst Error 154) beendet den Konstruktor
  mit `False`. Bei `New` wird der Speicher dann wieder freigegeben und das
  Ergebnis ist `nil`. Ein Konstruktor, der über `inherited` einen
  scheiternden Konstruktor ruft, prüft das selbst:
  `if not inherited Init(…) then Fail`.

### New und Dispose

| Aufruf | Wirkung |
| --- | --- |
| `New(P, Init(…))` | Speicher für den Typ von `P^` holen, `Init` mit dessen VMT aufrufen, `P` setzen (`nil` nach `Fail`). |
| `P := New(PTyp, Init(…))` | Dasselbe als Funktion; `PTyp` ist der Zeigertyp. |
| `Dispose(P, Done)` | Destruktor aufrufen (virtuell, falls er es ist), dann so viel Speicher freigeben, wie die VMT des tatsächlichen Typs angibt. |
| `New(P)`, `Dispose(P)` | Wie bei anderen Zeigern, ohne Konstruktor bzw. Destruktor; das VMT-Feld ist danach 0. |

Das zweite Argument muss ein Konstruktor (Error 152) bzw. Destruktor
(Error 153) des Typs von `P^` sein.

### Sichtbarkeit

Abschnitte `private` und `public` dürfen sich beliebig oft
abwechseln; in jedem stehen erst die Felder, dann die Methoden. Ohne
Abschnitt am Anfang ist alles `public`.

- `private` ist nur in der Unit bzw. dem Programm sichtbar, in der der Typ
  deklariert ist, auch für andere Typen und Routinen dort (keine Schranke je
  Typ, wie TP). Außerhalb ist ein privates Feld oder eine private Methode
  unbekannt (Error 44, hinter `@Typ.` Error 150, ohne Präfix Error 3), auch in
  Methoden von Nachfahren in anderen Units.
- Eine überschriebene virtuelle Methode darf ihre Sichtbarkeit nicht
  verringern (Error 912).
- `private` und `public` sind Standarddirektiven, keine reservierten
  Wörter.

### Zuweisung und Parameter

- Ein Nachfahr ist zuweisungsverträglich mit dem Vorfahren, ein Zeiger auf
  den Nachfahren mit einem Zeiger auf den Vorfahren, ein Nachfahr als
  `var`-Argument für einen Vorfahren-Parameter. Nicht umgekehrt (Error 26).
- **Zuweisung** kopiert nur die Felder des Zieltyps. Das VMT-Feld des Ziels
  bleibt, wie es ist, auch bei gleichem Typ: `A := B` macht aus `A` keinen
  Nachfahren und initialisiert `A` nicht. Nach der Zuweisung an ein nie
  konstruiertes `A` ergibt ein virtueller Aufruf weiter Laufzeitfehler 210.
- Ein **Wertparameter** ist immer ein Objekt des Parametertyps: Er bekommt
  dessen Felder und VMT, virtuelle Aufrufe gehen an die Methoden des
  Parametertyps. Soll der tatsächliche Typ erhalten bleiben, hilft `var`,
  `const` oder ein Zeiger.
- Ein **Funktionsergebnis** vom Objekttyp (Erweiterung) hat die VMT des
  Ergebnistyps. `A := Erzeuge(…)` folgt der Regel für Zuweisungen; ist `A`
  noch nie konstruiert, das Ergebnis aber schon, bekommt `A` die VMT seines
  eigenen Typs und ist danach ohne `A.Init` benutzbar.
- Records und Arrays mit Objekten darin werden als Ganzes samt VMT-Feld
  kopiert, `Move`, `FillChar` und `BlockRead` behandeln Objekte als rohe Bytes.
- **Abweichung:** TP nimmt die Größe der Kopie aus der VMT des Ziels und
  kopiert bei `P^ := B` auch Felder des Nachfahren hinter `P`; TPWA kopiert
  immer die Felder des deklarierten Typs.

### TypeOf und SizeOf

- `TypeOf(Typ)` ist die Adresse der VMT des Typs, `TypeOf(X)` der Inhalt des
  VMT-Felds von `X` (als `Pointer`); nur für Typen mit VMT (Error 147).
  `TypeOf(P^) = TypeOf(TKreis)` prüft den tatsächlichen Typ.
- `SizeOf(Typ)` ist die statische Größe. `SizeOf(X)` und `SizeOf(Self)`
  lesen bei Typen mit VMT die Größe des tatsächlichen Typs aus der VMT
  (ohne gesetztes VMT-Feld die statische Größe).

### Typisierte Konstanten und Anfangswerte

Typisierte Konstanten und initialisierte Variablen eines Objekttyps
schreiben die Felder wie bei Records, `(X: 1; Y: 2)`. Das VMT-Feld setzt
der Compiler, virtuelle Methoden gehen dort also ohne Konstruktoraufruf. Methoden
dürfen auch auf typisierten Konstanten aufgerufen werden.

### Speicherlayout

- Felder wie bei Records ([Ausrichtung](#ausrichtung-von-records-packed-und-a-n),
  auch `packed object` und `{$A n}`), die des Vorfahren zuerst; jeder
  Vorfahr ist ein Präfix seiner Nachfahren.
- Das VMT-Feld (so groß wie ein Zeiger, Adresse der VMT) liegt hinter den Feldern des
  ersten Typs der Kette, der virtuelle Methoden oder einen Konstruktor
  einführt; Nachfahren hängen ihre Felder dahinter an.
- Die VMT liegt schreibgeschützt am Anfang des Datensegments: Größe der
  Instanz, negierte Größe, danach je virtueller Methode ein Index in die
  Funktionstabelle (unter Windows die Code-Adresse), Vorfahren zuerst, neue
  virtuelle Methoden angehängt.
- Virtuelle Methoden eines Typs, dessen VMT das Programm nie setzt (kein
  Konstruktoraufruf, kein Wertparameter, kein Funktionsergebnis, keine
  Konstante), kommen nicht ins Modul.

### Nicht enthalten

`protected` und `published` (Delphi), dynamische Methoden (`virtual N` aus
TP 7, `dynamic` aus Delphi), Methodenzeiger,
Methoden als Prozedurvariable, `asm`. Objekte und Methoden sind an
`external` nicht erlaubt (Error 909).

## Externe Routinen

Eine Prozedur oder Funktion auf oberster Ebene kann eine Funktion des Hosts
sein (wie in BP 7):

```pascal
function Quadrat(X: Int64): Int64; external 'host' name 'square';
procedure Log(const S: string); external 'host';   { Importname = Pascal-Name: 'Log' }
```

An der Grenze sind nur einfache Typen erlaubt: Ordinaltypen, `Boolean`,
Zeiger (32 Bit), `Int64` und `Comp` (64 Bit), `Single` (`f32`) und die
übrigen Real-Typen (`f64`). Strings, Records, Arrays und Mengen gehen nur als
`var`- oder `const`-Parameter; der Host bekommt dann ihre Adresse (ein
String ist ein Längenbyte, gefolgt von den Bytes). Externe Routinen lassen
sich wie andere Routinen Prozedurvariablen zuweisen.

In Go stellt `runner.Options.Imports` die Funktionen bereit; über
`runner.Memory` lesen und schreiben sie den Speicher des Programms:

```go
runner.Run(ctx, wasm, runner.Options{Imports: map[string]map[string]any{"host": {
	"square": func(x int64) int64 { return x * x },
	"Log": func(m runner.Memory, addr uint32) {
		s, _ := m.ReadShortString(addr)
		fmt.Println(s)
	},
}}})
```

Fehlt ein Import, beginnt das Programm gar nicht erst. `pascal run` stellt
keine eigenen Importe bereit. Fehler: 909 bei einem nicht erlaubten Typ,
910 bei zwei Deklarationen desselben Imports mit verschiedenen Typen.

**Unter `linux64`** gibt es keine externen Routinen: Die Programme sind
statisch und rufen nur den Kernel auf, `external` ist dort Error 902.

**Unter `win32`** ist das Modul eine DLL (ohne Endung wird
`.dll` angehängt) und der Import ein Eintrag in der Importtabelle der
`.exe`; `wasi_snapshot_preview1` ist dort Error 902. Hinter dem Kopf steht
die Aufrufkonvention: `stdcall` (Vorgabe, Windows-API) oder `cdecl`
(C-Bibliotheken, der Aufrufer räumt die Argumente ab):

```pascal
function GetTickCount: LongInt; stdcall; external 'kernel32.dll' name 'GetTickCount';
function StrLen(P: PChar): LongInt; cdecl; external 'msvcrt' name 'strlen';
```

An der Grenze: Ordinaltypen und Zeiger mit 4 Byte, `Int64` und `Double`
mit 8, `Single` mit 4 Byte, `Comp` als 64-Bit-Ganzzahl; Ergebnisse in
`eax`, `Int64` und `Comp` in `edx:eax`, Gleitkomma in `ST0`.

**Unter `win64`** gilt durchweg die Aufrufkonvention von Microsoft x64,
auch intern; `stdcall` und `cdecl` werden angenommen und haben keine
Wirkung. Zeiger, `Integer` und `Cardinal` haben 8 Byte, `Single` geht als
`float`, `Comp` als 64-Bit-Ganzzahl; Rückrufe dürfen mehr als vier
Argumente haben.

**Unter `linux64`** gilt intern dieselbe Konvention wie unter `win64`.
`cdecl` heißt dort System V (Argumente in `rdi`, `rsi`, `rdx`, `rcx`, `r8`,
`r9`), wie der Kern Signal-Handler aufruft: Eine `cdecl`-Routine als
prozeduraler Wert und Aufrufe über eine `cdecl`-Prozedurvariable folgen
System V, direkte Aufrufe nicht. Erlaubt sind bis zu sechs (über eine
Prozedurvariable vier) Argumente ohne Gleitkomma, sonst Error 902. `stdcall`
hat keine Wirkung.

**Unter `linux32`** gilt intern die Konvention von `win32` (Argumente auf
dem Stapel, der Aufgerufene räumt ab); `cdecl` ist die übliche
Konvention von i386 (der Aufrufer räumt ab), mit der der Kern auch
Signal-Handler aufruft. Typen gehen wie intern, `stdcall` hat keine
Wirkung.

**Rückrufe:** `stdcall` und `cdecl` stehen auch hinter eigenen Routinen der
obersten Ebene und in prozeduralen Typen (wie in Delphi direkt hinter dem
Typ oder nach `;`). Eine solche Routine lässt sich an die API übergeben und
weiter aus Pascal aufrufen; an der Grenze gelten dieselben Typen wie bei
`external` (909, ein `Comp`-Ergebnis nur bei `external`). Zuweisbar sind
prozedurale Werte nur bei gleicher Konvention (Error 26). Ein prozeduraler
Typ an der Grenze braucht eine Konvention. Unter `wasip1` werden die
Direktiven geprüft, haben aber keine Wirkung.

```pascal
type
  PInteger = ^Integer;
  TCompare = function(A, B: Pointer): LongInt; cdecl;
procedure QSort(Base: Pointer; N, Size: LongInt; Cmp: TCompare); cdecl; external 'msvcrt' name 'qsort';
function Compare(A, B: Pointer): LongInt; cdecl;
begin
  Compare := PInteger(A)^ - PInteger(B)^
end;
```

**GUI-Programme** (`{$APPTYPE GUI}`, nur `win32`/`win64`) haben wie in Delphi kein
`Input` und `Output`: `Read` ergibt E/A-Fehler 104, `Write` 105; Dateien
gehen normal.

## Direktiven

Direktiven stehen in Kommentaren: `{$…}` oder `(*$…*)`. Groß- und
Kleinschreibung zählt nicht. Unbekannte Direktiven übergeht der Compiler
ohne Meldung, so wie Turbo Pascal.

### Schalter

Ein Schalter ist ein Buchstabe mit `+` oder `-`. Mehrere Schalter stehen in
einer Liste: `{$I-,R+}`. Die Vorgaben sind die von TP 7.0; abweichend sind
`O`, das in TPWA die Optimierung bedeutet, und `P`.

| Schalter | Vorgabe | TP 7.0 | Wirkung in TPWA |
| --- | --- | --- | --- |
| `A` | `+` | Ausrichtung auf Wortgrenzen | Ausrichtung von Records und Objekten: `{$A+}` = `{$A8}`, `{$A-}` = `{$A1}` (gepackt); dazu `{$A1}` … `{$A8}`, siehe [Ausrichtung](#ausrichtung-von-records-packed-und-a-n) |
| `B` | `-` | vollständige Auswertung boolescher Ausdrücke | ohne Wirkung: Boolesche Ausdrücke werden immer kurzgeschlossen |
| `D` | `+` | Debug-Informationen | Zeilennummern für Laufzeitfehler; `{$D-}` wirkt wie `-nolines` (Meldung ohne „ at …“), für das ganze Programm |
| `E` | `+` | 8087-Emulation | ohne Wirkung |
| `F` | `-` | Far-Aufrufe | ohne Wirkung; prozedurale Werte brauchen kein `{$F+}` |
| `G` | `-` | 80286-Code | ohne Wirkung |
| `I` | `+` | E/A-Prüfung | wie TP, je Anweisung: `{$I-}` setzt `IOResult` statt eines Laufzeitfehlers |
| `L` | `+` | lokale Symbole | ohne Wirkung |
| `N` | `-` | Koprozessor | ohne Wirkung; gerechnet wird immer mit `Double` |
| `O` | `+` | Overlay-Code (dort Vorgabe `-`) | Optimierung wie in Delphi; `{$O-}` wirkt wie `-noopt`, für das ganze Programm |
| `P` | `+` | offene String-Parameter (dort Vorgabe `-`) | ohne Wirkung: [offene Strings](#offene-string-parameter) und [Arrays](#offene-array-parameter) gelten immer |
| `Q` | `-` | Überlaufprüfung | ohne Wirkung (**Abweichung**): Ganzzahlen laufen ohne Meldung über |
| `R` | `-` | Bereichsprüfung | wie TP, aber für das ganze Programm (siehe unten); `{$R+}` wirkt wie `-rangechecks` |
| `S` | `+` | Stapelprüfung | ohne Wirkung: Der Stapel wird immer geprüft (Laufzeitfehler 202) |
| `T` | `-` | typisierter `@`-Operator | wie TP, je Programm oder Unit (siehe unten): Mit `{$T+}` ist `@X` ein `^T` statt ein `Pointer` |
| `V` | `+` | strenge Prüfung von String-`var`-Parametern | wie TP, je Anweisung: Mit `{$V-}` nimmt auch ein `var`-Parameter mit eigenem Typ (`string[20]`) jede String-Variable; [`var S: string`](#offene-string-parameter) nimmt sie immer |
| `X` | `+` | erweiterte Syntax | ohne Wirkung: Eigene Funktionen dürfen immer als Anweisung stehen |
| `Y` | `+` | Symbol-Referenzen | ohne Wirkung |

Andere Buchstaben (`K`, `W` …) nimmt der Compiler an und führt sie ohne
Wirkung mit. `{$IFOPT}` kennt einen solchen Schalter erst, wenn er gesetzt
wurde, sonst ist es Error 17.

**`O`, `D` und `R` gelten für das ganze Programm** samt aller Units, anders
als in TP, wo `R` je Routine wirkt. Maßgeblich ist der Stand in der
Hauptdatei nach dem Programmkopf, vor `uses`. Ändert die Hauptdatei einen der drei danach noch einmal,
ist das Error 917; derselbe Stand darf wiederholt werden. In Units wirken
die drei nur in `{$IFOPT}`.

Die Optionen der Kommandozeile `-noopt`, `-nolines` und `-rangechecks` (Go:
`compiler.Options.NoOptimize`, `NoLines`, `RangeChecks`; `pascal serve
-rangechecks`) setzen `O-`, `D-` bzw. `R+` schon zu Beginn jeder Datei.
Eine Direktive, die einer gesetzten Option widerspricht (`{$O+}` mit
`-noopt`, `{$D+}` mit `-nolines`, `{$R-}` mit `-rangechecks`), ist Error 917,
in der Hauptdatei wie in Units und auch in einer Schalterliste.

**Typisierter `@`-Operator mit `{$T+}`:** Ohne den Schalter ist `@X` ein
`Pointer` und passt zu jedem Zeigertyp. Mit `{$T+}` hat `@X` den Typ `^T`,
wobei `T` der Typ der Variable `X` ist, und passt nur noch zu Zeigern auf
`T` (und zu `Pointer`):

```pascal
program Typisiert;
{$T+}
var
  I: Integer;
  P: ^Integer;
  C: ^Char;
begin
  P := @I;
  C := @I;         { Error 26 }
  C := Pointer(@I) { Umwandlung bleibt möglich }
end.
```

- Wie bei anderen Zeigern passt die Adresse eines Objekts auch zu einem
  Zeiger auf seinen Vorfahren, und ein `^Char` ist ein [PChar](#pchar)
  (`P := @Buf[0]`; `@Buf` ist ein Zeiger auf das Array).
- `@` auf Routinen und Prozedurvariablen, `@@P` und `Addr(X)` liefern immer
  einen `Pointer`, ebenso `@` auf untypisierte und offene Array-Parameter.
- Der Schalter gilt für das Programm oder die Unit, in der er steht.
  Maßgeblich ist der Stand vor dem Deklarationsteil, also spätestens nach
  `uses` (in Units nach dem `uses` des Interface-Teils). Ein Wechsel danach
  ist wie in TP Error 17.

**Bereichsprüfung mit `{$R+}`:** Ein Verstoß beendet das Programm mit
Laufzeitfehler 201 an der Stelle. Geprüft werden:

- der Index eines Arrays gegen seine Grenzen (auch mehrdimensional und bei
  `var`-Parametern) und der Index eines Strings gegen die deklarierte
  Länge (wie TP gegen `High`, nicht gegen `Length`);
- Ordinalwerte, die an einen engeren Typ gehen: Zuweisungen an Variablen,
  Felder und Elemente, Wertparameter, Funktionsergebnisse (auch `Result`
  und `Exit(Wert)`), `Write` in typisierte Dateien und `Read` aus
  Textdateien, etwa `B := B + 1` mit `B: Byte = 255`, `LongInt := Int64`
  oder ein Teilbereich `1..6 := 0`;
- `Chr` gegen 0..255 sowie `Succ`, `Pred`, `Inc` und `Dec` auf
  Teilbereiche und Aufzählungen.

Nicht geprüft werden Typumwandlungen (`Byte(I)` kürzt wie bisher), Zeiger,
Mengen, `Succ`/`Inc` auf Ganzzahltypen wie `Byte` (das wäre Überlauf, `{$Q+}`
wirkt nicht), die Grenzen von `for`-Schleifen und die Laufzeit
selbst. Konstante Verstöße sind wie ohne `{$R+}` Error 76.

### Direktiven mit Parameter

| Direktive | Wirkung |
| --- | --- |
| `{$I datei}`, `{$INCLUDE datei}` | bindet eine Datei ein; ohne Endung `.pas`. Gesucht wird im Verzeichnis der einbindenden Datei, dann in den `-I`-Pfaden; `\` gilt als `/`, Groß-/Kleinschreibung ist egal, Namen mit Leerzeichen stehen in Hochkommas. Höchstens 16 Ebenen (Error 9, auch für eine Datei, die sich selbst einbindet). |
| `{$M stack}`, `{$M stack,heapmax}`, `{$M stack,heapmin,heapmax}` | Größe des Stapels und Grenzen des Heaps in Byte, dezimal oder mit `$`, nur im Hauptprogramm. Die Form mit zwei Zahlen folgt Free Pascal. `heapmin` ist der Heap, den das Programm beim Start braucht (sonst Laufzeitfehler 203 vor der ersten Anweisung), `heapmax` die Obergrenze. Ungültige Werte: Error 17. |
| `{$APPTYPE CONSOLE}`, `{$APPTYPE GUI}` | Subsystem der `.exe` wie in Delphi, nur im Hauptprogramm; unter `wasip1` und `linux64` ohne Wirkung. |
| `{$R datei}`, `{$RESOURCE datei}`, `{$ICON datei}`, `{$MANIFEST datei}` | Ressourcen für die Windows-Ziele (unter `wasip1` und `linux64` übergangen), siehe [Ressourcen](#ressourcen). `{$R+}`/`{$R-}` (auch `{$R +}`) bleibt der Schalter. |
| `{$A1}`, `{$A2}`, `{$A4}`, `{$A8}`, `{$ALIGN n}` | größte Ausrichtung eines Felds in danach deklarierten Records und Objekten (Delphi), siehe [Ausrichtung](#ausrichtung-von-records-packed-und-a-n); andere Werte: Error 17. |
| `{$L datei}` | ohne Wirkung (TP linkte damit `.OBJ`-Dateien; `external` ohne Modulname ist Error 902). |

### Bedingte Übersetzung

| Direktive | Wirkung |
| --- | --- |
| `{$DEFINE Name}`, `{$UNDEF Name}` | setzt bzw. löscht ein Symbol |
| `{$IFDEF Name}`, `{$IFNDEF Name}` | übersetzt den folgenden Teil, wenn das Symbol gesetzt bzw. nicht gesetzt ist |
| `{$IFOPT X+}`, `{$IFOPT X-}` | dasselbe für den Stand eines Schalters |
| `{$ELSE}`, `{$ENDIF}` | anderer Zweig, Ende |

Symbole sind Bezeichner ohne Rücksicht auf Groß-/Kleinschreibung. Jede Datei
einer Unit beginnt mit den vordefinierten Symbolen und denen aus `-D` (Go:
`compiler.Options.Defines`); ein `{$DEFINE}` wirkt nur bis zum Ende seiner
Unit bzw. seines Programms. `{$IF}` und `{$ELSEIF}` aus Delphi gibt es nicht.
Ein `{$ELSE}` oder `{$ENDIF}` ohne `{$IFDEF}` ist Error 128, ein fehlendes
`{$ENDIF}` Error 129 am Dateiende, ein fehlendes Symbol Error 2.

### Vordefinierte Symbole

| Symbol | gesetzt bei |
| --- | --- |
| `VER70` | allen Zielen (wie Turbo Pascal 7.0) |
| `TPWA` | allen Zielen |
| `WASIP1` | `wasip1` |
| `MSWINDOWS` | `win32` und `win64` (wie Delphi und Free Pascal) |
| `WIN32` | `win32` |
| `WIN64` | `win64` |
| `GNULINUX` | `linux64` und `linux32` |
| `LINUX64` | `linux64` |
| `LINUX32` | `linux32` |
| `CPU32` | `wasip1`, `win32` und `linux32` |
| `CPU64` | `win64` und `linux64` |
| `CPUX86` | `win32` und `linux32` |
| `CPUX64`, `CPUX86_64` | `win64` und `linux64` |

Unter `win64` sind `WIN32` und `CPUX86` bewusst nicht gesetzt (wie in
Delphi). Wer Windows unabhängig von 32 und 64 Bit erkennen will, fragt
`MSWINDOWS` ab, Linux mit `GNULINUX`. `MSDOS` und `CPU86` gibt es nicht,
unter Linux auch kein `UNIX`.

```pascal
{$IFDEF MSWINDOWS}
uses Windows;
{$ENDIF}
{$IFDEF CPU64}
const Bits = 64;
{$ELSE}
const Bits = 32;
{$ENDIF}
```

### Ressourcen

Programme für `win32` und `win64` können Ressourcen in die `.exe` mitnehmen.
Unter `wasip1` werden die Direktiven angenommen und übergangen (die Dateien
werden nicht einmal gesucht), damit derselbe Quelltext für beide Ziele
übersetzt.

| Direktive | Wirkung |
| --- | --- |
| `{$R datei}`, `{$RESOURCE datei}` | bindet eine 32-Bit-`.res`-Datei ein (aus `rc.exe`, `windres -O res`, `brcc32`); ohne Endung `.res`. `{$R *.res}` (oder `{$R *}`) setzt wie in Delphi den Namen der Unit bzw. des Programms ein, auch aus einer Include-Datei. `{$R+}`/`{$R-}` (auch `{$R +}`) bleibt der Schalter der Bereichsprüfung. Mehrfach erlaubt, auch in Units. |
| `{$ICON datei}` | bindet eine `.ico`-Datei als Programmsymbol ein (eigene Erweiterung): jedes Bild als `RT_ICON`, dazu die Gruppe `MAINICON` wie in Delphi. Ohne Endung `.ico`. |
| `{$MANIFEST datei}` | bindet ein Anwendungsmanifest ein (eigene Erweiterung): `RT_MANIFEST` Nummer 1. Ohne Endung `.manifest`. Die Datei muss wohlgeformtes XML sein. |
| `{$INCLUDE datei}` | lange Form von `{$I datei}` (unter beiden Zielen) |

Dateinamen werden wie bei `{$I}` relativ zur Datei mit der Direktive (bei `*`
relativ zur Unit bzw. zum Programm) und in den `-I`-Pfaden gesucht; `\` gilt
als `/`, Namen mit Leerzeichen stehen in
Hochkommas (`{$R 'mein programm.res'}`). Fehler: 15 (Datei fehlt), 914
(ungültige Datei, etwa eine 16-Bit-`.res` aus Windows 3.x), 915 (dieselbe
Ressource zweimal, etwa zwei `{$ICON}` im Programm und in einer Unit oder
eine `.res` mit `MAINICON` neben `{$ICON}`), 905 (mehr als 16 MB
Ressourcen).

**Eigene Ressourcen** schreibt man als `.rc`-Datei und übersetzt sie mit
`windres` (MinGW, Binutils) oder `rc.exe` (Windows SDK):

```c
// texte.rc
LANGUAGE 0, 0
STRINGTABLE
BEGIN
  1 "Hallo"
END
DATEN RCDATA "daten.bin"
```

```bash
x86_64-w64-mingw32-windres -O res -c 65001 texte.rc texte.res
```

```pascal
{$R texte}
uses Windows;
var
  Puffer: array[0..255] of WideChar;
begin
  if LoadStringW(HInstance, 1, @Puffer[0], 256) > 0 then
    WriteLn(WideCharToString(@Puffer[0]))
end.
```

**Symbol:** Der Explorer zeigt die erste Symbolgruppe als Programmsymbol;
mit `{$ICON}` ist das `MAINICON`. Fensterklassen laden es mit
`LoadIconW(HInstance, 'MAINICON')`. PNG-Bilder im `.ico` zeigt Windows erst
ab Vista; für Windows 2000/XP braucht es BMP-Bilder (16×16 und 32×32,
256 Farben bzw. 32 Bit mit Alphakanal ab XP).

**Manifest:** Vorlage ist [demos/tpwa.manifest](../demos/tpwa.manifest):
systemweites DPI-Bewusstsein (`dpiAware` `true`),
Steuerelemente im Stil der Windows-Version (Common Controls 6.0),
`supportedOS` für Vista bis Windows 10/11 und
`requestedExecutionLevel asInvoker` (ohne Administratorrechte). Mit
`dpiAware` skaliert Windows das Fenster auf dem Hauptmonitor nicht mehr
unscharf hoch; das Programm rechnet Schrift und Größen beim Start nach
`GetDeviceCaps(DC, LOGPIXELSY)` um (siehe `demos/notepad.pas`).

## Units

| Unit | Einbinden | Inhalt |
| --- | --- | --- |
| [System](#system) | immer da, ohne `uses` | Standardtypen, Ein- und Ausgabe, Dateien, Strings, Mathematik, Speicher, Programmablauf |
| [Crt](#crt) | `uses Crt;` | Farben, Cursor, Bildschirm löschen, `TextMode`, `Delay`, `ReadKey`, `KeyPressed` |
| [Dos](#dos) | `uses Dos;` | Datum und Uhrzeit, Dateiattribute, Suche, Pfade, Umgebung, unter Windows und Linux Laufwerke und `Exec` |
| [WinDos](#windos) | `uses WinDos;` | dasselbe wie Dos mit `PChar` statt `string` (TP 7.0) |
| [Strings](#strings) | `uses Strings;` | Routinen für nullterminierte Strings (`PChar`) wie in TP 7 |
| [WideStrUtils](#widestrutils) | `uses WideStrUtils;` | dasselbe für `PWideChar` (UTF-16), Namen mit `W` wie in Delphi |
| [Windows](#windows) | `uses Windows;` (nur `win32`/`win64`) | Windows-API für Fenster und Nachrichten, Menüs, Schriften, Dateien |
| [CommDlg](#commdlg) | `uses Windows, CommDlg;` (nur `win32`/`win64`) | Standarddialoge: Datei, Farbe, Schrift, Drucken, Seite, Suchen/Ersetzen |

Eigene Units sucht der Compiler im Verzeichnis des Programms und in den
`-I`-Pfaden, zuletzt unter den eingebauten; eine eigene `crt.pas` dort
verdeckt die eingebaute Unit. Die Groß-/Kleinschreibung des Dateinamens ist
egal. Bezeichner, die mit `_` beginnen, gehören zur Laufzeit und sind nicht
für Programme gedacht.

## System

### Konstanten

| Name | Wert |
| --- | --- |
| `False`, `True` | Wahrheitswerte |
| `MaxInt` | `High(Integer)`: 2147483647, unter `win64` 9223372036854775807 (**Abweichung:** TP 32767) |
| `MaxLongInt` | 2147483647 |
| `Pi` | 3.14159265358979… (eine Funktion ohne Parameter) |

### Variablen

| Name | Typ | Bedeutung |
| --- | --- | --- |
| `Input` | `Text` | Standardeingabe; `Read`/`ReadLn` ohne Datei lesen von hier |
| `Output` | `Text` | Standardausgabe; `Write`/`WriteLn` ohne Datei schreiben hierhin |
| `RandSeed` | `LongInt` | Startwert des Zufallsgenerators; ein fester Wert ergibt immer dieselbe Folge |
| `FileMode` | `Byte` | Zugriffsart für `Reset` typisierter und untypisierter Dateien: 0 nur lesen, 1 nur schreiben, 2 lesen und schreiben (Standard) |
| `ExitCode` | `LongInt` | Exit-Code des Programms (**Abweichung:** TP `Integer` mit 16 Bit); setzt `Halt(n)` bzw. ein Laufzeitfehler (die Fehlernummer). Eine Exit-Prozedur darf ihn ändern; im Hauptprogramm gesetzt zählt er nicht, weil das Programmende wie `Halt(0)` wirkt |
| `ExitProc` | `Pointer` | Kette der Exit-Prozeduren (siehe Programmablauf), anfangs `nil` |
| `ErrorAddr` | `Pointer` | In einer Exit-Prozedur: nach einem Laufzeitfehler nicht `nil` (**Abweichung:** die Zeilennummer statt einer Adresse), sonst `nil`. Auf `nil` gesetzt, unterbleibt die Meldung „Runtime error …“ |
| `HeapError` | `Pointer` | Adresse einer Funktion, die `New` und `GetMem` rufen, wenn der Heap erschöpft ist ([Heap erschöpft](#heap-erschöpft-heaperror)), anfangs `nil` |
| `HInstance` | `Cardinal` | Nur `win32`/`win64` (wie Delphi): Handle des Programms (`GetModuleHandleW(nil)`), etwa für `LoadIconW(HInstance, 'MAINICON')` und die anderen Ressourcen-Routinen der Unit `Windows` |

### Ein- und Ausgabe mit Text

| Signatur | Beschreibung |
| --- | --- |
| `Write([var F: Text,] A1, A2, …)` | Schreibt die Werte nacheinander. Erlaubt sind ganze Zahlen, Gleitkommazahlen, `Char`, Strings und `Boolean`. Jeder Wert kann eine Breite haben: `X:Breite` füllt links mit Leerzeichen auf, `R:Breite:Nachkomma` schreibt eine Gleitkommazahl mit festen Nachkommastellen. Ohne Format erscheint eine Gleitkommazahl wissenschaftlich (`1.5` → ` 1.5000000000E+00`), `Boolean` als `TRUE`/`FALSE`. |
| `WriteLn([var F: Text,] A1, …)` | Wie `Write`, danach ein Zeilenende. |
| `Write(var F: file of T, V1, …)` | Schreibt Datensätze in eine typisierte Datei. |
| `Read([var F: Text,] V1, V2, …)` | Liest in Variablen vom Typ ganze Zahl, Gleitkomma, `Char` oder String. Zahlen werden als Wort bis zum nächsten Leerraum gelesen; ein String bis zum Zeilenende (ohne es zu überlesen). `Read(C)` liefert am Zeilenende `#10` (**Abweichung:** TP `#13`), am Dateiende `#26`. |
| `ReadLn([var F: Text,] V1, …)` | Wie `Read`, überliest danach den Rest der Zeile. `ReadLn` ohne Variablen wartet auf Enter. |
| `Read(var F: file of T, V1, …)` | Liest Datensätze aus einer typisierten Datei. |
| `Eof[(var F)]: Boolean` | `True` am Dateiende. Ohne Parameter für `Input`. Auch für typisierte und untypisierte Dateien. |
| `Eoln[(var F: Text)]: Boolean` | `True` am Zeilenende oder Dateiende. |
| `SeekEof[(var F: Text)]: Boolean` | Überspringt Leerzeichen, Tabulatoren und Zeilenenden, dann wie `Eof`. |
| `SeekEoln[(var F: Text)]: Boolean` | Überspringt Leerzeichen und Tabulatoren, dann wie `Eoln`. |

Das Programm wartet bei `Read`/`ReadLn` auf `Input` auf eine ganze, mit
Enter abgeschlossene Zeile. Vor dem Lesen wird `Output` geleert.

### Dateien

Dateinamen sind relativ zum aktuellen Verzeichnis des Programms (siehe
`ChDir`) innerhalb einer Wurzel: in der CLI das Arbeitsverzeichnis, in Go
ein Verzeichnis aus `runner.Options.Dirs`. `\` gilt als `/`, ein führendes `/`
meint die Wurzel, `.` und `..` werden aufgelöst; Laufwerksbuchstaben gibt
es nicht. Pfade, die die Wurzel verlassen, ergeben E/A-Fehler 5.

**Lange Pfade (seit Etappe 59):** Ein Dateiname in `Assign`, `Rename`,
`ChDir`, `MkDir` und `RmDir` ist ein `string` (bis 255 Bytes), das aktuelle
Verzeichnis darf aber bis 4095 Bytes lang sein. Relative Namen gelten
dagegen, so erreicht man Dateien in beliebig tiefen Verzeichnissen mit den
Routinen von TP: mit [`WinDos.SetCurDir`](#windos) (Pfad als `PChar`) oder
schrittweise mit `ChDir` hinein, dann `Assign(F, 'datei.txt')`. Ein Pfad
über 4095 Bytes (UTF-8), auch einer, der erst zusammen mit dem aktuellen
Verzeichnis so lang wird, ist E/A-Fehler 3, auch wenn das System mehr
erlaubt. Einzelne Dateinamen über 255 Bytes (unter Windows mit vielen
Zeichen außerhalb von ASCII möglich, bis 765 Bytes) lassen sich mit
`Assign` nicht öffnen; `WinDos.FindFirst` zeigt sie.

**Groß-/Kleinschreibung** in Datei- und Verzeichnisnamen bestimmt das
Dateisystem des Rechners, auf dem das Programm läuft (**Abweichung:** TP
kannte keinen Unterschied). Unter Windows und macOS (Standardeinstellung)
findet `Assign(F, 'DATEN.TXT')` auch `daten.txt`, unter Linux nicht (E/A-Fehler
2, bei `ChDir` 3). Wer Programme auf allen Systemen gleich laufen lassen will,
schreibt Dateinamen genau so, wie sie auf der Platte heißen. Units und
`{$I}`-Dateien findet der Compiler dagegen immer unabhängig von der
Schreibweise.

| Signatur | Beschreibung |
| --- | --- |
| `Assign(var F; Name: string)` | Verbindet die Dateivariable mit einem Dateinamen. `Assign(F, '')` steht für Standardein- bzw. -ausgabe. |
| `Reset(var F [; RecSize: Word])` | Öffnet eine vorhandene Datei: Textdateien zum Lesen, typisierte und untypisierte Dateien nach `FileMode` (Standard 2: lesen und schreiben; eine schreibgeschützte Datei braucht `FileMode := 0`). Lesen bzw. Schreiben gegen die Zugriffsart ergibt E/A-Fehler 5. `RecSize` nur bei untypisierten Dateien (Standard 128). |
| `Rewrite(var F [; RecSize: Word])` | Legt die Datei neu an bzw. leert sie und öffnet sie zum Schreiben; typisierte und untypisierte Dateien unabhängig von `FileMode` auch zum Lesen. |
| `Append(var F: Text)` | Öffnet eine Textdatei zum Anhängen. |
| `Close(var F)` | Schreibt den Puffer und schließt die Datei. Nicht geschlossene Dateien verlieren ihren Puffer. |
| `Flush(var F: Text)` | Schreibt den Puffer einer Textdatei. |
| `SetTextBuf(var F: Text; var Buf [; Size: Cardinal])` | `Buf` wird der Puffer von `F` (`Size` Byte, sonst `SizeOf(Buf)`; eingebaut sind 256 Byte). Am besten nach `Assign` und vor `Reset`/`Rewrite` aufrufen; noch nicht geschriebene Ausgabe wird vorher geleert, gelesene Eingabe verfällt. |
| `Erase(var F)` | Löscht die Datei. |
| `Rename(var F; NeuerName: string)` | Benennt die Datei um. |
| `Seek(var F; N: LongInt)` | Setzt die Position auf Datensatz `N` (ab 0); nicht für Textdateien. |
| `FilePos(var F): LongInt` | Aktuelle Datensatznummer. |
| `FileSize(var F): LongInt` | Anzahl der Datensätze. |
| `Truncate(var F)` | Schneidet die Datei an der aktuellen Position ab. |

Den Versatz in Byte (`N` mal Satzgröße) rechnet die Laufzeit in 64 Bit:
Mit großen Sätzen gehen unter `wasip1`, `linux64` und `linux32` auch Dateien
über 4 GB (seit Etappe 55 bzw. 57), unter Windows bis 2 GB.
| `BlockRead(var F: file; var Buf; Count: Word [; var Result: Word])` | Liest `Count` Sätze nach `Buf`. Ohne `Result` ist ein zu kurzes Lesen ein E/A-Fehler, mit `Result` steht dort die Anzahl gelesener Sätze. |
| `BlockWrite(var F: file; var Buf; Count: Word [; var Result: Word])` | Schreibt `Count` Sätze aus `Buf`. |
| `IOResult: Integer` | Liefert den letzten E/A-Fehler und setzt ihn auf 0 zurück. |

**Fehlerbehandlung:** Normal (`{$I+}`) beendet ein E/A-Fehler das Programm
mit einem Laufzeitfehler. Unter `{$I-}` läuft das Programm weiter, aber jede
weitere E/A (auch `Write`) ruht, bis `IOResult` abgefragt wurde. Darum
`IOResult` zuerst in eine Variable lesen:

```pascal
{$I-} Reset(F); {$I+}
Fehler := IOResult;
if Fehler <> 0 then WriteLn('Fehler ', Fehler);
```

### Verzeichnisse

| Signatur | Beschreibung |
| --- | --- |
| `ChDir(Pfad: string)` | Wechselt das aktuelle Verzeichnis des Programms. Fehlt das Verzeichnis oder läge es oberhalb der Wurzel: E/A-Fehler 3. Unter Windows das echte Arbeitsverzeichnis des Prozesses, solange es höchstens 258 Zeichen hat (`MAX_PATH` − 2); ein längeres führt die Laufzeit selbst (siehe unten). Unter Linux wechselt auch der Prozess (`chdir`). |
| `MkDir(Pfad: string)` | Legt ein Verzeichnis an. |
| `RmDir(Pfad: string)` | Löscht ein leeres Verzeichnis. |
| `GetDir(Laufwerk: Byte; var S: string)` | Liefert das aktuelle Verzeichnis als `/pfad` (normalisiert, die Wurzel als `/`); `Laufwerk` wird ignoriert. Unter Windows der Windows-Pfad (`C:\Daten`), mit `Laufwerk` 1 = A: … das aktuelle Verzeichnis dieses Laufwerks. Passt es nicht in 255 Bytes, ist `S` leer und `IOResult` 3 (mit `{$I+}` Laufzeitfehler 3); `WinDos.GetCurDir` liefert es ganz. |

**Pfade unter `win32`:** Dateinamen gehen unverändert an Windows: relativ
zum aktuellen Verzeichnis, `/` und `\` als Trenner, ein `/` am Anfang ist
die Wurzel des aktuellen Laufwerks, Laufwerke (`C:\…`) und UNC-Pfade
gehen. Es gibt kein virtuelles Wurzelverzeichnis wie unter `wasip1`. Namen
sind UTF-8 und werden für Windows nach UTF-16 umgewandelt. Pfade ab 248
Zeichen gibt die Laufzeit vollständig mit dem Präfix `\\?\` (bzw.
`\\?\UNC\`) weiter; so gehen sie über `MAX_PATH` hinaus, ohne
`LongPathsEnabled` in der Registry und ohne `longPathAware` im Manifest.
Ein aktuelles Verzeichnis über 258 Zeichen führt die Laufzeit selbst und
löst relative Namen dagegen auf (auch `\name` und `C:name` auf seinem
Laufwerk); das Arbeitsverzeichnis des Prozesses bleibt solange beim letzten
kürzeren, dort startet auch `Dos.Exec` andere Programme.

### Pascal Strings

| Signatur | Beschreibung |
| --- | --- |
| `Length(S): Integer` | Länge in Bytes. |
| `Copy(S; Index, Count: Integer): string` | Teilstring ab `Index` (ab 1) mit höchstens `Count` Zeichen. `Copy('abc', 2, 5)` = `'bc'`. |
| `Concat(S1, S2, …): string` | Hängt Strings aneinander, wie `+`; gekürzt auf 255 Zeichen. |
| `Pos(Teil, S): Integer` | Position des ersten Vorkommens von `Teil` in `S`, 0 wenn nicht gefunden. |
| `Delete(var S: string; Index, Count: Integer)` | Entfernt `Count` Zeichen ab `Index`. |
| `Insert(Quelle: string; var S: string; Index: Integer)` | Fügt `Quelle` vor `Index` ein; gekürzt auf die deklarierte Länge von `S`. |
| `Str(X[:Breite[:Nachkomma]]; var S: string)` | Zahl in Text, mit denselben Formaten wie `Write`. |
| `Val(S: string; var V; var Code: Integer)` | Text in Zahl (`V` ganzzahlig oder Gleitkomma). `Code` = 0 bei Erfolg, sonst die Position des ersten ungültigen Zeichens. Führende Leerzeichen und `$hex` sind erlaubt, bei Gleitkomma dürfen wie in TP die Ziffern vor oder nach dem Punkt fehlen (`.5`, `5.`, auch `.` = 0). Ist eine ganze Zahl zu groß, zeigt `Code` wie in TP auf die Ziffer, mit der sie den Bereich verlässt (`99999999999`: 10), oder eine Stelle dahinter, wenn erst der Wert der letzten Ziffer zu groß ist (`2147483648`: 11). |
| `UpCase(C: Char): Char` | Großbuchstabe zu `'a'`..`'z'`; alle anderen Zeichen bleiben gleich. |

Die Routinen oben zählen **Bytes**. Für **Zeichen** (Unicode-Codepoints)
gibt es diese vier; ein ungültiges Byte bzw. eine abgebrochene UTF-8-Folge
zählt dabei als ein Zeichen `#$FFFD`:

| Signatur | Beschreibung |
| --- | --- |
| `UTF8Length(const S: string): Integer` | Anzahl der Zeichen: `UTF8Length('Größe')` = 5. |
| `UTF8Next(const S: string; var Index: Integer): WideChar` | Zeichen ab Byte `Index`; setzt `Index` dahinter. Außerhalb von 1..`Length(S)` ergibt es `#0`, `Index` bleibt. |
| `UTF8Index(const S: string; CharIndex: Integer): Integer` | Byte-Index des `CharIndex`-ten Zeichens; hinter dem letzten `Length(S) + 1`, unter 1 ergibt es 1. Damit lassen sich `Delete` und `Insert` zeichenweise verwenden. |
| `UTF8Copy(const S: string; Index, Count: Integer): string` | Wie `Copy`, aber in Zeichen: `UTF8Copy('Grüße', 3, 2)` = `'üß'`. Zerschneidet nie ein Zeichen. |

```pascal
var S: string; I: Integer; W: WideChar;
begin
  S := 'Grüße';
  I := 1;
  while I <= Length(S) do
  begin
    W := UTF8Next(S, I);      { G, r, ü, ß, e }
    Write(Ord(W), ' ')
  end;
  WriteLn;
  for W in S do               { dasselbe kürzer: mit WideChar zeichenweise }
    Write(W, '.');            { G.r.ü.ß.e. }
  WriteLn
end.
```

Mit einer `Char`-Laufvariable läuft `for c in s` weiter über die Bytes.

### Arithmetik

| Signatur | Beschreibung |
| --- | --- |
| `Abs(X)` | Betrag; Ergebnis vom Typ des Arguments. |
| `Sqr(X)` | Quadrat; Ergebnis vom Typ des Arguments. |
| `Sqrt(X): Real` | Quadratwurzel; negatives Argument ergibt Laufzeitfehler 207. |
| `Sin(X)`, `Cos(X)`, `ArcTan(X): Real` | Winkelfunktionen im Bogenmaß. |
| `Exp(X): Real` | e hoch `X`. |
| `Ln(X): Real` | Natürlicher Logarithmus; `X` ≤ 0 ergibt Laufzeitfehler 207. |
| `Int(X): Real` | Ganzzahliger Teil (Richtung 0). |
| `Frac(X): Real` | Nachkommateil, `X - Int(X)`. |
| `Trunc(X): Integer` | Abschneiden Richtung 0: `Trunc(-2.7)` = −2. |
| `Round(X): Integer` | Runden, halbe Werte von 0 weg: `Round(2.5)` = 3, `Round(-2.5)` = −3. Zu große Werte ergeben Laufzeitfehler 207. |
| `Pi: Real` | Die Kreiszahl. |
| `Random: Real` | Zufallszahl mit 0 ≤ x < 1 (2³² verschiedene Werte, wie TP). |
| `Random(N): Integer` | Zufallszahl 0..N−1 (0, wenn N ≤ 0). Ist `N` ein `Int64` oder `QWord` (unter `win64` auch ein `Integer`), ist das Ergebnis ein `Int64` und `N` darf bis `High(Int64)` gehen, wie `Random(Int64)` in Delphi; über `High(LongInt)` setzt die Laufzeit dann zwei Schritte des Generators zu einer 64-Bit-Zahl zusammen. Bis `High(LongInt)` ist die Folge dieselbe wie mit 32 Bit. Ein `LongWord` über `High(LongInt)` gilt als negativ und ergibt 0. |
| `Randomize` | Setzt `RandSeed` aus der Uhr, damit jeder Lauf andere Zufallszahlen liefert. |

### Ordinalwerte

| Signatur | Beschreibung |
| --- | --- |
| `Ord(X)` | Ordnungszahl eines Ordinalwerts (`Ord('A')` = 65) als `LongInt`, bei `Int64`, `LongWord` und `QWord` in deren Typ. |
| `Chr(N: Byte): Char` | Zeichen mit dem Code `N`; mit `{$R+}` außerhalb 0..255 Laufzeitfehler 201. |
| `Succ(X)`, `Pred(X)` | Nachfolger bzw. Vorgänger, im selben Typ. |
| `Odd(N): Boolean` | `True`, wenn `N` ungerade ist. |
| `Include(var S: set of T; X: T)` | Nimmt `X` in die Menge `S` auf (TP 7); außerhalb 0..255 ohne Wirkung. |
| `Exclude(var S: set of T; X: T)` | Nimmt `X` aus der Menge `S` heraus (TP 7). |
| `Inc(var X [; N: LongInt])` | Erhöht `X` um 1 bzw. `N`. |
| `Dec(var X [; N: LongInt])` | Vermindert `X` um 1 bzw. `N`. |
| `Hi(N): Byte` | Bits 8..15: `Hi($1234)` = `$12`. |
| `Lo(N): Byte` | Bits 0..7: `Lo($1234)` = `$34`. |
| `Swap(N)` | Tauscht die beiden unteren Bytes: `Swap($1234)` = `$3412`. |
| `Low(X)`, `High(X)` | Kleinster bzw. größter Wert eines Ordinaltyps, die Indexgrenzen eines Arrays, bei Strings 0 und die deklarierte Länge; bei einem [offenen Array-Parameter](#offene-array-parameter) 0 und der letzte Index, bei einem [offenen String-Parameter](#offene-string-parameter) 0 und die Maximallänge des Arguments, `High` dann jeweils zur Laufzeit. Argument ist ein Typ oder eine Variable (Erweiterung aus TP 7). |

### Speicher und Zeiger

| Signatur | Beschreibung |
| --- | --- |
| `New(var P)` | Legt eine neue dynamische Variable an; `P` zeigt darauf. Ist der Heap erschöpft: Laufzeitfehler 203 oder [`HeapError`](#heap-erschöpft-heaperror). |
| `New(var P, Konstruktor(…))` | Für Objekte: legt das Objekt an und ruft den Konstruktor; nach `Fail` ist `P` = `nil` ([Objekte](#objekte)). |
| `New(PTyp): PTyp` | Als Funktion wie in TP: legt die Variable an und liefert den Zeiger, `P := New(PKnoten)`. `PTyp` ist der Name eines Zeigertyps. Als Anweisung ist das Error 88. |
| `New(PTyp, Konstruktor(…)): PTyp` | Dasselbe für Objekte mit Aufruf des Konstruktors. |
| `Dispose(var P)` | Gibt die Variable wieder frei; `Dispose` mit `nil` ergibt Laufzeitfehler 204. |
| `Dispose(var P, Destruktor)` | Für Objekte: ruft den Destruktor und gibt so viel Speicher frei, wie die VMT des tatsächlichen Typs angibt. |
| `GetMem(var P: Pointer; Size: Cardinal)` | Reserviert `Size` Bytes; erschöpfter Heap wie bei `New`. `Size` = 0 setzt `P` auf `nil`. |
| `FreeMem(var P: Pointer; Size: Cardinal)` | Gibt `Size` Bytes frei; `Size` = 0 tut nichts. `nil` oder eine Adresse außerhalb des Heaps (globale oder lokale Variable, Literal) ergibt Laufzeitfehler 204, wie bei `Dispose`. |
| `Mark(var P: Pointer)` | Merkt sich den aktuellen Stand des Heaps. |
| `Release(var P: Pointer)` | Gibt alles frei, was nach dem zugehörigen `Mark` angelegt wurde. |
| `MemAvail: Cardinal` | Freier Heap-Speicher insgesamt in Byte bis zur Obergrenze: `heapmax` aus `{$M stack,heapmax}` bzw. `{$M stack,heapmin,heapmax}`, höchstens der verfügbare Bereich (unter `wasip1` knapp 4 GB, unter `win32` und `linux32` die beim Start gelungene Reserve, ohne `heapmax` 256 MB, unter `win64` und `linux64` 4 GB). Unter `win32` kostet die Reserve Adressraum: `heapmax` über etwa 1 GB lässt DLLs und Windows wenig Platz, eine zu große Reserve wird halbiert. |
| `MaxAvail: Cardinal` | Größter zusammenhängender freier Block in Byte (mit derselben Obergrenze wie `MemAvail`). |
| `SizeOf(X): Cardinal` | Größe eines Typs oder einer Variablen in Byte (siehe Tabelle der Typen; `SizeOf(string)` = 256). Bei Objekten mit VMT ist `SizeOf(X)` die Größe des tatsächlichen Typs, bei einem offenen Array-Parameter die des übergebenen Arrays. |
| `TypeOf(X): Pointer` | Adresse der VMT eines Objekttyps bzw. VMT-Feld einer Objektvariable (TP 5.5). |
| `Fail` | Nur in Konstruktoren: beendet ihn mit `False` (TP 6.0, [Objekte](#objekte)). |
| `FillChar(var X; Count: Cardinal; Wert)` | Füllt `Count` Bytes ab `X` mit `Wert` (Byte oder `Char`). |
| `Move(var Quelle, Ziel; Count: Cardinal)` | Kopiert `Count` Bytes, auch bei überlappenden Bereichen. |
| `Addr(X): Pointer` | Adresse von `X`, wie `@X`, aber auch mit [`{$T+}`](#schalter) ein `Pointer`. |
| `Ofs(X): Cardinal` | Adresse von `X` als vorzeichenlose Zahl. |
| `Seg(X): Word` | Immer 0 (es gibt keine Segmente). |
| `Ptr(Seg, Ofs): Pointer` | Zeiger auf die Adresse `Ofs`; `Seg` wird ignoriert. |
| `Assigned(P): Boolean` | `True`, wenn der Zeiger oder die Prozedurvariable `P` nicht `nil` ist (TP 7); eine Prozedurvariable wird dabei nicht aufgerufen. |

Jeder Zugriff über einen `nil`-Zeiger ergibt Laufzeitfehler 216, ebenso
jedes Schreiben über einen Zeiger in ein `PChar`-Literal (siehe unten).

### Heap erschöpft: `HeapError`

Ohne weiteres Zutun beendet ein erschöpfter Heap das Programm mit
Laufzeitfehler 203. Wie in TP kann das Programm stattdessen selbst
entscheiden:

```pascal
{$M 65536,0,1000000}
var
  P: Pointer;

function HeapFunc(Size: Cardinal): Integer;
begin
  HeapFunc := 1            { New und GetMem liefern nil }
end;

begin
  HeapError := @HeapFunc;
  GetMem(P, 2000000);
  if P = nil then
    WriteLn('kein Speicher')
end.
```

| Ergebnis der Funktion | Wirkung |
| --- | --- |
| 0 | Laufzeitfehler 203 an der Stelle von `New` bzw. `GetMem` |
| 1 | `New` und `GetMem` liefern `nil`, ebenso `StrNew`; bei `New(P, Init(…))` läuft der Konstruktor nicht |
| jedes andere, üblich 2 | noch einmal versuchen, nachdem die Funktion Speicher freigegeben hat |

- Die Signatur ist `function(Size: Cardinal): Integer`. In TP ist `Size` ein
  `Word`; alte Funktionen sollten auf `Cardinal` umgestellt werden, sonst
  sehen sie nur Größen bis 65535 richtig und passen unter `win64` nicht.
  `{$F+}` und `far` sind nicht nötig.
- Wie in TP ruft die Laufzeit die Funktion auch mit `Size = 0` auf, nachdem
  ein Block oben an den Heap angefügt wurde; das Ergebnis zählt dann nicht.
  Wer darin etwas tut, beginnt mit `if Size > 0`.
- In der Funktion erlaubt sind `Dispose`/`FreeMem`, eigene Anforderungen,
  `Halt` und `RunError`.
- `HeapError := nil` stellt das Verhalten vom Anfang wieder her
  (**Abweichung:** in TP stürzt das Programm dann ab).
- `heapmin` aus `{$M}`, das beim Start fehlt, bleibt Laufzeitfehler 203.

### Programmablauf

| Signatur | Beschreibung |
| --- | --- |
| `Halt[(Code: LongInt)]` | Beendet das Programm: setzt `ExitCode` auf `Code` (Standard 0), ruft die Exit-Prozeduren, schreibt `Output` und gibt `ExitCode` als Exit-Code zurück. **Abweichung:** TP nimmt ein `Word` (wie Delphi `Integer`). Windows reicht alle 32 Bit an den Aufrufer weiter, eine Shell unter Unix nur das untere Byte (0..255), wie DOS. |
| `RunError[(Code: Byte)]` | Beendet das Programm mit Laufzeitfehler `Code` (Standard 0) an der Stelle des Aufrufs. |
| `Exit[(Wert)]` | Verlässt die aktuelle Prozedur oder Funktion; im Hauptprogramm endet das Programm. In Funktionen setzt `Exit(Wert)` vorher das Ergebnis wie `Result := Wert` (Delphi 2009); sonst ist ein Wert ein Fehler. |
| `Break` | Verlässt die innerste Schleife. |
| `Continue` | Springt zum nächsten Durchlauf der innersten Schleife. |
| `ParamCount: Integer` | Anzahl der Kommandozeilenargumente. |
| `ParamStr(N): string` | Argument `N`; `ParamStr(0)` ist der Programmname (Dateiname ohne `.pas`; unter `win32` wie in TP der volle Pfad der `.exe`), außerhalb des Bereichs `''`. Unter `win32` zerlegt die Laufzeit die Kommandozeile nach den Regeln von `CommandLineToArgvW`. |

**Laufzeitfehler unter Windows:** gleiche Meldung und gleicher Exit-Code
wie unter `wasip1`; die `.exe` schreibt die Meldung selbst auf die
Standardausgabe, ein GUI-Programm zeigt sie in einer Meldungsbox (nicht mit
`TPWA_NOMSGBOX=1` in der Umgebung). Zugriffsverletzungen und andere
Ausnahmen von Windows werden zu Laufzeitfehler 216, ein Stapelüberlauf zu
202.

**Exit-Prozeduren:** Am Programmende, nach `Halt` und nach einem
Laufzeitfehler ruft die Laufzeit die Prozedur, auf die `ExitProc` zeigt,
und setzt `ExitProc` vorher auf `nil`; das wiederholt sich, bis `ExitProc`
`nil` bleibt. Eine Unit hängt sich so in die Kette ein:

```pascal
var AltExit: Pointer;

procedure MeinEnde;
begin
  ExitProc := AltExit;       { Kette fortsetzen }
  if ErrorAddr <> nil then
    WriteLn('Abbruch mit Fehler ', ExitCode)
end;

begin
  AltExit := ExitProc;
  ExitProc := @MeinEnde
end.
```

Exit-Prozeduren dürfen schreiben, lesen und `Delay` benutzen. Ein
Laufzeitfehler darin beendet nur diese Prozedur; die Kette läuft weiter,
gemeldet wird der letzte Fehler. **Abweichung:** Nach einem Laufzeitfehler
laufen Exit-Prozeduren nur mit `pascal run` bzw. dem Go-Paket `runner`,
nicht in anderen WASI-Laufzeiten.

### Nicht vorhanden

Diese Bezeichner der System-Unit von TP setzen das Speichermodell von
DOS voraus. Ihre Verwendung ergibt Error 902 (Not supported by TPWA):

`CSeg`, `DSeg`, `SSeg`, `SPtr`, `PrefixSeg`, `FreePtr`, `FreeMin`,
`HeapOrg`, `HeapPtr`, `Mem`, `MemW`, `MemL`, `Port`, `PortW`,
`Intr`, `MsDos`, `OvrHeapOrg`.

Ganz unbekannt (Error 3) sind die übrigen Variablen dieser Art: `HeapEnd`,
`FreeList`, `StackLimit`, `InOutRes`, `Test8086`, `Test8087`, `SelectorInc`,
`Seg0040`, `SegA000`, `SegB000`, `SegB800`, `SaveInt00` usw. und `Ovr…`,
ebenso die Typen `ByteBool` und `WordBool`.

## Crt

Steuert den Bildschirm über ANSI-Sequenzen. Es gibt keinen Bildschirmspeicher,
und das Programm kennt die Cursorposition nicht: Die Ausgabe läuft als Text
durch, Umbruch und Rollen übernimmt das Terminal. Setzen lässt sich der
Cursor mit `GotoXY`, die Größe des Terminals mit `TextMode`.

### Konstanten

Farben für `TextColor` und `TextBackground`:

| Wert | Name | Wert | Name |
| --- | --- | --- | --- |
| 0 | `Black` | 8 | `DarkGray` |
| 1 | `Blue` | 9 | `LightBlue` |
| 2 | `Green` | 10 | `LightGreen` |
| 3 | `Cyan` | 11 | `LightCyan` |
| 4 | `Red` | 12 | `LightRed` |
| 5 | `Magenta` | 13 | `LightMagenta` |
| 6 | `Brown` | 14 | `Yellow` |
| 7 | `LightGray` | 15 | `White` |

`Blink` (128) lässt die Schrift blinken: `TextColor(Red + Blink)`.

Textmodi für `TextMode` und `LastMode`:

| Name | Wert | Spalten × Zeilen | Farbe |
| --- | --- | --- | --- |
| `BW40` | 0 | 40 × 25 | nein |
| `CO40`, `C40` | 1 | 40 × 25 | ja |
| `BW80` | 2 | 80 × 25 | nein |
| `CO80`, `C80` | 3 | 80 × 25 | ja |
| `Mono` | 7 | 80 × 25 | nein |
| `Font8x8` | 256 | dazu addiert: 50 statt 25 Zeilen | wie ohne |

### Farben abschalten

In den Modi ohne Farbe (`BW40`, `BW80`, `Mono`) schreiben `TextColor`,
`TextBackground`, `HighVideo`, `LowVideo` und `NormVideo` keine
Escape-Sequenzen für Farben (`ESC[…m`), auch keine für Helligkeit und
Blinken; `TextAttr` ändert sich trotzdem wie gewohnt. Die Sequenzen für den
Cursor, das Löschen und die Größe bleiben. Dasselbe gilt immer, wenn die
Umgebungsvariable `NO_COLOR` gesetzt und nicht leer ist (siehe
[no-color.org](https://no-color.org)); dann bleibt es auch nach
`TextMode(CO80)` ohne Farben. `NO_COLOR` wird einmal beim Programmstart
gelesen, der Name wie bei `GetEnv` der Unit Dos.

### Variablen

| Name | Typ | Bedeutung |
| --- | --- | --- |
| `TextAttr` | `Byte` | Aktuelle Farben: Bits 0..3 Schrift, 4..6 Hintergrund, 7 Blinken. Startwert `LightGray` auf `Black`. Eine Zuweisung wirkt erst mit dem nächsten Aufruf von `TextColor`, `TextBackground`, `HighVideo` oder `LowVideo`. |
| `LastMode` | `Word` | Der zuletzt mit `TextMode` gesetzte Modus, wie in TP. Startwert immer `CO80`, unabhängig von der Größe des Terminals. Den Modus vor einem Wechsel merkt sich das Programm selbst: `OrigMode := LastMode; TextMode(CO40); … TextMode(OrigMode)`. |
| `CheckBreak`, `CheckEOF`, `DirectVideo`, `CheckSnow` | `Boolean` | vorhanden, aber ohne Wirkung |

### Prozeduren und Funktionen

| Signatur | Beschreibung |
| --- | --- |
| `TextMode(Mode: Word)` | Setzt die Größe des Terminals nach der Tabelle oben mit `ESC[8;Zeilen;Spaltent` (xterm), speichert `Mode` in `LastMode`, setzt die Attribute zurück (`TextAttr` = `LightGray` auf `Black`) und löscht den Bildschirm wie `ClrScr`. Der Modus bestimmt auch, ob es Farben gibt (siehe „Farben abschalten“). **Abweichung:** Ob das Terminal die Größe wirklich ändert, hängt vom Terminal ab, und das Programm erfährt es nicht; viele Terminals übergehen die Sequenz oder erlauben sie nur nach Einstellung. Andere Werte als die Konstanten oben gelten wie `CO80`; `Font8x8` ergibt auch mit 40 Spalten und `Mono` 50 Zeilen. |
| `ClrScr` | Löscht den Bildschirm und setzt den Cursor nach links oben. |
| `ClrEol` | Löscht von der Cursorposition bis zum Zeilenende. |
| `GotoXY(X, Y: Byte)` | Setzt den Cursor auf Spalte `X`, Zeile `Y`; 1,1 ist links oben im sichtbaren Bereich des Terminals. Ist `X` oder `Y` kleiner als 1, bleibt der Cursor stehen. **Abweichung:** Ohne `Window` gilt immer der ganze Bildschirm, und eine Obergrenze (TP: 80×25) wird nicht geprüft, weil das Terminal größer sein kann. |
| `InsLine` | Fügt an der Cursorzeile eine Leerzeile ein. |
| `DelLine` | Löscht die Cursorzeile. |
| `TextColor(Farbe: Byte)` | Setzt die Schriftfarbe (0..15, dazu `Blink`; 16..31 blinken ebenfalls). |
| `TextBackground(Farbe: Byte)` | Setzt die Hintergrundfarbe (0..7). |
| `HighVideo` | Helle Schrift: setzt Bit 3 der Schriftfarbe. |
| `LowVideo` | Dunkle Schrift: löscht Bit 3 der Schriftfarbe. |
| `NormVideo` | Zurück zu den Standardfarben des Terminals (`TextAttr` = `LightGray` auf `Black`). |
| `Delay(MS: Word)` | Wartet `MS` Millisekunden; die Ausgabe wird vorher geschrieben. |
| `ReadKey: Char` | Wartet auf eine Taste und liefert sie ohne Echo, ohne Enter (siehe [Tastatur](#tastatur)). Ein Zeichen mit mehreren UTF-8-Bytes kommt Byte für Byte, eine Sondertaste als `#0` und beim nächsten Aufruf ihr Scancode, wie in TP. Wird das Ergebnis ein `WideChar` (`W := ReadKey`, Wertparameter, Vergleich mit einem `WideChar` oder einem Literal wie `'ä'`), liefert `ReadKey` das ganze Zeichen. Die Ausgabe wird vorher geschrieben. |
| `KeyPressed: Boolean` | `True`, wenn eine Taste bereitsteht, ohne sie zu verbrauchen; am Ende der Tastendrücke immer `True` (`ReadKey` liefert dann `#26`). Die Ausgabe wird vorher geschrieben, damit eine Schleife `repeat … until KeyPressed` den Bildschirm zeigt. |
| `Sound(Hz: Word)`, `NoSound` | Ohne Wirkung. |

**Nicht vorhanden:** `WhereX`, `WhereY`, `Window`, `AssignCrt`. Ihre
Verwendung ergibt Error 3 (Unknown identifier).

### Tastatur

`ReadKey` und `KeyPressed` lesen Tasten, ohne dass Enter nötig ist; `Read`
und `ReadLn` lesen weiter Zeilen von stdin, beides lässt sich mischen (Menü
mit `ReadKey`, Eingaben mit `ReadLn`). Woher die Tasten kommen:

- **`KEYBOARD_IN`:** Steht in dieser Umgebungsvariablen ein Pfad, liest Crt
  die Tasten aus dieser Datei (unter allen Zielen; unter Windows ein nativer
  Pfad). `pascal run` (mit den Tasten des Terminals) und
  `runner.Options.Keyboard` stellen sie als `/.keyboard` bereit. Unter
  `wasip1` gibt es nur diesen Weg: Ohne `KEYBOARD_IN` ergibt der erste Aufruf von `ReadKey` oder `KeyPressed`
  Laufzeitfehler 1; lässt sich die Datei nicht öffnen, den Fehler des
  Öffnens (2, 3 oder 5). Geöffnet wird erst beim ersten Aufruf, Programme
  mit `Crt` ohne Tastatur laufen also überall.
- **Konsole** (`win32`/`win64` ohne `KEYBOARD_IN`): die Tastenereignisse der
  Konsole, mit Sondertasten wie in TP (Tabelle unten). Was vor einem
  `ReadLn` getippt wurde, bleibt erhalten.
- **Terminal** (`linux64` ohne `KEYBOARD_IN`, stdin ist ein Terminal, seit
  Etappe 56): Der erste Aufruf schaltet das Terminal in den Raw-Mode (ohne
  Echo und ohne Zeilenpuffer, Strg+C bleibt ein Signal); Sondertasten kommen
  aus den Escape-Folgen des Terminals (xterm, VT220, Linux-Konsole) mit den
  Scancodes der Tabelle unten. `Read`/`ReadLn` schalten für die Zeile zurück
  in den Zeilenmodus mit Echo, ebenso `Exec` für das Kind; Programmende,
  `Halt`, Laufzeitfehler und Strg+C stellen den alten Zustand wieder her.
  Ohne Terminal ergibt `ReadKey` wie unter `wasip1` Laufzeitfehler 1.
- **Pipe oder Datei als stdin** (`win32`/`win64` ohne `KEYBOARD_IN` und ohne
  Konsole, ebenso `pascal run` ohne Terminal): derselbe Strom wie `ReadLn`;
  `ReadKey` nimmt das nächste Byte, `ReadLn` den Rest der Zeile.
  `KeyPressed` ist `True`, wenn Daten anstehen oder die Pipe geschlossen ist.

Die Tastatur-Datei enthält die Bytes, die ein Terminal im Raw-Mode sendet:
je Taste ein Byte oder ein UTF-8-Zeichen. Escape-Sequenzen (Pfeile,
Funktionstasten, Alt+Taste) versteht Crt nicht; `pascal run` lässt sie weg.
Übersetzt wird nur, wo TP anders liefert:

| Byte in der Datei | Taste | `ReadKey` |
| --- | --- | --- |
| `$20`..`$7E` | Zeichen | das Zeichen |
| `$01`..`$1A` | Strg+A .. Strg+Z | `#1`..`#26` (Enter `#13`, Tab `#9`, Strg+H `#8`, Strg+J `#10`) |
| `$1B` | Esc | `#27` |
| `$1C`..`$1F` | Strg+\, Strg+], Strg+^, Strg+_ | `#28`..`#31` |
| `$7F` | Rücktaste | `#8` |
| `$00` | Strg+@ bzw. Strg+Leertaste | `#0`, dann `#3` |
| UTF-8-Zeichen bis U+FFFF | Zeichen, z. B. `ä` | die UTF-8-Bytes nacheinander (`#195`, `#164`); als `WideChar` das Zeichen |
| ungültiges UTF-8, Zeichen ab U+10000 | – | U+FFFD (`#239#191#189`) |
| Dateiende | – | `#26` |

Unter Windows an der Konsole und unter `linux64` am Terminal kommen dazu die
Sondertasten, als `#0` und dann der Scancode:

| Taste | allein | Shift | Strg | Alt |
| --- | --- | --- | --- | --- |
| F1..F10 | 59..68 | 84..93 | 94..103 | 104..113 |
| F11, F12 | 133, 134 | 135, 136 | 137, 138 | 139, 140 |
| Pos1 | 71 | 71 | 119 | 151 |
| Pfeil hoch | 72 | 72 | 141 | 152 |
| Bild↑ | 73 | 73 | 132 | 153 |
| Pfeil links | 75 | 75 | 115 | 155 |
| Pfeil rechts | 77 | 77 | 116 | 157 |
| Ende | 79 | 79 | 117 | 159 |
| Pfeil runter | 80 | 80 | 145 | 160 |
| Bild↓ | 81 | 81 | 118 | 161 |
| Einfg | 82 | 82 | 146 | 162 |
| Entf | 83 | 83 | 147 | 163 |
| Tab | `#9` | 15 | 148 | – |

Alt+Buchstabe liefert den Scancode der Taste (Alt+Q 16 … Alt+M 50, nach
ihrer Lage auf der Tastatur), Alt+1 bis Alt+= 120..131, Strg+2 `#0#3`.
Strg+Rücktaste ergibt `#127`, AltGr-Zeichen (`@`, `€`) das Zeichen, Alt+Ziffernblock
das Zeichen beim Loslassen von Alt. Umschalttasten allein, Maus und Fokus
zählen nicht. Strg+C beendet das Programm (unter `pascal run` mit Exit-Code 130,
unter Windows durch Windows selbst, unter `linux64` durch SIGINT); `ReadKey`
sieht nie `#3` von Strg+C. Am Terminal unter `linux64` hängen Strg und Alt an
den Escape-Folgen; was das Terminal nicht sendet (Strg+Tab, Alt+Ziffernblock,
AltGr), fehlt, und ein Esc unmittelbar vor einem Zeichen gilt als Alt+Zeichen.

## Dos

Datum und Uhrzeit, Dateiattribute und Dateizeit, Verzeichnissuche, Pfade,
Umgebungsvariablen und (unter Windows) Laufwerke und andere Programme. Fehler
melden die Routinen in `DosError`, nicht über `IOResult`.

### Konstanten, Typen, Variablen

| Name | Bedeutung |
| --- | --- |
| `ReadOnly = $01`, `Hidden = $02`, `SysFile = $04`, `VolumeID = $08`, `Directory = $10`, `Archive = $20`, `AnyFile = $3F` | Dateiattribute. **Abweichung:** Nur `Directory` und `Hidden` haben eine Wirkung (siehe unten). |
| `PathStr`, `DirStr`, `NameStr`, `ExtStr` | **Abweichung:** alle `string` mit 255 Bytes (TP: 79, 67, 8, 4), damit lange Namen ganz bleiben. |
| `DateTime = record Year, Month, Day, Hour, Min, Sec: Word end` | Zerlegte Zeit für `PackTime`/`UnpackTime`. |
| `SearchRec = record Fill; Attr: Byte; Time, Size: LongInt; Name: string end` | Ergebnis von `FindFirst`/`FindNext`; `Fill` ist intern. **Abweichung:** `Name` mit 255 Bytes (TP: 12); längere Namen überspringt `FindFirst`. |
| `DosError: Integer` | Fehler der letzten Routine: 0 ok, 2 Datei fehlt, 3 Pfad fehlt, 5 Zugriff verweigert, 6 Datei nicht geöffnet, 8 zu wenig Speicher, 11 kein Programm (`Exec`), 18 keine weiteren Dateien. |
| `fmClosed = $D7B0`, `fmInput = $D7B1`, `fmOutput = $D7B2`, `fmInOut = $D7B3` | Zustand einer Datei in `FileRec.Mode` bzw. `TextRec.Mode`. |
| `FileRec = record Handle, Mode, RecSize, Access: LongInt; Name: string end` | Aufbau einer typisierten oder untypisierten Dateivariable: `FileRec(F).Name`. `Access` ist die Zugriffsart aus `FileMode`. |
| `TextRec = record Handle, Mode, BufPos, BufEnd: LongInt; Name: string; BufSize: LongInt; BufPtr: ^TextBuf; Buffer: TextBuf end` | Aufbau einer Textdatei: `TextRec(F).Mode = fmInput`. `BufPtr` zeigt auf `Buffer` oder den Puffer aus `SetTextBuf`. **Abweichung:** `Name` ist ein `string`, `TextBuf` hat 256 Byte, Treiberzeiger (`OpenFunc` usw.) und `UserData` gibt es nicht. |

### Datum und Uhrzeit

| Signatur | Beschreibung |
| --- | --- |
| `GetDate(var Year, Month, Day, DayOfWeek: Word)` | Aktuelles Datum; `DayOfWeek` 0 = Sonntag … 6 = Samstag. |
| `GetTime(var Hour, Minute, Second, Sec100: Word)` | Aktuelle Uhrzeit; `Sec100` sind Hundertstelsekunden. |
| `PackTime(var T: DateTime; var P: LongInt)` | Zeit in das gepackte DOS-Format (Sekunden nur gerade). |
| `UnpackTime(P: LongInt; var T: DateTime)` | gepackte DOS-Zeit zerlegen. |

**Ortszeit:** Datum, Uhrzeit und Dateizeiten gelten in Ortszeit (unter
`win32` aus der Zeitzone von Windows, `GetTimeZoneInformation`). Den Versatz
zu UTC liest die Unit beim Programmstart aus der Umgebungsvariable
`UTC_OFFSET_MIN` (Minuten östlich von UTC, z. B. `60` für MEZ);
`pascal run` setzt sie selbst. Fehlt sie, gilt UTC.
**Abweichung:** Der Versatz bleibt für den ganzen Lauf gleich – ein Wechsel
der Sommerzeit während des Laufs und Dateizeiten aus der anderen
Jahreshälfte sind um eine Stunde verschoben.

**Unter `linux64`** gilt der Versatz zum jeweiligen Zeitpunkt, mit
Sommerzeit (seit Etappe 56): für `GetDate`/`GetTime` jetzt, für `GetFTime`
und `FindFirst`/`FindNext` die Zeit der Datei. Die Zone kommt aus
`UTC_OFFSET_MIN` (fester Versatz wie oben, für Tests), sonst aus `TZ`
(leer = UTC; `:Pfad`, `/Pfad` oder ein Name unter `/usr/share/zoneinfo` wie
`Europe/Berlin`; sonst eine POSIX-Regel wie `CET-1CEST,M3.5.0,M10.5.0/3`;
Ungültiges = UTC), sonst aus `/etc/localtime`, sonst UTC. Gelesen werden
TZif-Dateien der Versionen 1 bis 4; nach dem letzten Übergang einer Datei
gilt die Regel ihrer Fußzeile. Versätze zählen in ganzen Minuten.

### Dateien und Verzeichnisse

| Signatur | Beschreibung |
| --- | --- |
| `GetFAttr(var F; var Attr: Word)` | Attribute der Datei, die mit `Assign` an `F` hängt (offen oder geschlossen). Fehlt sie: `Attr` = 0, `DosError` = 2 bzw. 3. |
| `GetFTime(var F; var Time: LongInt)` | Änderungszeit der **geöffneten** Datei `F` als gepackte DOS-Zeit; nicht geöffnet: `DosError` = 6. |
| `FindFirst(Path: PathStr; Attr: Word; var S: SearchRec)` | Erster Eintrag, der auf das Muster im letzten Teil von `Path` passt (`*` und `?`, Groß-/Kleinschreibung egal; `*` und `*.*` passen auf alle Namen, auch ohne Punkt). Normale Dateien immer, Verzeichnisse nur mit `Directory` in `Attr`, versteckte nur mit `Hidden`. Kein Treffer: `DosError` = 18, Verzeichnis fehlt: 3. |
| `FindNext(var S: SearchRec)` | Nächster Eintrag; am Ende `DosError` = 18. |

```pascal
uses Dos;
var S: SearchRec;
begin
  FindFirst('*.pas', 0, S);
  while DosError = 0 do
  begin
    WriteLn(S.Name, ' ', S.Size);
    FindNext(S)
  end
end.
```

- **Attribute (Abweichung):** Nur zwei haben eine Wirkung: `Directory` für
  Verzeichnisse und `Hidden` für Namen, die mit einem Punkt beginnen
  (Unix-Konvention). `ReadOnly`, `SysFile`, `Archive` und `VolumeID` werden
  nie gemeldet und beim Suchen ignoriert; eine normale Datei hat `Attr` = 0.
- **Suche (Abweichung):** `.` und `..` werden nie geliefert; die Reihenfolge
  bestimmt der Rechner (nicht sortiert). Den Suchzustand gibt `FindNext` am
  Ende frei; bricht ein Programm eine Suche vorher ab, bleibt er bis
  Programmende belegt (TP kennt kein `FindClose`). `?` steht für ein
  Byte, ein Umlaut braucht also `??`.
- **Lange Namen:** Einträge, deren Name in UTF-8 länger als 255 Bytes ist
  (unter Windows möglich), überspringen `FindFirst`/`FindNext`, weil sie
  sich mit `string` weder anzeigen noch öffnen ließen; `WinDos.FindFirst`
  liefert sie (seit Etappe 59).

### Pfade und Umgebung

| Signatur | Beschreibung |
| --- | --- |
| `FExpand(Path: PathStr): PathStr` | Vollständiger Pfad ab der Wurzel wie bei `GetDir`: `FExpand('..\b\c.pas')` in `/a` ergibt `/b/c.pas`. **Abweichung:** `/` als Trenner, kein Laufwerk, keine Großschreibung; `..` über die Wurzel hinaus bleibt in der Wurzel. Unter Windows der Windows-Pfad (`GetFullPathNameW`): `C:\b\c.pas`. Passt das Ergebnis nicht in 255 Bytes, ist es `''` und `DosError` 3 (**Abweichung:** TP setzt hier kein `DosError`); `WinDos.FileExpand` liefert es ganz. |
| `FSplit(Path: PathStr; var Dir: DirStr; var Name: NameStr; var Ext: ExtStr)` | Zerlegt `Path`: `Dir` mit abschließendem Trenner (`\` oder `/`), `Ext` mit Punkt (ab dem letzten Punkt im Namen). **Abweichung:** TP 7.0 nimmt den ersten Punkt (`a.b.c` ergibt `a` und `.b.c`) und kürzt auf 8 bzw. 4 Zeichen. |
| `FSearch(Path: PathStr; DirList: string): PathStr` | Sucht eine **Datei** zuerst im aktuellen Verzeichnis, dann in den Verzeichnissen aus `DirList` (getrennt mit `;`); liefert den gefundenen Pfad oder `''`. Ist der gefundene Pfad länger als 255 Bytes: `''` und `DosError` 3 wie bei `FExpand`. |
| `GetEnv(EnvVar: string): string` | Wert der Umgebungsvariable; zuerst der exakte Name, dann ohne Rücksicht auf Groß-/Kleinschreibung. Fehlt sie: `''`. |
| `EnvCount: Integer` | Anzahl der Umgebungsvariablen. |
| `EnvStr(Index: Integer): string` | `'NAME=WERT'` der `Index`-ten Variable (ab 1), außerhalb `''`. |
| `DosVersion: Word` | `Lo(DosVersion)` ist die Haupt-, `Hi(DosVersion)` die Nebenversion. Unter `wasip1` immer 5.0. **Abweichung:** Unter Windows die Version von Windows (6.1 = Windows 7, 10.0 = Windows 10 und 11), unabhängig vom Manifest; unter `linux64` die des Kernels (`uname`, etwa 6.8). |

Woher die Umgebung kommt: `pascal run` gibt die Umgebung des Rechners weiter,
`runner.Options.Env` genau die angegebenen Variablen. Unter `win32` ist es
die Umgebung des Prozesses beim ersten Zugriff (ohne die Einträge mit `=`
am Anfang, die Windows für Laufwerke anlegt).

### Laufwerke

| Signatur | Beschreibung |
| --- | --- |
| `DiskFree(Drive: Byte): Int64` | Freier Platz auf dem Laufwerk in Byte, den das Programm nutzen kann (bei Kontingenten weniger als insgesamt frei). `Drive` 0 = aktuelles Laufwerk, 1 = A:, 2 = B:, 3 = C: …; gibt es das Laufwerk nicht oder hat es keinen Datenträger: −1. Unter `wasip1` immer −1, unter `linux64` gibt es nur Laufwerk 0 (das Dateisystem des aktuellen Verzeichnisses, `statfs`). |
| `DiskSize(Drive: Byte): Int64` | Größe des Laufwerks in Byte, sonst wie `DiskFree`. |

**Abweichung:** Ergebnis `Int64` (TP: `LongInt`, also höchstens 2 GB). Unter
`wasip1` gibt es keine Laufwerke; beide liefern dort immer −1.

### Programme starten

| Signatur | Beschreibung |
| --- | --- |
| `Exec(Path: PathStr; CmdLine: string)` | Startet das Programm `Path` mit den Argumenten `CmdLine` und wartet auf sein Ende. `DosError` ist 0 oder die Fehlernummer (2 Datei fehlt, 3 Pfad fehlt, 5 Zugriff verweigert, 8 zu wenig Speicher, 11 kein Programm). Unter `win32`/`win64` und `linux64`; unter `wasip1` Laufzeitfehler 1. Unter `linux64` zerlegt die Unit `CmdLine` nach den Regeln von Windows in Argumente (Leerzeichen trennen, `"` fasst zusammen, `\"` ist ein `"`), das Kind bekommt `Path` als `argv[0]`, die Umgebung und das Terminal im alten Zustand; `DosExitCode` ist der Exit-Code, nach einem Ende durch Strg+C (SIGINT) `$100` wie in TP, durch ein anderes Signal 128 + Signalnummer. |
| `DosExitCode: LongInt` | Exit-Code des letzten Programms aus `Exec`, 0 vor dem ersten Aufruf und nach einem Fehler. **Abweichung:** alle 32 Bit (TP: `Word` mit dem Grund des Endes im oberen Byte). |
| `SwapVectors` | Ohne Wirkung; in TP vor und nach `Exec` nötig, hier nur, damit solche Programme sich übersetzen lassen. |

```pascal
uses Dos;
begin
  SwapVectors;
  Exec(GetEnv('COMSPEC'), '/C dir *.pas');
  SwapVectors;
  if DosError <> 0 then
    WriteLn('Fehler ', DosError)
  else
    WriteLn('Exit-Code ', DosExitCode)
end.
```

- Wie in TP wird `Path` nicht über `PATH` gesucht und braucht die Endung
  (`.exe`); ein relativer Pfad gilt ab dem aktuellen Verzeichnis. Für
  Befehle der Shell startet man `GetEnv('COMSPEC')` mit `/C`.
- Das Programm bekommt die Kommandozeile `"Path" CmdLine` und erbt die
  Umgebung, das aktuelle Verzeichnis und die Standardkanäle: Es schreibt in
  dieselbe Konsole bzw. dieselbe Umleitung. Die Ausgabe des eigenen
  Programms ist vorher schon geschrieben (die Standardkanäle sind
  ungepuffert); eigene Textdateien sollte man vor `Exec` schließen.
- Unter `wasip1` gibt es keine Prozesse: `Exec` lässt sich übersetzen, damit
  derselbe Quelltext für alle Ziele baut, ein Aufruf endet aber mit
  Laufzeitfehler 1, wie `os/exec` in Go unter `wasip1`.

Alle anderen Routinen der Unit Dos (z. B. `Keep`, `SetDate`, `SetFAttr`,
`GetCBreak`, `SetVerify`) gibt es nicht.

## WinDos

`uses WinDos;` – das Gegenstück zur Unit [Dos](#dos) mit nullterminierten
Strings (`PChar`) statt `string`, wie in TP 7.0 und Turbo Pascal für
Windows (seit Etappe 58, auf allen Zielen), und die Unit für **lange
Pfade** (seit Etappe 59): Pfade bis 4095 Bytes, Namen bis 765 Bytes (UTF-8;
unter Linux höchstens 255 Bytes je Name, unter Windows 255 UTF-16-Zeichen).
Die Routinen verhalten sich wie die der Unit Dos: Attribute, Ortszeit,
Pfade, Suche, Umgebung und Laufwerke. Ergebnis-Puffer übergibt der
Aufrufer (`Dest`), meist als `array[0..fsPathName] of Char`; jede Routine
schreibt höchstens die jeweilige Länge und `#0`, passt ein Ergebnis nicht,
ist es leer und `DosError` 3. Fehler stehen in `WinDos.DosError`, einer
eigenen Variable neben `Dos.DosError`.

Nach `SetCurDir` in ein Verzeichnis mit langem Pfad gelten relative Namen in
`Assign`, `Reset`, `Rewrite`, `Erase`, `Rename`, `ChDir`, `MkDir`, `RmDir`
und den Routinen von Dos dort (siehe [Dateien](#dateien)):

```pascal
uses WinDos;
var F: Text;
begin
  SetCurDir('sehr/tiefes/verzeichnis/…');   { bis 4095 Bytes }
  Assign(F, 'notiz.txt');
  Rewrite(F);
  WriteLn(F, 'Hallo');
  Close(F)
end.
```

### Konstanten, Typen, Variablen

| Name | Bedeutung |
| --- | --- |
| `faReadOnly = $01`, `faHidden = $02`, `faSysFile = $04`, `faVolumeID = $08`, `faDirectory = $10`, `faArchive = $20`, `faAnyFile = $3F` | Dateiattribute wie `ReadOnly` … `AnyFile` in Dos (wirksam nur `faDirectory` und `faHidden`). |
| `fmClosed`, `fmInput`, `fmOutput`, `fmInOut` | Dateimodi wie in Dos. |
| `fsPathName`, `fsDirectory`, `fsFileName`, `fsExtension` | Längen der Puffer ohne `#0`. **Abweichung:** 4095, 4095, 765 und 765 Bytes (TP: 79, 67, 8, 4; bis Etappe 58 je 255). |
| `fcExtension = $0001`, `fcFileName = $0002`, `fcDirectory = $0004`, `fcWildcards = $0008` | Ergebnis von `FileSplit`. |
| `TDateTime = record Year, Month, Day, Hour, Min, Sec: Word end` | wie `DateTime`. |
| `TSearchRec = record Fill: array[1..21] of Byte; Attr: Byte; Time, Size: LongInt; Name: array[0..fsFileName] of Char end` | Ergebnis von `FindFirst`/`FindNext`; `Fill` ist intern. **Abweichung:** `Name` hat 766 Zeichen (TP: 13), 800 Byte insgesamt. |
| `TFileRec`, `TTextRec`, `TTextBuf`, `PTextBuf` | Laufzeit-Records wie `FileRec`, `TextRec` in Dos (`Name` ist ein `string`, keine Treiberzeiger). |
| `DosError: Integer` | Fehler der letzten Routine, Codes wie in Dos. |

### Routinen

| Signatur | Beschreibung |
| --- | --- |
| `GetDate`, `GetTime`, `PackTime`, `UnpackTime`, `GetFAttr`, `GetFTime`, `DosVersion` | wie in Dos (`PackTime`/`UnpackTime` mit `TDateTime`). |
| `DiskFree(Drive: Byte): Int64`, `DiskSize(Drive: Byte): Int64` | wie in Dos. **Abweichung:** `Int64` (TP: `LongInt`). |
| `FindFirst(Path: PChar; Attr: Word; var F: TSearchRec)`, `FindNext(var F: TSearchRec)` | wie in Dos; am Ende `DosError` 18, 3 bei fehlendem Pfad. Anders als Dos liefern sie auch Namen über 255 Bytes. |
| `FileSearch(Dest, Name, List: PChar): PChar` | sucht die Datei `Name` im aktuellen Verzeichnis, dann in den Verzeichnissen aus `List` (getrennt mit `;`); schreibt den gefundenen Pfad oder `''` nach `Dest`, liefert `Dest`. Über `fsPathName` Bytes: `''` und `DosError` 3. |
| `FileExpand(Dest, Name: PChar): PChar` | vollständiger Pfad wie `FExpand` nach `Dest`, liefert `Dest`. Über `fsPathName` Bytes: `''` und `DosError` 3. |
| `FileSplit(Path, Dir, Name, Ext: PChar): Word` | zerlegt `Path` wie `FSplit`; `Dir`, `Name`, `Ext` dürfen `nil` sein (der Teil wird dann nicht gespeichert). Ergebnis: `fcDirectory`, `fcFileName`, `fcExtension` für jeden nicht leeren Teil, dazu `fcWildcards`, wenn Name oder Endung `*` oder `?` enthalten. **Abweichung:** Die Endung beginnt wie bei `FSplit` am letzten Punkt im Namen (TP: am ersten, `a.b.c` ergibt dort `a` und `.b.c`); nichts wird gekürzt: Ist ein Teil länger als seine Konstante (`fsDirectory`, `fsFileName`, `fsExtension`), sind alle Teile leer, das Ergebnis 0 und `DosError` 3. |
| `GetCurDir(Dir: PChar; Drive: Byte): PChar` | aktuelles Verzeichnis wie `GetDir` nach `Dir` (bis 4095 Bytes), liefert `Dir`. Außer unter Windows gilt `Drive` nicht; ein fehlendes Laufwerk ist kein Fehler (TP: `DosError` 15). |
| `SetCurDir(Dir: PChar)`, `CreateDir(Dir: PChar)`, `RemoveDir(Dir: PChar)` | wie `ChDir`, `MkDir`, `RmDir` mit Pfaden bis 4095 Bytes, aber Fehler in `DosError` statt als Laufzeitfehler (3 fehlt oder zu lang, 5 gibt es schon bzw. nicht leer; ein fehlendes Verzeichnis bei `CreateDir`/`RemoveDir` unter `wasip1` und Linux 2, TP: 3); ein offener Fehler in `IOResult` hält sie nicht auf. |
| `GetArgCount: Integer` | wie `ParamCount`. |
| `GetArgStr(Dest: PChar; Index: Integer; MaxLen: Word): PChar` | Argument `Index` (0 = das Programm wie `ParamStr(0)`) mit höchstens `MaxLen` Bytes nach `Dest`; außerhalb von 0..`GetArgCount` ein leerer String. Liefert `Dest`. |
| `GetEnvVar(VarName: PChar): PChar` | Zeiger auf den Wert der Umgebungsvariable oder `nil`. Die Werte liegen in einer Kopie der Umgebung, die beim ersten Aufruf auf dem Heap entsteht und bis zum Programmende bleibt (in TP der Umgebungsblock); der Name wird wie bei `GetEnv` zuerst genau, dann ohne Rücksicht auf Groß-/Kleinschreibung gesucht. |

```pascal
uses WinDos;
var
  Pfad: array[0..fsPathName] of Char;
  Name: array[0..fsFileName] of Char;
  S: TSearchRec;
begin
  FindFirst('*.pas', faAnyFile, S);
  while DosError = 0 do
  begin
    FileSplit(S.Name, nil, Name, nil);
    WriteLn(Name, ': ', FileExpand(Pfad, S.Name));
    FindNext(S)
  end
end.
```

Mit `uses Dos, WinDos` verdeckt die zuletzt genannte Unit die gleichnamigen
Bezeichner der anderen (`FindFirst`, `GetDate`, `DosError` …); mit
`Dos.`/`WinDos.` davor erreicht man beide. Wie in Dos fehlen `SetDate`,
`SetTime`, `SetFAttr`, `SetFTime`, `GetCBreak`, `SetCBreak`, `GetVerify`,
`SetVerify`, `GetIntVec`, `SetIntVec`, der Typ `TRegisters` und die
Konstanten `fCarry` … `fOverflow` (Error 3); `Intr` und `MsDos` sind wie
überall Error 902.

## Strings

`uses Strings;` – Routinen für nullterminierte Strings wie in TP 7.
**Abweichung:** Längen und Größen sind `Cardinal` (plattformabhängig, vorzeichenlos) statt `Word`.
Alle Routinen arbeiten mit Bytes; sie kennen keine UTF-8-Zeichen.

| Signatur | Beschreibung |
| --- | --- |
| `StrLen(Str: PChar): Cardinal` | Anzahl Bytes bis `#0` |
| `StrEnd(Str: PChar): PChar` | Zeiger auf das abschließende `#0` |
| `StrMove(Dest, Source: PChar; Count: Cardinal): PChar` | `Count` Bytes kopieren, Überlappung erlaubt; liefert `Dest` |
| `StrCopy(Dest, Source: PChar): PChar` | kopieren samt `#0`; liefert `Dest` |
| `StrECopy(Dest, Source: PChar): PChar` | wie `StrCopy`, liefert das neue Ende von `Dest` |
| `StrLCopy(Dest, Source: PChar; MaxLen: Cardinal): PChar` | höchstens `MaxLen` Bytes, immer mit `#0` |
| `StrPCopy(Dest: PChar; Source: string): PChar` | `string` → `PChar` |
| `StrCat(Dest, Source: PChar): PChar` | `Source` an `Dest` anhängen |
| `StrLCat(Dest, Source: PChar; MaxLen: Cardinal): PChar` | anhängen, `Dest` danach höchstens `MaxLen` Bytes |
| `StrComp(Str1, Str2: PChar): Integer` | byteweiser Vergleich: < 0, 0, > 0 |
| `StrIComp(Str1, Str2: PChar): Integer` | ohne Groß-/Kleinschreibung (ASCII) |
| `StrLComp(Str1, Str2: PChar; MaxLen: Cardinal): Integer` | höchstens `MaxLen` Bytes |
| `StrLIComp(Str1, Str2: PChar; MaxLen: Cardinal): Integer` | beides |
| `StrScan(Str: PChar; Chr: Char): PChar` | erstes Vorkommen von `Chr` (auch `#0`) oder `nil` |
| `StrRScan(Str: PChar; Chr: Char): PChar` | letztes Vorkommen oder `nil` |
| `StrPos(Str1, Str2: PChar): PChar` | erstes Vorkommen von `Str2` oder `nil`; ein leeres `Str2` ergibt `nil` |
| `StrUpper(Str: PChar): PChar` | an Ort und Stelle groß (ASCII) |
| `StrLower(Str: PChar): PChar` | an Ort und Stelle klein (ASCII) |
| `StrPas(Str: PChar): string` | `PChar` → `string`, nach 255 Bytes abgeschnitten |
| `StrNew(Str: PChar): PChar` | Kopie auf dem Heap; `nil` und `''` ergeben `nil` |
| `StrDispose(Str: PChar)` | gibt eine Kopie aus `StrNew` frei; `nil` geht, alles außerhalb des Heaps ergibt Laufzeitfehler 204 |

## WideStrUtils

`uses WideStrUtils;` – die Routinen der Unit [Strings](#strings) für
`PWideChar`, mit `W` vor dem Namen wie in Delphis
`WideStrUtils`. Längen, Größen und Positionen zählen **Elemente** zu 2 Byte
(ein Zeichen ab U+10000 belegt zwei), als `Cardinal`. Groß-/Kleinschreibung
nur für ASCII.

| Signatur | Beschreibung |
| --- | --- |
| `WStrLen(Str: PWideChar): Cardinal` | Anzahl Elemente bis `#0` |
| `WStrEnd(Str: PWideChar): PWideChar` | Zeiger auf das abschließende `#0` |
| `WStrMove(Dest, Source: PWideChar; Count: Cardinal): PWideChar` | `Count` Elemente kopieren, Überlappung erlaubt; liefert `Dest` |
| `WStrCopy(Dest, Source: PWideChar): PWideChar` | kopieren samt `#0`; liefert `Dest` |
| `WStrECopy(Dest, Source: PWideChar): PWideChar` | wie `WStrCopy`, liefert das neue Ende von `Dest` |
| `WStrLCopy(Dest, Source: PWideChar; MaxLen: Cardinal): PWideChar` | höchstens `MaxLen` Elemente, immer mit `#0` |
| `WStrPCopy(Dest: PWideChar; Source: string): PWideChar` | `string` (UTF-8) → UTF-16 wie `StringToWideChar` |
| `WStrCat(Dest, Source: PWideChar): PWideChar` | `Source` an `Dest` anhängen |
| `WStrLCat(Dest, Source: PWideChar; MaxLen: Cardinal): PWideChar` | anhängen, `Dest` danach höchstens `MaxLen` Elemente |
| `WStrComp(Str1, Str2: PWideChar): Integer` | vergleichen nach Elementwert: < 0, 0, > 0 |
| `WStrIComp(Str1, Str2: PWideChar): Integer` | wie `WStrComp`, ohne Rücksicht auf ASCII-Groß-/Kleinschreibung |
| `WStrLComp(Str1, Str2: PWideChar; MaxLen: Cardinal): Integer` | höchstens `MaxLen` Elemente vergleichen |
| `WStrLIComp(Str1, Str2: PWideChar; MaxLen: Cardinal): Integer` | dasselbe ohne Groß-/Kleinschreibung |
| `WStrScan(Str: PWideChar; Chr: WideChar): PWideChar` | erstes Vorkommen von `Chr` (auch `#0`) oder `nil` |
| `WStrRScan(Str: PWideChar; Chr: WideChar): PWideChar` | letztes Vorkommen oder `nil` |
| `WStrPos(Str1, Str2: PWideChar): PWideChar` | erstes Vorkommen von `Str2` in `Str1` oder `nil` (auch bei leerem `Str2`) |
| `WStrUpper(Str: PWideChar): PWideChar` | in Großbuchstaben (ASCII), liefert `Str` |
| `WStrLower(Str: PWideChar): PWideChar` | in Kleinbuchstaben (ASCII), liefert `Str` |
| `WStrPas(Str: PWideChar): string` | UTF-16 → `string` (UTF-8) wie `WideCharToString`, nach 255 Bytes an einer Zeichengrenze abgeschnitten |
| `WStrNew(Str: PWideChar): PWideChar` | Kopie auf dem Heap (`(WStrLen + 1) * 2` Byte); `nil` und `''` ergeben `nil` |
| `WStrDispose(Str: PWideChar)` | gibt eine Kopie aus `WStrNew` frei; `nil` geht, alles außerhalb des Heaps ergibt Laufzeitfehler 204 |

## Windows

`uses Windows;` – nur bei den Zielen `win32` und `win64`; unter `wasip1` gibt es
die Unit nicht (`Error 15: File not found (Windows.pas)`). Eine eigene
`windows.pas` im Programmverzeichnis oder in einem `-I`-Pfad verdeckt sie.
Die Unit deklariert die wichtigsten Teile der Windows-API mit `stdcall`;
Feldnamen wie in Delphi, Strings über `PWideChar` (Literale gehen direkt).
**Abweichungen von Delphis `Windows`:** nur die `…W`-Funktionen (keine
Namen ohne Suffix, keine `…A`), `BOOL = LongBool` (also
`if not ShowWindow(…) then`, `InvalidateRect(W, nil, True)`), aber
`GetMessageW` liefert `LongInt` (−1 = Fehler), deutlich kleinerer Umfang, und
`LoadCursorW`/`LoadIconW` brauchen `MakeIntResourceW(IDC_ARROW)`, weil
`IDC_*`/`IDI_*` hier Zahlen sind (ebenso `RT_*` bei `FindResourceW`).

| Bereich | Inhalt |
| --- | --- |
| Typen | `DWORD`, `UINT` = `LongWord`; zeigergroß (Namen des Windows-SDK): `UINT_PTR`, `ULONG_PTR`, `SIZE_T` = `Cardinal`, `INT_PTR`, `LONG_PTR` = `Integer`; `WPARAM`, `THandle`, `HWND`, `HINST`, `HMODULE`, `HICON`, `HCURSOR`, `HBRUSH`, `HMENU`, `HDC`, `HFONT`, `HGDIOBJ`, `HRSRC`, `HGLOBAL` = `UINT_PTR`; `LPARAM`, `LRESULT` = `LONG_PTR`; `BOOL` = `LongBool`; `ATOM` = `Word`; `COLORREF` = `DWORD`; `TPoint`, `TRect`, `TMsg`, `TWndClassW`, `TWndClassExW`, `TCreateStructW`, `TPaintStruct`, `TLogFontW` (mit `P…`-Zeigertypen; Größen und Ausrichtung wie im SDK, unter `win64` z. B. `TMsg` 48 und `TWndClassExW` 80 Byte); `TWndProc`, `TTimerProc` (`stdcall`) |
| Fenster | `RegisterClassW`, `RegisterClassExW`, `UnregisterClassW`, `CreateWindowExW`, `DestroyWindow`, `IsWindow`, `IsWindowVisible`, `EnumWindows` (Rückruf `TEnumWindowsProc`), `ShowWindow`, `UpdateWindow`, `MoveWindow`, `SetWindowPos`, `GetClientRect`, `GetWindowRect`, `InvalidateRect`, `SetWindowTextW`, `GetWindowTextW`, `GetWindowTextLengthW`, `EnableWindow`, `SetFocus`, `GetParent`, `GetDlgItem`, `GetWindowLongW`, `SetWindowLongW`, `GetWindowLongPtrW`, `SetWindowLongPtrW` (zeigergroß; unter `win32` dieselben Einsprungpunkte wie ohne `Ptr`) |
| Nachrichten | `GetMessageW`, `PeekMessageW`, `TranslateMessage`, `DispatchMessageW`, `IsDialogMessageW` (Tastatur für nicht-modale Dialoge), `RegisterWindowMessageW`, `PostMessageW`, `SendMessageW`, `PostQuitMessage`, `DefWindowProcW`, `SetTimer`, `KillTimer` |
| Zeichnen bei `WM_PAINT` | `BeginPaint`, `EndPaint`, `DrawTextW`, `FillRect`, `GetSysColorBrush`; Gerätekontext `GetDC`, `ReleaseDC` |
| Ressourcen | `LoadIconW`, `LoadImageW` (`IMAGE_*`, `LR_*`), `DestroyIcon`, `LoadStringW`, `FindResourceW`, `LoadResource`, `LockResource`, `SizeofResource`, `RT_*` (siehe [Ressourcen](#ressourcen)) |
| Sonstiges | `MessageBoxW`, `MessageBeep`, `LoadCursorW`, `GetSystemMetrics`, `GetKeyState`, Menüs (`CreateMenu`, `CreatePopupMenu`, `AppendMenuW`, `SetMenu`, `DrawMenuBar`, `EnableMenuItem`, `CheckMenuItem`), `IsClipboardFormatAvailable` |
| Schriften (`gdi32`) | `CreateFontW`, `CreateFontIndirectW`, `DeleteObject`, `GetObjectW`, `GetDeviceCaps` (z. B. `LOGPIXELSY` für die DPI) |
| `kernel32` | `GetModuleHandleW`, `GetVersion`, `LoadLibraryW`, `FreeLibrary`, `GetProcAddress` (Funktionen dynamisch laden, die es nicht in jeder Windows-Version gibt), `MulDiv`, `CreateFileW`, `ReadFile`, `WriteFile`, `GetFileSize`, `CloseHandle`, `MultiByteToWideChar`, `WideCharToMultiByte` |
| Hilfsroutinen | `LoWord`, `HiWord`, `MakeLong`, `MakeIntResourceW` |
| Konstanten | `WM_*`, `WS_*`, `WS_EX_*`, `CS_*`, `CW_USEDEFAULT`, `SW_*`, `SWP_*`, `MB_*`, `ID*`, `IDC_*`, `IDI_*`, `COLOR_*`, `DT_*`, `PM_*`, `GWL_*`, `SM_*`, `VK_*`, `ES_*`, `EM_*`, `EN_*`, `MF_*`, `CF_TEXT`, `CF_UNICODETEXT`, `FW_*`, Zeichensätze und Schriftqualität, `GENERIC_*`, `FILE_SHARE_*`, `CREATE_*`, `OPEN_*`, `FILE_ATTRIBUTE_NORMAL`, `INVALID_HANDLE_VALUE` (= `THandle(-1)`), `CP_ACP`, `CP_UTF8`, `HORZRES`, `VERTRES`, `LOGPIXELSX`, `LOGPIXELSY` |

Beispiele: [demos/fenster.pas](../demos/fenster.pas) (Fenster mit
Fensterprozedur) und [demos/notepad.pas](../demos/notepad.pas) (Editor mit
den Standarddialogen aus [CommDlg](#commdlg), ohne eigene `external`); beide mit
Symbol und Manifest aus `demos/tpwa.ico` und `demos/tpwa.manifest`.

## CommDlg

`uses Windows, CommDlg;` – die Standarddialoge aus `comdlg32.dll` wie in TPW
und Delphi, nur bei den Zielen `win32` und `win64` (sonst
`Error 15: File not found (CommDlg.pas)`). Wie die Unit Windows nur die
`…W`-Varianten mit `PWideChar` und nur die klassische Win32-API: Es fehlt
`PrintDlgExW`, das COM-Schnittstellen braucht. Records und Feldnamen wie im
Windows-SDK; unter `win32` sind sie wie in `commdlg.h` auf 1 Byte gepackt
(`{$A1}`, [Ausrichtung](#ausrichtung-von-records-packed-und-a-n)), unter
`win64` natürlich ausgerichtet. Die Größen gehören vor dem Aufruf nach
`lStructSize` (`SizeOf(…)`), sonst meldet `CommDlgExtendedError`
`CDERR_STRUCTSIZE`.

| Dialog | Routine | Record (Größe `win32`/`win64`) | Hook-Typ |
| --- | --- | --- | --- |
| Datei öffnen, speichern | `GetOpenFileNameW`, `GetSaveFileNameW` | `TOpenFileNameW` (88/152, Fassung ab Windows 2000 mit `FlagsEx`) | `TOFNHookProc` |
| Farbe | `ChooseColorW` | `TChooseColorW` (36/72; `lpCustColors` zeigt auf 16 `COLORREF`) | `TCCHookProc` |
| Schrift | `ChooseFontW` | `TChooseFontW` (60/104; `lpLogFont` auf ein `TLogFontW`) | `TCFHookProc` |
| Drucken | `PrintDlgW` | `TPrintDlgW` (66/120) | `TPrintHookProc`, `TSetupHookProc` |
| Seite einrichten | `PageSetupDlgW` | `TPageSetupDlgW` (84/128) | `TPageSetupHook`, `TPagePaintHook` |
| Suchen, Ersetzen | `FindTextW`, `ReplaceTextW` (liefern das Fenster des Dialogs) | `TFindReplaceW` (40/80) | `TFRHookProc` |

Dazu `GetFileTitleW` (Name ohne Ordner; ob mit Endung, bestimmt die
Einstellung des Explorers), `CommDlgExtendedError`, `TDevNames` (Block hinter
`hDevNames`) und `P…`-Zeiger auf alle Records. Hook-Prozeduren sind
`function(Wnd: HWND; Msg: UINT; wParam: WPARAM; lParam: LPARAM): UINT_PTR;
stdcall` auf oberster Ebene und gelten mit dem Flag `…_ENABLEHOOK`.

**Konstanten:** `OFN_*` (auch `OFN_EX_NOPLACESBAR`), `CC_*`, `CF_*` der
Schriftdialoge (die Formate der Zwischenablage `CF_TEXT`, `CF_UNICODETEXT`
bleiben in Windows), Schriftarten `…_FONTTYPE`, `WM_CHOOSEFONT_*`, `PD_*`,
`DN_DEFAULTPRN`, `PSD_*`, `FR_*`, die Fehler `CDERR_*`, `PDERR_*`, `CFERR_*`,
`FNERR_*`, `FRERR_*`, `CCERR_CHOOSECOLORCODES` und die Namen der
Nachrichten `FINDMSGSTRINGW`, `HELPMSGSTRINGW`, `FILEOKSTRINGW`,
`COLOROKSTRINGW`, `SETRGBSTRINGW`, `SHAREVISTRINGW`, `LBSELCHSTRINGW` für
`RegisterWindowMessageW`.

**Suchen und Ersetzen** sind nicht-modal: `FindTextW` kehrt sofort zurück,
das `TFindReplaceW` muss leben, solange der Dialog offen ist (global), die
Meldeschleife reicht Nachrichten mit `IsDialogMessageW` an ihn weiter, und
jeder Knopf schickt dem Besitzer `hwndOwner` die Nachricht
`RegisterWindowMessageW(FINDMSGSTRINGW)`; beim Schließen ist
`FR_DIALOGTERM` gesetzt.

```pascal
uses Windows, CommDlg;
var
  O: TOpenFileNameW;
  Name: array[0..259] of WideChar;
begin
  FillChar(O, SizeOf(O), 0);
  Name[0] := WideChar(0);
  O.lStructSize := SizeOf(O);
  O.lpstrFilter := 'Textdateien'#0'*.txt'#0'Alle Dateien'#0'*.*'#0;
  O.lpstrFile := Name;
  O.nMaxFile := 260;
  O.Flags := OFN_FILEMUSTEXIST or OFN_HIDEREADONLY;
  if GetOpenFileNameW(O) then
    WriteLn(WideCharToString(Name))
  else if CommDlgExtendedError <> 0 then
    WriteLn('Fehler ', CommDlgExtendedError)
end.
```

## Fehlermeldungen

### Compilerfehler

Der Compiler bricht wie Turbo Pascal beim ersten Fehler ab und meldet ihn als
`datei.pas(zeile,spalte): Error NN: Text`, oft mit einer Angabe in Klammern:
`zahlen.pas(12,5): Error 3: Unknown identifier (Summe)`. Die Spalte zählt
Zeichen, nicht Bytes. Nummern und Texte sind die von Turbo Pascal 7.0, am
Original gemessen (Ausnahmen in [abweichungen.md](abweichungen.md)); Nummern
ab 900 gibt es nur in TPWA. In Go kommt der Fehler als `*compiler.Diagnostic`
mit `File`, `Line`, `Col`, `Code` und `Msg`.

| Nummer | Text | Hinweise |
| --- | --- | --- |
| 2 | Identifier expected | auch `{$IFDEF}` ohne Symbol |
| 3 | Unknown identifier | auch nicht vorhandene Routinen wie `WhereX` oder `USize` |
| 4 | Duplicate identifier | auch ein Feld, das ein Vorfahr schon hat, oder ein Parameter mit dem Namen eines Felds |
| 5 | Syntax error | auch ungültige ASCII-Zeichen |
| 6 | Error in real constant | |
| 7 | Error in integer constant | auch Ganzzahlen über `High(QWord)` |
| 8 | String constant exceeds line | |
| 9 | Too many nested files | `{$I}` tiefer als 16 Ebenen oder eine Datei, die sich selbst einbindet |
| 10 | Unexpected end of file | |
| 12 | Type identifier expected | auch `OpenString` als Funktionsergebnis, `New(P)` mit einer Variable im Ausdruck |
| 14 | Invalid file name | in `{$I}`, `{$R}`, `{$ICON}`, `{$MANIFEST}` |
| 15 | File not found | Programm, Unit, `{$I}`-Datei oder Ressource; die Units `Windows` und `CommDlg` ohne Windows-Ziel |
| 17 | Invalid compiler directive | fehlerhafte Direktive, unbekannter Schalter in `{$IFOPT}`, ungültige Werte in `{$M}`, `{$A n}` oder `{$APPTYPE}`, Wechsel von `{$T}` im oder nach dem Deklarationsteil |
| 19 | Undefined type in pointer definition | |
| 20 | Variable identifier expected | Konstante oder Standardroutine, wo eine Variable stehen muss, auch `@5` und `@WriteLn` |
| 21 | Error in type | auch `OpenString` außerhalb einer Parameterliste, anonymer Objekttyp |
| 22 | Structure too large | eine Struktur über 2 GB |
| 23 | Set base type out of range | |
| 24 | File components may not be files or objects | |
| 25 | Invalid string length | |
| 26 | Type mismatch | auch Operanden unverträglicher Typen (`I + B`), `var`-Argumente, deren Typ nicht genau passt, und prozedurale Werte anderer Aufrufkonvention |
| 27 | Invalid subrange base type | |
| 28 | Lower bound greater than upper bound | |
| 29 | Ordinal type expected | auch `Int64` und `QWord` als Index- oder Mengenbasistyp und Teilbereichsgrenzen, die nicht in 32 Bit passen |
| 30 | Integer constant expected | |
| 33 | Pointer type identifier expected | |
| 34 | Invalid function result type | Dateien als Ergebnis |
| 35 | Label identifier expected | |
| 36 | BEGIN expected | |
| 37 | END expected | auch ein Feld nach einer Methode desselben Abschnitts |
| 38 | Integer expression expected | |
| 39 | Ordinal expression expected | |
| 40 | Boolean expression expected | |
| 41 | Operand types do not match operator | den Operator gibt es für den Typ nicht: `B + B` mit `Boolean`, Arithmetik mit `WideChar` |
| 42 | Error in expression | auch leere Klammern, wo ein Argument fehlt |
| 43 | Illegal assignment | an eine typisierte Konstante (immer schreibgeschützt), eine Dateivariable, einen untypisierten Parameter oder `P^` mit `P: Pointer` |
| 44 | Field identifier expected | unbekanntes Feld oder unbekannte Methode hinter `.`, auch private außerhalb ihrer Unit |
| 49 | Data segment too large | statische Daten über `Limits.MaxStaticData` (Vorgabe 256 MB) |
| 50 | DO expected | |
| 54 | OF expected | |
| 55 | INTERFACE expected | |
| 57 | THEN expected | |
| 58 | TO or DOWNTO expected | |
| 59 | Undefined forward | auch eine Methode ohne Implementierung |
| 61 | Invalid type cast | unpassende Größe oder Art; Konstanten in andere als Ordinal- und Zeigertypen (`Real(5)`) sind Error 20, Funktionsergebnisse 122 |
| 62 | Division by zero | in einem Konstantenausdruck |
| 63 | Invalid file type | |
| 64 | Cannot Read or Write variables of this type | |
| 65 | Pointer variable expected | |
| 66 | String variable expected | |
| 67 | String expression expected | |
| 68 | Circular unit reference | Zyklus über die Interfaces |
| 69 | Unit name mismatch | Name der Unit passt nicht zum Dateinamen |
| 73 | IMPLEMENTATION expected | |
| 74 | Constant and CASE types do not match | |
| 75 | Record or object variable expected | `with` |
| 76 | Constant out of range | auch `#n` über 65535, Zeichen ab U+10000 als `WideChar`, zu große Real-Konstanten, Überlauf beim Falten von Konstanten |
| 77 | File variable expected | |
| 78 | Pointer expression expected | |
| 79 | Integer or real expression expected | |
| 80 | Label not within current block | |
| 81 | Label already defined | |
| 82 | Undefined label in preceding statement part | |
| 83 | Invalid @ argument | |
| 84 | UNIT expected | `uses` nennt eine Datei, die keine Unit ist |
| 85 | ";" expected | |
| 86 | ":" expected | |
| 87 | "," expected | auch zu wenige Argumente oder zu wenige Werte einer Array-Konstante |
| 88 | "(" expected | auch eine Prozedurvariable mit Parametern ohne Argumente, ein Typname als Anweisung |
| 89 | ")" expected | auch zu viele Argumente oder Werte, `P(I + 1)` an einen `var`-Parameter, `Exit(Wert)` außerhalb einer Funktion |
| 90 | "=" expected | |
| 91 | ":=" expected | auch `I = 1`, `I(1)` oder `(I)` als Anweisung |
| 92 | "[" or "(." expected | |
| 93 | "]" or ".)" expected | |
| 94 | "." expected | |
| 95 | ".." expected | |
| 97 | Invalid FOR control variable | keine Variable des aktuellen Blocks oder kein Ordinaltyp |
| 98 | Integer variable expected | |
| 99 | File types are not allowed here | typisierte Konstante vom Dateityp |
| 100 | String length mismatch | Literal passt nicht genau in `array[1..n] of Char` |
| 101 | Invalid ordering of fields | Felder einer Record-Konstante in falscher Reihenfolge |
| 102 | String constant expected | |
| 103 | Integer or real variable expected | `Val` |
| 104 | Ordinal variable expected | |
| 106 | Character expression expected | |
| 109 | No enclosing FOR, WHILE, or REPEAT statement | `Break` oder `Continue` außerhalb einer Schleife |
| 113 | Error in statement | Anweisung beginnt mit einer Konstante |
| 119 | No inherited methods are accessible here | `inherited` ohne Vorfahren |
| 121 | Invalid qualifier | `I^`, `I[1]` oder `I.X` mit einem Typ, der das nicht hat; ein Selektor hinter einer Konstante (`'abc'[1]`) |
| 122 | Invalid variable reference | Funktionsergebnis oder Umwandlung, wo eine Variable stehen muss; Schreiben in einen `const`-Parameter; Standardfunktion als Anweisung; `@@Routine` |
| 126 | Files must be var parameters | |
| 128 | Misplaced conditional directive | `{$ELSE}`/`{$ENDIF}` ohne `{$IFDEF}` |
| 129 | ENDIF directive missing | |
| 131 | Header does not match previous definition | |
| 133 | Cannot evaluate this expression | Variable oder typisierte Konstante in einem Konstantenausdruck, als `case`-Marke; `High` und `SizeOf` offener Parameter |
| 135 | Invalid format specifier | |
| 142 | Pointer or procedural variable expected | `Assigned` |
| 143 | Invalid procedure or function reference | verschachtelte Routine als prozeduraler Wert, `P = Q` und `P = nil` mit Prozedurvariablen, eine Prozedurvariable als Wert (`I := P`), `@Obj.Methode` |
| 147 | Object type expected | |
| 148 | Local object types are not allowed | |
| 149 | VIRTUAL expected | |
| 150 | Method identifier expected | auch `@Typ.Unbekannt` |
| 151 | Virtual constructors are not allowed | |
| 152 | Constructor identifier expected | |
| 153 | Destructor identifier expected | |
| 154 | Fail only allowed within constructors | |
| 900 | Source file is not valid UTF-8 | mit dem Hinweis auf `iconv -f CP437 -t UTF-8` |
| 901 | Invalid character; identifiers and symbols must be ASCII | |
| 902 | Not supported by TPWA | `asm`, `absolute` mit fester Adresse, `interrupt`, `inline`, `far`, `near`, `assembler`, `external` ohne Modulname oder unter `linux64`/`linux32`, Bezeichner des DOS-Speichermodells |
| 904 | Nesting too deep | `Limits.MaxDepth` (Vorgabe 500) |
| 905 | Source too large | `Limits.MaxSourceBytes` (16 MB), `MaxIncludes` (1000) oder `MaxResourceBytes` (16 MB) |
| 906 | Program too large | `Limits.MaxTokens` (2 000 000) |
| 907 | Invalid character in string literal | Steuerzeichen außer Tabulator und Noncharacters roh im Literal (dafür `#n`) |
| 908 | Bidirectional control character | überall im Quelltext („Trojan Source“) |
| 909 | Type not allowed in external or exported routine | |
| 910 | Conflicting external declaration | derselbe Import mit zwei Signaturen |
| 911 | Only one variable can be initialized | |
| 912 | Cannot reduce visibility of virtual method | |
| 914 | Invalid resource file | etwa eine 16-Bit-`.res` aus Windows 3.x |
| 915 | Duplicate resource | |
| 917 | Switch conflict | ein Schalter widerspricht einer Option, oder `O`, `D`, `R` ändern sich nach dem Programmkopf |

### Laufzeitfehler

Ein Laufzeitfehler beendet das Programm mit einer Meldung wie
`Runtime error 002 at daten.pas(7) in Lade` (Nummer wie in TP dreistellig) oder
`Runtime error 200 at zahlen.pas(42) in Auswerten` (ohne Zeilennummern, mit
`{$D-}` oder `-nolines`, nur `Runtime error 200`); der Exit-Code ist die
Fehlernummer. Unter Windows und `linux64` meldet das Programm auch Fehler
der Hardware selbst (Division durch 0: 200, Zugriffsverletzung: 216,
Stapelüberlauf: 202); unter `linux64` über Signal-Handler auf einem eigenen
Stapel (seit Etappe 56). Vorher laufen die Exit-Prozeduren (siehe
[Programmablauf](#programmablauf)); sie können die Meldung unterdrücken und
den Exit-Code ändern. In Go kommt der Fehler als `*runner.RuntimeError`.
Unter `{$I-}` beenden die E/A-Fehler (2 bis 106) das Programm nicht, sondern
stehen in `IOResult`.

| Nummer | Bedeutung |
| --- | --- |
| 0 | `RunError` ohne Nummer |
| 1 | Funktion nicht vorhanden: `Exec` unter `wasip1`, `ReadKey`/`KeyPressed` unter `wasip1` ohne `KEYBOARD_IN` (unter `linux64` ohne `KEYBOARD_IN` und ohne Terminal) |
| 2 | Datei nicht gefunden, auch `Erase` und `Rename` ohne `Assign` |
| 3 | Pfad nicht gefunden |
| 4 | Zu viele offene Dateien |
| 5 | Zugriff verweigert (schreibgeschützt, gegen `FileMode`, Pfad außerhalb der Wurzel, Verzeichnis nicht leer oder schon vorhanden) |
| 100 | Lesefehler (z. B. Lesen hinter dem Dateiende) |
| 101 | Schreibfehler |
| 102 | `Reset`, `Rewrite` oder `Append` ohne `Assign` |
| 103 | Datei nicht geöffnet (bei Textdateien nur `Close` und `Flush`) |
| 104 | Textdatei nicht zum Lesen geöffnet, auch geschlossen (auch `Read` in GUI-Programmen) |
| 105 | Textdatei nicht zum Schreiben geöffnet, auch geschlossen (auch `Write` in GUI-Programmen) |
| 106 | Ungültiges Zahlenformat beim Lesen |
| 200 | Division durch 0 (auch bei Gleitkomma) |
| 201 | Bereichsfehler, nur mit `{$R+}` |
| 202 | Stapelüberlauf (zu tiefe Rekursion, zu große Kopie eines offenen Array-Wertparameters) |
| 203 | Heap erschöpft (siehe [`HeapError`](#heap-erschöpft-heaperror)), auch `heapmin` aus `{$M}` nicht zu bekommen |
| 204 | `Dispose(nil)`, `FreeMem(nil, N)` mit `N > 0`; `Dispose`, `FreeMem`, `StrDispose` oder `WStrDispose` mit einer Adresse außerhalb des Heaps |
| 207 | Ungültige Gleitkommaoperation (`Sqrt` negativ, `Ln` ≤ 0, Überlauf bei `Trunc`/`Round`), auch `Low(LongInt) div -1` und `Low(Int64) div -1` |
| 210 | Virtueller Methodenaufruf auf einem Objekt, dessen Konstruktor nie lief (immer geprüft) |
| 216 | Zugriff über `nil` oder außerhalb des Speichers, Schreiben in ein `PChar`-Literal, Aufruf über eine ungültige Prozedurvariable; unter Windows auch Zugriffsverletzungen, unter `linux64` die Signale SIGSEGV, SIGBUS und SIGILL |

`RunError(N)` beendet das Programm mit jeder anderen Nummer von 0 bis 255.
