# Units von TPWA

Diese Referenz listet alles, was ein Programm aus den mitgelieferten Units
benutzen kann: Typen, Konstanten, Variablen, Prozeduren und Funktionen. Es
gibt sechs Units, davon eine nur bei den Windows-Zielen `win32` und `win64`.
Was hier „unter `win32`“ steht, gilt seit Etappe 38 ebenso für `win64`,
wenn nicht ausdrücklich anders vermerkt:

| Unit | Einbinden | Inhalt |
| --- | --- | --- |
| [System](#system) | immer da, ohne `uses` | Standardtypen, Ein- und Ausgabe, Dateien, Strings, Mathematik, Speicher, Programmablauf |
| [Crt](#crt) | `uses Crt;` | Farben, Bildschirm löschen, `Delay`, `ReadKey` |
| [Dos](#dos) | `uses Dos;` | Datum und Uhrzeit, Dateiattribute, Suche, Pfade, Umgebung |
| [Strings](#strings) | `uses Strings;` | Routinen für nullterminierte Strings (`PChar`) wie in TP 7 |
| [WideStrUtils](#widestrutils) | `uses WideStrUtils;` | dasselbe für `PWideChar` (UTF-16), Namen mit `W` wie in Delphi |
| [Windows](#windows) | `uses Windows;` (nur `win32`/`win64`) | Windows-API für Fenster und Nachrichten, Menüs, Schriften, Dateien |

Eigene Units sucht der Compiler im Verzeichnis des Programms und in den
`-I`-Pfaden; eine eigene `crt.pas` dort verdeckt die eingebaute Unit.
Bezeichner, die mit `_` beginnen, gehören zur Laufzeit und sind nicht für
Programme gedacht.

Objekttypen (`object`, Methoden, `virtual`, `inherited`) beschreibt
[objekte.md](objekte.md).

Zum Lesen der Signaturen: `var` heißt, dass eine Variable übergeben werden
muss; Teile in `[ ]` sind optional. Abweichungen von Turbo Pascal 6.0 sind
mit **Abweichung** markiert und in [abweichungen.md](abweichungen.md)
begründet.

## System

### Typen

| Typ | Wertebereich | Größe |
| --- | --- | --- |
| `Boolean` | `False`, `True` | 1 Byte |
| `LongBool` | `False`, `True`; jeder Wert ungleich 0 ist `True` (aus Delphi, für `BOOL` der Windows-API, siehe unten) | 4 Byte |
| `Char` | ein Byte, `#0`..`#255` | 1 Byte |
| `WideChar` | ein Unicode-Zeichen, `#0`..`#$FFFF` (siehe unten; aus Delphi) | 2 Byte |
| `ShortInt` | −128..127 | 1 Byte |
| `Byte` | 0..255 | 1 Byte |
| `SmallInt` | −32768..32767 (aus Delphi) | 2 Byte |
| `LongInt` | −2147483648..2147483647 | 4 Byte |
| `Integer` | plattformabhängig: auf 32-Bit-Zielen derselbe Typ wie `LongInt` (wie Delphi, **Abweichung:** TP: `Integer` 16 Bit), unter `win64` derselbe wie `Int64` (Delphi: immer 32 Bit) | 4 Byte (`SizeOf(Pointer)`) |
| `Int64` | −9223372036854775808..9223372036854775807 (aus Delphi 4) | 8 Byte |
| `Word` | 0..65535 | 2 Byte |
| `LongWord` | 0..4294967295 (aus Delphi, siehe unten) | 4 Byte |
| `Cardinal` | plattformabhängig: auf 32-Bit-Zielen derselbe Typ wie `LongWord`, unter `win64` derselbe wie `QWord`; Typ von `SizeOf`, `Ofs`, `MemAvail` und Größen | 4 Byte (`SizeOf(Pointer)`) |
| `QWord` | 0..18446744073709551615 (aus Free Pascal, siehe unten) | 8 Byte |
| `Real`, `Double`, `Extended` | Gleitkomma doppelter Genauigkeit (**Abweichung:** alle gleich) | 8 Byte |
| `Comp` | Real-Typ, gespeichert als 64-Bit-Ganzzahl wie in TP (siehe unten) | 8 Byte |
| `Single` | Gleitkomma einfacher Genauigkeit | 4 Byte |
| `Pointer` | untypisierter Zeiger, `nil` | 4 Byte |
| `PChar` | `^Char`: nullterminierter String wie in TP 7 (siehe unten) | 4 Byte |
| `PWideChar` | `^WideChar`: nullterminierter UTF-16-String wie in Delphi, für die Windows-API (siehe unten) | 4 Byte |
| `Text` | Textdatei (Aufbau: `TextRec` in der Unit Dos) | 536 Byte |

Dazu die Typkonstruktoren der Sprache: `string` und `string[n]` (immer
256 Byte, höchstens 255 Bytes Text), `array`, `record`, `set of`, `file`,
`file of T`, `^T`, Aufzählungen, Teilbereiche und prozedurale Typen
(`procedure(…)`, `function(…): T`, 4 Byte; siehe unten). Aufzählungen und
Teilbereiche belegen wie in TP 1, 2 oder 4 Byte, je nach Wertebereich.

**Aufzählungen mit festen Werten** (Delphi 6, Etappe 29):
`type TFarbe = (Rot = 1, Gruen, Blau = 4, Weiss = 7);` – ohne Angabe gilt
Vorgänger + 1 (`Gruen` = 2), der erste Name ohne Angabe ist 0. Werte dürfen
negativ sein, sich wiederholen oder einen früheren Namen nennen
(`(X = 5, Y = X)`). `Low`/`High` sind der kleinste und größte Wert, auch
Werte dazwischen ohne Namen gehören zum Typ (`TFarbe(3)`); `Succ`/`Pred`,
`Inc`/`Dec` und `for` laufen über alle Ordinalwerte. Größe nach dem
Wertebereich, Mengen nur, wenn er in 0..255 liegt.

**`LongBool`** (Etappe 29) ist ein Wahrheitswert mit 4 Byte wie `BOOL` der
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

**`QWord`** (Etappe 35) rechnet ohne Vorzeichen in 64 Bit (Überlauf modulo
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
  Arrays, Basis von Mengen und in Teilbereichen nicht (wie `Int64`).
  `Write`, `Read`, `Str` und `Val` arbeiten ohne Vorzeichen (`Val` meldet
  negative Werte als Fehler).
- An der Grenze zu `external`-Routinen wie `Int64`.

**`Integer` und `Cardinal`** (Etappe 35) sind je nach Ziel zweite Namen:
auf `wasip1` und `win32` für `LongInt` und `LongWord`, unter `win64` für
`Int64` und `QWord`. Meldungen nennen den festen Typ (`LongInt`). Wo die
Breite fest sein muss (Dateiformate, typisierte Dateien, Strukturen des
Betriebssystems), `LongInt`/`LongWord` nehmen. Bei `external`-Routinen
entspricht C-`int` `LongInt`, `unsigned`/`DWORD` `LongWord`,
`INT_PTR`/`SSIZE_T` `Integer` und `UINT_PTR`/`SIZE_T` `Cardinal`; ein als
`Integer` deklariertes Ergebnis einer C-Funktion mit `int` ist unter
`win64` falsch. `Length`, `Pos`, `IOResult`, `ParamCount`, `Random(n)`,
`Trunc`, `Round` und `P - Q` liefern `Integer`, `SizeOf`, `Ofs`,
`MemAvail` und `MaxAvail` `Cardinal`. `MaxInt` ist `High(Integer)`.
`$FFFFFFFF` ist neben `Cardinal` 4294967295, sonst −1.

**`Int64`** rechnet in 64 Bit, sobald ein Operand `Int64` ist; sonst
bleibt es bei 32 Bit (`MaxLongInt + 1` als `LongInt`-Ausdruck läuft also
über, `Int64(MaxLongInt) + 1` nicht). Zuweisungen an kleinere Ganzzahltypen
schneiden ab. `Int64` geht in `Write`, `Read`, `Str`, `Val`, `Inc`, `Dec`,
`Abs`, `Sqr`, `Odd`, `Succ`, `Pred`, `Ord`, `Low`, `High` und als
`for`-Laufvariable und seit Etappe 35 als `case`-Selektor, aber nicht als
Array-Index, Mengen- oder Teilbereichs-Basistyp. Dezimalkonstanten über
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

#### WideChar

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
  liefern `UTF8Next` und `for w in s do` (siehe Strings).

#### Prozedurale Typen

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
  Ebene eines Programms oder einer Unit stehen; verschachtelte Routinen und
  Standardroutinen wie `WriteLn` ergeben Error 143. Parameter (Anzahl, Art,
  Typen) und Ergebnistyp müssen übereinstimmen, die Namen nicht.
- Eine parameterlose Funktionsvariable `F` ruft im Ausdruck auf (`I := F`);
  nur bei der Zuweisung an eine andere Prozedurvariable (`G := F`) wird
  kopiert. Eine parameterlose Prozedurvariable ist als Anweisung ein Aufruf
  (`P;`, auch `A[1];` oder `R.P;`).
- `nil` ist erlaubt; geprüft wird mit `@P = nil`, denn `@P` liefert den Wert
  als `Pointer`. `@Name` ist ein `Pointer` auf die Routine, `TProc(Ptr)`
  wandelt zurück. Ein Aufruf über `nil` ergibt Laufzeitfehler 216.
- Typisierte Konstanten dürfen Routinen enthalten:
  `const Ops: array[1..2] of TBinOp = (Plus, Minus);`.
- **Leere Klammern** (wie in Delphi, Etappe 28): Routinen ohne Parameter
  dürfen mit `()` deklariert und aufgerufen werden – `procedure P();`,
  `function F(): Integer;`, `P()`, `X := F()`, `Obj.M()`,
  `New(P, Init())`, `inherited M()`, `WriteLn()`, `Random()`, auch in
  prozeduralen Typen (`procedure()`, `function(): Integer`). Kopf und
  Definition passen mit und ohne `()` zueinander. Mit `()` wird **immer
  aufgerufen**: `PV := Waehle()` weist das Ergebnis der Funktion `Waehle`
  zu, `PV := Waehle` die Funktion selbst (Error 26, wenn sie nicht zum Typ
  passt), `PV := Proc()` mit einer Prozedur ist Error 143.

### Konstanten

| Name | Wert |
| --- | --- |
| `False`, `True` | Wahrheitswerte |
| `MaxInt` | 2147483647 (**Abweichung:** TP 32767) |
| `MaxLongInt` | 2147483647 |
| `Pi` | 3.14159265358979… (eine Funktion ohne Parameter) |

### Variablen

| Name | Typ | Bedeutung |
| --- | --- | --- |
| `Input` | `Text` | Standardeingabe; `Read`/`ReadLn` ohne Datei lesen von hier |
| `Output` | `Text` | Standardausgabe; `Write`/`WriteLn` ohne Datei schreiben hierhin |
| `RandSeed` | `LongInt` | Startwert des Zufallsgenerators; ein fester Wert ergibt immer dieselbe Folge |
| `FileMode` | `Byte` | Zugriffsart für `Reset` typisierter und untypisierter Dateien: 0 nur lesen, 1 nur schreiben, 2 lesen und schreiben (Standard) |
| `ExitCode` | `Integer` | Exit-Code des Programms; setzt `Halt(n)` bzw. ein Laufzeitfehler (die Fehlernummer). Eine Exit-Prozedur darf ihn ändern; im Hauptprogramm gesetzt zählt er nicht, weil das Programmende wie `Halt(0)` wirkt |
| `ExitProc` | `Pointer` | Kette der Exit-Prozeduren (siehe Programmablauf), anfangs `nil` |
| `ErrorAddr` | `Pointer` | In einer Exit-Prozedur: nach einem Laufzeitfehler nicht `nil` (**Abweichung:** die Zeilennummer statt einer Adresse), sonst `nil`. Auf `nil` gesetzt, unterbleibt die Meldung „Runtime error …“ |
| `HInstance` | `Cardinal` | Nur `win32`/`win64` (wie Delphi, Etappe 30): Handle des Programms (`GetModuleHandleW(nil)`), etwa für `LoadIconW(HInstance, 'MAINICON')` und die anderen Ressourcen-Routinen der Unit `Windows` |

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
| `ChDir(Pfad: string)` | Wechselt das aktuelle Verzeichnis des Programms. Fehlt das Verzeichnis oder läge es oberhalb der Wurzel: E/A-Fehler 3. Unter `win32` das echte Arbeitsverzeichnis des Prozesses. |
| `MkDir(Pfad: string)` | Legt ein Verzeichnis an. |
| `RmDir(Pfad: string)` | Löscht ein leeres Verzeichnis. |
| `GetDir(Laufwerk: Byte; var S: string)` | Liefert das aktuelle Verzeichnis als `/pfad` (normalisiert, die Wurzel als `/`); `Laufwerk` wird ignoriert. Unter `win32` der Windows-Pfad (`C:\Daten`), mit `Laufwerk` 1 = A: … das aktuelle Verzeichnis dieses Laufwerks. |

**Pfade unter `win32`:** Dateinamen gehen unverändert an Windows: relativ
zum aktuellen Verzeichnis, `/` und `\` als Trenner, ein `/` am Anfang ist
die Wurzel des aktuellen Laufwerks, Laufwerke (`C:\…`) und UNC-Pfade
gehen. Es gibt kein virtuelles Wurzelverzeichnis wie unter `wasip1`. Namen
sind UTF-8 und werden für Windows nach UTF-16 umgewandelt.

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
| `Val(S: string; var V; var Code: Integer)` | Text in Zahl (`V` ganzzahlig oder Gleitkomma). `Code` = 0 bei Erfolg, sonst die Position des ersten ungültigen Zeichens. Führende Leerzeichen und `$hex` sind erlaubt. |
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
| `Trunc(X): LongInt` | Abschneiden Richtung 0: `Trunc(-2.7)` = −2. |
| `Round(X): LongInt` | Runden, halbe Werte von 0 weg: `Round(2.5)` = 3, `Round(-2.5)` = −3. Zu große Werte ergeben Laufzeitfehler 207. |
| `Pi: Real` | Die Kreiszahl. |
| `Random: Real` | Zufallszahl mit 0 ≤ x < 1. |
| `Random(N: Word): Integer` | Zufallszahl 0..N−1 (0, wenn N ≤ 0). |
| `Randomize` | Setzt `RandSeed` aus der Uhr, damit jeder Lauf andere Zufallszahlen liefert. |

### Ordinalwerte

| Signatur | Beschreibung |
| --- | --- |
| `Ord(X): LongInt` | Ordnungszahl eines Ordinalwerts (`Ord('A')` = 65). |
| `Chr(N: Byte): Char` | Zeichen mit dem Code `N`. |
| `Succ(X)`, `Pred(X)` | Nachfolger bzw. Vorgänger, im selben Typ. |
| `Odd(N): Boolean` | `True`, wenn `N` ungerade ist. |
| `Include(var S: set of T; X: T)` | Nimmt `X` in die Menge `S` auf (TP 7, Etappe 29); außerhalb 0..255 ohne Wirkung. |
| `Exclude(var S: set of T; X: T)` | Nimmt `X` aus der Menge `S` heraus (TP 7, Etappe 29). |
| `Inc(var X [; N: LongInt])` | Erhöht `X` um 1 bzw. `N`. |
| `Dec(var X [; N: LongInt])` | Vermindert `X` um 1 bzw. `N`. |
| `Hi(N): Byte` | Bits 8..15: `Hi($1234)` = `$12`. |
| `Lo(N): Byte` | Bits 0..7: `Lo($1234)` = `$34`. |
| `Swap(N)` | Tauscht die beiden unteren Bytes: `Swap($1234)` = `$3412`. |
| `Low(X)`, `High(X)` | Kleinster bzw. größter Wert eines Ordinaltyps, die Indexgrenzen eines Arrays, bei Strings 0 und die deklarierte Länge. Argument ist ein Typ oder eine Variable (Erweiterung aus TP 7). |

### Speicher und Zeiger

| Signatur | Beschreibung |
| --- | --- |
| `New(var P)` | Legt eine neue dynamische Variable an; `P` zeigt darauf. Ist der Heap erschöpft: Laufzeitfehler 203. |
| `New(var P, Konstruktor(…))` | Für Objekte: legt das Objekt an und ruft den Konstruktor; nach `Fail` ist `P` = `nil` ([objekte.md](objekte.md)). |
| `New(PTyp, Konstruktor(…)): PTyp` | Dasselbe als Funktion; `PTyp` ist ein Zeigertyp auf einen Objekttyp. |
| `Dispose(var P)` | Gibt die Variable wieder frei; `Dispose` mit `nil` ergibt Laufzeitfehler 204. |
| `Dispose(var P, Destruktor)` | Für Objekte: ruft den Destruktor und gibt so viel Speicher frei, wie die VMT des tatsächlichen Typs angibt. |
| `GetMem(var P: Pointer; Size: Cardinal)` | Reserviert `Size` Bytes. |
| `FreeMem(var P: Pointer; Size: Cardinal)` | Gibt `Size` Bytes frei. Eine Adresse außerhalb des Heaps (globale oder lokale Variable, Literal) ergibt Laufzeitfehler 204, wie bei `Dispose`. |
| `Mark(var P: Pointer)` | Merkt sich den aktuellen Stand des Heaps. |
| `Release(var P: Pointer)` | Gibt alles frei, was nach dem zugehörigen `Mark` angelegt wurde. |
| `MemAvail: Cardinal` | Freier Heap-Speicher insgesamt in Byte bis zur Obergrenze: `heapmax` aus `{$M stack,heapmax}` bzw. `{$M stack,heapmin,heapmax}`, höchstens der verfügbare Bereich (unter `wasip1` knapp 4 GB, unter `win32` die beim Start gelungene Reserve, ohne `heapmax` 256 MB). Unter `win32` kostet die Reserve Adressraum: `heapmax` über etwa 1 GB lässt DLLs und Windows wenig Platz, eine zu große Reserve wird halbiert (Etappe 32). |
| `MaxAvail: Cardinal` | Größter zusammenhängender freier Block in Byte (mit derselben Obergrenze wie `MemAvail`). |
| `SizeOf(X): Cardinal` | Größe eines Typs oder einer Variablen in Byte (siehe Tabelle der Typen; `string` = 256). Bei Objekten mit VMT ist `SizeOf(X)` die Größe des tatsächlichen Typs. |
| `TypeOf(X): Pointer` | Adresse der VMT eines Objekttyps bzw. VMT-Feld einer Objektvariable (TP 5.5). |
| `Fail` | Nur in Konstruktoren: beendet ihn mit `False` (TP 6.0, [objekte.md](objekte.md)). |
| `FillChar(var X; Count: Cardinal; Wert)` | Füllt `Count` Bytes ab `X` mit `Wert` (Byte oder `Char`). |
| `Move(var Quelle, Ziel; Count: Cardinal)` | Kopiert `Count` Bytes, auch bei überlappenden Bereichen. |
| `Addr(X): Pointer` | Adresse von `X`, wie `@X`. |
| `Ofs(X): Cardinal` | Adresse von `X` als vorzeichenlose Zahl. |
| `Seg(X): Word` | Immer 0 (es gibt keine Segmente). |
| `Ptr(Seg, Ofs): Pointer` | Zeiger auf die Adresse `Ofs`; `Seg` wird ignoriert. |
| `Assigned(P): Boolean` | `True`, wenn der Zeiger oder die Prozedurvariable `P` nicht `nil` ist (BP 7, Delphi; Etappe 29); eine Prozedurvariable wird dabei nicht aufgerufen. |

Jeder Zugriff über einen `nil`-Zeiger ergibt Laufzeitfehler 216, ebenso
jedes Schreiben über einen Zeiger in ein `PChar`-Literal (siehe unten).

#### PChar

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
  Bereichsprüfung). `P + N`, `N + P`, `P - N` ergeben `PChar`, `P - Q` den
  Abstand in Bytes (**Abweichung:** `LongInt` statt `Word`), `Inc(P[, N])`
  und `Dec(P[, N])` verschieben. Das gilt für jeden Zeiger auf `Char`, nicht
  für andere Zeigertypen.
- **`Write`** schreibt bis `#0`, Breite in Bytes; `nil` schreibt nichts.
  `Read` in ein `PChar` gibt es nicht.
- **Literale sind schreibgeschützt:** `P := 'abc'; P[0] := 'x'` ergibt
  Laufzeitfehler 216, ebenso `StrCopy`, `Move` oder `FillChar` auf ein
  Literal. Für veränderbare Texte ein `Char`-Array oder Speicher vom Heap
  nehmen. (**Abweichung:** Schreiben über einen `var`-Parameter, dem `P^`
  übergeben wurde, über untypisierte Parameter wie bei `BlockRead` und über
  Felder in `with P^ do` wird nicht geprüft.)

#### PWideChar

`PWideChar` zeigt auf `WideChar`-Elemente (UTF-16), die mit `#0` enden, wie
in Delphi. Gedacht ist es für die `…W`-Funktionen der Windows-API
(Etappe 25); es gibt es unter beiden Zielen. Die erweiterte Syntax gilt wie
bei `PChar`, aber in Elementen zu 2 Byte: null-basierte `WideChar`-Arrays
sind verträglich, `P[I]` ist das `I`-te Element, `P ± N` und `Inc`/`Dec`
verschieben um Elemente, `P - Q` ist der Abstand in Elementen.

Seit Etappe 27 wie bei `PChar`:

- **Literale:** Ein konstanter String oder ein Zeichen ist mit `PWideChar`
  verträglich, als Wert, Parameter, typisierte Konstante oder Anfangswert:
  `MessageBoxW(0, 'Text', 'Titel', 0)`, `T: PWideChar = 'Grüße';`. Der
  Compiler legt ihn als UTF-16 mit `#0` schreibgeschützt ab (Zeichen ab
  U+10000 als Surrogatpaar); Schreiben darüber ergibt Laufzeitfehler 216.
  Ein `string`-Wert dagegen nicht (dafür `StringToWideChar` bzw.
  `WStrPCopy`).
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

#### Initialisierte Variablen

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
sein; Dateivariablen haben keinen Anfangswert. Ein lokales `PChar` mit
Literal setzt nur den Zeiger; der Text bleibt schreibgeschützt.

### Programmablauf

| Signatur | Beschreibung |
| --- | --- |
| `Halt[(Code: Word)]` | Beendet das Programm: setzt `ExitCode` auf `Code` (Standard 0), ruft die Exit-Prozeduren, schreibt `Output` und gibt `ExitCode` als Exit-Code zurück. |
| `RunError[(Code: Word)]` | Beendet das Programm mit Laufzeitfehler `Code` (Standard 0) an der Stelle des Aufrufs. |
| `Exit[(Wert)]` | Verlässt die aktuelle Prozedur oder Funktion; im Hauptprogramm endet das Programm. In Funktionen setzt `Exit(Wert)` vorher das Ergebnis wie `Result := Wert` (Delphi 2009, Etappe 29); sonst ist ein Wert ein Fehler. |
| `Break` | Verlässt die innerste Schleife (Erweiterung aus TP 7). |
| `Continue` | Springt zum nächsten Durchlauf der innersten Schleife (Erweiterung aus TP 7). |
| `ParamCount: Integer` | Anzahl der Kommandozeilenargumente. |
| `ParamStr(N): string` | Argument `N`; `ParamStr(0)` ist der Programmname (Dateiname ohne `.pas`; unter `win32` wie in TP der volle Pfad der `.exe`), außerhalb des Bereichs `''`. Unter `win32` zerlegt die Laufzeit die Kommandozeile nach den Regeln von `CommandLineToArgvW`. |

**Laufzeitfehler unter `win32`:** gleiche Meldung und gleicher Exit-Code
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

### Externe Routinen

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

**Unter `win32`** (Etappe 25) ist das Modul eine DLL (ohne Endung wird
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

### Ressourcen

Programme für `win32` und `win64` können Ressourcen in die `.exe` mitnehmen (Etappe 30, 38).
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

### Nicht vorhanden

Diese Bezeichner der System-Unit von TP setzen das Speichermodell von
DOS voraus. Ihre Verwendung ergibt Error 902 (Not supported by TPWA):

`CSeg`, `DSeg`, `SSeg`, `SPtr`, `PrefixSeg`, `FreePtr`, `FreeMin`,
`HeapOrg`, `HeapPtr`, `HeapError`, `Mem`, `MemW`, `MemL`, `Port`, `PortW`,
`Intr`, `MsDos`, `OvrHeapOrg`.

## Crt

Steuert den Bildschirm über ANSI-Sequenzen. Es gibt keinen Bildschirmspeicher,
und das Programm kennt die Cursorposition nicht: Die Ausgabe läuft als Text
durch, Umbruch und Rollen übernimmt das Terminal. Setzen lässt sich der
Cursor mit `GotoXY`.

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

### Variablen

| Name | Typ | Bedeutung |
| --- | --- | --- |
| `TextAttr` | `Byte` | Aktuelle Farben: Bits 0..3 Schrift, 4..6 Hintergrund, 7 Blinken. Startwert `LightGray` auf `Black`. Eine Zuweisung wirkt erst mit dem nächsten Aufruf von `TextColor`, `TextBackground`, `HighVideo` oder `LowVideo`. |
| `CheckBreak`, `CheckEOF`, `DirectVideo`, `CheckSnow` | `Boolean` | vorhanden, aber ohne Wirkung |

### Prozeduren und Funktionen

| Signatur | Beschreibung |
| --- | --- |
| `ClrScr` | Löscht den Bildschirm und setzt den Cursor nach links oben. |
| `ClrEol` | Löscht von der Cursorposition bis zum Zeilenende. |
| `GotoXY(X, Y: Byte)` | Setzt den Cursor auf Spalte `X`, Zeile `Y`; 1,1 ist links oben im sichtbaren Bereich des Terminals. Ist `X` oder `Y` kleiner als 1, bleibt der Cursor stehen. **Abweichung:** Ohne `Window` gilt immer der ganze Bildschirm, und eine Obergrenze (TP: 80×25) wird nicht geprüft, weil das Terminal größer sein kann. |
| `InsLine` | Fügt an der Cursorzeile eine Leerzeile ein. |
| `DelLine` | Löscht die Cursorzeile. |
| `TextColor(Farbe: Byte)` | Setzt die Schriftfarbe (0..15, dazu `Blink`; 16..31 blinken ebenfalls). |
| `TextBackground(Farbe: Byte)` | Setzt die Hintergrundfarbe (0..7). |
| `HighVideo` | Helle Schrift: setzt Bit 3 der Schriftfarbe. |
| `LowVideo` | Dunkle Schrift: löscht Bit 3 der Schriftfarbe. |
| `NormVideo` | Zurück zu den Standardfarben des Terminals. |
| `Delay(MS: Word)` | Wartet `MS` Millisekunden; die Ausgabe wird vorher geschrieben. |
| `ReadKey: Char` | Liefert eine Taste. **Abweichung:** Die Eingabe ist zeilenweise; `ReadKey` wartet, bis eine Zeile mit Enter abgeschlossen ist, liefert deren erstes Zeichen und verwirft den Rest samt Enter. Eine leere Zeile (nur Enter) ergibt `#13`, das Dateiende `#26`. So liest ein folgendes `ReadLn` eine neue Zeile, wie nach einem Tastendruck in TP. Die Eingabe erscheint auf dem Bildschirm; Sondertasten (Pfeile, F-Tasten) gibt es nicht. |
| `Sound(Hz: Word)`, `NoSound` | Ohne Wirkung. |

**Nicht vorhanden:** `WhereX`, `WhereY`, `Window`, `KeyPressed`,
`TextMode`, `AssignCrt`. Ihre Verwendung ergibt Error 3 (Unknown identifier).

## Dos

Datum und Uhrzeit, Dateiattribute und Dateizeit, Verzeichnissuche, Pfade und
Umgebungsvariablen. Fehler melden die Routinen in `DosError`, nicht über
`IOResult`.

### Konstanten, Typen, Variablen

| Name | Bedeutung |
| --- | --- |
| `ReadOnly = $01`, `Hidden = $02`, `SysFile = $04`, `VolumeID = $08`, `Directory = $10`, `Archive = $20`, `AnyFile = $3F` | Dateiattribute. **Abweichung:** Nur `Directory` und `Hidden` haben eine Wirkung (siehe unten). |
| `PathStr`, `DirStr`, `NameStr`, `ExtStr` | **Abweichung:** alle `string` mit 255 Bytes (TP: 79, 67, 8, 4), damit lange Namen ganz bleiben. |
| `DateTime = record Year, Month, Day, Hour, Min, Sec: Word end` | Zerlegte Zeit für `PackTime`/`UnpackTime`. |
| `SearchRec = record Fill; Attr: Byte; Time, Size: LongInt; Name: string end` | Ergebnis von `FindFirst`/`FindNext`; `Fill` ist intern. **Abweichung:** `Name` mit 255 Bytes (TP: 12). |
| `DosError: Integer` | Fehler der letzten Routine: 0 ok, 2 Datei fehlt, 3 Pfad fehlt, 6 Datei nicht geöffnet, 18 keine weiteren Dateien. |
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

### Dateien und Verzeichnisse

| Signatur | Beschreibung |
| --- | --- |
| `GetFAttr(var F; var Attr: Word)` | Attribute der Datei, die mit `Assign` an `F` hängt (offen oder geschlossen). Fehlt sie: `Attr` = 0, `DosError` = 2 bzw. 3. |
| `GetFTime(var F; var Time: LongInt)` | Änderungszeit der **geöffneten** Datei `F` als gepackte DOS-Zeit; nicht geöffnet: `DosError` = 6. |
| `FindFirst(Path: PathStr; Attr: Word; var S: SearchRec)` | Erster Eintrag, der auf das Muster im letzten Teil von `Path` passt (`*` und `?`, Groß-/Kleinschreibung egal; `*` und `*.*` passen auf alle Namen, auch ohne Punkt). Normale Dateien immer, Verzeichnisse nur mit `Directory` in `Attr`, versteckte nur mit `Hidden`. Kein Treffer: `DosError` = 18, Verzeichnis fehlt: 3. |
| `FindNext(var S: SearchRec)` | Nächster Eintrag; am Ende `DosError` = 18. |

```pascal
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

### Pfade und Umgebung

| Signatur | Beschreibung |
| --- | --- |
| `FExpand(Path: PathStr): PathStr` | Vollständiger Pfad ab der Wurzel wie bei `GetDir`: `FExpand('..\b\c.pas')` in `/a` ergibt `/b/c.pas`. **Abweichung:** `/` als Trenner, kein Laufwerk, keine Großschreibung; `..` über die Wurzel hinaus bleibt in der Wurzel. Unter `win32` der Windows-Pfad (`GetFullPathNameW`): `C:\b\c.pas`. |
| `FSplit(Path: PathStr; var Dir: DirStr; var Name: NameStr; var Ext: ExtStr)` | Zerlegt `Path`: `Dir` mit abschließendem Trenner (`\` oder `/`), `Ext` mit Punkt (ab dem letzten Punkt im Namen). |
| `FSearch(Path: PathStr; DirList: string): PathStr` | Sucht eine **Datei** zuerst im aktuellen Verzeichnis, dann in den Verzeichnissen aus `DirList` (getrennt mit `;`); liefert den gefundenen Pfad oder `''`. |
| `GetEnv(EnvVar: string): string` | Wert der Umgebungsvariable; zuerst der exakte Name, dann ohne Rücksicht auf Groß-/Kleinschreibung. Fehlt sie: `''`. |
| `EnvCount: Integer` | Anzahl der Umgebungsvariablen. |
| `EnvStr(Index: Integer): string` | `'NAME=WERT'` der `Index`-ten Variable (ab 1), außerhalb `''`. |
| `DosVersion: Word` | Immer 5: `Lo(DosVersion)` = 5, `Hi(DosVersion)` = 0. |

Woher die Umgebung kommt: `pascal run` gibt die Umgebung des Rechners weiter,
`runner.Options.Env` genau die angegebenen Variablen. Unter `win32` ist es
die Umgebung des Prozesses beim ersten Zugriff (ohne die Einträge mit `=`
am Anfang, die Windows für Laufwerke anlegt).

Alle anderen Routinen der Unit Dos (z. B. `Exec`, `SetDate`, `SetFAttr`,
`DiskFree`, `GetCBreak`, `SetVerify`, `SwapVectors`) gibt es nicht.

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
`PWideChar` (Etappe 27), mit `W` vor dem Namen wie in Delphis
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

`uses Windows;` – nur bei den Zielen `win32` und `win64` (Etappen 28, 38); unter `wasip1` gibt es
die Unit nicht (`Error 15: File not found (Windows.pas)`). Eine eigene
`windows.pas` im Programmverzeichnis oder in einem `-I`-Pfad verdeckt sie.
Die Unit deklariert die wichtigsten Teile der Windows-API mit `stdcall`;
Feldnamen wie in Delphi, Strings über `PWideChar` (Literale gehen direkt).
**Abweichungen von Delphis `Windows`:** nur die `…W`-Funktionen (keine
Namen ohne Suffix, keine `…A`), `BOOL = LongBool` (seit Etappe 29, also
`if not ShowWindow(…) then`, `InvalidateRect(W, nil, True)`), aber
`GetMessageW` liefert `LongInt` (−1 = Fehler), deutlich kleinerer Umfang, und
`LoadCursorW`/`LoadIconW` brauchen `MakeIntResourceW(IDC_ARROW)`, weil
`IDC_*`/`IDI_*` hier Zahlen sind (ebenso `RT_*` bei `FindResourceW`).

| Bereich | Inhalt |
| --- | --- |
| Typen | `DWORD`, `UINT` = `LongWord`; zeigergroß (Etappe 35, Namen des Windows-SDK): `UINT_PTR`, `ULONG_PTR`, `SIZE_T` = `Cardinal`, `INT_PTR`, `LONG_PTR` = `Integer`; `WPARAM`, `THandle`, `HWND`, `HINST`, `HMODULE`, `HICON`, `HCURSOR`, `HBRUSH`, `HMENU`, `HDC`, `HFONT`, `HGDIOBJ`, `HRSRC`, `HGLOBAL` = `UINT_PTR`; `LPARAM`, `LRESULT` = `LONG_PTR`; `BOOL` = `LongBool`; `ATOM` = `Word`; `TPoint`, `TRect`, `TMsg`, `TWndClassW`, `TWndClassExW`, `TCreateStructW`, `TPaintStruct`, `TLogFontW` (mit `P…`-Zeigertypen; Größen und Ausrichtung wie im SDK, unter `win64` z. B. `TMsg` 48 und `TWndClassExW` 80 Byte); `TWndProc`, `TTimerProc` (`stdcall`) |
| Fenster | `RegisterClassW`, `RegisterClassExW`, `UnregisterClassW`, `CreateWindowExW`, `DestroyWindow`, `IsWindow`, `IsWindowVisible`, `EnumWindows` (Rückruf `TEnumWindowsProc`), `ShowWindow`, `UpdateWindow`, `MoveWindow`, `SetWindowPos`, `GetClientRect`, `GetWindowRect`, `InvalidateRect`, `SetWindowTextW`, `GetWindowTextW`, `GetWindowTextLengthW`, `EnableWindow`, `SetFocus`, `GetDlgItem`, `GetWindowLongW`, `SetWindowLongW`, `GetWindowLongPtrW`, `SetWindowLongPtrW` (zeigergroß; unter `win32` dieselben Einsprungpunkte wie ohne `Ptr`) |
| Nachrichten | `GetMessageW`, `PeekMessageW`, `TranslateMessage`, `DispatchMessageW`, `PostMessageW`, `SendMessageW`, `PostQuitMessage`, `DefWindowProcW`, `SetTimer`, `KillTimer` |
| Zeichnen bei `WM_PAINT` | `BeginPaint`, `EndPaint`, `DrawTextW`, `FillRect`, `GetSysColorBrush`; Gerätekontext `GetDC`, `ReleaseDC` |
| Ressourcen | `LoadIconW`, `LoadImageW` (`IMAGE_*`, `LR_*`), `DestroyIcon`, `LoadStringW`, `FindResourceW`, `LoadResource`, `LockResource`, `SizeofResource`, `RT_*` (siehe [Ressourcen](#ressourcen)) |
| Sonstiges | `MessageBoxW`, `MessageBeep`, `LoadCursorW`, `GetSystemMetrics`, `GetKeyState`, Menüs (`CreateMenu`, `CreatePopupMenu`, `AppendMenuW`, `SetMenu`, `DrawMenuBar`, `EnableMenuItem`, `CheckMenuItem`), `IsClipboardFormatAvailable` |
| Schriften (`gdi32`) | `CreateFontW`, `CreateFontIndirectW`, `DeleteObject`, `GetObjectW`, `GetDeviceCaps` (z. B. `LOGPIXELSY` für die DPI) |
| `kernel32` | `GetModuleHandleW`, `GetVersion`, `LoadLibraryW`, `FreeLibrary`, `GetProcAddress` (Funktionen dynamisch laden, die es nicht in jeder Windows-Version gibt), `MulDiv`, `CreateFileW`, `ReadFile`, `WriteFile`, `GetFileSize`, `CloseHandle`, `MultiByteToWideChar`, `WideCharToMultiByte` |
| Hilfsroutinen | `LoWord`, `HiWord`, `MakeLong`, `MakeIntResourceW` |
| Konstanten | `WM_*`, `WS_*`, `WS_EX_*`, `CS_*`, `CW_USEDEFAULT`, `SW_*`, `SWP_*`, `MB_*`, `ID*`, `IDC_*`, `IDI_*`, `COLOR_*`, `DT_*`, `PM_*`, `GWL_*`, `SM_*`, `VK_*`, `ES_*`, `EM_*`, `EN_*`, `MF_*`, `CF_TEXT`, `CF_UNICODETEXT`, `FW_*`, Zeichensätze und Schriftqualität, `GENERIC_*`, `FILE_SHARE_*`, `CREATE_*`, `OPEN_*`, `FILE_ATTRIBUTE_NORMAL`, `INVALID_HANDLE_VALUE` (= `THandle(-1)`), `CP_ACP`, `CP_UTF8`, `HORZRES`, `VERTRES`, `LOGPIXELSX`, `LOGPIXELSY` |

Beispiele: [demos/fenster.pas](../demos/fenster.pas) (Fenster mit
Fensterprozedur) und [demos/notepad.pas](../demos/notepad.pas) (Editor;
deklariert nur die Standarddialoge aus `comdlg32.dll` selbst); beide mit
Symbol und Manifest aus `demos/tpwa.ico` und `demos/tpwa.manifest`.

## Laufzeitfehler

Ein Laufzeitfehler beendet das Programm mit einer Meldung wie
`Runtime error 200 at zahlen.pas(42) in Auswerten`; der Exit-Code ist die
Fehlernummer. Vorher laufen die Exit-Prozeduren (siehe Programmablauf); sie
können die Meldung unterdrücken und den Exit-Code ändern.

| Nummer | Bedeutung |
| --- | --- |
| 2 | Datei nicht gefunden |
| 3 | Pfad nicht gefunden |
| 4 | Zu viele offene Dateien |
| 5 | Zugriff verweigert (schreibgeschützt, gegen `FileMode`, Pfad außerhalb der Wurzel, Verzeichnis nicht leer oder schon vorhanden) |
| 100 | Lesefehler (z. B. Lesen hinter dem Dateiende) |
| 101 | Schreibfehler |
| 102 | Datei nicht mit `Assign` zugewiesen |
| 103 | Datei nicht geöffnet |
| 104 | Datei nicht zum Lesen geöffnet |
| 105 | Datei nicht zum Schreiben geöffnet |
| 106 | Ungültiges Zahlenformat beim Lesen |
| 200 | Division durch 0 |
| 202 | Stapelüberlauf (zu tiefe Rekursion) |
| 203 | Heap erschöpft |
| 204 | `Dispose` oder `FreeMem` mit `nil`; `Dispose`, `FreeMem` oder `StrDispose` mit einer Adresse außerhalb des Heaps |
| 207 | Ungültige Gleitkommaoperation (`Sqrt` negativ, `Ln` ≤ 0, Überlauf bei `Trunc`/`Round`), auch `Low(LongInt) div -1` und `Low(Int64) div -1` |
| 210 | Virtueller Methodenaufruf auf einem Objekt, dessen Konstruktor nie lief (immer geprüft) |
| 216 | Zugriff über `nil` oder außerhalb des Speichers, Schreiben in ein `PChar`-Literal |
