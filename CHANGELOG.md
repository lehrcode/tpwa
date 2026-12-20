# Changelog

Alle nennenswerten Änderungen an Turbo Pascal WebAssembly (TPWA) stehen in
dieser Datei.

Das Format basiert auf [Keep a Changelog](https://keepachangelog.com/de/1.1.0/),
und dieses Projekt hält sich an [Semantic Versioning](https://semver.org/lang/de/).
Solange die Hauptversion 0 ist, können sich Sprache, Speicherlayout und API
auch in kleineren Versionen inkompatibel ändern; solche Änderungen sind unten
ausdrücklich genannt. Einzelheiten zu jeder Änderung stehen in
[docs/etappen.md](docs/etappen.md) (Etappen) und [docs/abweichungen.md](docs/abweichungen.md).

## [Unreleased]

Etappe 55: Ziel `linux64` – ELF, Syscalls, Laufzeit über eine WASI-Schicht.
Etappe 56: `linux64` – Laufzeitfehler über Signale, `Crt`, `Dos`, Ortszeit.
Etappe 57: Ziel `linux32` (i386).
Etappe 58: Unit `WinDos`.
Etappe 59: Lange Pfade und Dateinamen.
Etappe 60: Ausrichtung von Records – `packed record` und `{$A n}`.
Etappe 61: Unit `CommDlg`, Notepad ohne eigene `external`.

### Hinzugefügt

- Ziel `linux64`: statische ELF-Programme für GNU/Linux auf x86-64, ohne
  libc und ohne Linker, nur mit Aufrufen des Kernels (`pascal build -target
  linux64`, `"target": "linux64"` bei `pascal serve`,
  `compiler.TargetLinux64`). Typen wie `win64`, Laufzeit wie `wasip1`,
  Symbole `GNULINUX`, `LINUX64`, `CPU64`, `CPUX64`, `CPUX86_64`; `external`
  ist dort Error 902. Der Stapel hat die Größe aus `{$M}` unabhängig von
  `ulimit -s`; Schreiben in eine geschlossene Pipe ist Laufzeitfehler 101
  ([docs/abweichungen.md](docs/abweichungen.md)).
- `linux64`: Laufzeitfehler der Hardware (Division durch 0, Zugriffsverletzung,
  Stapelüberlauf) mit Meldung und Exit-Prozeduren wie unter Windows;
  `ReadKey`/`KeyPressed` am Terminal ohne `KEYBOARD_IN` (Raw-Mode, Sondertasten
  aus Escape-Folgen); `Exec`, `DosExitCode`, `DiskFree`/`DiskSize` und
  `DosVersion`; Ortszeit je Zeitpunkt mit Sommerzeit aus `TZ` bzw.
  `/etc/localtime` (TZif und POSIX-Regeln).
- Ziel `linux32`: dasselbe für i386 (ELF32, `-target linux32`,
  `compiler.TargetLinux32`) mit Typen wie `win32`, Symbole `GNULINUX`,
  `LINUX32`, `CPU32`, `CPUX86`; Dateien über 4 GB und Zeiten nach 2038. Auf
  64-Bit-Linux laufen die Programme über die IA32-Emulation des Kernels.
- Unit `WinDos` (TP 7.0): das Gegenstück zu `Dos` mit `PChar` statt
  `string` – `FileSplit`, `FileExpand`, `FileSearch`, `GetCurDir`,
  `SetCurDir`, `CreateDir`, `RemoveDir`, `GetArgCount`, `GetArgStr`,
  `GetEnvVar`, `FindFirst`/`FindNext` mit `TSearchRec` und die übrigen
  Routinen wie in `Dos`, auf allen Zielen (Längen 255,
  [docs/abweichungen.md](docs/abweichungen.md)).
- Lange Pfade auf allen Zielen: Pfade bis 4095 Bytes, unter Windows über
  `MAX_PATH` hinaus ohne Registry-Schalter und Manifest (Präfix `\\?\`).
  `WinDos` liefert Pfade und Namen ganz (`fsPathName` 4095, `fsFileName`
  765); mit `WinDos.SetCurDir` in ein tiefes Verzeichnis gelten relative
  Namen in `Assign`, `Reset`, `Erase`, `Rename`, `ChDir` usw. dort
  ([docs/language.md](docs/language.md#dateien)).
- `packed record` und `packed object` (ohne Füllbytes) sowie die Schalter
  `{$A1}`, `{$A2}`, `{$A4}`, `{$A8}` und `{$ALIGN n}` wie in Delphi: Felder
  liegen an `min(natürlich, n)`, für Strukturen der Windows-Header mit
  `#pragma pack` ([docs/language.md](docs/language.md#ausrichtung-von-records-packed-und-a-n)).
- Unit `CommDlg` für `win32` und `win64`: die Standarddialoge aus
  `comdlg32.dll` (`GetOpenFileNameW`, `GetSaveFileNameW`, `ChooseColorW`,
  `ChooseFontW`, `PrintDlgW`, `PageSetupDlgW`, `FindTextW`, `ReplaceTextW`,
  `GetFileTitleW`, `CommDlgExtendedError`) mit Records, Hook-Typen und
  Konstanten wie im Windows-SDK ([docs/language.md](docs/language.md#commdlg)).
  In der Unit `Windows` neu: `COLORREF`, `WM_INITDIALOG`, `GetParent`,
  `IsDialogMessageW`, `RegisterWindowMessageW`.
- `demos/notepad.pas` nimmt die Dialoge aus `CommDlg` (ohne eigene
  `external`) und kann suchen, weitersuchen (F3) und ersetzen.
- `pascal run -target linux64` bzw. `linux32` startet das Programm unter
  Linux direkt.
- VS-Code-Erweiterung: Aufgaben `build`, `run` und `check` mit Ziel
  (Einstellungen `tpwa.compiler.target` und `tpwa.compiler.path`) und
  Problem-Matcher `$tpwa` für die Compilermeldungen.

### Geändert

- `Seek`, `FilePos`, `FileSize` und `Truncate` rechnen den Versatz in Byte in
  64 Bit: Mit großen Sätzen gehen unter `wasip1` und `linux64` Dateien über
  4 GB (unter Windows weiter bis 2 GB).
- Die Tests für Linux heißen `linux_test.go`, `linux_pty_test.go` und
  `linux_tz_test.go` und laufen für beide Linux-Ziele.
- **Verhalten geändert:** Was nicht in einen `string` passt, wird nicht mehr
  still gekürzt: `GetDir` liefert dann `''` mit `IOResult` 3, `FExpand` und
  `FSearch` `''` mit `DosError` 3; `Dos.FindFirst`/`FindNext` überspringen
  Namen über 255 Bytes. Ein Pfad über 4095 Bytes ist überall Fehler 3.
- **Inkompatibel:** `WinDos.TSearchRec` hat 800 statt 288 Byte, die
  Konstanten `fsPathName` usw. sind 4095 bzw. 765 statt 255.
  `WinDos.DosError` hängt nicht mehr an `Dos.DosError` (die Routinen von
  WinDos setzen nur noch ihren eigenen).
- Unter Windows wird jedes Programm, das Dateien öffnet, rund 2,5 KB größer
  (Auflösen und Umwandeln langer Pfade).
- **Verhalten geändert:** `{$A-}` hatte bisher keine Wirkung und gibt jetzt
  gepackte Records und Objekte (wie in TP 7.0, `{$A1}`). Programme mit
  `{$A-}` bekommen dadurch andere Versätze und Größen, auch in typisierten
  Dateien.

### Behoben

- Eine Unit kann eine Routine ihres Interface implementieren, auch wenn eine
  Unit aus der uses-Liste der Implementation denselben Namen hat (bisher
  Error 59); im Implementation-Teil gehen die eigenen Bezeichner vor, wie in
  TP 7.0.
- `wasip1`: Ein Speicherfehler (WASM-Trap) in einer Exit-Prozedur nach einem
  ersten Laufzeitfehler meldete die Nummer des ersten Fehlers statt 216.

## [0.14.1] - 2026-12-15

Etappe 53: `Char`-Arrays in der Zeigerarithmetik, `{$IFOPT}` mit `Q`, `G` und `Y`.
Etappe 54: `Char`-Arrays als String-Wert und als Wert von `PChar`-Konstanten.

### Hinzugefügt

- Null-basierte `Char`-Arrays als Operand von `+` und `-` wie in Turbo Pascal
  7.0: `P := Buf + 7`, `(Buf + 1)^ := 'x'`, `WriteLn(Buf + 2)` (bisher Error
  26). Mit `WideChar`-Arrays entsteht ein `PWideChar`
  ([docs/language.md](docs/language.md#pchar)).

- `Char`-Arrays bis 255 Elemente gelten wie in Turbo Pascal 7.0 als
  String-Wert: `S := Buf`, `S := Buf + 'x'`, `Buf = 'abc'`, `const`- und
  Wertparameter, `Length`, `Copy`, `Pos`, `Val`, `Assign` usw. (bisher Error
  26, 41 oder 67). Es zählen alle Elemente, auch `#0`. `WideChar`-Arrays ebenso
  als UTF-8 ([docs/language.md](docs/language.md#char-arrays-als-string)).
- `const P: PChar = Buf;`, auch `Buf + 1`, `M[2]`, `R.Name`, in Array- und
  Record-Konstanten und als Anfangswert globaler und lokaler Variablen, ebenso
  mit `PWideChar` (bisher Error 133).

### Geändert

- VS-Code-Extension: Der Code besteht aus ES-Modulen und braucht VS Code ab
  1.100. `lexer.js`, `folding.js` und `formatter.js` laufen auch im Browser,
  ebenso `builtins.js` mit den eingebauten Bezeichnern, aus dem auch die
  Grammatik entsteht.
- VS-Code-Extension: Methoden werden in Deklarationen, Köpfen und Aufrufen
  eingefärbt, Routinen derselben Datei auch beim Aufruf. Neu in der Grammatik
  sind u. a. `Assigned`, `Include`, `Exclude`, `SetTextBuf`, die Typen der Unit
  Dos und die Unit WideStrUtils.

### Behoben

- `{$IFOPT}` kennt `Q`, `G` und `Y` mit den Vorgaben von Turbo Pascal 7.0
  (`Q-`, `G-`, `Y+`); bisher war es Error 17, solange der Schalter nicht
  gesetzt wurde.
- VS-Code-Extension: Lexer und Grammatik unterscheiden Steuerzeichen
  (`const LF = ^J;`) und Zeigertypen (`type P = ^T;`) wie der Compiler.
- VS-Code-Extension: Der Formatierer brauchte bei sehr tiefer Verschachtelung
  quadratische Laufzeit je Zeile.

## [0.14.0] - 2026-12-12

Turbo Pascal 7.0 ist der neue Maßstab (bisher 6.0).
Etappe 45: `case` mit Sprungtabellen.
Etappe 46: `library`/`exports` entfernt, `absolute` auf Variablen, offene
Array-Parameter. Etappe 47: offene String-Parameter. Etappe 48: typisierter
`@`-Operator `{$T+}`. Etappe 49: automatische Dereferenzierung, Objekte, Heap
und Fehlercodes wie Turbo Pascal 7.0. Etappe 50: `P^` mit `Pointer` und
`New(PTyp)`. Etappe 51: Selektoren hinter Klammern, Aufruf über Umwandlungen.
Etappe 52: `SizeOf` als Arraygrenze unter `win64`, mehrere Namen vor `absolute`.

### Hinzugefügt

- `absolute` auf eine Variable wie in Turbo Pascal:
  `Laenge: Byte absolute Text;`, auch auf Parameter, `Result`, `Self`,
  typisierte Konstanten (schreibgeschützt) und Variablen anderer Units
  ([docs/language.md](docs/language.md#variablen-überlagern-absolute)).
  Feste Adressen bleiben Error 902.
- Offene Array-Parameter wie in Turbo Pascal 7.0: `A: array of T` als Wert-,
  `var`- und `const`-Parameter, auch in Methoden und prozeduralen Typen, mit
  `High(A)` und `SizeOf(A)` zur Laufzeit. Zeichenkettenkonstanten passen zu
  `array of Char` und (eigene Erweiterung) `array of WideChar`
  ([docs/language.md](docs/language.md#offene-array-parameter)).
- Offene String-Parameter wie in Turbo Pascal 7.0: `var S: string` und
  `var S: OpenString` nehmen jede String-Variable, `High(S)` ist ihre
  Maximallänge, und Zuweisungen kürzen darauf. Sie gelten immer, ohne
  `{$P+}` ([docs/language.md](docs/language.md#offene-string-parameter)).
  Mit `{$V-}` konnte ein `string[10]` bisher länger als 10 werden.
  `High(S)` eines solchen Parameters ist keine Konstante mehr.
- Typisierter `@`-Operator wie in Turbo Pascal 7.0: Mit `{$T+}` ist `@X` ein
  Zeiger auf den Typ von `X` statt ein `Pointer`, falsche Zuweisungen sind
  Error 26. Der Schalter gilt je Programm oder Unit und muss vor dem
  Deklarationsteil stehen (sonst Error 17,
  [docs/language.md](docs/language.md#schalter)).
- `@@P` liefert die Adresse einer Prozedurvariable (bisher Error 83).
- Automatische Dereferenzierung wie in Delphi und Go: `P.Feld`, `P.Methode`
  und `with P do` gehen bei Zeigern auf Records und Objekte ohne `^`
  ([docs/language.md](docs/language.md#automatische-dereferenzierung)).
- `@Typ.Methode` und `@` auf verschachtelte Routinen liefern wie in Turbo
  Pascal 7.0 einen `Pointer` (bisher ein Fehler).
- Objekttypen mit virtuellen Methoden brauchen keinen Konstruktor mehr;
  Error 913 entfällt.
- `HeapError`: eine eigene Funktion entscheidet, was bei erschöpftem Heap
  geschieht (bisher Error 902,
  [docs/language.md](docs/language.md#heap-erschöpft-heaperror)).
- `Val` und `Read` nehmen Gleitkommazahlen ohne Ziffern vor oder nach dem
  Punkt an (`.5`, `5.`).
- `P^` mit `P: Pointer` wie in Turbo Pascal 7.0: `FillChar(P^, N, 0)`,
  `Move(P^, B, N)`, `Byte(P^) := 1`, an untypisierte Parameter (bisher Error
  65, [docs/language.md](docs/language.md#untypisierte-zeiger-p-mit-pointer)).
  `SizeOf` eines untypisierten Parameters ist 0 (bisher Error 20).
- `P := New(PTyp)` als Funktion ohne Konstruktor.
- `string` als Typname in Ausdrücken: `SizeOf(string)`, `High(string)`,
  `string(X)`.
- Selektoren hinter Klammern und Klammern am Anfang einer Anweisung wie in
  Turbo Pascal: `(P + 1)^ := 'X'`, `(@I)^`, `(R).X`, `(I) := 1`
  ([docs/language.md](docs/language.md#klammern-um-variablen)).
- `TProc(P);` und `I := TFunc(P)` rufen die Routine auf, auf die `P` zeigt
  (bisher nur `TProc(P)()`).
- Mehrere Namen vor `absolute`: `A, B: Word absolute X` (bisher Error 85).

### Entfernt

- **Inkompatibel:** Bibliotheken mit `library` und `exports` (seit 0.10.0,
  nur `wasip1`). TPWA übersetzt wie Turbo Pascal nur noch Programme;
  `library Name;` ist Error 36. Error 916 entfällt.
- **Inkompatibel:** die Go-API dafür: `compiler.Result.Library`,
  `runner.Load`, `runner.Library`, `runner.ExitError` und die Helfer
  `EncodeI32`/`DecodeI32` … `EncodeF64`/`DecodeF64`. Programme laufen wie
  bisher über `runner.Run`.

### Geändert

- Maßstab ist jetzt Turbo Pascal 7.0 statt 6.0; die Dokumentation ist darauf
  umgestellt. Was davon fehlt, steht in
  [docs/abweichungen.md](docs/abweichungen.md#nicht-vorhanden).
- **Inkompatibel:** Das vordefinierte Symbol heißt `VER70` statt `VER60`.
- **Inkompatibel:** `LongInt(TFunc(P))` und `Pointer(TFunc(P))` rufen wie in
  Turbo Pascal die Funktion auf und wandeln ihr Ergebnis um; bisher lieferten
  sie die Adresse (dafür `@TFunc(P)`).
- **Inkompatibel:** Compilerfehler tragen die Nummern und Texte von Turbo
  Pascal 7.0, am Original gemessen, etwa 133 statt 31 (Variable in einem
  Konstantenausdruck), 109 statt 903 (`Break` außerhalb einer Schleife), 44
  statt 3 (unbekanntes Feld), 26 statt 41 (Operanden unverträglicher Typen),
  128/129 statt 17/10 (`{$ELSE}`, `{$ENDIF}`), 17 statt 917 (`{$T}` zu spät).
  Wer `Code` aus der Go-API oder `pascal serve` auswertet, muss die Werte
  prüfen; die Liste steht in
  [docs/language.md](docs/language.md#compilerfehler). 31 und 903 entfallen.
- **Inkompatibel:** E/A-Fehler wie Turbo Pascal 7.0: Lesen und Schreiben einer
  geschlossenen oder nie zugewiesenen Textdatei ist 104 bzw. 105 (bisher 103
  bzw. 102), 102 gibt es nur noch beim Öffnen; `Flush` nach `Reset` ist kein
  Fehler.
- **Inkompatibel:** Laufzeitfehler nennen die Nummer dreistellig
  (`Runtime error 002 at …`), auch in `runner.RuntimeError.Error()`. Exit-Code
  und `RuntimeError.Code` bleiben gleich.
- **Inkompatibel:** Objektzuweisungen lassen das VMT-Feld des Ziels stehen,
  und ein Wertparameter hat immer die VMT seines Parametertyps, wie in Turbo
  Pascal. Bisher behielt die Kopie die VMT des Nachfahren, und virtuelle
  Methoden konnten über das Ende der Variable hinaus lesen und schreiben.
- Das VMT-Feld lokaler Objekte und neuer Blöcke aus `New` steht anfangs auf 0;
  ein virtueller Aufruf ohne Konstruktor ist damit immer Laufzeitfehler 210.
- **Inkompatibel:** `GetMem(P, 0)` setzt `P` auf `nil`, `FreeMem(P, 0)` tut
  nichts.
- `Val` meldet bei zu großen Ganzzahlen dieselbe Stelle wie Turbo Pascal
  (`2147483648`: 11 statt 10).
- `case` mit vier und mehr dicht liegenden Marken springt auf allen Zielen
  über eine Sprungtabelle (`br_table` bzw. eine Tabelle in `.rdata`), statt
  die Marken nacheinander zu vergleichen. An der Bedeutung ändert sich
  nichts. Ein Interpreter mit 40 Befehlen läuft unter `win32` und `win64`
  je nach Programm 1,7- bis 3,8-mal so schnell.

### Behoben

- Unter `win64` waren `array[1..SizeOf(Pointer)]`, `1..Length('abc')` und
  andere Teilbereiche mit 64-Bit-Konstanten Error 29. Jetzt zählt auf allen
  Zielen der Wert der Grenze, der in 32 Bit passen muss.
- Die Umwandlung einer Funktionsvariable in einen anderen prozeduralen Typ
  (`G := TFunc(F)`) rief `F` auf und nahm das Ergebnis als Adresse.

## [0.13.0] - 2026-12-10

Etappe 43: Unit `Crt` – `TextMode`, `LastMode`, Schwarzweiß-Modi und
`NO_COLOR`.
Etappe 44: `ReadKey` und `KeyPressed` über `KEYBOARD_IN` und die
Windows-Konsole.

### Hinzugefügt

- Unit `Crt`: `ReadKey` liest einzelne Tasten ohne Enter und Echo,
  `KeyPressed` kommt hinzu. Die Tasten kommen aus der Datei in der
  Umgebungsvariablen `KEYBOARD_IN` (Bytes eines Terminals im Raw-Mode,
  `$7F` → `#8`, `$00` → `#0#3`, UTF-8-Zeichen als Bytes nacheinander), unter
  `win32`/`win64` sonst aus der Konsole mit Sondertasten wie TP (F1–F12,
  Pfeile, Pos1 … mit Shift, Strg, Alt) oder aus stdin (Pipe, Datei).
- `ReadKey` liefert ein ganzes Zeichen, wo das Ergebnis ein `WideChar` wird
  (`W := ReadKey`, Wertparameter, Vergleich).
- `pascal run` stellt die Tastatur über das Terminal im Raw-Mode bereit
  (Strg+C beendet weiter mit Exit-Code 130); ohne Terminal lesen Tastatur
  und stdin denselben Strom.
- `runner.Options.Keyboard` und `runner.Keyboard`: Tastendrücke für ein
  Programm, als `/.keyboard` mit `KEYBOARD_IN`.
- Test-Harness: `name.keys` liefert die Tastendrücke eines Testprogramms.
- Unit `Crt`: `TextMode(Mode)` setzt die Größe des Terminals über
  `ESC[8;Zeilen;Spaltent` (40/80 Spalten, 25 oder mit `Font8x8` 50 Zeilen),
  setzt die Attribute zurück und löscht den Bildschirm; Konstanten `BW40`,
  `CO40`, `BW80`, `CO80`, `Mono`, `Font8x8`, `C40`, `C80`; Variable
  `LastMode` (Startwert `CO80`).
- Unit `Crt`: keine Farbsequenzen in den Modi `BW40`, `BW80` und `Mono`
  sowie mit der Umgebungsvariablen `NO_COLOR`.

### Geändert

- Die Windows-Testläufe geben `name.env` an die `.exe` weiter und entfernen
  `NO_COLOR` aus der geerbten Umgebung.
- **Inkompatibel:** `ReadKey` liest nicht mehr zeilenweise von stdin. Unter
  `wasip1` braucht es `KEYBOARD_IN` (sonst Laufzeitfehler 1); `pascal run`
  setzt sie selbst. Eigene Hosts stellen die Tastatur über
  `runner.Options.Keyboard` oder eine Datei mit `KEYBOARD_IN` bereit.
- `cmd/pascal` benutzt `golang.org/x/sys` direkt (Terminal unter Unix,
  Konsole unter Windows).

## [0.12.0] - 2026-12-10

Etappe 36: Ziel `win64` – Gerüst, Laufzeit für 64 Bit, Encoder, PE32+.
Etappe 37: Ziel `win64` – vollständiger Codegenerator mit Optimierungen.
Etappe 38: Ziel `win64` – Windows-Schicht der Laufzeit, DLLs, Rückrufe,
Unit `Windows`, Demos.
Etappe 39: Ziel `win64` – Laufzeitfehler, Ausnahmen der CPU, Werkzeuge.
Etappe 40: Ziel `win64` – Registervariablen und weitere
Geschwindigkeitsoptimierungen.
Etappe 41: Schalter `{$O}`, `{$D}` und `{$R}`.
Etappe 42: Unit `Dos` – `Exec`, `DosExitCode`, `SwapVectors`, `DiskFree`,
`DiskSize`, `DosVersion`.

### Hinzugefügt

- Neues Ziel `win64` (`pascal build -target win64`, `compiler.TargetWin64`,
  `"target": "win64"` in `pascal serve`): eine PE32+-`.exe` für x86-64 ab
  Windows 7, ohne Assembler und Linker, mit Unwind-Daten (`.pdata`/`.xdata`)
  für jede Routine. Die ganze Sprache, alle Units samt `Windows`, DLLs,
  Rückrufe, GUI-Programme, Ressourcen und Laufzeitfehler mit Datei, Zeile
  und Routine wie unter `win32`; Demos aus demselben Quelltext. `Integer`
  und `Cardinal` sind dort 64 Bit breit, `LongInt`/`LongWord` bleiben 32
  Bit; Symbole `MSWINDOWS`, `WIN64`, `CPU64`, `CPUX64`, `CPUX86_64`.
  Bibliotheken (`library`) bleiben `wasip1` vorbehalten.
- Codegenerator `win64` mit Wertestapel in Registern, Argumenten direkt in
  den Argumentregistern, Gleitkomma mit SSE2, `Copy`/`Fill` bis 64 Byte
  inline, Registervariablen in `rbx`, `rsi`, `rdi`, `r12`–`r15` (alle
  Ganzzahlbreiten, Zeiger) und `xmm6`–`xmm15` (`Double`) und den übrigen
  Optimierungen von `win32`; Elemente globaler Arrays mit Index in einem
  Befehl. `testdata/bench` gegenüber der ersten Fassung ohne
  Registervariablen: `bubble` 59 %, `sieb` 83 %, `strings` 5 % schneller,
  `.text` rund 5 % kleiner.
- Unter `win64` lässt sich eine ganzzahlige Konstante mit 4 Byte in einen
  Zeiger umwandeln (`Pointer($12345678)`, wie Delphi).
- Bereichsprüfung mit `{$R+}`, `pascal build`/`run`/`check -rangechecks`
  bzw. `compiler.Options.RangeChecks`: Array- und String-Indizes,
  Zuweisungen, Parameter und Ergebnisse mit engerem Ordinaltyp, `Read`,
  `Chr`, `Succ`/`Pred`/`Inc`/`Dec` auf Teilbereiche und Aufzählungen;
  ein Verstoß ist Runtime error 201. Gilt für das ganze Programm (nicht
  örtlich wie in TP), nicht für die Laufzeit.
- `pascal serve -rangechecks` erzwingt die Bereichsprüfung für jede
  Anfrage; ein `{$R-}` in einer Anfrage ist dann Error 917.
- `{$O-}` schaltet die Optimierung ab wie `-noopt`, `{$D-}` die
  Zeilennummern wie `-nolines`. Ein Schalter, der einer Option der
  Kommandozeile widerspricht oder sich nach dem Programmkopf ändert, ist
  Error 917.
- Unit `Dos`: `Exec(Path, CmdLine)` startet unter `win32` und `win64` ein
  Programm und wartet auf sein Ende (`CreateProcessW`); `DosExitCode`
  liefert dessen Exit-Code als `LongInt` mit allen 32 Bit. Unter `wasip1`
  ist `Exec` Laufzeitfehler 1. `SwapVectors` gibt es ohne Wirkung.
- Unit `Dos`: `DiskFree(Drive)` und `DiskSize(Drive)` wie in TP (0 =
  aktuelles Laufwerk, 1 = A: …, −1 für ein Laufwerk, das es nicht gibt), mit
  Ergebnis `Int64`; unter `wasip1` immer −1.
- Dokumentation: [docs/language.md](docs/language.md) fasst `docs/units.md`,
  `docs/objekte.md` und `docs/bibliotheken.md` zusammen, jetzt mit allen
  Direktiven und Schaltern, den vordefinierten Symbolen je Ziel und der
  vollständigen Liste der Compiler- und Laufzeitfehler.

### Geändert

- **Inkompatibel:** `RunError` nimmt wie in TP und Delphi ein `Byte`
  (bisher `Word`), `Halt` ein `LongInt` (bisher jede Ganzzahl), und
  `ExitCode` ist `LongInt` (bisher `Integer`, unter `win64` also 64 Bit):
  `RunError(256)` und `Halt(2147483648)` sind Error 76; mit `{$R+}` prüft
  die Laufzeit das Argument (201).
- **Inkompatibel:** `{$IFOPT O+}` und `{$IFOPT X+}` sind ohne Direktive wahr
  (bisher falsch); `{$O+}` meint nicht mehr Overlay-Code, sondern die
  Optimierung.
- **Inkompatibel:** `win64`: feste Basisadresse `0x400000` wie `win32`
  (bisher `0x140000000`); Code und Daten liegen damit unter 4 GB.
- `Random(N)` mit einem `Int64` oder `QWord` (unter `win64` auch mit
  `Integer`) liefert ein `Int64` und deckt Bereiche bis `High(Int64)` ab;
  bisher wurde `N` auf 32 Bit gekürzt (`Random(4294967296)` war immer 0).
  Bis `High(LongInt)` bleibt die Folge gleich.
- Unit `Dos`: `DosVersion` liefert unter `win32` und `win64` die Version
  von Windows (6.1 = Windows 7, 10.0 = Windows 10 und 11) statt 5.0.
- Windows (`win32` und `win64`): Ausgaben in eine echte Konsole gehen über
  `WriteConsoleW` (UTF-16) statt `WriteFile`; unabhängig von der Codepage,
  unter Windows 7 ohne doppelte Ausgabe. Dateien und Pipes unverändert.
  Programme werden dadurch rund 1 KB größer.
- Windows: Ein Vectored Exception Handler macht aus Ausnahmen der CPU im
  eigenen Code sofort einen Laufzeitfehler, auch in Rückrufen aus dem
  Kernel (`WM_PAINT`), die 64-Bit-Windows 7 sonst verschluckt; Ausnahmen in
  DLLs gehen weiter an deren eigene Behandlung. Nach einem
  Stapelüberlauf bleiben 32 KB für Meldung und Exit (beides ab Windows XP
  bzw. Vista, sonst wie bisher; rund 0,6 KB mehr Code).
- `Trunc`/`Round` mit 64-Bit-`Integer` schneiden ab und brechen außerhalb
  des Bereichs mit Runtime error 207 ab.
- Alle Ziele: `div`/`mod` durch eine Konstante (außer `-1` mit Vorzeichen)
  merkt keine Fehlerstelle mehr vor. `win32`/`win64`: Abbrüche nach einer
  Prüfung (`IOResult`, Bereich) stehen am Ende der Routine, der Normalfall
  fällt durch.
- Dokumentation: `docs/units.md`, `docs/objekte.md` und
  `docs/bibliotheken.md` entfallen (siehe `docs/language.md`); Größen unter
  `win64` berichtigt. `docs/abweichungen.md` verweist auf die Referenz,
  statt die Einzelheiten zu wiederholen.

### Behoben

- Unit `Windows`: `INVALID_HANDLE_VALUE` ist `THandle(-1)` (bisher
  `$FFFFFFFF`, als `LongInt` −1).
- `demos/notepad.pas` übergab Zeiger als `LongInt` an `SendMessageW`.
- VS-Code-Extension: Der Test des Formatierers las noch
  `rtl/win32/windows.pas`; `Exec`, `DosExitCode`, `SwapVectors`,
  `DiskFree` und `DiskSize` werden hervorgehoben.

## [0.11.0] - 2026-12-09

Etappe 32: `{$M}` mit einer bis drei Zahlen, `heapmax` ohne feste Grenze.
Etappe 33: Erste Optimierungen – Fehlerstellen, Sprünge, Befehlsauswahl `win32`.
Etappe 34: Optimierungen II – Stellen über Code-Adressen, Registervariablen,
Schleifen `win32`.
Etappe 35: `QWord`, `Integer`/`Cardinal` plattformabhängig statt `USize`,
`MSWINDOWS`.

### Hinzugefügt

- `pascal build -noopt` bzw. `compiler.Options.NoOptimize` schaltet die
  Optimierungen zur Fehlersuche im Compiler ab.
- `QWord`: 64 Bit ohne Vorzeichen mit Konstanten bis 18446744073709551615,
  gemischten Operanden nach Delphi (mit Vorzeichen → `Int64`, Vergleiche
  mathematisch richtig), `Write`/`Read`/`Str`/`Val`, `for`, `case` und an
  der Grenze zu `external`. `case` geht auch mit `Int64`.
- Symbol `MSWINDOWS` unter `win32`.
- Unit `Windows`: zeigergroße Typen `UINT_PTR`, `ULONG_PTR`, `INT_PTR`,
  `LONG_PTR` (dazu `SIZE_T`), Handles und `WPARAM`/`LPARAM`/`LRESULT`
  darauf aufgebaut; `GetWindowLongPtrW`/`SetWindowLongPtrW`.

### Geändert

- **Inkompatibel:** `USize` entfällt (Error 3); stattdessen `Cardinal`.
  `Integer` und `Cardinal` sind plattformabhängig (auf `wasip1` und `win32`
  wie bisher `LongInt` und `LongWord`, unter dem geplanten `win64` 64 Bit).
  `SizeOf`, `Ofs`, `MemAvail`, `MaxAvail` liefern `Cardinal`, `Length`,
  `Pos`, `Trunc`, `Round` und `P - Q` `Integer`. Meldungen nennen den festen
  Typ `LongInt` statt `Integer`. `HInstance` ist `Cardinal`.
- **Inkompatibel:** Dezimalkonstanten über 9223372036854775807 sind
  `QWord`-Konstanten, über 18446744073709551615 Error 76 (bisher
  Real-Konstanten).
- Kleinerer Code: Fehlerstellen werden nur noch vor Befehlen vorgemerkt, die
  abbrechen können, als eine Nummer statt Datei, Zeile und Routine; der
  Kontrollfluss wird aufgeräumt. Unter `win32` zusätzlich kurze Sprünge,
  Prolog ohne Füllung, bessere Blockreihenfolge und Befehlsauswahl
  (`demos/notepad.pas`: `.text` 37 731 → 24 000 Byte; WASM-Module etwa 17 %
  kleiner).
- **Inkompatibel:** WASM-Module exportieren `__rt_pos` statt `__rt_file`,
  `__rt_line` und `__rt_func`; `tpwa.lines` hat Version 2 mit einer Tabelle
  der Stellen. Betrifft nur eigene Hosts, die diese Werte lesen; `runner`
  versteht beide Fassungen.
- Ein Laufzeitfehler in der Bedingung von `while` oder `until` nennt die
  Zeile der Bedingung statt der zuletzt ausgeführten Anweisung des Rumpfs.
- Schnellere Schleifen unter `win32` (Etappe 34): Laufzeitfehler finden ihre
  Stelle über die Code-Adresse statt über Speicherbefehle im Code, bis zu
  drei Variablen je Routine liegen in Registern (auch Schleifenzähler des
  Hauptprogramms), Schleifen werden rotiert, Werte im Block gemerkt,
  `div`/`mod` durch Konstanten ohne `idiv` (`testdata/bench`: `bubble`
  0,94 → 0,32 s, `sieb` 1,19 → 0,81 s; `demos/notepad.pas`: `.text`
  24 000 → 22 205 Byte, `.rdata` wächst um die Tabelle). Auch mit `-noopt`
  schneller, weil die vorgemerkte Stelle nicht mehr neben den Daten des
  Programms liegt. WASM-Module unverändert.

- **Inkompatibel:** `{$M stack,heapmax}` mit zwei Zahlen setzt jetzt Stack
  und `heapmax` (wie Free Pascal); bis 0.10.0 war die zweite Zahl
  `heapmin`. `{$M stack}` setzt nur die Stackgröße,
  `{$M stack,heapmin,heapmax}` bleibt wie in TP.
- `heapmax` und `heapmin` dürfen bis `High(USize)` gehen (4294967295 auf
  beiden Zielen) statt bis 1,5 GB; größer ist Error 17. Wie viel Heap es
  wirklich gibt, entscheidet die Laufzeit.
- `heapmin` wirkt wie in TP: Der Heap wird beim Start bereitgestellt; ist
  er nicht zu bekommen, endet das Programm vor der ersten Anweisung mit
  `Runtime error 203` (Exit-Code 203).
- `win32`: Die Reserve für den Heap entsteht beim Start; scheitert sie
  (zu großes `heapmax`), wird sie halbiert, bis sie gelingt, aber nicht
  unter `heapmin`.
- Der Compiler übersetzt etwa 40 % schneller und braucht knapp halb so
  viel Speicher: Der Lexer baute für jedes Satzzeichen eine Map neu auf.

### Behoben

- `win32`: Eine gescheiterte Heap-Reserve hinterließ `_HeapBase` = 0.
- Nach dem Aufruf einer `external`-Routine, die in Pascal-Code zurückruft
  (z. B. `DispatchMessageW` → Fensterprozedur), nannte ein folgender
  Laufzeitfehler die Stelle in der Rückrufroutine.

## [0.10.0] - 2026-12-06

Etappe 31: Bibliotheken mit `library` und `exports`, dazu `USize` mit
vorzeichenlosen Adressen, `{$M}`-Heapgrenze und weitere Verbesserungen.

### Hinzugefügt

- Neuer vordefinierter Typ `USize`: plattformabhängiger, vorzeichenloser
  Größentyp (`LongWord` auf 32-Bit-Zielen; im Compiler über `types.Layout`
  mit `Layout64` bereits für 64-Bit-Adressen wie Memory64/AMD64 vorbereitet).
- Vordefinierte bedingte Symbole `CPU32` (auf beiden 32-Bit-Zielen `wasip1`
  und `win32`) und `CPUX86` (nur `win32`).
- `IMAGE_FILE_LARGE_ADDRESS_AWARE` im PE32-Header (`win32`), sowie `SIZE_T`
  in der Unit `Windows`.
- Bibliotheken mit `library` und `exports` (BP 7 / Delphi, Etappe 31, nur
  Ziel `wasip1`): erzeugt einen WASI-Reactor mit `_initialize` statt `_start`
  ([docs/etappen.md](docs/etappen.md), Etappe 31). Unterstützt qualifizierte
  Namen (`[UnitName.]Routine [name 'exportname']`), Mehrfachexport,
  Re-Export von `external`-Routinen und alle einfachen Typen an der Grenze
  (inkl. `Single`, `Comp`, `LongWord`, `LongBool`, `PWideChar`, `var`- und
  strukturierte `const`-Parameter). Neuer Fehler 916 für doppelte, leere
  (`name ''`) und reservierte Exportnamen; `library` unter `win32` ergibt
  Error 902.
- Go-API für Bibliotheken: `compiler.Result.Library`, `runner.Load`,
  `runner.Library` (`Call`, `Memory`, `Exports`, `Close`), `runner.ExitError`
  und Wert-Helfer `EncodeI32`/`DecodeI32` … `EncodeF64`/`DecodeF64`.
  `pascal run` weist Bibliotheken mit Hinweis auf `pascal build` ab.

### Geändert

- **Inkompatibel:** Adressen sind jetzt 32-Bit vorzeichenlos (`USize`):
  `SizeOf`, `Ofs`, `MemAvail`, `MaxAvail`, die Laufzeit (`rtl/system.pas`,
  inkl. `TextRec`/`FileRec`), `Strings` und `WideStrUtils` verwenden
  `USize` für plattformabhängige Längen und Adressen. Der 32-Bit-Heap
  unter `wasip1` reicht bis `$FFFF0000` (knapp 4 GB statt 2 GB); Programme,
  die `MemAvail`/`MaxAvail` in `LongInt` statt `USize` speichern, sollten
  auf `USize` umstellen.
- **Inkompatibel:** `pascal build` legt die Ausgabe wie `go build` im
  aktuellen Verzeichnis an statt neben der Quelldatei
  (`pascal build proj/notepad.pas` erzeugt `./notepad.wasm`).
- **Inkompatibel:** `{$M stack,heapmin,heapmax}` wertet jetzt auch
  `heapmax` aus und begrenzt den Heap unter beiden Zielen wörtlich
  (`{$M 16384,0,655360}` ergibt 640 KB Heap wie unter DOS). Unter `win32`
  bestimmt `heapmax` auch den reservierten Adressraum (sonst 256 MB);
  `heapmin` wird nur geprüft. `MemAvail`/`MaxAvail` zählen unter `win32`
  jetzt nur bis zum Ende der Reserve.
- `pascal build -o datei.exe` ohne `-target` übersetzt für `win32`,
  `-o datei.wasm` für `wasip1`; ein angegebenes `-target` hat Vorrang.

### Behoben

- Vorzeichenlose Adressprüfung (`readOnly` mit `LtU`/`GeU`) und
  Zero-Extension bei `Int64(Pointer)` verhindern falsche Laufzeitfehler 216
  und negative Adresswerte ab `$80000000`.
- Qualifizierte Typnamen aus der System-Unit (`System.PChar`,
  `System.PWideChar`) werden jetzt auch im Interface von `rtl/system.pas`
  gefunden.
- `{$R *.res}` (sowie `{$ICON *}` und `{$MANIFEST *}`) in einer Include-Datei
  setzt jetzt wie in Delphi den Namen (und das Verzeichnis) der Unit bzw. des
  Programms ein statt der Include-Datei.
- `demos/tpwa.manifest` setzt nur noch systemweites DPI-Bewusstsein
  (`<dpiAware>true</dpiAware>` ohne `dpiAwareness`), passend zu
  `demos/notepad.pas`.

## [0.9.0] - 2026-12-04

Etappe 29: `LongBool` und kleine Sprachmittel aus TP 7 und Delphi.
Etappe 30: Ressourcen in der `.exe`.

### Hinzugefügt

- `LongBool` (Delphi): Wahrheitswert mit 4 Byte wie `BOOL` der
  Windows-API, jeder Wert ungleich 0 ist `True`.
- `Exit(Wert)` (Delphi 2009), `Assigned` (BP 7), `Include`/`Exclude`
  (TP 7), Aufzählungen mit festen Werten (`(Rot = 1, Gruen, Blau = 4)`,
  Delphi 6).
- Unit `Windows`: `IsWindow`, `IsWindowVisible`, `EnumWindows`, `GetDC`,
  `ReleaseDC`, `GetDeviceCaps`, `GetVersion`, `LoadLibraryW`,
  `FreeLibrary`, `GetProcAddress`, `MulDiv`.
- Ressourcen unter `win32`: `{$R datei}`/`{$RESOURCE datei}` bindet
  32-Bit-`.res`-Dateien ein (wie Delphi, auch `{$R *.res}`), `{$ICON datei}`
  ein Programmsymbol (`MAINICON`) aus einer `.ico`-Datei und
  `{$MANIFEST datei}` ein Anwendungsmanifest (beides eigene Erweiterungen).
  Unter `wasip1` werden die Direktiven übergangen. Neue Fehler 914
  (ungültige Ressourcendatei) und 915 (doppelte Ressource), neue Grenze
  `compiler.Limits.MaxResourceBytes`.
- `{$INCLUDE datei}` als lange Form von `{$I datei}`; Dateinamen mit
  Leerzeichen in Hochkommas.
- `HInstance` (Delphi) in der System-Unit unter `win32`; Unit `Windows`:
  `LoadImageW`, `DestroyIcon`, `LoadStringW`, `FindResourceW`,
  `LoadResource`, `LockResource`, `SizeofResource`, `RT_*`.
- `pascal serve`: Feld `binaryFiles` für binäre Dateien (Base64).
- `demos/notepad.pas` und `demos/fenster.pas` bringen Symbol
  (`demos/tpwa.ico`) und Manifest (`demos/tpwa.manifest`: DPI-bewusst,
  Common Controls 6) mit; Notepad skaliert Schrift und Fenstergröße nach
  den DPI des Bildschirms.

### Geändert

- **Inkompatibel:** In der Unit `Windows` ist `BOOL` jetzt `LongBool` statt
  `LongInt`: `if not ShowWindow(…)`, `InvalidateRect(W, nil, True)`;
  Vergleiche wie `SetWindowTextW(…) <> 0` übersetzen nicht mehr.
  `GetMessageW` liefert weiter `LongInt`.
- `Boolean`-Ergebnisse externer Funktionen und `Boolean`-Parameter eigener
  `stdcall`/`cdecl`-Routinen zählen nur das unterste Byte (wie `bool` in C).

### Behoben

- Der Compiler als WASM-Modul (`pascal` unter wasmtime oder wazero) fand
  `{$I}`-Dateien und Units neben dem Programm nicht, weil sich die Wurzel
  unter WASI nicht auflisten lässt.

## [0.8.0] - 2026-12-02

Etappe 28: leere Klammern `()` und Unit `Windows`.

### Hinzugefügt

- Leere Klammern wie in Delphi: `procedure P();`, `P()`, `X := F()`,
  `Obj.M()`, `New(P, Init())`, `WriteLn()`, prozedurale Typen
  `procedure()`; mit `()` wird immer aufgerufen (`PV := GetProc()`).
- Unit `Windows` (nur beim Ziel `win32`): Fenster und Nachrichten,
  Menüs, Schriften, Dateien und UTF-8/UTF-16-Umwandlung der Windows-API,
  nur `…W`-Namen. `demos/fenster.pas` und `demos/notepad.pas` benutzen sie.

## [0.7.0] - 2026-12-01

Etappen 23 bis 26: Ziel `win32` – `.exe` aus der ganzen Sprache mit
Windows-Laufzeit, DLL-Aufrufen, Rückrufen und Laufzeitfehlermeldungen.
Etappe 27: `PWideChar` wie `PChar`, `LongWord`/`Cardinal`, `Integer` =
`LongInt`.

### Hinzugefügt

- `LongWord` und `Cardinal` (Delphi): 32 Bit ohne Vorzeichen mit den
  Mischregeln von Delphi; `$80000000`..`$FFFFFFFF` sind im
  `LongWord`-Zusammenhang positiv.
- `PWideChar` wie `PChar`: Literale (`MessageBoxW(0, 'Text', 'Titel', 0)`),
  `WideChar`-Arrays mit String-Anfangswert, `Write`, und die neue Unit
  `WideStrUtils` (`WStrLen`, `WStrCopy`, … – 21 Routinen).
- Ziel `win32` (`compiler.TargetWin32`, `pascal build -target win32`,
  `"target": "win32"` bei `pascal serve` mit dem Feld `exe`): eigener
  x86-Codegenerator (Registerzuteilung über einen Wertestapel, `Int64` auf
  Registerpaaren, Gleitkomma und Mengen mit SSE2) und PE32-Schreiber ohne
  externe Werkzeuge. Prozedurale Werte sind dort Code-Adressen. Die
  Laufzeit geht über `kernel32.dll` (Dateien und Verzeichnisse mit
  nativen Pfaden, Uhr und Zeitzone, Argumente, Umgebung, Konsole in UTF-8
  mit VT-Sequenzen). Laufzeitfehler melden sich wie unter `wasip1`
  (Exit-Prozeduren, `Runtime error NNN at datei.pas(zeile) in Routine`),
  auch für Ausnahmen von Windows; GUI-Programme zeigen die Meldung in einer
  Meldungsbox. Beispiel mit Fenster: `demos/fenster.pas`.
- `stdcall` und `cdecl` (Delphi) hinter `external`-Routinen, eigenen
  Routinen und prozeduralen Typen: unter `win32` Aufrufe in beliebige DLLs
  und Rückrufe aus der Windows-API oder C-Bibliotheken; unter `wasip1` ohne
  Wirkung.
- `PWideChar` mit erweiterter Syntax, `StringToWideChar` und
  `WideCharToString` (Delphi) unter beiden Zielen.
- `{$APPTYPE GUI}`: `Input` und `Output` sind nicht geöffnet (E/A-Fehler
  104/105) wie in Delphi.
- `{$APPTYPE CONSOLE|GUI}` wie in Delphi (PE-Subsystem; unter `wasip1` ohne
  Wirkung).
- Vordefiniertes Symbol `WIN32` beim Ziel `win32`.

### Geändert

- `Integer` und `LongInt` sind derselbe Typ (wie Delphi): ein `Integer` geht
  als Argument für einen `var`-Parameter vom Typ `LongInt` und umgekehrt.
  Meldungen nennen den Typ `Integer`.

## [0.6.0] - 2026-11-30

Etappe 22: Objekte im Stil von Turbo Pascal 5.5/6.0. Etappe 22a:
Kompatibilität mit Turbo Pascal 6.0; TPWA ist jetzt ein Compiler für
Turbo Pascal 6.0.

### Hinzugefügt

- `SetTextBuf(F, Puffer [, Größe])` für einen eigenen Puffer einer
  Textdatei; `TextRec`, `FileRec`, `TextBuf` und `fmClosed`, `fmInput`,
  `fmOutput`, `fmInOut` in der Unit Dos.
- `{$V-}`: Ein `var`-Parameter vom Typ String nimmt jede String-Variable.
- Error 902 statt eines Folgefehlers für `far`, `near`, `assembler` und die
  `asm`-Anweisung (bewusst nicht unterstützt).

- Objekte wie in Turbo Pascal 5.5 ([docs/objekte.md](docs/language.md#objekte)):
  `object`-Typen mit Einfachvererbung, statischen und virtuellen Methoden,
  Konstruktoren und Destruktoren, `Self`, `New(P, Init(…))`,
  `P := New(PTyp, Init(…))`, `Dispose(P, Done)` mit polymorpher Größe,
  `TypeOf` und `SizeOf` aus der VMT, typisierte Konstanten und
  initialisierte Variablen von Objekttypen. Dazu `inherited`, `private`
  und `Fail` aus TP 6.0 und `public` aus TP 7.
- Runtime error 210 bei einem virtuellen Aufruf ohne Konstruktor (immer
  geprüft). Compilerfehler 147–154 wie TP, neu 912 (Sichtbarkeit einer
  virtuellen Methode verringert) und 913 (virtuelle Methoden ohne
  Konstruktor).
- Virtuelle Methoden eines Typs, dessen Konstruktor nie aufgerufen wird,
  kommen nicht ins Modul.

### Geändert

- `Fail`, `TypeOf` und `SetTextBuf` sind vordefinierte Bezeichner der
  System-Unit.
- **Inkompatibel:** Das vordefinierte Symbol heißt `VER60` statt `VER50`.
- `SizeOf(Text)` ist 536 statt 528 Byte.
- `docs/abweichungen.md` ist nach Themen gegliedert und beschreibt nur
  noch den aktuellen Stand gegenüber Turbo Pascal 6.0.

## [0.5.0] - 2026-11-29

Etappe 20: Nur noch das Ziel `wasip1` (WASI Preview 1, wie `GOOS=wasip1`).
Das Ziel `gojs` entfällt samt Browser-Demo, Browser-Compiler (`cmd/pascaljs`),
Verzeichnis `web/` und den Node-Werkzeugen. Etappe 21: Der Scheduler
entfällt; Eingabe, `Delay` und `Halt` sind gewöhnliche Aufrufe, die Module
werden kleiner und Ausgaben schneller. Die Sprache ändert sich nicht.

### Geändert

- **Inkompatibel:** Das Ziel heißt `wasip1`. Der alte Name `wasi` bleibt als
  Alias: CLI `-target wasi`, `"target": "wasi"` bei `pascal serve`,
  `compiler.TargetWASI` als veraltetes Alias von `TargetWASIP1` in der
  Go-API. `gojs` ist ein unbekanntes Ziel (CLI Exit-Code 2 mit „unbekanntes
  Ziel“, `serve` antwortet „unbekanntes target“).
- **Inkompatibel:** Das vordefinierte bedingte Symbol heißt `WASIP1`;
  `WASI` und `GOJS` werden nicht mehr definiert, `{$IFDEF WASI}` in
  vorhandenen Programmen greift also nicht mehr.
- **Inkompatibel:** Das Importmodul `gojs` ist nicht mehr reserviert;
  `external 'gojs' name 'x'` ist ein normaler Host-Import wie jedes andere
  Modul (`runner.Options.Imports`).
- Entfernt: `web/` (Demo, `loader.js`, `wasm_exec.js`, `terminal.js`,
  Node-Werkzeuge, Beispiele), `cmd/pascaljs`, die Tests `TestProgramsGoJS`,
  `TestGoJSWithoutFiles` und `TestWebCompiler`, die Markierung `name.wasi`
  in `testdata/`. `pascal build -target gojs` endet mit Exit-Code 2.
- **Inkompatibel (Modul-Schnittstelle):** Der Scheduler ist entfernt
  (Etappe 21). `_start` ist das Hauptprogramm ohne Treiberschleife, `_exit`
  ruft die Exit-Prozeduren direkt auf; die Exporte `__sched_state`,
  `__sched_reason`, `__sched_arg` und `__sched_resume` gibt es nicht mehr.
  `Read` und `Delay` blockieren in `fd_read` bzw. `poll_oneoff`, `Halt`
  endet über `proc_exit`; es gibt keine neuen WASI-Importe. Ein Host, der
  beim Warten weiterarbeiten will, hält das Programm selbst an (z. B. mit
  JSPI). `_exit`, `__rt_*`, `tpwa.lines` und die Kodierung des Exit-Codes
  bleiben gleich.
- Module sind ohne Scheduler etwa 28 % kleiner (Testprogramme, Hallo-Welt
  4,5 → 2,6 KB); Programme mit viel Konsolenausgabe laufen etwa 19 %
  schneller, weil `Write` nicht mehr die Uhr liest und keine Routine mehr
  als Dispatch-Schleife mit allen Variablen im Frame übersetzt wird.

### Behoben

- `for C in S` mit `WideChar`-Laufvariable in einer Routine ohne Ein- und
  Ausgabe ergab den internen Fehler „Variable … liegt nicht im Speicher“
  (seit Etappe 14): Ein Hilfswert, dessen Adresse genommen wird, liegt
  jetzt im Frame.

### Hinzugefügt

- VS-Code-Extension mit Syntax-Highlighting für den TPWA-Dialekt
  (`vscode/`, Sprache `tpwa-pascal` für `.pas`/`.inc`).

## [0.4.0] - 2026-11-29

Das Projekt heißt jetzt Turbo Pascal WebAssembly (TPWA). Etappe 17:
`Int64`, `external` und eine Laufzeit ohne fest eingebaute WASI-Aufrufe.
Etappe 18: ungenutzter Code fällt weg. Etappe 19: `PChar`, Unit `Strings`
und initialisierte Variablen.

### Hinzugefügt

- `PChar` mit der erweiterten Syntax von TP 7 (Literale und null-basierte
  `Char`-Arrays an `PChar`, `P[I]`, `P + N`, `P - Q`, `Inc`/`Dec`, `Write`)
  und die Unit `Strings` mit allen 21 Routinen (Längen als `Integer`).
  `PChar`-Literale sind schreibgeschützt (Runtime error 216).
- Initialisierte Variablen: `var A: Integer = 5;` global wie Delphi, lokal
  bei jedem Aufruf neu (eigene Erweiterung); Error 911 bei mehreren Namen.
- Typ `Int64` (aus Delphi 4): 64-Bit-Arithmetik, sobald ein Operand `Int64`
  ist; `Write`, `Read`, `Str`, `Val`, `file of Int64`, `for`-Schleifen.
  Hexkonstanten mit 9 bis 16 Ziffern sind `Int64`.
- `external 'modul' [name 'importname']` für Host-Funktionen (Ziel WASI),
  in Go über `runner.Options.Imports` und `runner.Memory`; fehlende
  Importe meldet `runner.Run` vor dem Start. Neue Fehler 909 (Typ an der
  Grenze nicht erlaubt) und 910 (widersprüchlicher Import).

### Geändert

- **Inkompatibel:** Umbenennung von WasmPascal in Turbo Pascal WebAssembly
  (TPWA). Go-Modul `github.com/lehrcode/tpwa` statt
  `github.com/lehrcode/wasmpascal`; vordefiniertes Symbol `TPWA` statt
  `WASMPASCAL`; die Ortszeit kommt aus `UTC_OFFSET_MIN` statt
  `WASMPASCAL_UTC_OFFSET`; Custom Section `tpwa.lines` statt
  `wasmpascal.lines`; im Browser und in Node.js heißen die Objekte `Tpwa`
  und `TpwaTerminal` statt `WasmPascal` und `WasmPascalTerminal`; Error 902
  lautet „Not supported by TPWA“.
- **Inkompatibel:** Module enthalten nur noch die Routinen, die das Programm
  erreicht (Wurzeln: Hauptprogramm, die Laufzeitroutinen des Codegenerators
  und jede Routine der Funktionstabelle). „Hallo Welt“ schrumpft dadurch von
  33,4 KB auf 4,5 KB und importiert keine `path_*`-WASI-Aufrufe mehr; mit
  `uses Crt, Dos` 42,5 KB auf 10,1 KB. Ungenutzte `external`-Deklarationen
  erscheinen nicht als Importe. Die Typprüfung bleibt vollständig: Fehler in
  ungenutzten Routinen werden weiterhin gemeldet. Globale Variablen und
  typisierte Konstanten bleiben im Modul.
- **Inkompatibel:** `FreeMem` und `Dispose` mit einer Adresse außerhalb des
  Heaps ergeben Runtime error 204; jedes Schreiben über einen Zeiger in die
  freie Seite 0 ergibt 216 (bisher nur bei `nil`).
- **Inkompatibel:** Dezimalkonstanten über `MaxLongInt` sind `Int64` statt
  Real (`3000000000` ist eine Ganzzahl; als `LongInt` zugewiesen Error 76).
- **Inkompatibel:** `Comp` wird wie in TP als 64-Bit-Ganzzahl gespeichert
  und beim Speichern gerundet (`C := 1.5` ergibt 2, `C := 2.5` ergibt 2);
  Records und Dateien mit `Comp` haben das Layout von TP.
- Die Laufzeit deklariert ihre WASI- und `gojs`-Aufrufe selbst mit
  `external`; die fest eingebauten Intrinsics dafür sind entfernt.
- Interne Bezeichner der Laufzeit (`rtl/*.pas`) und der Go-Tests sind
  englisch; neue Arbeitsregel: Bezeichner englisch, Kommentare und Doku
  deutsch. Gemeinsame Hilfsroutinen stehen einmal in der System-Unit
  (`_LastSep`, `_KindFile` usw.), doppelter Code in `system.pas` und
  `dos.pas` ist zusammengefasst. Das Verhalten ändert sich nicht.

### Behoben

- `pascal run` (und `runner.Run` allgemein) brach unter `cmd.exe` mit
  `runner: environ invalid: empty key` ab, bevor das Programm lief: Die von
  cmd.exe vererbten versteckten Variablen (`=C:` usw.) ergaben beim Aufteilen
  am ersten `=` einen leeren Namen, den wazero ablehnt. `runner.Options.Env`
  überspringt namense-lose Einträge jetzt; WASI kann solche Namen nicht
  darstellen (siehe [docs/abweichungen.md](docs/abweichungen.md)).

## [0.3.0] - 2026-11-27

Etappen 15 und 16: Sprachumfang von Turbo Pascal 5.0 mit prozeduralen Typen
und Exit-Prozeduren, Unit `Dos` erweitert, Ortszeit.

### Hinzugefügt

- Prozedurale Typen wie in TP 5.0: `type TFunc = function(X: Real): Real;`,
  Prozedur- und Funktionsvariablen, Funktionsparameter, Arrays, Records und
  typisierte Konstanten mit Routinen, `@Routine`, `@P = nil`, `TProc(Ptr)`.
  Zuweisbar sind Routinen der obersten Ebene; Aufrufe über `nil` ergeben
  Runtime error 216. Indirekt aufgerufene Routinen dürfen anhalten
  (`ReadLn`, `Delay`).
- `ExitProc`, `ErrorAddr` und verkettete Exit-Prozeduren wie in TP: am
  Programmende, nach `Halt` und nach jedem Laufzeitfehler, auch nach
  WASM-Traps. Eine Exit-Prozedur kann die Meldung „Runtime error …“
  unterdrücken (`ErrorAddr := nil`) und `ExitCode` ändern. Dafür exportiert
  jedes Modul `_exit`, das `runner` und `web/loader.js` nach einem Trap
  rufen.
- `RunError[(Code)]` (aus TP 5.0).
- `{$A+}`/`{$A-}` wird angenommen (ohne Wirkung auf die Ausrichtung).
- Unit `Dos`: `GetFAttr`, `GetFTime`, `FindFirst`, `FindNext`, `PackTime`,
  `UnpackTime` (aus TP 4.0) sowie `FExpand`, `FSplit`, `FSearch`, `GetEnv`,
  `EnvCount`, `EnvStr` und `DosVersion` (aus TP 5.0); Typen `SearchRec`,
  `DateTime`, `PathStr`, `DirStr`, `NameStr`, `ExtStr`, die
  Attributkonstanten und `DosError`. Nur die Attribute `Directory` und
  `Hidden` (Name mit Punkt am Anfang) haben eine Wirkung.
- Umgebungsvariablen für Programme: `runner.Options.Env`, Option `env` in
  `web/loader.js`, `node-run.js --env`/`--setenv`; `pascal run` gibt die
  Umgebung des Rechners weiter.
- Datei-Host des Loaders: `readdirSync` und `mtimeMs` (für `FindFirst` und
  Dateizeiten unter `gojs`).

### Geändert

- **Inkompatibel:** Das vordefinierte Symbol heißt `VER50` statt `VER40`.
- Die Dokumentation nennt Turbo Pascal 5.0 als Sprachumfang; der Hinweis
  „ohne OOP“ entfällt (Objekte kamen erst mit TP 5.5).
- Das Programmende wirkt wie `Halt(0)` und läuft über die Exit-Prozeduren;
  unter WASI endet ein Programm dadurch immer über `proc_exit`.
- Der Aufruf einer Variable ohne prozeduralen Typ (`I(1)`) ergibt Error 142
  statt 143; `@` auf eine verschachtelte Routine ergibt Error 143 statt 83.
- `GetDate`, `GetTime` und Dateizeiten liefern Ortszeit statt UTC, wenn
  `WASMPASCAL_UTC_OFFSET` gesetzt ist (`pascal run` und der Browser setzen
  sie). Der Versatz gilt für den ganzen Lauf.

### Behoben

- `GetTime` lieferte bei manchen Bruchteilen einer Sekunde (z. B. 0,25 s)
  einen Hundertstel zu wenig.

## [0.2.0] - 2026-11-26

Etappe 14: Unicode-Zeichen als Wert, 16-Bit-Ganzzahlen wie in TP und
Prüfungen der Zeichen im Quelltext.

### Hinzugefügt

- Typ `WideChar` (aus Delphi 2.0): ein Unicode-Zeichen bis U+FFFF, 2 Byte,
  Ordinaltyp ohne Arithmetik. Ein Literal mit genau einem Zeichen (`'ä'`,
  `'€'`) gilt dort als `WideChar`, wo eines erwartet wird; gegenüber einem
  `WideChar` wird ordinal verglichen. Als String eingesetzt (Zuweisung, `+`,
  Vergleich mit Strings, `Length`, `Pos`, …) wird ein `WideChar` zu UTF-8.
- `#n` von 256 bis 65535 ist eine `WideChar`-Konstante (`#$20AC` = `'€'`);
  in einer Folge wie `'x'#$20AC` wird das Zeichen als UTF-8 eingesetzt.
- `Read`, `Write` (Breite in Zeichen) und `file of WideChar` für `WideChar`.
- `for … in` mit einer `WideChar`-Laufvariable läuft über die Zeichen eines
  Strings statt über die Bytes (eigene Erweiterung).
- UTF-8-Routinen in der System-Unit: `UTF8Length`, `UTF8Next`, `UTF8Index`
  und `UTF8Copy`. Ungültige Bytefolgen werden nach der Unicode-Empfehlung zu
  `#$FFFD`.
- Typ `SmallInt` (16 Bit mit Vorzeichen, 2 Byte).

### Geändert

- **Inkompatibel:** `Word` belegt wie in TP 2 Byte statt 4, und jede
  Zuweisung kürzt auf 16 Bit: `65535 + 1` ergibt jetzt 0 statt 65536.
  `SizeOf(Word)` ist 2; Records und typisierte Dateien mit `Word`-Feldern
  haben dadurch das Layout von TP.
- **Inkompatibel:** Teilbereiche und Aufzählungen belegen wie in TP 1, 2 oder
  4 Byte (bisher 1 oder 4): `1000..1100` hat jetzt 2 Byte, eine Aufzählung
  mit 300 Werten ebenfalls.
- **Inkompatibel:** Steuerzeichen (U+0000–U+001F außer Tabulator) und
  Noncharacters direkt in einem String-Literal ergeben Error 907; über `#n`
  und `^X` bleiben Steuerzeichen erreichbar (`#27'[34m'`, `'Zeile'#10`).
  Alte Quelltexte mit einem rohen ESC im String müssen auf `#27` umgestellt
  werden.
- `#n` über 255 ist kein Fehler mehr; `#n` über 65535, Surrogate
  (`#$D800`..`#$DFFF`) und Noncharacters (`#$FFFE`, `#$FFFF`,
  `#$FDD0`..`#$FDEF`) ergeben Error 76.

### Sicherheit

- Bidi-Steuerzeichen (U+202A–U+202E, U+2066–U+2069) ergeben im ganzen
  Quelltext Error 908, auch in Kommentaren und eingebundenen Dateien. Mit
  ihnen kann ein Editor Quelltext anders anzeigen, als er übersetzt wird
  („Trojan Source“, CVE-2021-42574).

## [0.1.0] - 2026-11-25

Erste Version: Etappen 0 bis 13.

### Hinzugefügt

- Compiler für Turbo Pascal 4.0 ohne OOP nach WebAssembly, geschrieben in Go:
  Units, Records mit Varianten, Aufzählungen, Teilbereiche, Mengen, Zeiger,
  ShortStrings, typisierte und untypisierte Dateien, verschachtelte
  Prozeduren, `goto`. Erweiterungen aus TP 7 und Delphi: `Result`,
  `Break`/`Continue`, `Low`/`High`, `const`-Parameter, `for … in`,
  Funktionsaufrufe als Anweisung, Record- und Array-Ergebnisse.
- Laufzeit in Pascal: Units `System`, `Crt` (Farben über ANSI, `ClrScr`,
  `GotoXY`, `Delay`, `ReadKey` zeilenweise) und `Dos` (Datum, Uhrzeit);
  Laufzeitfehler als `Runtime error NNN at datei.pas(zeile) in Prozedur`.
- Ziele WASI (Preview 1) und `gojs` (Schnittstelle von `GOOS=js`, mit
  `web/wasm_exec.js` und `web/loader.js`); ein Scheduler hält Programme bei
  Eingaben, `Delay` und langen Ausgaben an, damit der Browser bedienbar
  bleibt. Dateien und Verzeichnisse unter beiden Zielen, unter `gojs` über
  einen Datei-Host des Loaders.
- Kommandozeile `pascal` mit `build`, `run`, `check` und `serve`
  (Compiler-Server mit JSON-Zeilen).
- Go-API: Paket `compiler` (nur Standardbibliothek, baut auch für `GOOS=js`
  und `GOOS=wasip1`) mit einstellbaren Grenzen (`compiler.Limits`) für
  Quelltexte aus fremder Hand, Paket `runner` (wazero).
- Compiler als WebAssembly im Browser (`pascalCompile`), Demo-Seite mit
  Editor und Terminal, Node.js-Werkzeuge `node-compile.js` und `node-run.js`.
- Dokumentation: README, Referenz der Units (`docs/units.md`), Abweichungen
  von TP (`docs/abweichungen.md`), MIT-Lizenz.

[Unreleased]: https://github.com/lehrcode/tpwa/compare/v0.14.1...HEAD
[0.14.1]: https://github.com/lehrcode/tpwa/compare/v0.14.0...v0.14.1
[0.14.0]: https://github.com/lehrcode/tpwa/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/lehrcode/tpwa/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/lehrcode/tpwa/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/lehrcode/tpwa/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/lehrcode/tpwa/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/lehrcode/tpwa/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/lehrcode/tpwa/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/lehrcode/tpwa/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/lehrcode/tpwa/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/lehrcode/tpwa/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/lehrcode/tpwa/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/lehrcode/tpwa/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/lehrcode/tpwa/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/lehrcode/tpwa/releases/tag/v0.1.0
