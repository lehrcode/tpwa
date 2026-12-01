# Abweichungen von Turbo Pascal 6.0

Maßstab ist Turbo Pascal 6.0 (bis Etappe 15 war es TP 4.0, bis Etappe 22
TP 5.0). Hier stehen die Einzelentscheidungen und Annahmen, die im Code mit
`// TP-ANNAHME` markiert sind. Die grundsätzlichen Abweichungen
(Typabbildung, Speichermodell, UTF-8, Erweiterungen aus TP 7 und Delphi)
stehen in [PLAN.md](../PLAN.md), die Routinen der Units mit ihren
Besonderheiten in [units.md](units.md), die Objekte in
[objekte.md](objekte.md). Wie es zu einer Entscheidung kam und was vorher
galt, steht in [etappen.md](etappen.md) bei der genannten Etappe.

## Nicht vorhanden

| Etappe | Thema | Entscheidung |
| --- | --- | --- |
| 2, 22a | Direktiven und `asm` | `absolute`, `interrupt`, `inline`, `external` ohne Modulname (`.OBJ`) sowie die Direktiven `far`, `near` und `assembler` und die `asm`-Anweisung (TP 6.0) ergeben Error 902 „Not supported by TPWA“. `asm` bleibt ein normaler Bezeichner (in TP 6.0 reserviert). |
| 16, 22a | Units und Werkzeuge | `Graph`, `Printer`, `Overlay` (samt `{$O}`), `Turbo3`, `Graph3`, Turbo Vision (`Objects`, `Views`, `Drivers` usw.), 8087-Emulation (`{$E}`) und Debugger-Direktiven. Die System-Bezeichner des DOS-Speichermodells (`Mem`, `Port`, `CSeg` …, Liste in [units.md](units.md#nicht-vorhanden)) ergeben Error 902. |
| 8 | Crt | `WhereX`, `WhereY` und `Window` fehlen, weil das Programm die Cursorposition nicht kennt (kein Bildschirmspeicher); `KeyPressed` fehlt, weil das Terminal im Zeilenmodus bleibt und es ohne Rückfrage beim Host nicht sinnvoll geht. Ebenso `TextMode` und `AssignCrt`. |
| 16 | Dos | Nur Datum und Uhrzeit, Attribute, Dateizeit, Suche, Pfade und Umgebung; es fehlen u. a. `Exec`, `Keep`, `SetDate`, `SetFAttr`, `DiskFree`, `Intr`, `MsDos`, `GetCBreak`, `SetCBreak`, `GetVerify`, `SetVerify` und `SwapVectors`. |
| 4, 22a | Laufzeitprüfungen | Keine Bereichs- und Überlaufprüfung: `{$R+}` wird ignoriert, alles verhält sich wie `{$R-}`. Division durch 0, Stapelüberlauf (unabhängig von `{$S}`), `nil`-Zeiger und der Heap werden dagegen immer geprüft. |
| 22 | Objekte | `dynamic` und `virtual N` (BP 7), `protected` und `published` (Delphi), Methodenzeiger, Methoden als Prozedurvariable. |

## Quelltext und Direktiven

| Etappe | Thema | Entscheidung |
| --- | --- | --- |
| 1, 22a | Reservierte Wörter | Die Wörter von TP 6.0 (TP 4.0 einschließlich `inline`, dazu `object`, `constructor`, `destructor`, `inherited`) außer `asm`, das ein normaler Bezeichner bleibt. `absolute`, `external`, `forward`, `interrupt`, `virtual`, `private`, `public` sind Standarddirektiven, also normale Bezeichner (`// TP-ANNAHME`). |
| 1 | Bezeichner | Signifikant sind die ersten 63 Zeichen, wie in TP. Nur ASCII; sonst Error 901. |
| 1 | Positionen | Spalten zählen Zeichen (UTF-8-Codepoints), nicht Bytes; ein Tab zählt als ein Zeichen. |
| 1 | Dateiende | Ein Strg+Z (`#26`) beendet die Quelldatei wie unter DOS. Nach dem abschließenden `end.` wird nichts mehr gelesen; ein danach offenes `{$IFDEF}` fällt nicht auf. |
| 1 | Steuerzeichen `^X` | `^` gefolgt von einem Zeichen aus `@`..`_` oder `a`..`z` ist ein Steuerzeichen (`Ord xor 64`), wenn danach kein Bezeichnerzeichen folgt und das `^` nicht hinter einem Operanden (Bezeichner, `)`, `]`, `^`) oder im Typkontext steht. `^a` = `^A` (`// TP-ANNAHME`). Typkontext ist nach `=` im type-Teil, nach `:` in Deklarationen und nach `array … of`/`file of`, nicht nach `set of` (damit `set of ^A..^Z` geht). |
| 14 | Zeichen im Quelltext | Quelltext ist UTF-8 (sonst Error 900). Steuerzeichen außer Tabulator und Noncharacters direkt in einem Literal ergeben Error 907 (statt dessen `#n`); TP nahm jedes Byte an. Bidi-Steuerzeichen (U+202A–U+202E, U+2066–U+2069) ergeben im ganzen Quelltext Error 908 (Schutz gegen „Trojan Source“, CVE-2021-42574). |
| 1 | Bedingte Übersetzung | Wie TP: `{$DEFINE}`, `{$UNDEF}`, `{$IFDEF}`, `{$IFNDEF}`, `{$IFOPT x+}`, `{$ELSE}`, `{$ENDIF}`. Die Schalter werden für `{$IFOPT}` mitgeführt, wirken aber nur bei `I` und `V`; `{$A-}` ändert die Ausrichtung nicht. |
| 1, 22a | Vordefinierte Symbole | `VER60` (bis Etappe 22 `VER50`), `TPWA` und `WASIP1`. `MSDOS` und `CPU86` fehlen bewusst. |
| 23 | `{$APPTYPE}` | Wie Delphi: `CONSOLE` (Voreinstellung) oder `GUI` setzt beim Ziel `win32` das PE-Subsystem; ein anderer Wert ist Error 17. Unter `wasip1` ohne Wirkung. Gilt nur im Hauptprogramm. |
| 1, 12 | `{$I datei}` | Ohne Endung wird `.pas` angenommen. Gesucht wird im Verzeichnis der einbindenden Datei, dann in den `-I`-Pfaden; `\` gilt als Trenner, Groß-/Kleinschreibung ist egal. Höchstens 16 Ebenen (Error 9, auch bei einer Datei, die sich selbst einbindet); je Übersetzung höchstens 1000 Einbindungen und 16 MB Quelltext (Error 905). |
| 1, 2, 3 | Fehlernummern | Nach der Liste von TP 7, wo es eine Nummer gibt (`// TP-ANNAHME`). Eigene Nummern: 900 ungültiges UTF-8, 901 Nicht-ASCII-Zeichen, 902 nicht unterstützt, 903 `Break`/`Continue` außerhalb einer Schleife, 904–906 Grenzen (siehe unten), 907/908 Zeichen im Quelltext, 909/910 `external`, 911 initialisierte Variablen, 912/913 Objekte. Ungültiges ASCII-Zeichen: 5; `#n` über 255: 76; fehlplatziertes `{$ELSE}`/`{$ENDIF}` und fehlerhafte Direktiven: 17; fehlendes `{$ENDIF}`: 10 am Dateiende. |

## Syntax und Typprüfung

| Etappe | Thema | Entscheidung |
| --- | --- | --- |
| 2 | Vorzeichen | `+`/`-` als Vorzeichen binden wie `not` am stärksten, damit `a * -b` wie in TP erlaubt ist; `-a*b` wird als `(-a)*b` gelesen, mit demselben Ergebnis. |
| 2 | Vergleiche | Ein Ausdruck enthält höchstens einen Vergleichsoperator (`a = b = c` ist ein Syntaxfehler). |
| 2 | Programmkopf | `program Name;` ist optional; Parameter wie `(Input, Output)` werden gelesen und ignoriert. |
| 2, 3 | Typisierte Konstanten | `(a, b)` ist eine Array-, `(x: 1; y: 2)` eine Record-Konstante; ein einzelner geklammerter Wert `(5)` darf ein Array mit einem Element belegen. Felder stehen in Deklarationsreihenfolge und dürfen fehlen (`// TP-ANNAHME`). |
| 3 | Konstantenausdrücke | Mit `Abs`, `Chr`, `Hi`, `High`, `Length`, `Lo`, `Low`, `Odd`, `Ord`, `Pred`, `Round`, `SizeOf`, `Succ`, `Swap`, `Trunc`, `UpCase` und `Concat`; typisierte Konstanten sind darin nicht erlaubt (Error 31), wie in TP. |
| 3, 17 | Ganzzahlkonstanten | `$80000000`..`$FFFFFFFF` sind negative `LongInt`-Werte, Hexkonstanten mit 9 bis 16 Ziffern `Int64` (`$FFFFFFFFFFFFFFFF` = −1). Dezimalkonstanten über `MaxLongInt` sind `Int64`, erst über `High(Int64)` Real (`// TP-ANNAHME`). Überlauf beim Falten ist Error 76. |
| 1, 14, 27 | Ganzzahltypen | `Integer` ist derselbe Typ wie `LongInt` (wie Delphi, seit Etappe 27; `MaxInt` = 2147483647), also auch für `var`-Parameter, Zeigertypen und Signaturen verträglich; Programme, die mit 16-Bit-Überlauf rechnen, verhalten sich anders. In Meldungen heißt der Typ `Integer`. Gerechnet wird in 32 Bit. `Byte`, `ShortInt`, `Char`, `Word`, `SmallInt` und kleine Teilbereiche werden bei jeder Zuweisung auf 8 bzw. 16 Bit gekürzt, wie TP mit `{$R-}`. Teilbereiche und Aufzählungen belegen 1, 2 oder 4 Byte nach ihrem Wertebereich. |
| 17 | `Int64` | Aus Delphi 4: Ganzzahl- und Ordinaltyp, aber nicht als Index- oder Basistyp von Arrays, Mengen und Teilbereichen (Error 29) und nicht als `case`-Selektor (Error 39). Ein Ausdruck rechnet in 64 Bit, sobald ein Operand `Int64` ist; `Trunc` und `Round` liefern weiter `LongInt`. |
| 4, 17 | `Single`, `Comp` | `Single` rechnet in Ausdrücken als `f64` und rundet beim Speichern. `Comp` ist ein Real-Typ, im Speicher eine 64-Bit-Ganzzahl: Speichern rundet zur geraden Zahl, außerhalb des Bereichs und bei NaN entsteht `$8000000000000000` (`// TP-ANNAHME`); in Ausdrücken verlieren Werte über 2⁵³ Stellen (der 8087 hatte 64 Bit Mantisse). `Int64` ↔ `Comp`-Variable kopiert exakt. |
| 14 | `WideChar` | Aus Delphi 2.0: ein Zeichen bis U+FFFF, 2 Byte, Ordinaltyp ohne Arithmetik (`w + 1` ist Error 41). `Char` → `WideChar` implizit über den Code (Bytes 128..255 werden U+0080..U+00FF, `w := s[1]` mit `s = 'ä'` ergibt also `'Ã'`), zurück nur mit `Char(w)`. Als String eingesetzt wird es UTF-8 (`Length(w)` = 1–3), Surrogate als U+FFFD. Ein Literal mit genau einem Zeichen bis U+FFFF ist dort ein `WideChar`, wo eines erwartet wird; `#n` von 256 bis 65535 ist ein `WideChar`, bis 255 ein Byte (`#$E9` ist nicht `'é'`). Zeichen ab U+10000, Surrogate und Noncharacters als Konstante: Error 76. |
| 14 | UTF-8 dekodieren | `Read(F, w)`, `UTF8Next`, `UTF8Length`, `UTF8Copy` und `for … in` mit `WideChar` machen aus dem längsten gültigen Anfang einer ungültigen Folge (mindestens ein Byte) ein `#$FFFD`, ebenso aus einem gültigen Zeichen ab U+10000. |
| 3 | Typumwandlungen | Ordinal ↔ Ordinal (Konstanten werden auf die Zielbreite gekürzt), Zeiger ↔ Zeiger, Zeiger ↔ 4-Byte-Ganzzahl; sonst Variablenumwandlung bei gleicher Größe. `Real(i)` ist wie in TP ein Fehler (61). |
| 3 | Zeigerverträglichkeit | Typisierte Zeiger sind nur bei gleichem Basistyp verträglich (bei Objekten auch Nachfahr → Vorfahr); `Pointer`, `@x` und `nil` mit allen. |
| 3, 22a | `var`-Parameter | Verlangen identische Typen (Error 26), bei Objekten auch Nachfahr für Vorfahr. Mit `{$V-}` nimmt ein String-Parameter jede String-Variable; schreibt die Routine mehr hinein, als die Variable fassen kann, steht danach ein Längenbyte über ihrer Maximallänge (Speicher wird nicht überschrieben, weil jeder String 256 Byte belegt). |
| 3 | Funktionsaufruf als Anweisung | Aufrufe eigener Funktionen dürfen immer als Anweisung stehen (wie `{$X+}`), das Ergebnis wird verworfen. Standardfunktionen, Typumwandlungen und Variablen ergeben Error 122. |
| 3 | Funktionsergebnisse | Wie Delphi 1.0 alle Typen außer Dateien, also auch Records, Arrays, Mengen und Objekte (sonst Error 34); der Ergebnistyp ist ein Typbezeichner. Nur `F := …` setzt das Ergebnis, `F.x` im Rumpf ist ein rekursiver Aufruf; Felder setzt man über `Result.x`. |
| 3 | `for`-Laufvariable | Muss eine Variable des aktuellen Blocks oder ein Wertparameter sein (Error 97). |
| 3 | `case` | Marken werden auf Verträglichkeit geprüft, nicht auf Doppelungen oder Wertebereich (`// TP-ANNAHME`). |
| 3 | Argumentzahl | Wie TP: zu viele Argumente ergeben `")" expected` (89), zu wenige `"," expected` (87). |
| 4 | Auswertungsreihenfolge | Funktionsaufrufe in einem Ausdruck werden vor dem übrigen Ausdruck ausgewertet (in der IR stehen Aufrufe nur auf Anweisungsebene). Ändert eine Funktion eine Variable, die im selben Ausdruck gelesen wird, kann das Ergebnis von TP abweichen; TP legt die Reihenfolge ebenfalls nicht fest. Boolesche Ausdrücke werden immer kurzgeschlossen (`{$B-}`). |
| 5, 14 | `for … in` | Über Mengen läuft eine Kopie (der Rumpf darf die Menge ändern), bei Strings wird die Länge zu Beginn festgehalten. Mit `WideChar`-Laufvariable läuft die Schleife über die Zeichen eines Strings (eigene Erweiterung), mit `Char` über die Bytes. |
| 5 | `with` | Die Adresse des Records bzw. Objekts wird einmal zu Beginn ausgewertet. |
| 8 | `goto` | Auch irreduzibler Kontrollfluss (Sprünge in eine Schleife hinein, wie in TP ungeprüft). Marken müssen im selben Block deklariert sein (Error 80); eine angesprungene Marke, die im Anweisungsteil fehlt, ist Error 82. |
| 16 | Prozedurale Typen | Zuweisbar sind nur Routinen der obersten Ebene; verschachtelte Routinen und Standardroutinen ergeben Error 143, auch bei `@` und `Addr`. `{$F+}` ist nicht nötig. Der Wert ist unter `wasip1` ein Index in die WASM-Funktionstabelle, keine Adresse (unter `win32` die Code-Adresse); `@P` liefert ihn als `Pointer`, `TProc(Ptr)` wandelt zurück. Ein Aufruf über einen falschen Index oder mit falscher Signatur ergibt Runtime error 216. `P = nil` und `P = Q` sind Fehler; verglichen wird über `@P = nil` bzw. `@P = @Q` (`// TP-ANNAHME`). Error 142 für den Aufruf einer Variable ohne prozeduralen Typ, 88 für eine Prozedurvariable mit Parametern ohne Argumente. |

## Objekte

Die Regeln stehen in [objekte.md](objekte.md); hier nur die Annahmen.

| Etappe | Thema | Entscheidung |
| --- | --- | --- |
| 22 | Error 210 | Ein virtueller Aufruf auf einem Objekt mit VMT-Feld 0 (Konstruktor nie gelaufen) ist immer Runtime error 210, nicht nur mit `{$R+}`. Andere ungültige VMT-Felder prüft TPWA nicht. |
| 22 | Layout | Die VMT enthält je virtueller Methode unter `wasip1` einen Index in die Funktionstabelle statt einer Adresse (unter `win32` die Adresse) und ist schreibgeschützt. |
| 22 | Konstruktor und `Fail` | Den Speicher für `New` holt der Aufrufer und gibt ihn nach `Fail` frei. `inherited Init` und ein Aufruf ohne Präfix in einer Methode lassen das VMT-Feld unverändert. Scheitert ein über `inherited` gerufener Konstruktor, liefert er nur `False`; der äußere prüft das selbst (`if not inherited Init then Fail`). (Jeweils `// TP-ANNAHME`.) |
| 22 | Zuweisung | Wertzuweisung Nachfahr → Vorfahr und Wertparameter kopieren die Größe des Zieltyps samt VMT-Feld; die Kopie behält die VMT des Nachfahren (`// TP-ANNAHME`). |
| 22 | Fehlernummern | 912, wenn eine überschriebene virtuelle Methode `private` wird; 913, wenn ein Typ virtuelle Methoden, aber keinen Konstruktor hat; Error 5 für ein Feld nach einer Methode desselben Abschnitts; Error 148 auch für einen anonymen Objekttyp (jeweils `// TP-ANNAHME`). |
| 22 | Typisierte Konstanten | Methoden dürfen auf schreibgeschützten typisierten Konstanten aufgerufen werden, obwohl `Self` ein `var`-Parameter ist. `Fail` und `TypeOf` sind vordefinierte Bezeichner und lassen sich überdecken. |

## Speicher, Programmende und Laufzeitfehler

| Etappe | Thema | Entscheidung |
| --- | --- | --- |
| 1, 19 | Zeigerprüfung | Jedes `p^` prüft lesend auf `nil`, schreibend auf eine Adresse unterhalb von `RoEnd` (`PChar`-Literale und VMTs): Runtime error 216 (Nummer wie „General protection fault“ in BP 7), weil WASM keinen Speicherschutz hat. Nicht geprüft wird Schreiben über `var`-Parameter, denen `P^` übergeben wurde, über untypisierte Parameter (`BlockRead`) und über Felder in `with P^ do`. |
| 0, 9 | Meldung | `Runtime error 2 at datei.pas(12) in Proc`: Nummer ohne führende Nullen, Dateiname ohne Verzeichnis (damit kein Hostpfad im Modul steht), Zeile statt Adresse. |
| 5, 17, 22 | Laufzeitfehlernummern | 200 Division durch 0 (auch Real), 202 Stapelüberlauf (an der Deklaration der Routine), 203 Heap erschöpft, 204 `Dispose`/`FreeMem`/`StrDispose` mit `nil` oder außerhalb des Heaps, 207 Gleitkommafehler, Überlauf bei `Trunc`/`Round` und `Low(LongInt) div -1` (TP: 200), 210 Objekt nicht initialisiert, 216 Zugriffe über `nil` oder außerhalb des Speichers. Der Exit-Code ist die Nummer. |
| 6 | Fehlerstelle | Routinen der System-Unit pflegen die vorgemerkte Stelle nicht; ein Fehler darin (z. B. `Ln(0)`) nennt die Anweisung des Programms. |
| 5 | Heap | Blöcke ohne Kopf, Größen auf 8 Byte aufgerundet, first fit mit Verschmelzen; ein freier Block am oberen Ende gibt Platz zurück. Obergrenze knapp unter 2 GB, damit Adressen als `LongInt` positiv bleiben; `MemAvail`/`MaxAvail` zählen den noch nicht angeforderten Speicher bis dorthin mit. `Release` verwirft auch freie Blöcke oberhalb (`// TP-ANNAHME`). |
| 16 | Exit-Prozeduren | Laufen wie in TP am Programmende, nach `Halt` und nach jedem Laufzeitfehler, auch nach echten WASM-Traps; sie dürfen `ReadLn` und `Delay` benutzen. Nach einem Laufzeitfehler laufen sie nur mit `runner` bzw. `pascal run` (Export `_exit` nach dem Trap), nicht in anderen WASI-Laufzeiten. Ein Laufzeitfehler in einer Exit-Prozedur ersetzt den ersten, die Kette läuft weiter. |
| 16 | `ErrorAddr`, `ExitCode` | `ErrorAddr` ist nach einem Laufzeitfehler die Zeilennummer als Zeiger (`Ptr(0, Zeile)`, mindestens 1), sonst nil. Das Programmende wirkt wie `Halt(0)`: Ein im Hauptprogramm gesetzter `ExitCode` zählt nicht, nur einer aus einer Exit-Prozedur. `RunError` ohne Parameter ist Runtime error 0. (Jeweils `// TP-ANNAHME`.) |
| 3 | `Seg(x)` | Ist die Konstante 0; `Ofs` liefert die lineare Adresse als `LongInt`. |

## Ein- und Ausgabe, Dateien

| Etappe | Thema | Entscheidung |
| --- | --- | --- |
| 4, 6 | Zeilenende | `WriteLn` schreibt LF, nicht CR LF; ein CR vor dem LF wird beim Lesen überlesen. `Read(c)` liefert am Zeilenende `#10` (TP unter DOS: `#13`), am Dateiende `#26`. |
| 4, 5, 6 | `Write`-Formate | Real ohne Format in Exponentialschreibweise mit Breite 17 (` 1.5000000000E+00`), mit `:w` entsprechend weniger Stellen, mit `:w:d` Festkomma; halbe Werte werden von null weg gerundet, bezogen auf den exakten Binärwert, ab etwa der 16. Stelle können Ziffern abweichen; NaN und ±Inf erscheinen als `NaN`, `+Inf`, `-Inf`. Boolean als `TRUE`/`FALSE`. Eine negative Breite füllt nicht auf. |
| 6 | Zahlen lesen | `Read` liest ein Wort bis zum Leerraum und wertet es mit `Val` aus; am Dateiende ergibt es 0. `Val` erlaubt führende Leerzeichen und `$hex`; `Code` ist die Position des ersten ungültigen Zeichens, bei leerem String 1 (`// TP-ANNAHME`). |
| 6, 21, 22a | Pufferung | Konsolenausgaben (Handle 0–2) gehen nach jedem `Write`/`WriteLn` hinaus, Dateien über ihren Puffer (256 Byte oder der von `SetTextBuf`) bis `Close`/`Flush`; nicht geschlossene Dateien verlieren ihren Puffer wie in TP. Vor dem Lesen von `Input` wird `Output` geleert. Eingabe und `Delay` blockieren in `fd_read` bzw. `poll_oneoff`; ein Host, der dabei weiterarbeiten will, hält das Programm selbst an (z. B. mit JSPI im Browser). `SetTextBuf` leert vorher noch nicht geschriebene Ausgabe (`// TP-ANNAHME`). |
| 6, 22a | Datei-Records | `SizeOf(Text)` = 536 und `SizeOf(file)` = 272 (TP: 256 und 128). `TextRec` und `FileRec` aus der Unit Dos sind diese Records: `Name` ist ein `string` statt `array[0..79] of Char`, es gibt keine Zeiger auf Treiberroutinen (`OpenFunc` usw.) und kein `UserData`, `BufPtr` zeigt auf `TextBuf` mit 256 statt 128 Byte. |
| 6 | E/A-Fehler | Wie TP: Nach einem Fehler unter `{$I-}` ruht alle E/A bis `IOResult`; unter `{$I+}` folgt ein Laufzeitfehler an der Anweisung. Nummern 2, 3, 4, 5 aus den WASI-Fehlern, 100/101 Lese-/Schreibfehler, 102 nicht zugewiesen (auch eine nie zugewiesene globale Dateivariable), 103 nicht geöffnet, 104/105 falsche Richtung, 106 ungültiges Zahlenformat. |
| 6, 11, 13 | Dateinamen | Relativ zum aktuellen Verzeichnis innerhalb einer Wurzel (CLI: Arbeitsverzeichnis); `\` gilt als `/`, ein führendes `/` meint die Wurzel, `.` und `..` werden aufgelöst, Laufwerksbuchstaben gibt es nicht. `..` über die Wurzel hinaus ergibt bei `ChDir` E/A-Fehler 3, sonst 5. `GetDir` liefert `/pfad`. Ob die Groß-/Kleinschreibung zählt, bestimmt das Dateisystem (unter Linux ja; bewusst nicht nachgebildet). `Assign(f, '')` steht für Standardein- und -ausgabe. |
| 11 | `FileMode` | `Reset` öffnet typisierte und untypisierte Dateien nach `FileMode and 3` (0 lesen, 1 schreiben, 2 und 3 beides); die Sharing-Bits werden ignoriert. Lesen bzw. Schreiben gegen die Zugriffsart ergibt E/A-Fehler 5 (`// TP-ANNAHME`). `Rewrite`, `Append` und Textdateien beachten `FileMode` nicht. |
| 6 | `ParamStr` | Aus den WASI-Argumenten; `pascal run` übergibt als `ParamStr(0)` den Dateinamen ohne `.pas`. |

## Units und Routinen

| Etappe | Thema | Entscheidung |
| --- | --- | --- |
| 7 | Unit-Suche | `uses X` sucht `X.pas` (Groß-/Kleinschreibung egal) im Verzeichnis des Programms, dann in den `-I`-Pfaden, zuletzt unter den eingebauten Units; eine eigene `crt.pas` überdeckt also die eingebaute. Jede Unit beginnt mit den Symbolen aus `-D`, `{$DEFINE}` wirkt nur in ihrer Datei. Fehler: 15 nicht gefunden, 68 Zyklus in den Interfaces, 69 Name passt nicht zum Dateinamen, 84 keine Unit (`// TP-ANNAHME`). |
| 7 | Sichtbarkeit und Initialisierung | Bei gleichen Namen gewinnt die zuletzt genannte Unit, eigene Deklarationen gehen vor, `Unit.Name` erreicht jede; `uses` wirkt nicht transitiv. Initialisiert wird in Tiefensuche über die `uses`-Listen (erst Interface, dann Implementation), jede Unit nach denen, die sie benutzt. |
| 5 | String-Routinen | `Copy` mit Index < 1 zählt wie 1; `Delete` außerhalb von 1..Length löscht nichts; `Insert` hinter dem Ende hängt an (`// TP-ANNAHME`). Verkettungen werden auf 255 Bytes gekürzt, Zuweisungen und Wertparameter auf die deklarierte Länge. Mengenkonstruktoren kürzen Elemente außerhalb von 0..255 auf 8 Bit. |
| 6 | Mathematik | `Sin`, `Cos`, `ArcTan`, `Exp`, `Ln` über Reihen in Pascal (Genauigkeit etwa 1e-15). `Random` ist die lineare Kongruenz von TP 7 (`RandSeed * 134775813 + 1`), `Randomize` nimmt die Uhr. |
| 7, 8 | Crt | Farben und Bildschirm über ANSI-Sequenzen; jede Farbänderung schreibt die vollständigen Attribute. `GotoXY` gilt relativ zum sichtbaren Bereich, ohne Obergrenze (`// TP-ANNAHME`). `ReadKey` arbeitet zeilenweise: erstes Zeichen einer mit Enter abgeschlossenen Zeile, der Rest verfällt, eine leere Zeile ergibt `#13`, das Dateiende `#26`. `Sound`/`NoSound` ohne Wirkung. |
| 8 | Strg+C | `pascal run` schreibt `ESC[0m` und einen Zeilenumbruch und endet mit Exit-Code 130, auch während das Programm auf Eingabe wartet. |
| 15 | Dos | Ortszeit über den festen Versatz aus `UTC_OFFSET_MIN`, einmal beim Start gelesen (ein Sommerzeitwechsel während des Laufs verschiebt um eine Stunde). Nur die Attribute `Directory` und `Hidden` (Name mit Punkt) wirken. `SearchRec.Name` und `PathStr` usw. haben 255 Bytes; `*` und `*.*` passen auf alle Namen, `.` und `..` werden nie geliefert, ohne `FindClose` bleibt eine abgebrochene Suche belegt. `FExpand` liefert `/pfad`. `GetEnv` vergleicht erst exakt, dann ohne Groß-/Kleinschreibung (`// TP-ANNAHME`); `DosVersion` ist 5.0; Variablen ohne Namen (`=C:` von cmd.exe) fallen weg. |
| 19 | `PChar`, `Strings` | Erweiterte Syntax von TP 7 immer an. `P - Q` liefert `LongInt` statt `Word`, Längen der Unit `Strings` sind `Integer`. `Write` mit `nil` schreibt nichts; `StrPos` mit leerem `Str2` liefert `nil` (`// TP-ANNAHME`). Literale sind schreibgeschützt (siehe Zeigerprüfung). |
| 19 | Initialisierte Variablen | Global wie Delphi (im Datensegment, beschreibbar), lokal eigene Erweiterung: Der Wert wird bei jedem Aufruf neu gesetzt. Je Deklaration ein Name (Error 911). |

## Ziel, Einbettung und Grenzen

| Etappe | Thema | Entscheidung |
| --- | --- | --- |
| 20 | Ziel `wasip1` | Einziges Ziel ist WASI Preview 1; `wasi` gilt als Alias (`-target wasi`, `"target": "wasi"`, `compiler.TargetWASI`). |
| 23 | Ziel `win32` | Erzeugt eine PE32-`.exe` (x86 mit SSE2, feste Basis 0x400000, ab Windows 2000); der Codegenerator kann die ganze Sprache (Etappe 24), die Laufzeit geht über `kernel32.dll` (Etappe 25). `pascal run` führt `win32` nicht aus. Der Heap reserviert immer 256 MB Adressraum (`{$M}` wertet wie unter `wasip1` nur die Stackgröße aus, sie wird `SizeOfStackReserve`). `PChar`-Literale und VMTs liegen im beschreibbaren Datenabschnitt; Schreibzugriffe darauf fängt wie unter `wasip1` die Prüfung im Code ab. |
| 26 | Laufzeitfehler unter `win32` | Meldung und Exit-Code wie unter `wasip1`; die Meldung schreibt die `.exe` selbst auf die Standardausgabe (wie TP), bei `{$APPTYPE GUI}` in eine `MessageBoxW` (Titel „Error“, `user32.dll` wird erst dann geladen; mit `TPWA_NOMSGBOX=1` in der Umgebung keine Box, für automatische Tests). Ausnahmen von Windows: Zugriffsverletzung und andere 216, Division durch 0 200. Stapelüberlauf (202) prüft der Prolog jeder Routine gegen eine Grenze 64 KB (bei kleinem Stack ein Viertel) vor dem Ende des Stacks; Exit-Prozeduren und Meldung laufen in diesem Rest ohne weitere Prüfung. Reicht das nicht (riesige Frames), fängt der Ausnahmefilter den Überlauf: nur die Meldung, ohne Exit-Prozeduren. Ist ein Debugger angehängt, ruft Windows den Filter nicht; dann meldet der Debugger die Ausnahme. |
| 25 | Konsole ohne VT | Vor Windows 10 (und in alten Konsolen) erscheinen die Escape-Sequenzen der Unit `Crt` roh. |
| 25 | Pfade unter `win32` | Native Windows-Pfade statt des virtuellen Wurzelverzeichnisses von `wasip1`: relativ zum Arbeitsverzeichnis, `/` am Anfang ist die Wurzel des aktuellen Laufwerks, `GetDir` und `FExpand` liefern Windows-Pfade (`C:\…`). `ParamStr(0)` ist der volle Pfad der `.exe`; die Umgebung ist die des Prozesses. `Rename` ersetzt ein vorhandenes Ziel wie unter `wasip1`. `FindFirst` liest das Verzeichnis ganz ein, damit kein offenes Suchhandle `RmDir` verhindert. |
| 25 | GUI-Programme | Mit `{$APPTYPE GUI}` sind `Input` und `Output` nicht geöffnet (`Read` E/A-Fehler 104, `Write` 105), wie in Delphi. Konsolenprogramme schalten beim Start die Konsole auf UTF-8 und, ab Windows 10, auf VT-Sequenzen. |
| 17 | `external` | Wie in BP 7 mit Modulname: `external 'modul' [name 'importname']`, nur auf oberster Ebene (sonst 902). An der Grenze nur einfache Typen (Error 909); Strings, Records, Arrays und Mengen nur als `var`- oder `const`-Parameter (als Adresse), Objekte gar nicht. Ein Import mit zwei verschiedenen Signaturen ist Error 910. In Go stellt `runner.Options.Imports` die Funktionen bereit; `pascal run` stellt keine bereit. Unter `win32` Importe aus DLLs (Etappe 25). |
| 25 | `stdcall`, `cdecl` | Aus Delphi: hinter `external`-Routinen, eigenen Routinen der obersten Ebene (sonst 902) und prozeduralen Typen; Vorgabe für `external` ist `stdcall`. An der Grenze nur einfache Typen (909), ein prozeduraler Typ nur mit Konvention, ein `Comp`-Ergebnis nur bei `external`. Prozedurale Werte nur bei gleicher Konvention zuweisbar (26). Unter `wasip1` ohne Wirkung. |
| 25, 27 | `PWideChar` | Aus Delphi: `^WideChar` mit erweiterter Syntax wie `PChar` in Elementen zu 2 Byte, dazu `StringToWideChar` und `WideCharToString` (UTF-8 ↔ UTF-16, Surrogatpaare). Seit Etappe 27 wie `PChar`: Literale (UTF-16, schreibgeschützt), `WideChar`-Arrays mit String-Anfangswert (Länge in UTF-16-Elementen genau), `Write` (Breite in Zeichen, nicht Bytes) und die Unit `WideStrUtils` mit 21 Routinen nach dem Muster der Unit `Strings` (`W` + Name; Delphis `WideStrUtils` hat einen anderen Umfang, z. B. `WStrAlloc`, aber nicht alle diese Namen; Längen in Elementen als `Integer`). Kein `Read`, keine Typumwandlung eines Literals (`PWideChar('x')`, wie bei `PChar`). |
| 27 | `LongWord`, `Cardinal` | Aus Delphi 4: 32 Bit ohne Vorzeichen, `Cardinal` derselbe Typ. Gemischte Ausdrücke wie Delphi (mit Vorzeichen → `Int64`), aber nicht-negative Konstanten zählen als `LongWord`. `$80000000`..`$FFFFFFFF` sind nur im `LongWord`-Zusammenhang positiv (auch über gefaltete Konstantenausdrücke hinweg), sonst negative `LongInt`-Werte wie in TP (Delphi: immer `Cardinal`). Teilbereiche über `MaxLongInt` haben den Basistyp `LongWord`; ihre Art zählt nach der Untergrenze (`// TP-ANNAHME`). `Trunc`/`Round` liefern weiter `LongInt`, Real-Werte über `MaxLongInt` lassen sich nicht direkt in ein `LongWord` runden. Bestehende Routinen der Laufzeit bleiben bei `LongInt`. |
| 12 | Grenzen | `compiler.Options.Limits` (Voreinstellung, 0 = Voreinstellung, −1 = aus): `MaxDepth` (500) → Error 904; `MaxSourceBytes` (16 MB) und `MaxIncludes` (1000) → 905; `MaxTokens` (2 000 000) → 906; `MaxStaticData` (256 MB) → 49; `MaxStackSize` (256 MB) → bei `{$M}` Error 17. Die Tiefe zählt Anweisungen, Ausdrücke, Typen, typisierte Konstanten und Prozedurblöcke; Ketten wie `a+b+c` zählen je Glied. |
