# Erledigte Etappen von Turbo Pascal WebAssembly (TPWA)

Archiv aus [PLAN.md](../PLAN.md): jede abgeschlossene Etappe mit Ziel,
Entscheidungen, Umsetzungsnotizen und Tests, unverändert übernommen. Die
allgemeinen Abschnitte von `PLAN.md` (Rahmenbedingungen, Architektur,
Typabbildung) und [abweichungen.md](abweichungen.md) beschreiben den
aktuellen Stand; spätere Etappen können frühere Festlegungen ändern.

## Etappe 0: Gerüst ✅

- Go-Modul `github.com/lehrcode/wasmpascal`, Verzeichnisstruktur, `cmd/pascal` mit leeren Unterbefehlen `build`, `run`, `check`. Die CLI nutzt nur die öffentliche API; deren Signaturen aus dem Abschnitt Go-API sind als Stubs angelegt.
- Test-Harness: für jede `testdata/**/*.pas` kompilieren, ausführen, stdout mit `*.out` vergleichen; `*.err` für erwartete Compilerfehler. Flag `-update` schreibt erwartete Ausgaben neu.
- **Fertig, wenn:** `go test ./...` und `go vet ./...` grün sind und `GOOS=wasip1 GOARCH=wasm go build ./compiler/...` sowie `GOOS=js GOARCH=wasm go build ./compiler/...` bauen.
- *Erledigt (Nov 24, 2026).* Entscheidungen: Testfall = `*.pas` mit `*.out` oder `*.err` (Units/Includes ohne beides werden übersprungen), optional `*.in` als Eingabe; stdout und stderr landen gemeinsam in `*.out`, Laufzeitfehler als eigene Zeile, Exit-Code ≠ 0 als `[Exit-Code N]`. `runner.Options.Args` ist wie `os.Args` aufgebaut (`Args[0]` = `ParamStr(0)`). Die CLI übergibt Hostdateien über ein `os.DirFS` auf die Laufwerkswurzel. Handkodierte Test-Module liegen in `internal/wasmtest`.

## Etappe 1: Lexer und Quelltext ✅

- Alle Tokens von TP 4.0 plus die reservierten Wörter object, constructor, destructor, inherited, Bezeichner case-insensitive, Kommentare `{ }` und `(* *)`, Zeichenkonstanten `#65`, `^M`, `$FF`, Strings mit `''`.
- Direktiven-Präprozessor (`{$I}`, `{$DEFINE}`, `{$IFDEF}` ...), Positionsangaben mit Datei, Zeile, Spalte. Prüfung auf gültiges UTF-8, BOM überspringen, Bezeichner nur ASCII.
- **Fertig, wenn:** Tabellengetriebene Lexer-Tests für alle Token-Arten bestehen.
- *Erledigt (Nov 24, 2026).* Pakete `source` (Positionen, Fehler, Loader mit DOS-artiger Dateisuche, Symbole und Bedingungsstapel) und `lexer` (Tokens, Direktiven, Includes). `^C` ist kontextabhängig: Der Parser schaltet mit `Lexer.SetTypeMode` an Typstellen auf Zeiger um. `{$I+/-}` steht als `Token.IOChecks` an jedem Token, `{$M}` über `Lexer.StackSize`. `compiler.Check`/`Compile` zerlegen bereits in Tokens und melden Lexerfehler; Golden-Tests dazu in `testdata/lexer/`. Einzelentscheidungen in `docs/abweichungen.md`.

## Etappe 2: Parser und AST ✅

- Vollständige Grammatik von TP 4.0: `program`, `unit` (interface/implementation/Initialisierung), `uses`, `const` (auch typisiert), `type`, `var`, Prozeduren/Funktionen inkl. `forward`, alle Anweisungen, `with`, `case` mit Bereichen und `else`.
- `goto`/`label` werden vollständig geparst. Bis Etappe 8 meldet die Typprüfung „goto noch nicht unterstützt“.
- Ein AST-Printer für Golden-Tests. Dazu die Syntax der Erweiterungen: const-Parameter und for-in.
- **Fertig, wenn:** Mindestens 30 Parser-Golden-Tests bestehen, darunter typische Programme aus TP-Lehrbüchern (selbst geschrieben).
- *Erledigt (Nov 24, 2026).* Paket `ast` mit S-Ausdruck-Printer (`ast.Sprint`), Paket `parser` (Recursive Descent, Abbruch per Panic/Recover beim ersten Fehler). 37 Golden-Tests in `compiler/internal/parser/testdata/` (`go test ./compiler/internal/parser -update`), dazu Tabellen für Fehler und Sonderfälle sowie Fehler-Golden-Tests in `testdata/parser/`. Namensauflösung (Recordfeld oder `Unit.Name`, Aufruf oder Typumwandlung) bleibt der Typprüfung überlassen. `{$I-}` steht als `IOChecks` an jeder Anweisung.

## Etappe 3: Typprüfung ✅

- Scopes, Symboltabellen, alle Typen aus der Typabbildung, Typverträglichkeit und Zuweisungskompatibilität, Konstantenauswertung, Typumwandlungen `T(x)`.
- Standardprozeduren und -funktionen als eingebaute Symbole: `Write`/`WriteLn`/`Read`/`ReadLn` mit Formatangaben, `Inc`, `Dec`, `Ord`, `Chr`, `Succ`, `Pred`, `Low`/`High` (Erweiterung aus TP 7), `SizeOf`, `Length`, `Copy`, `Concat`, `Pos`, `Delete`, `Insert`, `Str`, `Val`, `New`, `Dispose` usw.
- Erweiterungen: Result, schreibgeschützte Konstanten, const-Parameter, Low/High, Prüfung von Break/Continue. Units noch ohne Mehrdatei-Auflösung; die System-Unit ist zunächst ein Stub.
- **Fertig, wenn:** Fehler-Golden-Tests (`*.err`) für typische Typfehler und positive Tests für alle Konstrukte bestehen.
- *Erledigt (Nov 24, 2026).* Paket `types` (Typen mit Größen und Ausrichtung, Konstantenwerte, Symbole, Scopes) und `check` (Deklarationen, Konstantenauswertung, Ausdrücke, Anweisungen, 84 Standardroutinen, Erweiterungen). `check.Info` hält Typen, Konstanten, Symbolbezüge, Felder, Aufrufe und Scopes für die Codegenerierung. Tests: Symbol-Golden-Tests in `compiler/internal/check/testdata/` (`-update`), Tabellen mit 61 Ausdruckstypen und 107 Fehlerfällen, alle Parser-Lehrbuchprogramme ohne Units/goto, Fehler-Golden-Tests in `testdata/check/`. AST-Positionen von Ausdrücken zeigen jetzt auf den Ausdrucksanfang (`BinaryExpr.OpPos` für den Operator).
- *Nachtrag nach Rückfrage:* Funktionsaufrufe als Anweisung sind immer erlaubt; Funktionen dürfen wie in Delphi 1.0 Records, Arrays und Mengen zurückgeben (siehe Tabelle der Erweiterungen).

## Etappe 4: IR, Codegenerator, Encoder, erstes Programm ✅

- IR als CFG mit Basisblöcken; Lowering vom getypten AST.
- Strukturierte WASM-Erzeugung aus dem CFG für nicht anhaltefähige Prozeduren (Kontrollfluss ohne `goto` ist immer reduzierbar; Prozeduren mit goto folgen in Etappe 8).
- Eigener Binär-Encoder; Validierung der erzeugten Module in Tests über wazero.
- `pascal run` mit wazero, Ziel `wasi`; Ganzzahlen, Reals, Boolean, Char, `if`/`while`/`repeat`/`for`/`case`, Prozeduren, Funktionen, `WriteLn` für Zahlen und Strings (vorerst in Go-Hostfunktionen erlaubt, wird in Etappe 6 ersetzt).
- **Fertig, wenn:** Hello World, Fakultät, Fibonacci, Primzahlsieb und ein Programm mit `case` korrekte Ausgaben liefern (darunter Result, Schleifen mit Break und Continue sowie for-in über ein Array), sowohl über die CLI als auch über einen Example-Test, der compiler.Compile und runner.Run direkt aufruft.
- *Erledigt (Nov 24, 2026).* Pakete `wasm` (Encoder), `ir` (CFG mit Ausdrucksbäumen; Aufrufe nur auf Anweisungsebene; Variablen abstrakt, Ablage entscheidet die Codegenerierung), `codegen` (Locals oder Frame auf dem Schatten-Stack, Prolog/Epilog, strukturierter Kontrollfluss nach Ramsey „Beyond Relooper“ über Dominatorbaum). Übersetzbar: Ganzzahlen, Reals, Boolean, Char, Aufzählungen, Teilbereiche, Arrays (global, lokal, typisierte Konstanten, als Wert-, const- und var-Parameter sowie Funktionsergebnis), var-Parameter, alle Anweisungen außer `with`/`goto`, `Write`/`WriteLn` auf die Standardausgabe über vorläufige Hostfunktionen (Modul `wasmpascal`, Go-Runner). Noch nicht übersetzbare Sprachmittel ergeben Error 902 mit der Etappe. Tests: zehn Programme in `testdata/etappe4/` mit von Hand hergeleiteten Ausgaben, dieselben Programme mit allen Variablen im Frame (`TestForceFrame`), Example-Tests in `compiler` und `runner`, Encoder-Validierung über wazero.

## Etappe 5: Speicher und zusammengesetzte Typen ✅

- Schatten-Stack, Static Link für verschachtelte Prozeduren, `var`-Parameter, Records inkl. Varianten, Arrays (mehrdimensional, beliebige Ordinal-Indizes), ShortStrings, Mengen, Zeiger, Heap-Allocator, `with`.
- Laufzeitfehler: Division durch 0, `nil`-Dereferenzierung (Runtime error 216), Heap erschöpft, jeweils mit Datei, Zeile und Prozedur; dazu Name Section, Zeilentabelle und deren Auswertung im Runner (siehe Laufzeitfehler mit Zeilennummern).
- **Fertig, wenn:** Testprogramme für verkettete Listen, Binärbäume, Quicksort auf Record-Arrays, Mengenoperationen, for-in über Strings und Mengen, const-Parameter mit Records und rekursive innere Prozeduren bestehen, außerdem ein globales Array über 64 KB, ein Heap-Block über 64 KB, ein Test für Addr/Ofs/Seg/Ptr und ein Test, der mit kleinem {$M}-Stack absichtlich Runtime error 202 auslöst. Alle Fehlertests prüfen die vollständige Meldung mit Datei und Zeile, auch für einen provozierten WASM-Trap.
- *Erledigt (Nov 24, 2026).* Nach Rückfrage wird `rtl/system.pas` schon jetzt als implizite System-Unit mitübersetzt (Heap mit Free-List, String- und Mengenroutinen in Pascal; vorgezogen aus Etappe 7). Static Link als versteckter erster Parameter innerer Prozeduren, Zugriff über die Kette der Frames; Records mit Varianten, `with`, ShortStrings (256 Byte, Kürzung auf die deklarierte Länge), Mengen mit `v128`, Zeiger mit `nil`-Prüfung, `New`/`Dispose`/`GetMem`/`FreeMem`/`Mark`/`Release`, `Addr`/`@`/`Ofs`/`Seg`/`Ptr`, `FillChar`/`Move`. Laufzeitfehler 200/202/203/204/216 und WASM-Traps erscheinen als `Runtime error NNN at datei.pas(zeile) in Prozedur`; die Stelle kommt über exportierte Globale statt über Code-Offsets (siehe `docs/abweichungen.md`). Tests: 16 Programme in `testdata/etappe5/` mit von Hand hergeleiteten Ausgaben, alle zusätzlich mit erzwungener Frame-Ablage, sowie `-nolines`.

## Etappe 6: Laufzeitbibliothek in Pascal ✅

- `rtl/system.pas`: String-Routinen, `Str`/`Val`, Formatierung für `Write` wie TP (z. B. `WriteLn(1.5)` ergibt `  1.5000000000E+00 `, `x:8:2`), `Read`/`ReadLn` für Zahlen und Strings, `Sin`/`Cos`/`ArcTan`/`Exp`/`Ln` (Reihen bzw. Polynome), `Random`/`Randomize`, `UpCase`, Dateien (`Assign`, `Reset`, `Rewrite`, `Append`, `Close`, `Eof`, `Eoln`, `Seek`, `FilePos`, `FileSize`, `BlockRead`/`BlockWrite`, `Erase`, `Rename`), `IOResult`, `ParamStr`/`ParamCount`, `Halt`.
- Nur wenige Intrinsics bleiben in Go/WASM: Speicher, `Sqrt`, `Trunc`/`Round`, WASI-Aufrufe.
- **Fertig, wenn:** Alle Hilfsfunktionen aus Etappe 4 durch Pascal-Code ersetzt sind und ein Testprogramm Textdateien schreibt, liest und anhängt.
- *Erledigt (Nov 24, 2026).* Die vorläufigen Go-Hostfunktionen sind entfernt; `Write`/`Read`, Formatierung, `Str`/`Val`, Text-, typisierte und untypisierte Dateien, `IOResult`/`{$I-}`, Verzeichnisse, Mathematik, `Random`, `ParamStr` und `Halt` sind Pascal in `rtl/system.pas`. In Go/WASM bleiben Speicher (`memory.grow`, `memory.copy`), `Sqrt`/`Trunc`/`Round`/`Int` und die WASI-Aufrufe als Intrinsics (`compiler/internal/abi`). Tests: 12 Programme in `testdata/etappe6/` mit von Hand hergeleiteten Ausgaben (Abnahme: `textdatei.pas`), alle auch mit erzwungener Frame-Ablage; jeder Testfall bekommt ein eigenes Verzeichnis.

## Etappe 7: Units ✅

- Mehrdatei-Programme: `uses` sucht `name.pas` im Programmverzeichnis und in `-I`-Pfaden; Abhängigkeitsreihenfolge, zyklische `uses` im Interface als Fehler, Initialisierungsteile in richtiger Reihenfolge.
- `System` implizit, `Crt` und `Dos` aus `rtl/` per `go:embed`.
- **Fertig, wenn:** Ein Programm mit drei eigenen Units und gegenseitigen `uses` im Implementation-Teil läuft.
- *Erledigt (Nov 24, 2026).* Der Compiler sucht und parst alle erreichbaren Units, der Checker prüft erst die Interfaces in Abhängigkeitsreihenfolge (Zyklus: Error 68), dann die Implementation-Teile; Scopes importieren die Interfaces der benutzten Units. Die Initialisierungen sind eigene Funktionen, aufgerufen in Abhängigkeitsreihenfolge (Tiefensuche über die `uses`-Listen). `rtl/crt.pas` (ANSI-Teil; `Delay`/`ReadKey` in Etappe 8) und `rtl/dos.pas` (`GetDate`/`GetTime`) sind eingebettet. Abnahme: `testdata/etappe7/dreiunits/haupt.pas` (Protokoll → Werkzeug → Zaehler → Protokoll); dazu Verdecken/Qualifizieren, Fehlerfälle 3/15/68/69/84, Crt, Dos, `-I`-Pfade.

## Etappe 8: Scheduler und `Crt` ✅

- Analyse der Anhaltefähigkeit, Zustandsmaschinen-Codegenerierung, Unwind/Rewind wie im Scheduler-Abschnitt. Dieselbe Dispatch-Schleife übersetzt auch Prozeduren mit goto/label.
- `rtl/crt.pas` über ANSI: `ClrScr`, `ClrEol`, `TextColor`/`TextBackground` (CGA-Farbtabelle → ANSI, 8–15 als helle Farben, +16 = Blinken), `TextAttr`, `HighVideo`/`LowVideo`/`NormVideo`, `InsLine`/`DelLine`, `Delay` und `ReadKey` im Zeilenmodus: `ReadKey` wartet, bis eine Zeile mit Enter abgeschlossen ist, liefert deren erstes Zeichen und verwirft den Rest samt Enter (eine leere Zeile ergibt `#13`; nach Rückfrage geändert, damit ein folgendes `ReadLn` eine neue Zeile liest); Sondertasten gibt es nicht. `GotoXY` setzt den Cursor mit `ESC[y;xH` (nach Rückfrage ergänzt). Nicht enthalten sind `WhereX`, `WhereY`, `Window` und `KeyPressed`; ihre Verwendung ergibt den normalen Fehler für unbekannte Bezeichner.
- Kein Schatten-Bildschirm und kein Cursor-Tracking: Die Ausgabe geht direkt als Text und ANSI-Sequenzen ans Terminal, Umbruch und Scrollen übernimmt das Terminal. Alle Bytes gehen unverändert durch (UTF-8, siehe Zeichensatz).
- Nativer Runner: Das Terminal bleibt im normalen Zeilenmodus, Echo und Zeilenbearbeitung übernimmt das Terminal. Die CLI fängt Strg+C mit `os/signal` ab und gibt `ESC[0m` aus, damit keine Farbe hängen bleibt. Unterstützt werden Terminals mit ANSI-Unterstützung (Linux, macOS, Windows Terminal); die alte Windows-Konsole ohne VT-Modus wird nicht unterstützt.
- **Fertig, wenn:** Ein kleines Zahlenraten `zahlen.pas` (selbst geschrieben: farbige Ausgabe, `ClrScr`, Eingaben mit `ReadLn`, eine kurze Animation mit `Delay`, „Weiter mit Enter“ über `ReadKey`) im Terminal korrekt läuft. Außerdem besteht ein Testprogramm mit goto (Sprung aus verschachtelten Schleifen und zurück nach oben).
- *Erledigt (Nov 24, 2026).* `analysis` markiert anhaltefähige Funktionen über den Aufrufgraph der IR (Anhaltepunkt: Intrinsic `_Suspend`). Anhaltefähige Funktionen und Funktionen mit `goto` werden als Dispatch-Schleife (`loop` + `br_table`) übersetzt, gesplittet vor jedem Anhaltepunkt und jedem Aufruf einer anhaltefähigen Funktion; Abwickeln sichert das Segment im Frame, Fortsetzen springt dorthin zurück. Der WASI-Treiber `_start` wickelt bei jedem Anhalten wirklich ab und setzt fort. `rtl/crt.pas` hat jetzt `Delay` und `ReadKey`; die CLI fängt Strg+C ab. Tests: `testdata/etappe8/` mit `zahlen.pas` (Abnahme, reproduzierbar mit `-fest`), Anhalten tief in einer Rekursion mit inneren Prozeduren, Zeitscheiben und `goto` samt irreduziblem Sprung; alle Programme auch mit erzwungener Frame-Ablage.

## Etappe 9: Ziel `gojs` ✅

- Importe aus Modul `gojs` mit Go-Stack-Layout (`sp`), Exporte `run`, `resume`, `getsp`, `mem`; Ausgabe über `runtime.wasmWrite`, Zeit, Timer, Zufall, Exit; Eingabe-Callback (mit einfachem Zeileneditor im Loader: Echo, Backspace, Enter) über `syscall/js`-Importe.
- `wasm_exec.js` der festgelegten Go-Version wird mitgeliefert. Ein kleiner Zusatz zum Loader übersetzt WASM-Traps über die Zeilentabelle in die Pascal-Fehlermeldung.
- **Fertig, wenn:** Das Zahlenraten unverändert mit `pascal build -target gojs` im Browser mit `wasm_exec.js` läuft.
- *Erledigt (Nov 24, 2026).* `rtl/system.pas` hat eine unterste Schicht (`SysWrite`, `SysRead`, `SysOpen`, …, `_Clock`, `SysArgs`, `_SuspendAction`) je Ziel per `{$IFDEF GOJS}`; alles darüber ist gemeinsam. Unter gojs: Ausgabe über `runtime.wasmWrite`, Uhren über `nanotime1`/`walltime`, `Delay` und Zeitscheiben über `scheduleTimeoutEvent`, `Halt` über `wasmExit` (jetzt unter beiden Zielen ein Anhaltepunkt), Eingabe zeilenweise über eine mit `_makeFuncWrapper` erzeugte Callback-Funktion und `go.wasmPascalReadLine`, gelesen in der neuen Routine `_GoResumeAction` vor dem Fortsetzen; `memory.grow` meldet `resetMemoryDataView`. Der Codegenerator erzeugt die Exporte `run`, `resume`, `getsp`, `mem`. `web/`: `wasm_exec.js` (Go 1.27.4), `loader.js` (Browser und Node, Traps → Pascal-Meldung über `__rt_*` und `wasmpascal.lines`, mehrere Programme gleichzeitig, Abbruch über `AbortSignal`), `run.html` (xterm.js 5.5.0 mit Zeileneditor), `node-run.js`. Tests: `TestProgramsGoJS` führt alle Testprogramme ohne Dateizugriff (74) mit Node aus und vergleicht mit denselben `.out`-Dateien; Abnahme im Browser mit headless Chromium (`zahlen.pas`, Laufzeitfehler). Nach Rückfrage bettet das Modul nur noch Dateinamen ohne Verzeichnis ein (keine Hostpfade im `.wasm`).

## Etappe 10: Compiler als WASM und Browser-Demo ✅

- `compiler` mit `GOOS=js GOARCH=wasm` bauen, eine JS-Funktion `pascalCompile(sources) → wasm | error` exportieren.
- `web/`: Editor-Textfeld, xterm.js-Terminal, Kompilieren und Ausführen im Browser.
- **Fertig, wenn:** Die Demo-Seite lokal über einen statischen Server das Zahlenraten kompiliert und startet.
- *Erledigt (Nov 24, 2026).* `cmd/pascaljs` (nur `GOOS=js GOARCH=wasm`) legt `pascalCompile(sources, options)` an: Quelltexte als Objekt Dateiname → String oder `Uint8Array` (oder ein einzelner String), Optionen `main`, `defines`, `stack`; Ergebnis `{wasm}` (Ziel gojs) oder `{error, file, line, column, code}`. `web/index.html`: Editor, Beispiele (`web/beispiele/`), xterm.js-Terminal, Strg+Enter, Sprung zur Fehlerstelle, Stopp; das Terminal mit Zeileneditor liegt jetzt in `web/terminal.js` (auch für `run.html`). `web/node-compile.js` übersetzt mit demselben WASM-Compiler in Node. Tests: `TestWebCompiler` baut den Browser-Compiler, übersetzt alle Testprogramme damit in Node und verlangt byte-gleiche Module und dieselben Compilermeldungen wie der native Compiler; `TestWebExamples` übersetzt die Beispiele. Abnahme mit headless Chromium: Zahlenraten auf der Seite übersetzt (etwa 0,2 s) und durchgespielt, Compilerfehler mit markierter Fehlerstelle.

## Etappe 11: Dateien unter `gojs` ✅

**Idee:** Unter `gojs` benutzt die RTL für echte Dateien (Handle ≥ 3)
dieselben WASI-Aufrufe wie unter WASI. Konsole, Eingabe, Uhr, Argumente und
Anhaltepunkte bleiben auf dem gojs-Weg. Das Modul importiert dann neben
`gojs` auch eine kleine Teilmenge von `wasi_snapshot_preview1`, die
`web/loader.js` bereitstellt. Alle Dateiaufrufe sind synchron; die Eingabe
bleibt asynchron über `go.wasmPascalReadLine`. Der Compiler muss dafür nicht
geändert werden: `abi.Intrinsics` enthält WASI- und gojs-Intrinsics für
beide Ziele, und Importe entstehen erst, wenn ein Intrinsic aufgerufen wird
(`codegen.go`, `hostIndex`).

Zum Umfang gehören ausdrücklich auch `ChDir`, `MkDir`, `RmDir` und `GetDir`:
`MkDir`/`RmDir` laufen über `path_create_directory`/`path_remove_directory`
zum Host, `ChDir` prüft das Ziel über `path_open` mit `O_DIRECTORY`, und
`GetDir` liefert das in der RTL geführte aktuelle Verzeichnis.

**Abgrenzung zu Go (`GOOS=js`, `syscall/fs_js.go`):** Go ruft die
Callback-Variante der Node-API über `globalThis.fs` auf und blockiert dabei
die Goroutine; `Chdir`/`Getwd` gehen an `process.chdir`/`process.cwd`, und
es gibt keine Sandbox. Wir übernehmen von Go die Node-API als Vorbild für den
Host-Vertrag, weichen aber bewusst ab:

- **Synchron statt Callbacks:** Bei uns müsste sonst jede Dateioperation ein
  Anhaltepunkt sein, und jede Routine mit `Read(f)`/`Write(f)` würde zur
  Dispatch-Schleife. Folge: Hosts im Browser müssen synchron sein
  (Dateisystem im Speicher, OPFS nur in einem Worker).
- **Aktuelles Verzeichnis in der RTL** (`CurDir`) statt `process.chdir`: Es
  gehört wie in TP zum Programm, mehrere Programme dürfen gleichzeitig
  laufen, und im Browser gibt es kein `process`. Unter WASI ist es schon so.
- **Wurzel als Sandbox** statt freiem Zugriff auf das Host-Dateisystem.

### RTL (`rtl/system.pas`)

- Die unterste Schicht neu aufteilen:
  - **Gemeinsam** (aus `{$IFNDEF GOJS}` herausziehen): `SysOpen`, `SysClose`
    (Handles ≤ 2 nicht schließen), `SysSeek`, `SysSize`, `SysSetSize`,
    `SysUnlink`, `SysRename`, `SysMkDir`, `SysRmDir`.
  - **Je Ziel** bleiben nur: `SysWrite`, `SysRead`, `InputPending`,
    `MemGrown`, `_Clock`, `SysArgs`, `_SuspendAction` (gojs zusätzlich
    `_GoResumeAction` und die Hilfsroutinen).
- gojs-`SysWrite`: Handle 1 und 2 über `_GoWasmWrite` wie bisher, alle
  anderen über `_FdWrite`. Handle 0 bleibt `EBADF`.
- gojs-`SysRead`: Handle 0 aus dem Zeilenpuffer wie bisher, alle anderen über
  `_FdRead`. `PeekChar` hält nur bei Handle 0 an; daran ändert sich nichts.
- **Pfade normalisieren (beide Ziele):** `_Path` löst `.` und `..` auf und
  fasst doppelte `/` zusammen, bevor ein Pfad an `Sys*` geht; `ChDir` speichert
  nur normalisierte Pfade in `CurDir`. Behebt einen Fehler, der heute schon
  unter WASI auftritt: Nach `MkDir('a'); ChDir('a'); ChDir('..')` liefert
  `GetDir` `/a/..` statt `/`. Ein `..` oberhalb der Wurzel ergibt E/A-Fehler 3
  bei `ChDir` bzw. 5 bei den übrigen Routinen (`// TP-ANNAHME:`, unter DOS
  bleibt man in der Wurzel; wir melden den Fehler, statt still zu kürzen).
  Der Loader prüft trotzdem selbst auf Ausbruch aus der Wurzel.
- **`FileMode` auswerten (beide Ziele):** `Reset` öffnet typisierte und
  untypisierte Dateien wie in TP je nach `FileMode and 3`: 0 = nur lesen,
  1 = nur schreiben, 2 = lesen und schreiben (Standard), 3 wie 2
  (`// TP-ANNAHME:`; die Sharing-Bits ab `$10` werden ignoriert). Die RTL
  übergibt die passenden WASI-Rechte (`fd_read` 0x2, `fd_write` 0x40) und
  merkt sich die Zugriffsart in der Dateivariablen. Lesen aus einer nur zum
  Schreiben bzw. Schreiben in eine nur zum Lesen geöffnete Datei ergibt
  E/A-Fehler 5, geprüft in der RTL vor dem Host-Aufruf, damit beide Ziele
  gleich reagieren (`// TP-ANNAHME:` DOS meldet „Zugriff verweigert“).
  `Rewrite` und `Append` sowie Textdateien beachten `FileMode` nicht (wie TP).
  Eine schreibgeschützte Datei lässt sich damit mit `FileMode := 0` lesen;
  mit dem Standardwert 2 scheitert `Reset` wie in TP mit Fehler 5.
- Die Kopfkommentare der System-Unit und von `compiler/internal/abi`
  anpassen („Nur die unterste Schicht unterscheidet sich“ gilt weiter, aber
  gojs nutzt jetzt auch WASI-Importe für Dateien).
- Danach importiert ein gojs-Modul genau diese WASI-Funktionen:
  `fd_read`, `fd_write`, `fd_close`, `fd_seek`, `fd_filestat_get`,
  `fd_filestat_set_size`, `path_open`, `path_unlink_file`, `path_rename`,
  `path_create_directory`, `path_remove_directory`. Nicht dazu gehören
  `args_*`, `clock_time_get`, `proc_exit`, `poll_oneoff`.

### Loader (`web/loader.js`)

- `go.importObject.wasi_snapshot_preview1` **immer** belegen, sonst schlägt
  `WebAssembly.instantiate` fehl. Ohne Host liefert jede Funktion
  `ENOTCAPABLE` (76) – das ist das heutige Verhalten (E/A-Fehler 5).
- Neue Option `files` für `WasmPascal.run`: ein **synchroner Host mit einer
  Teilmenge der Node-API `fs`**. So kann `node-run.js` direkt Nodes `fs`
  benutzen, und ein Playground kann sein virtuelles Dateisystem um dieselben
  Methoden ergänzen. Vertrag (Pfade sind relativ zur Wurzel, mit `/`):

  | Methode | Verwendung |
  | --- | --- |
  | `openSync(path, flags)` → fd | `flags` als String: `"r"`, `"r+"`, `"w"`, `"w+"` |
  | `readSync(fd, buf, offset, length, position)` → Anzahl | `position` immer angegeben (Loader führt die Position) |
  | `writeSync(fd, buf, offset, length, position)` → Anzahl | dito |
  | `closeSync(fd)` | |
  | `fstatSync(fd)`, `statSync(path)` → `{ size, isDirectory() }` | Größe, `ChDir`, Dateityp |
  | `ftruncateSync(fd, length)` | `Truncate` |
  | `unlinkSync(path)`, `renameSync(from, to)` | `Erase`, `Rename` |
  | `mkdirSync(path)`, `rmdirSync(path)` | `MkDir`, `RmDir`; darf `EPERM` werfen |

  Fehler wirft der Host als Exception mit Node-Code in `err.code`. Der
  Loader übersetzt in WASI-Fehlernummern: ENOENT→44, EACCES→2, EPERM→63,
  EBADF→8, EEXIST→20, EISDIR→31, ENOTDIR→54, ENOTEMPTY→55, EMFILE→33,
  ENOSPC→51, alles andere → 29 (EIO). Die RTL (`IoError`) macht daraus die
  TP-Nummern 2, 3, 4, 5 bzw. den Standardwert.
- Umsetzung im Loader:
  - Handle 3 ist die vorgeöffnete Wurzel (`RootFd` in der RTL); weitere
    Handles verwaltet der Loader selbst (eigene Tabelle Handle →
    `{hostFd, pos, append, write, dir}`), damit die Nummern nicht vom Host
    abhängen.
  - `path_open`: Pfad aus dem Speicher (UTF-8) lesen und normalisieren.
    Pfade, die die Wurzel verlassen (`..`), ergeben `ENOTCAPABLE`, wie unter
    wazero. Abbildung: `O_DIRECTORY` (2) → `statSync` + Verzeichnis-Handle,
    sonst `ENOTDIR`; Schreibrecht = Bit `fd_write` (0x40) in
    `rights_base`; `O_CREAT|O_TRUNC` (9) → `"w"` bzw. `"w+"`; Schreiben ohne
    `O_CREAT` → `"r+"`; nur lesen → `"r"`. `FDFLAGS_APPEND` (1) setzt die
    Position vor jedem Schreiben ans Ende. Kein Rückfall auf `"r"`, wenn
    `"r+"` scheitert: Schreibgeschützte Dateien öffnet das Programm über
    `FileMode := 0` (siehe RTL). Nur schreiben ohne `O_CREAT`
    (`FileMode = 1`) lässt sich mit den String-Flags nicht ausdrücken und
    wird als `"r+"` geöffnet; die RTL verhindert das Lesen
    (`// TP-ANNAHME:` eine Datei ohne Leserecht scheitert dann unter gojs
    mit Fehler 5, unter WASI nicht).
  - Die Handle-Tabelle gehört zu einem Programmlauf (`WasmPascal.run`),
    nicht zum Loader; mehrere Programme dürfen gleichzeitig laufen.
  - `fd_read`/`fd_write`: iovec-Liste (je 8 Byte: Adresse, Länge), Anzahl
    an die Ergebnisadresse.
  - `fd_seek`: `whence` 0/1/2 (SET/CUR/END, END über `fstatSync`), neue
    Position als u64 an die Ergebnisadresse.
  - `fd_filestat_get`: 64 Byte, Dateityp (u8) bei Offset 16 (3 =
    Verzeichnis, 4 = Datei), Größe (u64) bei Offset 32, Rest 0.
  - **Fallstricke:** i64-Parameter (`fd_seek` offset, `rights_*`,
    `fd_filestat_set_size`) kommen in JS als `BigInt` (JavaScript-Typ, kein
    Pascal-Typ; in Pascal bleibt alles `LongInt`). Den Speicher bei
    jedem Aufruf neu über `instance.exports.mem.buffer` ansprechen, weil
    `memory.grow` den Puffer austauscht. Binärdaten nie über Strings
    leiten.
- Kopfkommentar von `loader.js` und `web/README.md` um die Option `files`
  ergänzen; der Vertrag oben gilt als feste Schnittstelle.

### Node-Werkzeuge und Tests

- `web/node-run.js`: neue Option `--dir verz`. Dann bekommt der Loader als
  `files` einen Host aus Nodes `fs`, der Pfade unter `verz` auflöst (und
  nichts außerhalb). Ohne `--dir` kein Dateizugriff wie bisher.
- `TestProgramsGoJS` (`harness_gojs_test.go`): Den Ausschluss über
  `usesFiles` entfernen. Jeder Testfall bekommt wie unter WASI ein eigenes
  Verzeichnis und läuft mit `--dir`. Die Programme mit Dateizugriff (u. a.
  `testdata/etappe6/textdatei.pas`) müssen dieselben `.out` liefern wie
  unter WASI.
- `TestGoJSWithoutFiles` bleibt: ohne `--dir` scheitern `Rewrite` und
  `MkDir` weiter mit 5.
- Neue Testprogramme (unter beiden Zielen):
  - Pfad außerhalb der Wurzel (`'..\geheim.txt'`) → `IOResult` 5.
  - `Append` auf eine fehlende Datei → 2.
  - `file of Byte` mit allen Werten 0..255 schreiben und wieder lesen
    (Binärdaten bleiben unverändert).
  - `Seek`/`FilePos`/`FileSize`/`Truncate` auf einer typisierten Datei.
  - `Erase` und `Rename` einer geschlossenen Datei. (Nicht bei geöffneter
    Datei: In TP undefiniert, und das Ergebnis hängt vom Betriebssystem des
    Hosts ab – Windows verweigert das Löschen offener Dateien.)
  - Verzeichnisse: `MkDir`, `ChDir` hinein und mit `'..'` zurück, `GetDir`
    jeweils normalisiert (`/a`, dann `/`); `ChDir` auf ein fehlendes
    Verzeichnis → 3; `ChDir('..')` in der Wurzel → 3; `RmDir` auf ein nicht
    leeres Verzeichnis → 5, auf ein fehlendes → 2; `MkDir` auf ein
    vorhandenes → 5; Datei in einem Unterverzeichnis über einen relativen Pfad
    nach `ChDir` anlegen und lesen.
  - `FileMode`: schreibgeschützte typisierte Datei (Schreibschutz setzt der
    Go-Test vorher auf dem Host) mit `FileMode := 0` lesen, mit dem
    Standardwert 2 → 5; mit `FileMode := 0` geöffnet schreiben → 5, mit
    `FileMode := 1` lesen → 5. Unter Windows läuft der Teil mit Schreibschutz
    nicht (`t.Skip`).
- Browser-Demo (`index.html`, `run.html`) bleibt ohne Dateien; keine
  Änderung nötig.

### Doku

- `docs/abweichungen.md`: Zeilen für Etappe 11 (Dateien unter gojs über
  WASI-Importe, Host-Vertrag, Verhalten ohne Host, Abgrenzung zu Go,
  `FileMode`, normalisierte Pfade, `..` oberhalb der Wurzel); die Zeile
  „Dateien unter gojs“ aus Etappe 9 und den Teil „`FileMode` wird nicht
  ausgewertet“ der Zeile „Datei-Records“ aus Etappe 6 als überholt
  kennzeichnen.
- `docs/units.md`: Dateiroutinen und Verzeichnisse unter gojs, `FileMode`
  (Variable und `Reset`); `CLAUDE.md`: Abschnitt „Ziele“.

**Fertig, wenn:** Alle Testprogramme mit Dateizugriff, auch
`etappe6/verzeichnis.pas` und die neuen Verzeichnis- und `FileMode`-Tests,
laufen unter gojs mit Node und `--dir` mit denselben Ausgaben wie unter WASI;
ohne Host verhalten sich gojs-Module wie bisher; `TestWebCompiler` bleibt
grün (byte-gleiche Module).
- *Erledigt (Nov 25, 2026).* Die Dateiroutinen der untersten Schicht (`SysOpen` … `SysRmDir`, dazu `WasiWrite`/`WasiRead`) sind gemeinsam; gojs-`SysWrite`/`SysRead` leiten Handles ≥ 3 an WASI weiter. `_Path` ist durch `NormPath`/`HostPath` ersetzt (`.`/`..` aufgelöst, `..` oberhalb der Wurzel: `ChDir` 3, sonst 5). `Reset` beachtet `FileMode`; die Zugriffsart steht im Feld `Access` von `TFileRec` (vorher `Reserved`), `CanRead`/`CanWrite` prüfen sie vor jedem Lesen bzw. Schreiben. `web/loader.js` stellt die elf WASI-Funktionen bereit (Handle-Tabelle je Lauf, Option `files`), `node-run.js --dir` den Host über Nodes `fs`. Tests: `testdata/etappe11/` (`verzeichnisse`, `dateien`, `filemode`, auch mit erzwungener Frame-Ablage), `TestReadOnlyFile` (schreibgeschützte Datei unter beiden Zielen); `TestProgramsGoJS` läuft jetzt ohne Ausschluss über alle 84 Testprogramme.

## Etappe 12: Härtung für fremde Quelltexte ✅

**Ziel:** `compiler.Compile` darf mit beliebigem Quelltext im Prozess eines
Servers laufen: Er endet immer mit Ergebnis oder `*Diagnostic`, in
begrenzter Zeit und mit begrenztem Speicher, und bringt den Prozess nie zum
Absturz.

### Gefundene Schwachstellen

Gemessen am 25. 11. 2026 mit `pascal build` bzw. `check` und einem CPU-Profil:

| Stelle | Problem | Messung |
| --- | --- | --- |
| `compiler/internal/lexer/lexer.go` (`posAt`) | Die Spalte jedes Tokens wird ab Zeilenanfang neu gezählt (`utf8.RuneCount`): quadratischer Aufwand in der **Zeilenlänge**, ganz ohne Schachtelung. Die Tiefengrenze hilft dagegen nicht. | 400 KB flacher Code in einer Zeile: 19 s (auf viele Zeilen verteilt: 0,1 s); mit 16 MB in einer Zeile wären es Stunden |
| `compiler/internal/ir/lower.go` (`alloc`, `declare`) | Globale Variablen liegen im Datensegment und werden **Byte für Byte** angehängt; jede darf bis `MaxStructSize` (2 GB) groß sein, die Summe ist unbegrenzt. Das Modul enthält alle Nullbytes. | `var A, B, C: array[1..2000000000] of Byte` → `fatal error: out of memory` (nicht abfangbar, Prozess beendet); ein 10-MB-Array ergibt ein 10-MB-Modul |
| `compiler/internal/parser/parser.go` | Recursive Descent ohne Tiefengrenze. Linkslastige Ketten (`a+b+c+…`), `else if`-Ketten, verschachtelte Klammern, Typen und Prozeduren erzeugen beliebig tiefe ASTs, über die auch `check`, `ir` und `codegen` rekursiv laufen. Bei genügend Tiefe läuft der Go-Stack über (`fatal error`). | 20 000 Klammern 0,46 s (10 000: 0,14 s); 20 000 `else if` 34 s |
| `compiler/internal/codegen/structure.go` (`push`) | Kopiert den Kontext je Ebene: quadratischer Aufwand in der Schachtelungstiefe. | Teil der 34 s bei `else if` |
| `compiler/internal/lexer/lexer.go` (`include`) | *Erledigt (vorgezogen, siehe unten).* | |
| alle Phasen | `ctx` wird nur zwischen den Phasen und je Unit geprüft; eine laufende Phase lässt sich nicht abbrechen. | |

### Grenzen

Alle Grenzen kommen in `compiler.Options.Limits` (Typ `compiler.Limits`, mit
Doku-Kommentar und `Example`). Ein Feld mit 0 bedeutet die Voreinstellung,
−1 schaltet die Grenze ab. Die Voreinstellungen lassen alle bisherigen
Testprogramme zu; die CLI bekommt keine neuen Flags (bei Bedarf später).

| Feld | Voreinstellung | Fehler |
| --- | --- | --- |
| `MaxDepth` – Schachtelung von Ausdrücken, Anweisungen, Typen, Prozeduren | 500 | 904 „Nesting too deep“ |
| `MaxSourceBytes` – alle gelesenen Quelltextbytes inkl. Units und Includes, jede Einbindung erneut (ohne eingebettete RTL) | 16 MB | 905 „Source too large“ (*vorhanden*) |
| `MaxIncludes` – Anzahl `{$I}` insgesamt | 1000 | 905 (*vorhanden*) |
| `MaxTokens` – Tokens aller Dateien einer Übersetzung (statt `MaxNodes`: ein Zähler an einer Stelle, begrenzt die AST-Größe ebenso) | 2 000 000 | 906 „Program too large“ |
| `MaxStaticData` – Summe aller globalen Variablen und typisierten Konstanten | 256 MB | 49 „Data segment too large“ (`// TP-ANNAHME:` Nummer wie TP 7) |
| `MaxStackSize` – `{$M}` bzw. `Options.StackSize` | 256 MB | 905er-Reihe oder passende TP-Nummer |

Fehlernummern ab 904 in `compiler/internal/source/error.go` und in
`docs/abweichungen.md` eintragen.

### Änderungen in dieser Reihenfolge

Geordnet nach Nutzen und Aufwand: Die Punkte 1 bis 4 sind klein und beheben
alle gemessenen Abstürze und das quadratische Verhalten; die übrigen bringen
Einstellbarkeit und Komfort für den Einsatz im Server.

1. **Spalte im Lexer schrittweise mitführen** (Nutzen sehr hoch, Aufwand
   sehr gering): Je Datei die zuletzt berechnete Stelle (Offset, Spalte)
   merken und nur ab dort weiterzählen; bei einem Zeilenwechsel neu
   beginnen. Positionen und Meldungen bleiben byte-gleich.
2. **`MaxStaticData` in der Typprüfung** (hoch, gering): Größen der globalen
   Variablen und typisierten Konstanten je Übersetzung aufsummieren und an
   der Deklaration, die die Grenze überschreitet, Error 49 melden – bevor
   `ir` Speicher belegt. `alloc` legt den Platz auf einmal an (kein Anhängen
   in einer Schleife).
3. **Tiefengrenze im Parser** (hoch, gering bis mittel): ein Zähler mit
   `enter()`/`leave()` in den rekursiven Produktionen (Ausdruck, Term,
   Faktor, Anweisung, Typ, Prozedurblock). In den Schleifen für zweistellige
   Operatoren zählt jeder weitere Operator eine Ebene, weil der Baum dort
   tiefer wird. Damit sind auch die späteren Phasen begrenzt. `structure.go`
   dabei auf einen Stapel mit `append`/Kürzen umstellen (kein Kopieren je
   Ebene).
4. **`ErrInternal` und `MaxTokens`** (mittel, sehr gering): Das `recover`
   in `compile` bleibt; interne Fehler bekommen ein Kennzeichen
   (`errors.Is(err, compiler.ErrInternal)`), damit ein Server sie von
   Quelltextfehlern unterscheiden und protokollieren kann. Die Token-Grenze
   zählt wie die Include-Grenzen im `source.Loader` über alle Dateien.
5. **`compiler.Limits`** (mittel, gering bis mittel): die Grenzen oben als
   API; Weitergabe an Loader, Lexer, Parser und `check`; die festen
   Konstanten aus `source` (`MaxIncludes`, `MaxSourceBytes`) ablösen.
6. **Datensegment ohne Nullbytes (BSS)** (mittel, mittel bis hoch):
   Nicht initialisierte globale Variablen in einen eigenen Bereich hinter
   dem Datensegment legen: `ir.Module` bekommt `BSSSize`, `alloc` für
   Variablen vergibt nur Offsets, `codegen` setzt den Schatten-Stack hinter
   Daten + BSS. Ins Modul kommen nur die initialisierten Bytes.
   Speicherlayout in `PLAN.md` (Typabbildung und Speichermodell) und
   `CLAUDE.md` nachziehen.
7. **Abbruch über `ctx`, minimal** (gering, sobald 1 bis 5 greifen; volle
   Durchreichung wäre aufwendig): `ctx` über die Config-Strukturen
   durchreichen (kein globaler Zustand) und prüfen im Lexer alle 4096
   Tokens (deckt Lexer und Parser ab) und in `check` je Routine. Weitere
   Phasen nur, wenn ihre Laufzeit trotz der Grenzen messbar ins Gewicht
   fällt. Ergebnis ist dann `ctx.Err()`, kein `Diagnostic`.
8. **Fuzzing, zeitlich begrenzt** (hoch fürs Aufdecken, Befunde nach oben
   offen): `FuzzCompile` im Paket `compiler` mit den Testprogrammen aus
   `testdata/` als Startkorpus, jeder Aufruf mit Timeout-`ctx` und den
   Voreinstellungen. Ein interner Fehler (`ErrInternal`) oder ein Hängen
   gilt als Befund. In der Etappe werden nur Abstürze und Hänger behoben;
   alle übrigen Befunde kommen als Liste in den Bericht. In
   `testdata/README.md` beschreiben, wie man es laufen lässt
   (`go test ./compiler -fuzz=FuzzCompile -fuzztime=10m`).
9. **Doku:** Im Paketkommentar von `compiler` einen Abschnitt „Einbetten in
   Server“: was garantiert ist (Grenzen, Abbruch, keine Goroutinen, kein
   Dateizugriff außer `Options.FS`) und was nicht (keine harte
   Speicherobergrenze des Prozesses – für fremde Eingaben in gemeinsam
   genutzten Servern zusätzlich einen eigenen Prozess empfehlen).

*Schon erledigt – Quelltextmenge begrenzen (vorgezogen, Nov 25, 2026):*
`source.Loader` zählt je Übersetzung jede Einbindung und ihre Bytes erneut
(`MaxIncludes` = 1000, `MaxSourceBytes` = 16 MB, eingebettete Laufzeit
ausgenommen) → Error 905 „Source too large“. Zusätzlich erkennt der Lexer
Include-Zyklen sofort (Error 9 „circular include of …“). Pfade in `{$I}`
bleiben wie in TP erlaubt (eine Beschränkung auf Dateinamen hilft gegen die
Vervielfachung nicht und bräche TP-Quelltexte).

### Tests

`compiler/limits_test.go`, jeweils mit `ctx`-Timeout von 2 s und Prüfung des
Speicherverbrauchs (`runtime.MemStats` vorher/nachher, z. B. < 64 MB):

- 400 KB flacher Code in einer Zeile wird so schnell übersetzt wie auf viele
  Zeilen verteilt (Punkt 1); Spaltenangaben in Meldungen unverändert.
- `var a, b, c: array[1..2000000000] of Byte;` → 49, ohne großen
  Speicherverbrauch (Punkt 2).
- 100 000 verschachtelte Klammern, `a+a+…+a` mit 100 000 Operanden,
  100 000 `else if`, 10 000 verschachtelte `begin`, tief verschachtelte
  Typen (`array … of array …`, Records) und Prozeduren → 904 (Punkt 3).
- Ein Quelltext mit mehr als `MaxTokens` Tokens → 906; ein künstlich
  ausgelöster interner Fehler → `ErrInternal` (Punkt 4).
- Jede Grenze lässt sich über `Limits` ändern und mit −1 abschalten
  (Punkt 5).
- Ein Programm mit 1 MB globaler Variablen: Modul bleibt klein (Punkt 6).
- Abbruch: großer, gültiger Quelltext mit sofort abgelaufenem `ctx` →
  `context.Canceled` bzw. `DeadlineExceeded` (Punkt 7).
- Alle bisherigen Tests unverändert grün, `TestWebCompiler` byte-gleich.

**Fertig, wenn:** Alle Tests oben liefern innerhalb von 1 s ein
`*Diagnostic` bzw. `ctx.Err()`, ohne nennenswerten Speicher zu belegen;
`FuzzCompile` läuft 10 Minuten ohne Absturz oder Hänger; alle bisherigen
Tests und `TestWebCompiler` sind unverändert grün.
- *Erledigt (Nov 25, 2026).* Punkte 1 bis 9 umgesetzt: Spalten im Lexer schrittweise (400 KB in einer Zeile: 19 s → 0,08 s); `MaxStaticData` in `check` (Error 49, ohne Speicher zu belegen); Tiefe im Parser (`ParseDepth`, Error 904); `ErrInternal`; `MaxTokens` im `source.Loader` (Error 906); `compiler.Limits` (0 = Voreinstellung, −1 = aus; `{$M}` über `MaxStackSize`: Error 17); BSS (`ir.Module.BSSBase`/`BSSSize`, Adressen am Ende von `Lower` nachgetragen); `ctx` im Lexer alle 4096 Tokens und in `check` je Routine; `FuzzCompile` 10 Minuten (8,75 Mio. Aufrufe) ohne Befund. **Abweichung vom Plan:** `structure.go` kopiert den Kontext weiter je Ebene – bei höchstens 500 Ebenen gemessen unter 0,03 s, der Umbau hätte jede Funktion des Strukturierers berührt. Tests: `compiler/limits_test.go` (lange Zeile, statische Daten, zwölf Schachtelungsfälle, knapp unter der Grenze, Tokens, `ErrInternal`, alle Grenzen einstellbar, BSS mit Laufzeitprobe, Abbruch über `ctx`), `TestCheckCanceled`, `ExampleLimits`.

## Etappe 13: Compiler-Server ✅

**Ziel:** `pascal serve` übersetzt Quelltexte aus fremder Hand im
Dauerbetrieb über JSON-Zeilen auf stdin/stdout. Der Compiler läuft nativ im
Prozess (`compiler.Compile`); Schutz geben die Grenzen aus Etappe 12.

**Entscheidungen (nach Rückfrage):** Dauerbetrieb mit JSON-Zeilen; der
Compiler läuft **nativ im Prozess**, nicht als `wasip1`-Modul in wazero.
Abgewogen wurde (Prototyp vom 25. 11. 2026): Als WASM-Sandbox gäbe es eine
harte Speichergrenze je Anfrage, Abbruch an jeder Stelle und eingegrenzte
Abstürze, aber etwa 0,4 s je Anfrage, ein eingechecktes Modul von 4,7 MB
und einen `go generate`-Schritt nach jeder Compiler-Änderung. Nativ dauert
eine Anfrage Millisekunden, dafür gilt:

- **Speicher:** Die Grenzen (`Limits`) halten den Verbrauch einer
  Übersetzung klein; eine harte Grenze gibt es nicht. `-memory` setzt
  `debug.SetMemoryLimit` (weiches Ziel der Speicherbereinigung für den
  ganzen Prozess).
- **Zeit:** `-timeout` gibt jeder Anfrage einen `ctx`; er wirkt dort, wo
  der Compiler ihn prüft (zwischen den Phasen, im Lexer alle 4096 Tokens,
  in der Typprüfung je Routine). Mit den Grenzen sind die übrigen Phasen
  kurz.
- **Abstürze:** Panics kommen als `ErrInternal` zurück, der Server läuft
  weiter. Ein `fatal error` von Go (Stacküberlauf, Speichermangel) beendet
  dagegen den Prozess; die Grenzen aus Etappe 12 sollen genau das
  verhindern (Extremfälle und Fuzzing ohne Befund). Für den Betrieb mit
  fremden Quelltexten wird ein Container mit Speichergrenze und
  automatischem Neustart empfohlen (Doku).

### Aufbau

- **`internal/compilereq`** (nur Standardbibliothek und `compiler`): Typen
  `Request`/`Response`, `Decode` (JSON, unbekannte Felder sind ein Fehler,
  damit Tippfehler in `limits` auffallen) und `Handle(ctx, Request)
  Response`. Quelltexte kommen ausschließlich aus `files` (`fstest.MapFS`);
  Dateinamen werden mit `fs.ValidPath` geprüft (kein `/` am Anfang, kein
  `..`), `IncludePaths` sind leer. `cmd/pascaljs` kann das Paket später
  übernehmen (nicht Teil dieser Etappe).
- **`pascal serve`** in `cmd/pascal`:
  - liest stdin zeilenweise, je Zeile eine Anfrage, und schreibt je Anfrage
    genau eine Antwortzeile nach stdout, in derselben Reihenfolge;
    Anfragen werden nacheinander bearbeitet;
  - Optionen: `-timeout` (je Anfrage, Standard 10 s), `-memory` (MB, setzt
    `debug.SetMemoryLimit`, Standard 0 = nicht setzen), `-maxrequest` (MB,
    Standard 64; eine längere Zeile wird verworfen und als kaputte Anfrage
    beantwortet);
  - endet mit Exit-Code 0 bei Ende von stdin; ungleich 0 nur, wenn der Start
    scheitert (ungültige Optionen) oder stdout nicht beschreibbar ist.
    Fehler einzelner Anfragen beenden den Server nie;
  - liest keine Hostdateien und nutzt keine Umgebungsvariablen.

### Protokoll

Anfrage, eine Zeile JSON (wie `pascalCompile`):

```json
{"id": 7, "files": {"name.pas": "…"}, "main": "name.pas", "target": "gojs",
 "defines": [], "stack": 0, "limits": {"maxDepth": 500, "maxStaticData": -1}}
```

- `files` Pflicht, `main` Pflicht bei mehr als einer Datei; `target`
  `"wasi"` (Standard, wie `pascal build`) oder `"gojs"`; `limits` mit den
  Feldern von `compiler.Limits` in camelCase (0 = Voreinstellung, −1 = aus).
- `id` ist optional und beliebiges JSON; die Antwort enthält es unverändert.

Antwort, eine Zeile JSON:

- Erfolg: `{"id": 7, "wasm": "<base64>"}`
- Quelltextfehler: `{"id": 7, "kind": "source", "error": "name.pas(3,9): Error 85: \";\" expected", "file": "name.pas", "line": 3, "column": 9, "code": 85}`
- kaputte Anfrage (kein JSON, unbekanntes Feld, Zeile zu lang, ungültiger
  Name, …): `{"id": 7, "kind": "request", "error": "…"}`
- interner Fehler (`compiler.ErrInternal`): `{"id": 7, "kind": "internal", "error": "…"}`
- Zeitüberschreitung: `{"id": 7, "kind": "timeout", "error": "…"}`

Die Exit-Code-Regel aus der Anforderung (0 auch bei Quelltextfehlern,
ungleich 0 nur bei internem Fehler oder kaputter Anfrage) gilt im
Dauerbetrieb je Anfrage und steht deshalb in `kind`; der Prozess selbst
endet nur am Ende der Eingabe.

### Tests

- `internal/compilereq`: gültige Anfrage (Modul byte-gleich zu
  `compiler.Compile`, als base64 in JSON), Quelltextfehler mit allen
  Feldern, kaputte Anfragen (kein JSON, unbekanntes Feld, fehlende `files`,
  fehlendes `main` bei mehreren Dateien, ungültige Namen wie `../x.pas` oder
  `/x.pas`, unbekanntes `target`), `limits` kommt im Compiler an, `id` kommt
  zurück, Zeitüberschreitung → `timeout`, Panic → `internal` (über einen
  Test-Haken im Paket, nicht über die Anfrage).
- `pascal serve` (über `run()` wie `TestCLI`): mehrere Zeilen in einer
  Eingabe, darunter Erfolg, Quelltextfehler, kaputte Zeile, zu lange Zeile,
  Zeitüberschreitung (`-timeout` sehr kurz, großer Quelltext), danach jeweils
  eine gültige Anfrage → Erfolg; Antworten in Reihenfolge, Exit-Code 0 am
  Ende.
- Keine Hostdateien: `{$I /etc/passwd}` und `{$I ../geheim.inc}` ergeben
  Quelltextfehler, auch wenn die Dateien existieren.

### Doku

- `README.md`, Abschnitt „In eigene Projekte einbinden“: neuer
  Unterabschnitt „Compiler-Server“ mit einem kurzen Beispiel – eine Anfrage
  per Shell (`echo '{…}' | pascal serve`) und ein Go-Ausschnitt, der
  `pascal serve` als Kindprozess startet und über `json.Encoder`/
  `json.Decoder` Anfragen schickt. Beide Beispiele werden beim Schreiben
  ausgeführt. Dazu die Garantien und Grenzen aus den Entscheidungen oben
  (Container empfohlen).
- Hilfetext von `pascal` (`usage`) und `pascal serve -h`.
- `CLAUDE.md`: `pascal serve` und `internal/compilereq` kurz erwähnen.

**Fertig, wenn:** `pascal serve` beantwortet eine Folge von Anfragen
einschließlich Quelltextfehler, kaputter Anfrage und Zeitüberschreitung
jeweils mit genau einer Antwortzeile und läuft danach weiter; erzeugte
Module sind byte-gleich zu `compiler.Compile`; kein Zugriff auf
Hostdateien; alle bisherigen Tests sind grün.
- *Erledigt (Nov 25, 2026).* `internal/compilereq` (`Request`, `Response`, `Decode`, `Handle`, `RequestError`; unbekannte Felder und ungültige Namen sind kaputte Anfragen, Fehler ohne Diagnostic aus `compiler.Compile` ebenso) und `pascal serve` (`cmd/pascal/serve.go`: `-timeout`, `-memory`, `-maxrequest`, Leerzeilen werden übersprungen, Strg+C ohne ANSI-Ausgabe). Tests: `internal/compilereq` (byte-gleiche Module für wasi und gojs, Quelltextfehler, neun kaputte Anfragen, Grenzen, keine Hostdateien, Zeitlimit, interner Fehler und Panic, `Example`), `cmd/pascal/serve_test.go` (Folge aus sieben Anfragen samt kaputter und zu langer Zeile, Zeitlimit, Optionen). README mit Shell- und Go-Beispiel, beide ausgeführt.

## Etappe 14: `WideChar`, 16-Bit-Ganzzahlen und UTF-8-Hilfsfunktionen ✅

**Ziel:** Einzelne Unicode-Zeichen lassen sich als Wert behandeln, und
UTF-8-Strings lassen sich zeichenweise statt byteweise verarbeiten.
`string` bleibt UTF-8 mit 255 Bytes, `Char` bleibt ein Byte. Dazu kommen
16-Bit-Ganzzahlen wie in TP: `SmallInt` neu, `Word` künftig mit 2 Byte.

**Entscheidungen (nach Rückfrage):**

- Zeichen außerhalb der Basic Multilingual Plane (U+10000 und höher, z. B.
  Emojis) passen wie in Delphi nicht in ein `WideChar`.
- `SmallInt` (16 Bit mit Vorzeichen) kommt neu hinzu. `Word` belegt
  künftig wie in TP 2 Byte, und jede Zuweisung kürzt auf 16 Bit
  (`65535 + 1` ergibt 0). Das löst die Festlegung aus Etappe 1 („Word
  4 Byte, kein 16-Bit-Überlauf“) ab. Teilbereiche und Aufzählungen belegen
  wie in TP 1, 2 oder 4 Byte. `Integer` bleibt 32 Bit.
- Im Quelltext werden Steuerzeichen (U+0000–U+001F außer Tabulator) in
  String- und Zeichenliteralen verboten, wie JSON sie in Strings nur als
  Escape erlaubt; sie bleiben über `#n` erreichbar. Bidi-Steuerzeichen
  werden im ganzen Quelltext verboten (Schutz gegen „Trojan Source“).
- Noncharacters (U+FDD0–U+FDEF und die jeweils letzten zwei Codepoints
  jeder Ebene, U+FFFE/U+FFFF bis U+10FFFE/U+10FFFF) und einzelne Surrogate
  (U+D800–U+DFFF) sind als Zeichenkonstanten verboten: weder direkt im
  Literal noch über `#n`.

### 16-Bit-Ganzzahlen und Speichergrößen

| Typ | Wertebereich | Im Speicher | Zuweisung |
| --- | --- | --- | --- |
| `SmallInt` (neu, aus Delphi) | −32768..32767 | 2 Byte, Ausrichtung 2 | kürzt auf 16 Bit mit Vorzeichen |
| `Word` (geändert) | 0..65535 | 2 Byte, Ausrichtung 2 (bisher 4) | kürzt auf 16 Bit (bisher keine Kürzung) |
| Teilbereiche | wie bisher | 1 Byte, wenn alle Werte in 0..255 bzw. −128..127 passen; **2 Byte**, wenn in 0..65535 bzw. −32768..32767; sonst 4 | auf die Speichergröße gekürzt |
| Aufzählungen | wie bisher | 1 Byte bis 256 Werte, **2 Byte** bis 65536, sonst 4 | |

- Gerechnet wird weiter in 32 Bit (`i32`); gekürzt wird nur beim Speichern,
  genau wie heute bei den 1-Byte-Typen: in WASM-Locals mit `and $FFFF` bzw.
  Vorzeichenerweiterung (`i32.extend16_s`), im Speicher über 16-Bit-Zugriffe.
- Konstanten außerhalb des Bereichs bleiben Compilerfehler (Error 76),
  Typumwandlungen (`SmallInt(x)`, `Word(x)`) kürzen.
- `SmallInt` ist ein Ganzzahltyp wie `ShortInt`; für das Ergebnis von
  Ausdrücken gilt dieselbe Regel wie heute (`Integer`, mit `LongInt` dann
  `LongInt`).
- Folgen: `SizeOf(Word)` = 2, Records und typisierte Dateien mit
  `Word`-Feldern haben das Layout von TP (binäre Dateien aus TP passen).
  `testdata/etappe4/typen.out` ändert sich (`Word 65535+1 = 0`), weitere
  Ausgaben möglicherweise bei `SizeOf` von Records; jeden Diff mit
  `-update` prüfen und im Bericht nennen. `GetDate`/`GetTime`,
  `Delay`/`Sound` haben `Word`-Parameter und laufen unverändert.

### Der Typ `WideChar`

| Eigenschaft | Festlegung |
| --- | --- |
| Herkunft | Delphi 2.0 |
| Wertebereich | `#0`..`#$FFFF` (UTF-16-Codeeinheit). Surrogate (U+D800..U+DFFF) und Noncharacters (U+FDD0..U+FDEF, U+FFFE, U+FFFF) lassen sich nicht als Konstante schreiben (Error 76), entstehen aber über `WideChar(n)` und als `High(WideChar)`; beim Dekodieren entstehen Surrogate nie |
| Darstellung | WASM-Wert `i32`, im Speicher 2 Byte, Ausrichtung 2 |
| Art | Ordinaltyp und Zeichentyp, kein Ganzzahltyp: keine Arithmetik (`w + 1` ist Error 41), aber `Ord`, `Succ`, `Pred`, `Inc`, `Dec`, `Low`, `High`, Vergleiche, `case`-Marken, Array-Index, `for`-Laufvariable, Teilbereiche (Größe nach der Tabelle oben) |
| Mengen | `set of WideChar` ist wie jede Menge mit mehr als 256 Elementen ein Fehler (Error 23); Teilbereiche innerhalb `#0`..`#255` sind erlaubt |
| Typumwandlung | `WideChar(n)` aus jedem Ordinalwert (auf 16 Bit gekürzt), `Char(w)` auf 8 Bit gekürzt, `Word(w)`, `Integer(w)` usw. wie bei anderen Ordinaltypen |
| Ausgabe als UTF-8 | 1–3 Bytes; ein Surrogat-Wert (U+D800..U+DFFF) wird als U+FFFD ausgegeben, damit nie ungültiges UTF-8 entsteht |

**Konstanten:**

- Ein String-Literal, das genau **ein** Unicode-Zeichen bis U+FFFF enthält
  (`'ä'`, `'€'`), ist zuweisungsverträglich mit `WideChar` und darf überall
  stehen, wo ein `WideChar` erwartet wird (Zuweisung, Wertparameter,
  Vergleich mit einem `WideChar`, `case`-Marke über einem `WideChar`,
  typisierte Konstante, Teilbereichsgrenze nach `WideChar(…)`). Ohne
  solchen Kontext bleibt es wie bisher ein String (bzw. `Char`, wenn es
  ein Byte lang ist), damit `Write('ä')` und `s := 'ä'` unverändert
  funktionieren.
- **Vorrang beim Vergleich:** Steht ein solches Literal einem `WideChar`
  gegenüber (`w = 'ä'`, `w < '€'`), wird es `WideChar`, und verglichen wird
  ordinal. Die Regel „`WideChar` → String beim Vergleich mit einem String“
  gilt nur für String-Ausdrücke, die kein solches Literal sind. (Für
  Zeichen bis U+FFFF käme dasselbe heraus, weil UTF-8 die Reihenfolge der
  Codepoints erhält; der ordinale Vergleich ist aber billiger und
  eindeutig.)
- Ein Literal mit einem Zeichen ab U+10000 ergibt in `WideChar`-Kontext
  Error 76 („Constant out of range“).
- `#n` mit n in 256..65535 (auch `#$20AC`) ist eine `WideChar`-Konstante,
  wie in Delphi; ausgenommen Surrogate (`#$D800`..`#$DFFF`) und
  Noncharacters (`#$FDD0`..`#$FDEF`, `#$FFFE`, `#$FFFF`), die Error 76
  „Constant out of range (surrogate)“ bzw. „(noncharacter)“ ergeben. `#n` bis 255 bleibt `Char` (ein **Byte**: `#$E9` ist also
  nicht `'é'`, das als UTF-8 zwei Bytes hat; als Abweichung dokumentieren);
  über 65535 bleibt es Error 76. `#n`-Folgen mit gemischten Größen
  (`'x'#$20AC`) sind Strings: Jedes `WideChar` darin wird als UTF-8
  eingesetzt.
- Der Lexer setzt `#n` über 255 als UTF-8 in den Wert des String-Tokens
  ein und vermerkt im Token, wenn es aus genau einem solchen `#n` besteht
  (Feld mit dem Codepoint). Die Typprüfung macht daraus eine
  `WideChar`-Konstante, sonst einen String.

**Verträglichkeit:**

| Von → nach | Regel |
| --- | --- |
| `Char` → `WideChar` | implizit, über den Ordinalwert (Byte 128..255 wird zu U+0080..U+00FF; sinnvoll nur für ASCII, als Abweichung in `docs/abweichungen.md`) |
| `WideChar` → `Char` | nur explizit mit `Char(w)` |
| `WideChar` → `string` | implizit überall, wo ein String-Wert erwartet wird: Zuweisung, Wert- und `const`-Parameter, `+`, `Concat`, Vergleich mit einem String (siehe Vorrang oben) und die Standardroutinen mit String-Argument (`Length`, `Pos`, `Copy`, `Insert`, `Assign`, `ChDir`, `MkDir`, `RmDir`, `Val`, …). Das Zeichen wird als UTF-8 eingesetzt; `Length(w)` liefert also 1–3 (Bytes). |
| `string` → `WideChar` | nie implizit (Error 26); dafür `UTF8Next` |
| `WideChar` ↔ `WideChar`/`Char` im Vergleich | ordinal, `Char` wird erweitert |
| `var`-Parameter | identischer Typ wie bisher |

**Ein- und Ausgabe:**

- `Write(w)`/`Write(w:n)` schreibt das Zeichen als UTF-8; die Breite zählt
  Zeichen, nicht Bytes (also `n − 1` Leerzeichen davor).
- `Read(F, w)` auf einer Textdatei (auch `Input`) liest eine
  UTF-8-Sequenz von 1–4 Bytes und dekodiert sie. Eine Sequenz wird immer
  ganz verbraucht; ungültige Bytes (je Byte), Überlangkodierungen und
  Zeichen ab U+10000 (alle 4 Bytes zusammen) ergeben einmal `#$FFFD`. Am
  Zeilenende `#10`, am Dateiende `#26`, wie `_ReadChar`.
- `file of WideChar` speichert 2 Bytes little-endian, wie jede typisierte
  Datei die Rohbytes.
- `Str`/`Val` gibt es für `WideChar` nicht; `UpCase` bleibt auf `Char`
  beschränkt.

**`for … in` über Strings:** Ist die Laufvariable ein `WideChar`, läuft die
Schleife über die **Zeichen** des Strings (dekodiert wie `UTF8Next`, also
ungültige Bytes und Zeichen ab U+10000 als `#$FFFD`). Ist sie ein `Char`,
bleibt es bei den Bytes. Das ist eine kleine eigene Erweiterung von
`for … in` (Delphi kennt den Fall nicht, weil Strings dort UTF-16 sind).

**Hinweis für die Doku:** `s[i]` ist ein **Byte**. `w := s[1]` mit
`s = 'ä'` ergibt `'Ã'` (U+00C3, das erste UTF-8-Byte über die
`Char`→`WideChar`-Regel). Zeichenweise Zugriffe gehen über `UTF8Next`
bzw. `for … in` mit `WideChar`; das gehört mit Beispiel in
`docs/units.md`.

### Prüfungen des Quelltexts

| Was | Wo | Fehler |
| --- | --- | --- |
| Steuerzeichen U+0000–U+001F außer Tabulator (U+0009) **direkt** in einem String- oder Zeichenliteral `'…'` | Lexer, beim Lesen des Literals | 907 „Invalid character in string literal (control character U+001B); use #27“ (Stelle des Zeichens) |
| Noncharacter **direkt** in einem Literal (U+FDD0–U+FDEF, U+xFFFE, U+xFFFF aller Ebenen) | Lexer, beim Lesen des Literals | 907 „Invalid character in string literal (noncharacter U+FFFE)“ |
| Surrogat oder Noncharacter über `#n` (`#$D800`..`#$DFFF`, `#$FDD0`..`#$FDEF`, `#$FFFE`, `#$FFFF`) | Lexer, bei `#n` | 76 „Constant out of range (surrogate)“ bzw. „(noncharacter)“ |
| Surrogat direkt im Quelltext | `source.Loader` (UTF-8-Prüfung, schon vorhanden) | 900 wie bisher: kodierte Surrogate sind kein gültiges UTF-8 |
| Bidi-Steuerzeichen U+202A–U+202E und U+2066–U+2069 **irgendwo** im Quelltext, auch in Kommentaren und Literalen | `source.Loader`, gleich nach der UTF-8-Prüfung | 908 „Bidirectional control character (U+202E)“, in Literalen mit Hinweis auf `#$202E` |

- Vorbild sind JSON (RFC 8259: Steuerzeichen in Strings nur als Escape)
  und Rust bzw. GCC (`-Wbidi-chars`), die Bidi-Steuerzeichen wegen
  CVE-2021-42574 („Trojan Source“) ablehnen: Mit ihnen kann ein Editor
  Quelltext anders anzeigen, als er übersetzt wird.
- Über `#n` bleibt alles erreichbar: `#27` für ANSI-Sequenzen, `#7`,
  `'Zeile'#13#10`, nach dieser Etappe auch `#$202E`. Zeilenumbrüche im
  Literal sind wie bisher Error 8.
- Weiter erlaubt: Tabulator im Literal, Steuerzeichen und Noncharacters in
  Kommentaren (außer Bidi), Null-Breite-Zeichen in Strings und Kommentaren,
  Typumwandlungen wie `WideChar($FFFE)` und `High(WideChar)` (Werte, keine
  Zeichenkonstanten) und alles im laufenden Programm (`Chr(7)`, eingelesene
  Dateien; `Read` und `UTF8Next` dekodieren Noncharacters als gültige
  Zeichen, Surrogat-Werte gibt `Write` als U+FFFD aus).
- **TP-Kompatibilität:** TP nahm jedes Byte im Literal an; alte
  DOS-Programme enthalten oft ein rohes ESC für ANSI-Sequenzen. Sie brechen
  jetzt mit 907 ab und müssen auf `#27` umgestellt werden (Abweichung).

### UTF-8-Hilfsfunktionen in `rtl/system.pas`

Alle in Pascal, öffentlich in der System-Unit. „Zeichen“ heißt
Unicode-Codepoint; ein ungültiges Byte zählt als ein Zeichen und dekodiert
zu `#$FFFD`. Indizes sind wie bei `Copy` 1-basiert.

| Routine | Wirkung |
| --- | --- |
| `function UTF8Length(const S: string): Integer` | Anzahl der Zeichen |
| `function UTF8Next(const S: string; var Index: Integer): WideChar` | dekodiert das Zeichen ab Byte `Index` und setzt `Index` dahinter; `Index` außerhalb von 1..`Length(S)` → `#0`, `Index` bleibt |
| `function UTF8Index(const S: string; CharIndex: Integer): Integer` | Byte-Index des `CharIndex`-ten Zeichens; hinter dem letzten Zeichen `Length(S) + 1`, unter 1 → 1 |
| `function UTF8Copy(const S: string; Index, Count: Integer): string` | wie `Copy`, aber in Zeichen gezählt (zerschneidet nie ein Zeichen) |

Nicht aufgenommen: Löschen und Einfügen in Zeichen (geht mit `UTF8Index`
plus `Delete`/`Insert`).

### Umsetzung (Hinweise)

- `compiler/internal/types/types.go`: neue Arten `KWideChar` **direkt
  hinter `KChar`** und `KSmallInt` **zwischen `KByte` und `KInteger`**
  (dann stimmen `IsInteger` = `KShortInt`..`KLongInt` und `IsReal` ab
  `KReal` weiter). `WideChar` und `SmallInt` mit `size: 2`, `Word` mit
  `size: 2`; `Enum.Size` und `Subrange.Size` um die 2-Byte-Stufe
  erweitern; Zeichentyp-Prüfungen (`IsOrdinal`, Ausrichtung) ergänzen.
- **16-Bit-Speicherzugriffe:** `ir` bekommt `MemI16` und `MemU16`
  (bisher nur `MemI8`, `MemU8`, `MemI32` und Gleitkomma); `codegen` nutzt
  `i32.load16_s`/`i32.load16_u`/`i32.store16` (Opcodes hat der Encoder
  schon) und kürzt Locals mit `and $FFFF` bzw. `i32.extend16_s` (dafür in
  `ir` eine Operation `Ext16` analog zu `Ext8`); `encode`
  schreibt 2-Byte-Werte für typisierte Konstanten.
- `compiler/internal/check/universe.go`: `WideChar` und `SmallInt` als
  vordefinierte Typen; `UTF8…` kommen über `rtl/system.pas`.
- `compiler/internal/check/expr.go`: `isStringish` wird an acht Stellen
  benutzt (u. a. `stringExpr` für alle Standardroutinen mit
  String-Argument, `compatible`, `isAssignable`, `binary`, `read`,
  `write`) – jede Stelle ausdrücklich auf die Regeln oben prüfen.
  `compatible` prüft Ordinaltypen vor Strings; `Char` gegen `WideChar`
  muss dort als verträglich (ordinal) gelten. Literale mit einem Zeichen
  bis U+FFFF im `WideChar`-Kontext.
- `compiler/internal/lexer`: `#n` bis 65535 zulassen, UTF-8 in den Wert
  einsetzen, Codepoint im Token vermerken (siehe Konstanten).
- `compiler/internal/check/stmt.go` und `ir/lower.go`: `for … in` mit
  `WideChar`-Laufvariable über Strings (über `UTF8Next`).
- `compiler/internal/ir/lower_builtin.go` und `lower_expr.go`: `Write` und
  `Read` für `WideChar`, Umwandlung `WideChar` → String an allen
  Stellen von `isStringish`.
- `rtl/system.pas`: `_WriteWideChar`, `_ReadWideChar`, `_WideCharToStr`
  (UTF-8-Kodierung, 1–3 Bytes, Surrogate → U+FFFD) und die öffentlichen
  Routinen aus der Tabelle; keine neuen Intrinsics.
- Neue Fehlernummern nur für die Quelltext-Prüfungen: 907 und 908 in
  `compiler/internal/source/error.go`; sonst reichen 26, 41, 76 und 23.
- Lexer: im String-Literal jedes Zeichen unter U+0020 außer Tabulator und
  jedes Noncharacter mit 907 ablehnen; bei `#n` Surrogate und
  Noncharacters mit 76. `source.Loader`: nach `utf8.Valid` die Bidi-Codepoints
  suchen (die Position wie bei Error 900 bestimmen).

### Tests

- `testdata/etappe14/ganzzahl16.pas`: `SmallInt` und `Word` mit Überlauf
  bei Zuweisung (`32767 + 1` → −32768, `65535 + 1` → 0), auch als
  Record-Feld, Array-Element, `var`-Parameter und in typisierten
  Konstanten; `SizeOf` von `SmallInt`, `Word`, Teilbereichen (`0..1000`
  → 2, `-1..40000` → 4) und einer Aufzählung mit 300 Werten (→ 2);
  `file of Word` mit Dateigröße = 2 × Anzahl; Typumwandlungen.
- `testdata/etappe14/widechar.pas`: Zuweisungen aus Literalen (`'ä'`,
  `'€'`, `#$20AC`), `Ord`, `Succ`/`Pred`, `Inc`/`Dec`, `Low`/`High`,
  Vergleiche mit `Char`, `WideChar` und Literalen (ordinal), `case` mit
  `WideChar`-Marken, Array mit `WideChar`-Index, Verkettung mit Strings,
  `Length(w)`, `Write` mit Breite, Surrogat-Wert in `Write` (→ U+FFFD),
  Typumwandlungen in beide Richtungen, `SizeOf(WideChar)` = 2, `#$E9`
  gegen `'é'`, `s[1]`-Falle.
- `testdata/etappe14/utf8.pas`: alle Hilfsfunktionen, auch mit
  ungültigen Bytes (`#$FF`), abgeschnittenen Sequenzen, leeren Strings,
  Indizes außerhalb; `for … in` mit `WideChar` und mit `Char` über
  denselben String.
- `testdata/etappe14/lesen.pas` mit `.in`: `Read` einzelner `WideChar`
  aus einer Eingabe mit Umlauten, `€`, einem Emoji (→ einmal `#$FFFD`),
  einem ungültigen Byte und Zeilenende (`#10`).
- `testdata/etappe14/datei.pas`: `file of WideChar` schreiben und lesen,
  Dateigröße = 2 × Anzahl.
- Fehlertests (`*.err`): `set of WideChar` (23), Emoji-Literal an
  `WideChar` (76), `#70000` (76), String-Variable an `WideChar` (26),
  `w + 1` (41), `WideChar` an `var c: Char` (26), `SmallInt`-Konstante
  40000 (76).
- `compiler/internal/check/testdata`: Symbol-Golden-Test mit `WideChar`
  und `SmallInt` in Typ-, Konstanten- und Variablendeklarationen.
- Lexer-Test für `#256`, `#$FFFD` (größter erlaubter Wert unterhalb der
  Noncharacters), `#$FFFF` und `#$FFFE` (76, noncharacter), `#$FDD0` (76),
  `#$D800` und `#$DFFF` (76, surrogate), `#$D7FF` und `#$E000` (erlaubt),
  `#65536` (76) – der bisherige Fall „# zu groß“ mit `#256` ändert sich.
- Quelltext-Prüfungen (Lexer- bzw. Source-Tests und `*.err`): rohes ESC und
  NUL im Literal (907 an der Stelle des Zeichens, Meldung mit `#27` bzw.
  `#0`), Tabulator im Literal erlaubt, `#27` erlaubt, Steuerzeichen im
  Kommentar erlaubt; U+202E im Kommentar, im Literal und in einer
  `{$I}`-Datei (908 mit Datei und Stelle), U+2066 ebenso; U+FFFE, U+FDD0
  und U+10FFFF im Literal (907, noncharacter), im Kommentar erlaubt;
  U+200B im Literal erlaubt; `WideChar($FFFE)` und `High(WideChar)`
  übersetzen.
- Prüfen, dass kein bestehendes Testprogramm und kein Beispiel in
  `web/beispiele/` ein rohes Steuerzeichen im Literal enthält.
- Bestehende Golden-Files mit `-update` neu schreiben und jeden Diff prüfen
  (mindestens `typen.out`).
- Alle neuen Programme laufen wie üblich auch unter `gojs`, mit erzwungener
  Frame-Ablage und mit dem Browser-Compiler (byte-gleich).

### Doku

- `PLAN.md`: Typabbildung (`Word` 2 Byte, Zeilen `SmallInt` und
  `WideChar`), „Festlegungen zu Wertebereichen“ (Word mit 16-Bit-Kürzung),
  Regel für Teilbereiche und Aufzählungen, Abschnitt Zeichensatz (Hinweis
  auf `WideChar` und die Hilfsfunktionen), Tabelle der Erweiterungen um
  `WideChar` (Delphi 2.0), `SmallInt` und `for … in` mit `WideChar`.
- `CLAUDE.md`: Typtabelle (`Word`, `SmallInt`, `WideChar`, Teilbereiche
  und Aufzählungen), Erweiterungsliste.
- `docs/units.md`: Typtabelle (`SmallInt`, `Word` mit 2 Byte, `WideChar`),
  `WideChar` (Konstanten, Ein-/Ausgabe), die vier Routinen mit Beispielen,
  ausdrücklich `UTF8Next` statt `s[i]` für Zeichen.
- `docs/abweichungen.md`: Zeilen für Etappe 14 (Umwandlung `Char` →
  `WideChar` über den Ordinalwert, `#128`..`#255` als Byte, `#$FFFD` für
  ungültige Eingaben, Surrogate → U+FFFD, `for … in` mit `WideChar`,
  `Length(w)` in Bytes, Steuerzeichen in Literalen nur über `#n`,
  Bidi-Steuerzeichen verboten, Noncharacters und Surrogate als
  Zeichenkonstanten verboten, Fehler 907 und 908); die Zeile aus Etappe 1
  zu `Word` als überholt kennzeichnen.
- `README.md`, Abschnitt Umfang: `WideChar`, `SmallInt`, 16-Bit-`Word` und
  UTF-8-Hilfsfunktionen.

**Fertig, wenn:** ein Programm Umlaute und `€` als `WideChar` speichern,
vergleichen, in `case` verwenden, ausgeben und einlesen kann; die
Hilfsfunktionen zählen, kopieren und durchlaufen UTF-8-Strings zeichenweise
auch mit ungültigen Bytes korrekt; `SmallInt` und `Word` belegen 2 Byte und
laufen bei Zuweisung wie in TP über; rohe Steuerzeichen in Literalen und
Bidi-Steuerzeichen im Quelltext werden mit 907 bzw. 908 abgelehnt,
Noncharacters und Surrogate als Zeichenkonstanten mit 907 bzw. 76; alle
Fehlertests melden die erwarteten
Nummern; alle bisherigen Tests (mit geprüften Diffs) sind unter WASI,
`gojs` und mit dem Browser-Compiler grün.
- *Erledigt (Nov 26, 2026).* `SmallInt` neu, `Word`, Teilbereiche und Aufzählungen mit 2 Byte (IR `MemI16`/`MemU16`, `Ext16`); `WideChar` als Basistyp hinter `Char`, Verträglichkeit über `charPair`/`isWide` statt über `host` (sonst würden `'a'..'z'`-Teilbereiche zu `WideChar`), Literale mit einem Zeichen über `wideLiteral` im Kontext (Zuweisung, Parameter, Vergleich, `case`, typisierte Konstante, Teilbereich, Array-Index); `#n` bis 65535 mit `CodePoint` im Token; Prüfungen 907 (Lexer) und 908 (`source.Loader`); Laufzeit `_WideCharToStr`, `_WriteWideChar`, `_ReadWideChar`, `UTF8Length`/`Next`/`Index`/`Copy`, `for … in` über `UTF8Next`. **Entscheidung bei der Umsetzung:** ungültige UTF-8-Folgen nach der Unicode-Empfehlung (maximal subpart, wie der Encoding-Standard der Browser) je Abschnitt als ein `#$FFFD`, nicht je Byte wie Go – nur so verhalten sich `Read` (sieht nur ein Byte voraus) und `UTF8Next` gleich; ein Byte, das nie gültig ist (`C0`, `FF`, …), bleibt ein eigenes Zeichen. Geänderte Golden-Files: `typen.out` (`Word 65535+1 = 0`, `SizeOf(w)` = 2), `deklarationen.sym` (Größen von `Word` und Teilbereich `1000..1100`), `lexer/zeichen_zu_gross.pas` (`#300` ist jetzt erlaubt, Test nutzt `#70000`). Tests: `testdata/etappe14/` (vier Programme, zehn Fehlertests), Lexer- und Source-Tests, `breit.sym`, Frame-Ablage. Nebenbei: `TestServeTimeout` mit mehr Abstand (unter Last lief auch die kleine Anfrage ins 20-ms-Limit).

## Etappe 15: Unit `Dos` erweitern und Ortszeit ✅

**Ziel:** Die Unit `Dos` bekommt die Routinen für Dateiattribute, Dateizeit,
Verzeichnissuche, Pfade und Umgebungsvariablen, die Lehrprogramme typisch
benutzen. `GetDate`, `GetTime` und Dateizeiten liefern Ortszeit statt UTC.

**Befund vor der Etappe (27. 11. 2026):** `GetDate`/`GetTime` stimmen unter
WASI und `gojs` auf die Sekunde mit der Systemuhr überein, aber in **UTC**
(Test unter Europe/Berlin: Programm 13:58, lokal 14:58 CET). WASI Preview 1
kennt keine Zeitzone, und die Laufzeit bekommt auch sonst keine.

**Entscheidungen** (1 und 4 nach Rückfrage; 2, 3 und 5 als Vorschlag
angenommen, ohne Widerspruch):

1. *Entschieden:* Ortszeit über einen festen UTC-Versatz beim Programmstart
   (Variante A), siehe „Ortszeit“.
2. `SearchRec.Name` und `PathStr`/`DirStr`/`NameStr`/`ExtStr` als `string`
   mit 255 Bytes statt TP-Längen (12, 79, 67, 8, 4), damit lange Namen nicht
   abgeschnitten werden.
3. Zusätzlich zu den gewünschten Routinen `DosError`, `DateTime`,
   `PackTime`, `UnpackTime` und die Attributkonstanten (ohne sie lassen sich
   `GetFAttr`, `GetFTime` und `FindFirst` nicht sinnvoll benutzen).
4. *Entschieden:* Nur `Directory` und `Hidden` haben eine Wirkung.
   `ReadOnly`, `SysFile`, `Archive` und `VolumeID` werden nie gemeldet und
   beim Suchen ignoriert (kein Probe-Öffnen; WASI kennt keine Rechtebits).
5. `pascal run` gibt die Umgebung des Hosts an das Programm weiter (wie ein
   natives Programm); `runner` und Loader geben ohne Angabe keine weiter.

### Neue Routinen und Typen in `rtl/dos.pas`

| Routine | Festlegung |
| --- | --- |
| `procedure GetFAttr(var F; var Attr: Word)` | `F` zugewiesen (offen oder geschlossen). Nur zwei Bits haben eine Wirkung (Entscheidung 4): `Directory` aus dem Dateityp, `Hidden` für Namen mit `.` am Anfang (Unix-Konvention). `ReadOnly`, `SysFile`, `Archive` und `VolumeID` sind nie gesetzt; eine normale Datei hat also `Attr` = 0. Fehlt die Datei: `DosError` = 2 bzw. 3. |
| `procedure GetFTime(var F; var Time: LongInt)` | `F` geöffnet; Änderungszeit (`mtim`) als gepackte DOS-Zeit in Ortszeit. Nicht geöffnet: `DosError` = 6 (`// TP-ANNAHME`). |
| `procedure FindFirst(Path: PathStr; Attr: Word; var S: SearchRec)` | Muster mit `*` und `?` im letzten Teil von `Path`, Groß-/Kleinschreibung beim Vergleich egal (wie DOS; der Dateizugriff selbst bleibt beim Host). `*` und `*.*` passen auf alle Namen (auch ohne Punkt). Normale Dateien immer; Verzeichnisse nur mit `Directory`, versteckte nur mit `Hidden` in `Attr`; die übrigen Bits in `Attr` haben keine Wirkung. `.` und `..` werden nie geliefert. Kein Treffer: `DosError` = 18, Pfad fehlt: 3. |
| `procedure FindNext(var S: SearchRec)` | nächster Treffer, am Ende `DosError` = 18. Reihenfolge wie vom Host (nicht sortiert). |
| `function FExpand(Path: PathStr): PathStr` | vollständiger Pfad ab der Wurzel wie `GetDir`: `/a/b/datei.txt`, mit `/` als Trenner, `.` und `..` aufgelöst, ohne Laufwerk und ohne Großschreibung. |
| `procedure FSplit(Path: PathStr; var Dir: DirStr; var Name: NameStr; var Ext: ExtStr)` | reine Zeichenkettenoperation: `Dir` mit abschließendem Trenner (`\` und `/` gelten beide), `Ext` mit Punkt (letzter Punkt im letzten Teil). |
| `function FSearch(Path: PathStr; DirList: string): PathStr` | zuerst das aktuelle Verzeichnis, dann die Verzeichnisse aus `DirList` (getrennt durch `;`); liefert den ersten Pfad zu einer vorhandenen **Datei**, sonst `''`. |
| `function GetEnv(EnvVar: string): string` | Wert der Variable; zuerst exakter Name, dann ohne Rücksicht auf Groß-/Kleinschreibung (`// TP-ANNAHME`: DOS speicherte Namen groß). Fehlt sie: `''`. |
| `function EnvCount: Integer` | Anzahl der Variablen. |
| `function EnvStr(Index: Integer): string` | `'NAME=WERT'` der `Index`-ten Variable (ab 1), außerhalb `''`. |
| `function DosVersion: Word` | immer 5, also `Lo` = 5 (Hauptversion), `Hi` = 0. |

Dazu (Entscheidung 3):

- `var DosError: Integer` – Fehler der letzten Dos-Routine (0, 2, 3, 6, 18).
- Konstanten `ReadOnly = $01`, `Hidden = $02`, `SysFile = $04`,
  `VolumeID = $08`, `Directory = $10`, `Archive = $20`, `AnyFile = $3F`.
- `type DateTime = record Year, Month, Day, Hour, Min, Sec: Word end`,
  `procedure PackTime(var T: DateTime; var P: LongInt)`,
  `procedure UnpackTime(P: LongInt; var T: DateTime)` – gepackt wie DOS
  (Bits: Jahr−1980, Monat, Tag, Stunde, Minute, Sekunde/2).
- `type SearchRec = record Fill: array[1..21] of Byte; Attr: Byte; Time:
  LongInt; Size: LongInt; Name: string end` (Entscheidung 2: `Name` mit 255
  Bytes; `Fill` enthält einen Zeiger auf den Suchzustand im Heap).
  Größe über 2 GB wird auf `MaxLongInt` gekürzt.
- `PathStr`, `DirStr`, `NameStr`, `ExtStr` = `string` (Entscheidung 2).
- Herkunft: Beim Umsetzen gegen die TP-4.0-Referenz prüfen, welche
  Routinen es erst ab TP 5.0 gibt (vermutlich `FExpand`, `FSplit`,
  `GetEnv`, `DosVersion`); die gehören dann in die Tabelle der
  Erweiterungen.

**Suchzustand:** `FindFirst` legt den Zustand (Verzeichnis-Handle, Cookie
von `fd_readdir`, Muster, Attribute, Lesepuffer) im Heap ab, `FindNext` liest
ihn, beim Ende (`DosError` = 18) wird er freigegeben. Bricht ein Programm
eine Suche vorher ab, bleibt er bis Programmende liegen (TP 4.0 hat kein
`FindClose`; dokumentieren).

### Ortszeit (Entscheidung 1)

**Wie Go es macht** (`$GOROOT/src/time`): Unter `GOOS=js` nimmt Go einmal
beim Start `new Date().getTimezoneOffset()` und rechnet danach mit diesem
festen Versatz (Zone „UTC+1“, `zoneinfo_js.go`). Unter `GOOS=wasip1` ist
`time.Local` immer UTC („zoneinfo is managed by the runtime“,
`zoneinfo_wasip1.go`). `-tags timetzdata` bettet die IANA-Datenbank
(`zoneinfo.zip`, gut 400 KB) ins Programm ein, damit `time.LoadLocation`
ohne Systemdateien funktioniert; den Namen der Zone muss das Programm selbst
bekommen, z. B. aus `Intl.DateTimeFormat().resolvedOptions().timeZone` im
Browser. Für WasmPascal hieße das: gut 400 KB zusätzlich in **jedem**
übersetzten Programm (heute meist 30–60 KB) – zu viel. Übernehmen lässt
sich die Idee, die Regeln der einen Zone vom Host zu bekommen (Variante B).

**Variante A – fester Versatz (gewählt):**

- Die Laufzeit liest beim Start die Umgebungsvariable
  `WASMPASCAL_UTC_OFFSET` (Minuten östlich von UTC, z. B. `60` für CET,
  `120` für CEST). Fehlt sie, gilt wie bisher UTC.
- `GetDate`, `GetTime`, `GetFTime` und `SearchRec.Time` rechnen mit diesem
  Versatz. Er gilt für die ganze Laufzeit: Ein Wechsel der Sommerzeit
  während des Laufs und Dateizeiten aus der anderen Jahreshälfte sind um
  eine Stunde verschoben (Abweichung, dokumentieren).
- Wer setzt sie: `pascal run` aus `time.Now().Zone()`; `web/loader.js`
  aus `new Date().getTimezoneOffset()`, wenn `env` sie nicht schon enthält;
  `runner` als Bibliothek nur, wenn der Aufrufer sie in `Env` angibt.
**Verworfen – Variante B (Zeitzonenregel):** Der Host hätte die Regel der
lokalen Zone als POSIX-TZ-String (`CET-1CEST,M3.5.0,M10.5.0/3`) in `TZ`
übergeben, die Laufzeit sie in Pascal ausgewertet; dann stimmten auch
Sommerzeitwechsel und Dateizeiten aus der anderen Jahreshälfte. Nach
Rückfrage zugunsten der einfacheren Variante A zurückgestellt; bei Bedarf
später nachrüstbar, ohne Variante A zu brechen (`TZ` hätte Vorrang).

### Unterste Schicht, Runner, Loader

- Neue WASI-Importe in `compiler/internal/abi`: `environ_sizes_get`,
  `environ_get`, `fd_readdir`, `path_filestat_get`. In `rtl/system.pas`
  gemeinsame `Sys…`-Routinen dafür; Umgebung unter `gojs` aus dem Speicher
  hinter `argv` (dort legt `wasm_exec.js` sie ab, Ende mit einem
  Null-Zeiger). Für die Dos-Unit bekommt die System-Unit Routinen mit `_`
  im Interface (Pfad normalisieren wie `NormPath`, Umgebung lesen, Datei
  stat/readdir), damit `dos.pas` nichts doppelt implementiert.
- `runner.Options` bekommt `Env []string` (`"NAME=WERT"`; nil = leere
  Umgebung) mit Doku-Kommentar und Beispiel. `pascal run` übergibt
  `os.Environ()` plus `WASMPASCAL_UTC_OFFSET` (Entscheidung 5).
- `web/loader.js`: Option `env` (Objekt Name → Wert) an `go.env`; die
  WASI-Funktionen `fd_readdir` und `path_filestat_get` für den Datei-Host.
  Der Host-Vertrag wächst um `readdirSync(path)` (Namen, ohne `.`/`..`) und
  `mtimeMs` in `statSync`/`fstatSync` (Node liefert beides schon);
  `node-run.js` reicht seine Umgebung mit `--env` weiter (sonst keine).
- Tests mit fester Uhr: `runner` bekommt eine nicht exportierte
  Testmöglichkeit für `WithWalltime`, damit Datum und Uhrzeit in Tests
  feststehen.

### Tests

- `testdata/etappe15/` (laufen wie üblich auch unter `gojs`):
  `fsplit.pas` (Pfade mit `\` und `/`, ohne Endung, mehrere Punkte,
  Punkt im Verzeichnis), `fexpand.pas` (nach `ChDir`, mit `..`),
  `fsearch.pas` (Treffer im aktuellen Verzeichnis, in der Liste, Verzeichnis
  statt Datei, kein Treffer), `findfirst.pas` (Muster `*.txt`, `?`,
  `*.*`, Verzeichnisse nur mit `Directory`, versteckte Datei, kein Treffer
  18, fehlender Pfad 3; Ausgabe ohne Abhängigkeit von der Reihenfolge, z. B.
  gezählt oder sortiert im Programm), `fattr.pas` (`GetFAttr` für Datei,
  Verzeichnis, fehlende Datei), `ftime.pas` (`GetFTime` + `UnpackTime` +
  `PackTime` hin und zurück; Plausibilität statt fester Zeit),
  `umgebung.pas` (mit `.env`-Datei neben `.args`/`.in`: `GetEnv`,
  `EnvCount`, `EnvStr`, Groß-/Kleinschreibung), `dosversion.pas`.
- Harness: optionale `name.env` (Zeilen `NAME=WERT`) für beide Ziele.
- `runner`-Tests mit fester Uhr und `WASMPASCAL_UTC_OFFSET`: Datum,
  Uhrzeit, Wochentag und Tageswechsel (23:30 UTC mit +60 → nächster Tag,
  00:30 UTC mit −300 → Vortag), Schaltjahr (29. 2.), Jahreswechsel, ein
  Versatz mit halben Stunden (+330), ohne Variable UTC; `GetFTime` einer
  Datei mit bekannter Änderungszeit.
- `pascal run` übergibt den Versatz des Systems (Test mit gesetztem `TZ`
  des Go-Prozesses, z. B. `TZ=Asia/Kolkata` → 330).
- `GetFAttr` und `FindFirst` melden für eine schreibgeschützte Datei kein
  `ReadOnly` (Entscheidung 4).

### Doku

- `docs/units.md`: Abschnitt Dos neu (alle Routinen, Typen, Konstanten,
  `DosError`, Ortszeit).
- `docs/abweichungen.md`: Ortszeit über den festen Versatz beim Start
  (Sommerzeitwechsel während des Laufs und Dateizeiten aus der anderen
  Jahreshälfte um eine Stunde verschoben),
  Attribute (nur `Directory` und `Hidden` per Punkt), lange Namen in
  `SearchRec`/`PathStr`, Pfade mit `/` in `FExpand`, keine `.`/`..` in
  `FindFirst`, Reihenfolge vom Host, Suchzustand ohne `FindClose`;
  Zeile „Dos: nur Datum und Uhrzeit, UTC“ (Etappe 7) als überholt.
- `PLAN.md`: „Weggelassen“ (Dos) anpassen, ggf. Erweiterungstabelle;
  `README.md` (Umfang), `web/README.md` (Host-Vertrag, `env`),
  `CHANGELOG.md` (Unreleased).

**Fertig, wenn:** alle genannten Routinen unter WASI und `gojs` dieselben
Ergebnisse liefern; `GetDate`/`GetTime` mit gesetztem Versatz Ortszeit
liefern (geprüft mit fester Uhr) und `pascal run` den Versatz des Systems
übergibt; alle bisherigen Tests sind grün.
- *Erledigt (Nov 27, 2026).* `rtl/dos.pas` mit allen Routinen, Typen, Konstanten und `DosError`; Ortszeit über `WASMPASCAL_UTC_OFFSET`. System-Unit: WASI-Importe `environ_sizes_get`, `environ_get`, `fd_readdir`, `path_filestat_get`; im Interface `_EnvCount`, `_EnvStr`, `_FullPath`, `_FileName`, `_FileStat`, `_FileStatF`, `_DirOpen`, `_DirNext`, `_DirClose`; Umgebung unter `gojs` hinter `argv`. `runner.Options.Env` (mit `ExampleRun_env`) und eine Uhr für Tests im Paket; `pascal run` gibt die Umgebung des Rechners plus Versatz weiter; Loader: Option `env`, `fd_readdir`, `path_filestat_get`, `mtim`, Host-Vertrag um `readdirSync` und `mtimeMs` erweitert; `node-run.js` mit `--env`, `--setenv`, `--emptyenv`; Harness mit `name.env`. Herkunft geklärt: `DosVersion`, `EnvCount`, `EnvStr`, `FExpand`, `FSearch`, `FSplit`, `GetEnv` sind laut README zu TP 5.0 dort neu (Erweiterungstabelle). Nebenbei behoben: `GetTime` lieferte bei Bruchteilen wie 0,25 s wegen der `f64`-Genauigkeit der Nanosekunden manchmal einen Hundertstel zu wenig (gefunden durch die Tests mit fester Uhr). Tests: `testdata/etappe15/` (sieben Programme, WASI und `gojs`, auch mit Frame-Ablage), `runner/zeit_test.go` (zehn Fälle mit fester Uhr, Dateizeit), `TestProgramEnv`.

## Etappe 16: Turbo Pascal 5.0 – prozedurale Typen, `ExitProc` ✅

**Ziel:** WasmPascal deckt den Sprachumfang von Turbo Pascal 5.0 ab (ohne
Overlays und Debugger, die ohne DOS bedeutungslos sind) und darf sich in
der Doku so nennen.

**Entscheidungen (nach Rückfrage):**

- Prozedurale Typen wie in TP 5.0. Damit wird `ExitProc` möglich, das es
  schon in TP 4.0 gibt, WasmPascal aber bisher fehlt.
- `VER50` ersetzt `VER40` als Bedingungssymbol.
- `RunError[(Code)]` (neu in TP 5.0, einzige neue Routine der System-Unit)
  kommt dazu.
- `{$A+}`/`{$A-}` (neu in TP 5.0) wird angenommen und für `{$IFOPT}`
  mitgeführt (Voreinstellung `A+`), wirkt aber nicht: Records und Arrays
  sind immer natürlich ausgerichtet. Steht in `docs/abweichungen.md`.
- Exit-Prozeduren laufen bei **jedem** Laufzeitfehler, auch nach einem
  WASM-Trap; der Host stößt sie nach dem Trap an (Abschnitt unten).
- Weiterhin weggelassen: Overlays (`Overlay`, `{$O}`), 8087-Emulation
  (`{$E}`), Debugger-Direktiven (`{$D}`, `{$L}`), `Exec`, `SwapVectors`,
  Interrupt-Vektoren, `DiskFree`/`DiskSize`, `SetFAttr` sowie die neuen
  Dos-Routinen `GetCBreak`, `SetCBreak`, `GetVerify` und `SetVerify`.
- Fehlernummern für prozedurale Typen wie in TP 5.0 (neue Nummern 133–145
  laut README zu TP 5.0, z. B. 142 und 143), keine eigenen.

### Prozedurale Typen

| Thema | Festlegung |
| --- | --- |
| Deklaration | `type TProc = procedure(X: Integer); TFunc = function(X: Real): Real;` Parameterlisten wie bei normalen Routinen (Wert-, `var`- und `const`-Parameter). Als Typ von Variablen, Parametern, Record-Feldern, Array-Elementen und typisierten Konstanten. |
| Zuweisung | `P := Name` mit einer Prozedur oder Funktion, die auf oberster Ebene eines Programms oder einer Unit deklariert ist. Verschachtelte Routinen und Standardroutinen der System-Unit (`WriteLn`, `Length`, …) ergeben Error 143 („Invalid procedure or function reference“), wie in TP. `{$F+}` ist nicht nötig. |
| Verträglichkeit | Gleiche Anzahl Parameter, paarweise identische Typen und Arten (Wert/`var`/`const`), bei Funktionen identischer Ergebnistyp. Parameternamen zählen nicht. Zwei prozedurale Typen mit gleicher Signatur sind zuweisungsverträglich. |
| Aufruf | `P(1)`; eine parameterlose Prozedurvariable als Anweisung `P;`. Eine parameterlose Funktionsvariable `F` in einem Ausdruck ruft auf, außer das Ziel ist selbst prozedural (`G := F` kopiert), wie in TP. |
| `nil` | `P := nil` ist erlaubt; `@P = nil`/`@P <> nil` prüft (`// TP-ANNAHME`). Ein Aufruf über `nil` ergibt Runtime error 216. |
| `@` | `@Name` ist ein `Pointer` auf die Routine. `@P` mit einer Prozedurvariable liefert ihren Wert als `Pointer` (für Vergleiche und `ExitProc`). Der Rückweg `Pointer` → prozeduraler Typ geht nur über eine Typumwandlung `TProc(Ptr)`. |
| Darstellung | `i32`: Index in die WASM-Funktionstabelle; 0 = `nil` (Slot 0 bleibt leer). Aufruf über `call_indirect` mit der WASM-Signatur des prozeduralen Typs; ein falscher Index oder eine falsche Signatur fängt WASM selbst ab (Trap → 216). Im Speicher 4 Byte. |
| Speicher | Kein Static Link nötig, weil nur Routinen der obersten Ebene zugewiesen werden dürfen. |
| Typisierte Konstanten | `const P: TProc = Name;` (auch in Records und Arrays). Der Tabellenindex steht erst im Codegenerator fest, `ir` schreibt die Bytes aber schon beim Kodieren der Konstanten. Deshalb hinterlässt `encode` einen Platzhalter (0) und trägt Stelle und Routine in eine Liste des `ir.Module` ein; der Codegenerator setzt dort den Index ein, bevor er das Datensegment schreibt. Die Routine zählt damit als adressiert. |

**Scheduler:** Ein indirekter Aufruf kann jede Routine treffen, deren
Adresse genommen wird. `analysis.MarkSuspendable` behandelt deshalb einen
indirekten Aufruf als anhaltefähig, wenn eine adressierte Routine mit
derselben WASM-Signatur anhaltefähig ist. Beim Fortsetzen ruft der
Aufrufer über den im Frame gesicherten Tabellenindex erneut auf.
Adressierte Routinen und indirekte Aufrufe stehen in einer eigenen Liste
im `ir.Module`, damit der Aufrufgraph sie kennt.

### `ExitProc`, `ErrorAddr`, `ExitCode`

- `ExitProc: Pointer` und `ErrorAddr: Pointer` sind neue Variablen der
  System-Unit (TP 4.0).
- Die Kette der Exit-Prozeduren läuft wie in TP in einer Schleife:
  `P := ExitProc; ExitProc := nil; P aufrufen`, bis `ExitProc` nil bleibt.
  Exit-Prozeduren dürfen `ExitProc` neu setzen (Verkettung), `ExitCode` und
  `ErrorAddr` lesen und ändern und Anhaltepunkte benutzen (`WriteLn`,
  `ReadLn`).
- `ErrorAddr` ist nil, wenn kein Laufzeitfehler vorliegt, sonst ein Wert
  ungleich nil (die Zeilennummer, `// TP-ANNAHME`). Setzt eine
  Exit-Prozedur `ErrorAddr := nil`, unterbleibt die Meldung „Runtime
  error …“, wie in TP.
- **Normales Ende und `Halt`:** Die Laufzeit ruft die Kette selbst (am Ende
  des Hauptprogramms und in `_Halt`), danach endet das Programm mit
  `ExitCode`.
- **Laufzeitfehler (geprüft oder Trap):** Ein Laufzeitfehler bleibt ein
  Trap wie heute; `_RunError` und `RunError` laufen nicht selbst über die
  Kette. So muss nicht jede Funktion mit einer Fehlerstelle anhaltefähig
  werden, und auch Traps ohne Prüfung (Speicherzugriff außerhalb, 202, 207
  bei `Trunc`/`Round`) sind abgedeckt. Nach dem Trap ruft der Host
  (`runner`, `web/loader.js`) eine exportierte Routine (Arbeitsname
  `_exit`) mit der Fehlernummer auf. Sie setzt den Schatten-Stack zurück,
  setzt `ExitCode` und `ErrorAddr` und lässt die Kette laufen; danach liest
  der Host `ExitCode` und `ErrorAddr` und meldet den Fehler nur, wenn
  `ErrorAddr` nicht nil ist. Die Routine ist anhaltefähig wie das
  Hauptprogramm: unter WASI mit eigener Treiberschleife wie `_start`, unter
  `gojs` treibt sie der Loader mit `resume` wie `run`. Geprüft: Eine
  wazero-Instanz bleibt nach einem Trap aufrufbar, eine Browser-Instanz
  ebenso.
- Ein Laufzeitfehler in einer Exit-Prozedur ist wieder ein Trap; der Host
  ruft `_exit` erneut und die Kette läuft mit dem Rest weiter. Weil
  `ExitProc` vor jedem Aufruf nil wird, endet das sicher.
- **Grenze:** Fremde WASI-Laufzeiten ohne unseren Runner (`wasmtime`,
  `node:wasi`) kennen `_exit` nicht; dort laufen bei Laufzeitfehlern keine
  Exit-Prozeduren (normales Ende und `Halt` gehen). Steht in
  `docs/abweichungen.md`.

### `RunError`

`procedure RunError[(Code: Word)]` beendet das Programm mit Runtime error
`Code` (ohne Parameter 0) an der Stelle des Aufrufs, wie in TP 5.0. Als
Laufzeitroutine pflegt sie die Fehlerstelle nicht, die Meldung nennt also
die Zeile des Aufrufers. Exit-Prozeduren laufen wie bei jedem anderen
Laufzeitfehler.

### Bedingungssymbol

`VER50` statt `VER40`; `WASMPASCAL` bleibt. Programme, die `VER40`
abfragen, verhalten sich wie unter TP 5.0.

### Umsetzung (Hinweise)

- `compiler/internal/types`: neuer Typ `Proc` (Signatur, Funktion oder
  Prozedur); `IsOrdinal` nein, Größe 4.
- `compiler/internal/check`: Deklaration, Verträglichkeit, Zuweisung mit
  der Kontextregel (Aufruf oder Kopie), Error 143, `@`, Typumwandlung aus
  `Pointer`, `nil`.
- `compiler/internal/lexer`: Schalter `A` (Voreinstellung `+`) in den
  Voreinstellungen, sonst ohne Wirkung.
- `compiler/internal/ir`: `CallIndirect` (Signatur, Index-Wert) und
  `FuncRef` (Tabellenindex einer Routine); Liste der adressierten Routinen
  und der Platzhalter in typisierten Konstanten im Modul.
- `compiler/internal/analysis`: indirekte Aufrufe im Aufrufgraph, Regel
  oben; `_exit` ist eine weitere Wurzel wie das Hauptprogramm.
- `compiler/internal/codegen` und `wasm`: Table-, Element- und
  Typabschnitt für die Funktionstabelle, `call_indirect`; im
  Dispatch-Code den Index im Frame sichern; Platzhalter im Datensegment
  füllen; Export `_exit` samt Treiber unter WASI.
- `rtl/system.pas`: `ExitProc`, `ErrorAddr`, `RunError`, die Schleife der
  Exit-Prozeduren am Programmende und in `_Halt`, die Routine hinter
  `_exit`.
- `runner/rterror.go`, `web/loader.js`: nach einem Trap `_exit` aufrufen,
  danach `ExitCode`/`ErrorAddr` auswerten; Ausgaben der Exit-Prozeduren
  erscheinen vor der Meldung „Runtime error …“.

### Doku

- Der ausdrückliche Hinweis „ohne OOP“ entfällt überall in der Doku
  (`README.md` zweimal, `CLAUDE.md`, Kopf von `PLAN.md`); dass es keine
  Objekte gibt, folgt aus „Turbo Pascal 5.0“ (OOP kam erst mit 5.5).
  Bereits veröffentlichte Einträge in `CHANGELOG.md` (0.1.0) bleiben
  unverändert.
- Überall „Turbo Pascal 4.0“ → „Turbo Pascal 5.0“, wo der Sprachumfang
  gemeint ist. Die Stellen:
  - `README.md`: Einleitung, Abschnitt Sprache, Doku-Tabelle (Zeile zu
    `docs/abweichungen.md`);
  - `CLAUDE.md`: Kopfzeile, Verweis auf die Abweichungen, Arbeitsregel
    „Im Zweifel TP 4.0 nachbilden“;
  - `PLAN.md`: Titel, Ziel, Sprachumfang, Einleitung der
    Erweiterungstabelle („über TP 5.0 hinaus“; die Zeilen der
    Dos-Routinen aus TP 5.0 wandern dort heraus in den Sprachumfang),
    Arbeitsregel „Im Zweifel … TP 4.0“;
  - `docs/abweichungen.md`: Titel; Etappe-1-Zeile zu `VER40` als überholt
    kennzeichnen;
  - `docs/units.md`: Einleitung (Abweichungen von …);
  - `web/index.html`: Untertitel;
  - Paketdoku in `doc.go`, `compiler/compiler.go` und
    `compiler/internal/parser`; Kommentar zu `VER40` in
    `compiler/internal/source/cond.go`.
  
  Historische Aussagen bleiben („TP 4.0 kannte nur …“, die reservierten
  Wörter von TP 4.0, die sich in 5.0 nicht geändert haben, Herkunftsangaben
  wie „aus TP 4.0“).
- `PLAN.md`: Typabbildung Zeile „Prozedurale Typen“ (`i32`, Tabellenindex,
  4 Byte); Direktiven (`{$A}`); Weggelassen-Liste der Unit `Dos` anpassen
  (die vier Routinen zu Break und Verify).
- `docs/units.md`: `ExitProc`, `ErrorAddr`, `RunError`, prozedurale Typen
  in den Grundlagen.
- `docs/abweichungen.md`: Zeilen für Etappe 16 (Exit-Prozeduren bei
  Laufzeitfehlern nur mit unserem Runner und Loader, `ErrorAddr`-Wert,
  `{$A}` ohne Wirkung).

**Fertig, wenn:** Programme mit Prozedurvariablen, Funktionsparametern,
prozeduralen typisierten Konstanten und verketteten Exit-Prozeduren laufen
unter WASI, `gojs` und mit dem Browser-Compiler gleich; Exit-Prozeduren
laufen nach `Halt`, `RunError`, einem geprüften Laufzeitfehler und einem
Trap (z. B. 216, 202), auch mit `WriteLn` darin und mit einem
Laufzeitfehler in der Exit-Prozedur selbst; die Doku spricht von Turbo
Pascal 5.0; alle bisherigen Tests sind grün.

- *Erledigt (Nov 27, 2026).* Prozedurale Typen in AST (`ast.ProcType`), Parser, `types.ProcType`, Typprüfung (`autoCall`, `operand`, `procRef`, `check.CallIndirect`, `Info.ProcRefs`), IR (`CallIndirect`, `FuncSig`, `Module.Table`/`Sigs`), Analyse und Codegenerator (Table- und Element-Abschnitt, `call_indirect`, Index im Frame); `RunError`, `ExitProc`, `ErrorAddr`, `_Halt`/`_ErrorExit`/`Terminate` in `rtl/system.pas`, Export `_exit` mit Auswertung in `runner` und `web/loader.js`; `VER50`, Schalter `A`. Abweichungen von den Hinweisen oben: (1) Der Tabellenindex steht schon beim Lowering fest (Reihenfolge der ersten Verwendung), deshalb braucht `encode` keinen Platzhalter; (2) `_ErrorExit` kehrt nie zurück, sondern endet wie `Halt` über `SuspendHalt`; nach einem Laufzeitfehler kodiert der Exit-Code `ExitCode * 2 + 1` (Meldung) bzw. `ExitCode * 2` (`ErrorAddr = nil`), so wirken auch `Halt` in einer Exit-Prozedur und Anhaltepunkte ohne eigenes Protokoll; (3) das Programmende ist `_Halt(0)` (TP-ANNAHME: ein im Hauptprogramm gesetzter `ExitCode` zählt nicht); (4) `RunError` setzt Bit 16 der Fehlernummer, damit `RunError(0)` kein echter Trap ist; (5) Aufrufe als Anweisung auch über Index und Zeiger (`A[1];`, `P^;`), Error 91 sonst erst in der Typprüfung; (6) Error 142 für den Aufruf einer Variable, die keine Prozedurvariable ist (bisher 143), `@` und `Addr` auf verschachtelte Routinen ergeben 143 (bisher 83); (7) `Addr(Routine)` wie `@Routine`. Tests: `testdata/etappe16/` (14 Programme, 8 Fehlerfälle, WASI, `gojs`, Frame-Ablage), Golden-Tests `38_prozedurtypen` und `prozedurtypen.sym`, `TestMarkSuspendableIndirect`.

## Etappe 17: `Int64`, `external` und Laufzeit ohne Intrinsics ✅

**Ziel:** Programme können Funktionen des Hosts als `external` aufrufen,
und die Laufzeit erreicht WASI und `gojs` auf demselben Weg statt über die
34 fest eingebauten Intrinsics aus `compiler/internal/abi`. Neue
WASI-Aufrufe brauchen danach nur noch Pascal-Code. Für die
64-Bit-Parameter von WASI kommt der Typ `Int64` hinzu; `Comp` wird wie in
TP eine echte 64-Bit-Ganzzahl im Speicher.

**Entscheidungen (nach Rückfrage):**

- Neuer Typ `Int64` (aus Delphi 4). `Comp` wird im Speicher auf `i64`
  umgestellt; die Laufzeit benutzt `Int64`, nicht `Comp`.
- `external` wie in Borland Pascal 7/Delphi. Eigene externe Routinen in
  Programmen und Units gibt es nur für das Ziel WASI; unter `gojs` sind sie
  ein Fehler. Die Laufzeit selbst deklariert ihre WASI- **und** ihre
  `gojs`-Aufrufe mit `external` (Modul `gojs` bleibt der System-Unit
  vorbehalten).
- Nur einfache Typen an der Grenze (wie später bei `exports`, Etappe 20).
- `library` und `exports` folgen in Etappe 20, das Entfernen ungenutzten
  Codes in Etappe 18.

### Der Typ `Int64`

| Thema | Festlegung |
| --- | --- |
| Wertebereich, Darstellung | −2⁶³..2⁶³−1; WASM-Wert `i64`, im Speicher 8 Byte, Ausrichtung 8 |
| Art | Ganzzahltyp und Ordinaltyp: Arithmetik (`+ - * div mod`, Vorzeichen), Bitoperationen (`and or xor not shl shr`), Vergleiche, `Inc`, `Dec`, `Succ`, `Pred`, `Odd`, `Abs`, `Sqr`, `Low`, `High`, `Ord` (Ergebnis `Int64`), `for`-Laufvariable. **Nicht** als Index- oder Basistyp von Arrays, Mengen und Teilbereichen (Error 29 „Ordinal type expected“) und nicht als `case`-Selektor (Error 39 „Ordinal expression expected“), wie bei Real-Typen. |
| Ergebnistyp | Ist ein Operand `Int64`, wird in 64 Bit gerechnet und das Ergebnis ist `Int64`; sonst bleibt alles wie heute (32 Bit). `shl`/`shr` auf `Int64` schieben modulo 64. |
| Zuweisung | Ganzzahl → `Int64` implizit (mit Vorzeichen erweitert); `Int64` → kleinere Ganzzahltypen implizit, abgeschnitten wie heute bei `LongInt` → `Byte` (keine Überlaufprüfung, wie `{$R-}`); `Int64` → Real-Typen implizit (ab 2⁵³ gerundet). Real → `Int64` nicht direkt: `Trunc` und `Round` liefern weiter `LongInt` (TP, Überlauf 207); für größere Werte geht der Weg über `Comp` (`C := X; I := C;`, gerundet). |
| Konstanten | Dezimalkonstanten über `MaxLongInt` sind `Int64`-Konstanten (bisher Real-Konstanten), bis 9223372036854775807; darüber weiter Real. Hexkonstanten mit bis zu 8 Ziffern bleiben `LongInt` (`$FFFFFFFF` = −1), mit 9 bis 16 Ziffern sind sie `Int64`. Konstantenausdrücke falten in 64 Bit, wenn ein Operand `Int64` ist; Überlauf ist Error 76. |
| Typumwandlungen | `Int64(x)` aus Ordinalwerten und Zeigern; `LongInt(i64)` usw. schneiden ab. |
| Laufzeitfehler | Division durch 0 → 200; `Low(Int64) div -1` → 200 (WASM-Trap, wie bei `LongInt`). |
| Ein-/Ausgabe | `Write`/`WriteLn` mit Breite, `Read`/`ReadLn`, `Str`, `Val` für `Int64` (in Pascal in `rtl/system.pas`); `file of Int64` speichert 8 Byte little-endian. |

**`Comp`:** bleibt wie in TP ein **Real-Typ** (Ausdrücke rechnen in
`f64`, `Write` gibt Exponentialschreibweise aus, `Comp / Comp` ist Real),
wird aber als `i64` gespeichert: Laden mit `f64.convert_i64_s`, Speichern
rundet zur nächsten Ganzzahl (bei Gleichstand zur geraden, wie die
8087-Voreinstellung) und ergibt außerhalb des Bereichs sowie für NaN den
Wert `$8000000000000000` („indefinite“ des 8087, `// TP-ANNAHME`).
`SizeOf(Comp)` bleibt 8; Records und typisierte Dateien mit `Comp`-Feldern
haben damit das Format von TP. `Comp` ↔ `Int64`: implizit in beide
Richtungen über den Ganzzahlwert (ohne Umweg über `f64`, wenn kein Rechnen
dazwischen liegt). Werte über 2⁵³ verlieren in Ausdrücken Stellen; in TP
rechnete der 8087 mit 64 Bit Mantisse (Abweichung).

### `external`

```pascal
function HostRandom(Max: LongInt): LongInt; external 'host' name 'random';
procedure HostLog(P: Pointer; Len: LongInt); external 'host';  { Importname = Pascal-Name }
```

| Thema | Festlegung |
| --- | --- |
| Syntax | `external 'modul' [name 'importname'];` hinter dem Kopf einer Routine auf oberster Ebene eines Programms oder einer Unit (im `interface` einer Unit erlaubt, dann ohne Rumpf im `implementation`-Teil). Ohne `name` ist der Importname der Pascal-Name in der deklarierten Schreibweise. `external` ohne Modulname (TP-Form für `.OBJ`) bleibt Error 902. |
| Typen | Parameter und Ergebnis nur einfach: Ordinaltypen (außer `Int64`) und `Boolean` → `i32`; `Int64` und `Comp` → `i64`; `Single` → `f32`; `Real`, `Double`, `Extended` → `f64`; `Pointer`, typisierte Zeiger und `var`-Parameter → `i32` (Adresse). Strings, Records, Arrays, Mengen, Dateien und prozedurale Typen als Wertparameter oder Ergebnis sind ein Fehler (neue Nummer 909 „Type not allowed in external or exported routine“); als `var`- oder `const`-Parameter werden sie als Adresse übergeben. |
| Verhalten | Synchron, nie ein Anhaltepunkt; kein Static Link; Laufzeitfehler im Host sind Traps und laufen wie andere Traps über `_exit`. Adressierbar mit `@` und Prozedurvariablen: Die importierte Funktion steht direkt in der Funktionstabelle (WASM erlaubt Importe dort, die Signatur stimmt mit der des prozeduralen Typs überein); keine Hüllfunktion. Die Analyse der Anhaltefähigkeit behandelt Importe in der Tabelle als nie anhaltend. |
| Ein Import, mehrere Deklarationen | Derselbe Import (Modul + Name) darf mehrfach deklariert sein, wenn die WASM-Signatur gleich ist; sonst Error 910 „Conflicting external declaration“. Im Modul erscheint er einmal. |
| Ziele | Unter `gojs` ist `external` außerhalb der System-Unit Error 902. Das Modul `gojs` ist außerhalb der System-Unit immer Error 910. `wasi_snapshot_preview1` dürfen Programme benutzen (umgehen damit die Laufzeit; Doku). |
| Host (Go) | `runner.Options.Imports map[string]map[string]any`: Modul → Name → Go-Funktion mit passenden Parametern (`int32`/`uint32`, `int64`/`uint64`, `float32`, `float64`, optional `context.Context` und `runner.Memory` als erste Parameter). wazero bindet solche Funktionen direkt ein; der Speicherzugriff ginge dort nur über `api.Module`, deshalb gibt es eine eigene schmale Schnittstelle `runner.Memory` (Lesen und Schreiben von Bytes und Zahlen an einer Adresse), die der Runner an die Go-Funktion weitergibt. Keine wazero-Typen in der öffentlichen API. `wasi_snapshot_preview1` und `gojs` lassen sich dort nicht belegen. Fehlt ein Import, liefert `runner.Run` vor dem Start einen klaren Fehler (Modul, Name, Signatur). |
| CLI | `pascal run` stellt keine eigenen Importe bereit; ein Programm mit eigenem `external` scheitert dort mit dieser Meldung. `pascal build` übersetzt es normal. |

### Laufzeit ohne Intrinsics

- `rtl/system.pas` deklariert alle Aufrufe aus `abi.WASI` und `abi.GoJS`
  selbst mit `external` (`wasi_snapshot_preview1` bzw. `gojs`), mit den
  heutigen Pascal-Namen (`_FdWrite`, `_PathOpen`, `_GoWasmWrite`, …), die
  `gojs`-Aufrufe unter `{$IFDEF GOJS}`. 64-Bit-Parameter (`fd_seek`,
  `fd_filestat_set_size`, `path_open`, `clock_time_get`, `fd_readdir`)
  werden `Int64`; die Aufrufer übergeben `Int64`-Werte statt erweiterter
  `LongInt`.
- `compiler/internal/abi` und die Intrinsic-Behandlung in `check` und `ir`
  (`BWasiBase`, `wasiHost`, `ExtS64`/`ExtU64` für Argumente) entfallen.
  Echte Intrinsics bleiben nur, wo es keinen Import gibt (`_MemGrow`,
  `_MemSize`, `_HeapBase`, Anhaltepunkte usw.).
- Die Reihenfolge der Importe darf sich ändern (Reihenfolge der ersten
  Verwendung); die Module bleiben deterministisch und byte-gleich zum
  Browser-Compiler. Ein Diff der erzeugten Module vor/nach der Umstellung
  (nach Normalisieren der Importreihenfolge) dient als Prüfung, dass sich
  sonst nichts ändert.

### Umsetzung (Hinweise)

- IR und Codegenerator: `i64` als vollwertiger Werttyp (bisher nur für
  WASI-Argumente): Locals, Frame-Slots, `MemI64`, Arithmetik, Vergleiche,
  Umwandlungen `i32` ↔ `i64` ↔ `f64`, Konstanten; der Scheduler sichert
  `i64`-Locals im Frame wie die übrigen.
- `types`: `KInt64` als Ganzzahlart **innerhalb** von `KShortInt`..`KLongInt`
  einordnen oder `IsInteger` anpassen; `Comp` bleibt Real-Art, bekommt aber
  eine eigene Speicherdarstellung (`MemI64` + Umwandlung).
- `check`: `host()` macht heute jede Ganzzahl zu `LongInt`; für `Int64` muss
  es `Int64` bleiben, sonst rechnet `I64 + 1` in 32 Bit. Dasselbe gilt für
  `intResult`.
- `Comp` speichern: `f64.nearest` (Gleichstand zur geraden), dann eine
  eigene Prüfung auf NaN und den Bereich, weil weder `i64.trunc_f64_s`
  (Trap) noch die sättigende Variante „indefinite“ liefern; außerhalb wird
  `$8000000000000000` gespeichert.
- `check`: Regeln aus den Tabellen, Error 909/910, `external` im Parser
  (heute Error 902 bei `external`).
- Konstantenfaltung: 64-Bit-Überlaufprüfung für `Int64`, 32 Bit wie bisher
  für die übrigen.
- `runner`: `Options.Imports`, Prüfung fehlender Importe vor dem Start.

### Tests

- `testdata/etappe17/int64.pas`: Arithmetik und Bitoperationen an den
  Grenzen (`High(Int64)`, `Low(Int64)`, Überlauf bei `+` ohne Prüfung),
  gemischte Ausdrücke mit `LongInt`, Zuweisung in beide Richtungen,
  Konstanten (dezimal, `$` mit 9–16 Ziffern), `Inc`/`Dec`, `for`-Schleife,
  `Write` mit Breite, `Str`/`Val`, `Read` (`.in`), `file of Int64`,
  Division durch 0 (200).
- `testdata/etappe17/comp.pas`: Rundung beim Speichern (0,5 → 0, 1,5 → 2,
  −2,5 → −2), Ausgabe wie bisher, `SizeOf`, `Comp` in Record und Datei
  (8 Byte Ganzzahl), Wert außerhalb (`$8000000000000000`).
- `testdata/etappe17/extern.pas`: Programm mit eigenen Importen; der
  Test-Harness stellt einen festen Satz Test-Importe (Modul `test`) über
  `runner.Options.Imports` bereit, Go-seitig im Harness (eine Textdatei
  kann keine Go-Funktionen beschreiben); Parameter aller erlaubten Typen,
  `var`-Parameter, Ergebnis `Int64`/`Real`, Aufruf über Prozedurvariable.
  Programme mit eigenen Importen laufen nur unter WASI: Eine Datei
  `name.wasi` (leer) neben dem Programm lässt `TestProgramsGoJS` es
  überspringen; `testdata/README.md` beschreibt das.
- Fehlertests: String als Wertparameter (909), Record als Ergebnis (909),
  widersprüchliche Deklaration (910), Modul `gojs` im Programm (910),
  `external` unter `gojs` (902), `external` ohne Modul (902), `Int64` als
  Array-Index und `case`-Selektor.
- `runner`: fehlender Import → Fehler vor dem Start; `Imports` mit
  reserviertem Modul → Fehler.
- Alle bisherigen Tests (WASI, `gojs`, Frame-Ablage, `TestWebCompiler`)
  bleiben grün; `pascal run` funktioniert nach der Umstellung unverändert.

### Doku

- `PLAN.md`: Typabbildung (`Int64`; `Comp` als `i64` im Speicher),
  Tabelle der Erweiterungen (`Int64` aus Delphi 4, `external` aus BP 7),
  Weggelassen-Liste (`external` nur noch ohne Modulname).
- `CLAUDE.md`: Typtabelle, Pipeline (keine WASI-Intrinsics mehr, Laufzeit
  deklariert Importe selbst).
- `docs/units.md`: `Int64`; Abschnitt „Externe Routinen“ mit Beispiel in
  Pascal und Go.
- `docs/abweichungen.md`: Zeilen für Etappe 17 (`Comp`-Rundung und
  „indefinite“, Genauigkeit von `Comp` in Ausdrücken, Dezimalkonstanten
  über `MaxLongInt` jetzt `Int64`, `Trunc`/`Round` bleiben `LongInt`,
  `external`-Regeln); Zeile Etappe 6 „WASI-Aufrufe“ als überholt
  kennzeichnen.
- `README.md` (Umfang, Go-Beispiel mit `Imports`), `CHANGELOG.md`
  (Unreleased; **inkompatibel:** Dezimalkonstanten über `MaxLongInt`,
  Layout von `Comp`, `Comp` rundet beim Speichern: `C := 1.5` ergibt 2).

**Fertig, wenn:** `Int64` und `Comp` verhalten sich wie festgelegt; ein
Programm ruft eigene Host-Funktionen über `runner.Options.Imports` auf; die
Laufzeit enthält keine Intrinsics mehr für WASI und `gojs`, und alle
bisherigen Tests sind unter WASI, `gojs` und mit dem Browser-Compiler grün.

- *Erledigt (Nov 28, 2026).* `types.Int64` (`KInt64`, `IsInteger` reicht bis dahin), `host`/`intResult`/`compatible`/`isAssignable` für `Int64`, Konstanten und 64-Bit-Faltung (`foldInt` mit `math/big`); IR mit `i64` als vollwertigem Werttyp (`Int64Const`, `MemI64`, L-Operationen, `widen`/`wrap`), `MemComp` mit Rundung im Codegenerator (`compBits`: `f64.nearest` plus Bereichsprüfung); RTL: ein `_IntStr`/`_WriteInt` für alle Ganzzahlen (Parameter `Int64`), `_ValInt64` als Kern von `_ValInt`, `_ReadInt64`, gemeinsames `ReadNumber`. `external` in Parser, Typprüfung (909, 910, 902) und IR (`ir.HostCall`, Import je Modul + Name einmal, `Func.Host` für Tabelleneinträge, Hüllfunktion bei Single/Comp); `runner.Options.Imports` mit eigener Schnittstelle `runner.Memory` (Adapter per Reflection über `WithGoModuleFunction`), Prüfung aller Importe vor dem Start. `rtl/system.pas` deklariert alle 20 WASI- und 14 `gojs`-Aufrufe selbst; `compiler/internal/abi` ist entfernt. Abweichungen von den Hinweisen: Der Modulvergleich vor/nach der Umstellung entfiel, weil die RTL in derselben Etappe auf `Int64` umgestellt wurde und die Module sich deshalb ohnehin ändern; abgesichert ist die Umstellung durch alle bisherigen Tests (WASI, `gojs`, Frame-Ablage, `TestWebCompiler`). `Low(Int64) div -1` ergibt wie bei `LongInt` 207, nicht 200 (offene Frage). Tests: `testdata/etappe17/` (`int64`, `comp`, `extern` mit `extern.wasi`, 8 Fehlerfälle), `TestExternal`, `TestRunImports`, `ExampleRun_imports`, neue Fälle in `TestExprTypes`.

## Etappe 18: Ungenutzten Code entfernen ✅

**Ziel:** Ein Modul enthält nur die Routinen, die das Programm erreichen
kann. Heute landet die ganze Laufzeit in jedem Modul: „Hallo Welt“ hatte
vor Etappe 17 32,6 KB (27,5 KB mit `-nolines`), mit `uses Dos, Crt`
41,8 KB; die System-Unit allein hat rund 200 Routinen. Die Größen ändern
sich mit Etappe 17 und werden zu Beginn dieser Etappe neu gemessen. Das
Verhalten der Programme ändert sich nicht.

**Entscheidungen:**

- Entfernt werden nur ganze Routinen (samt den Stringkonstanten ihrer
  Rümpfe) und unbenutzte `external`-Deklarationen: Seit Etappe 17 sind auch
  die WASI- und `gojs`-Aufrufe der Laufzeit solche Deklarationen; ein
  Import erscheint nur, wenn eine erreichbare Routine ihn aufruft oder er
  in der Funktionstabelle steht. Globale
  Variablen bleiben: Sie liegen im BSS und kosten im Modul nichts.
  Typisierte Konstanten bleiben ebenfalls.
- Die Typprüfung bleibt vollständig: Fehler in ungenutzten Routinen meldet
  der Compiler weiterhin, wie TP.
- Immer an, ohne Schalter. Die Reihenfolge der verbleibenden Funktionen
  bleibt die heutige (Reihenfolge der Deklaration), damit die Module
  deterministisch und zwischen nativem und Browser-Compiler byte-gleich
  bleiben.
- Andere Optimierungen (etwa Variablen anhaltefähiger Funktionen, die über
  keinen Anhaltepunkt leben, in WASM-Locals) gehören nicht dazu.

### Erreichbarkeit

Wurzeln sind:

- das Hauptprogramm (es ruft die Initialisierungen der Units auf),
- die Routinen, die der Codegenerator selbst aufruft: `SuspendAction`,
  `ResumeAction` und `ErrorExit` (für `_start`, `run`, `resume` und
  `_exit`),
- jede Routine der Funktionstabelle, also jede, deren Adresse genommen
  wird (`@P`, `Addr`, Zuweisung an eine Prozedurvariable, typisierte
  Konstanten); indirekte Aufrufe brauchen dann keine eigene Behandlung.
- ab Etappe 20 jede exportierte Routine einer Bibliothek. Die Wurzeln
  deshalb als erweiterbare Liste anlegen.

Erreichbar ist, was von einer Wurzel aus über `ir.Call` aufgerufen wird.
Verschachtelte Routinen werden nur über ihre umschließende Routine oder
Geschwister erreicht und fallen mit ihr weg.

### Umsetzung in zwei Schritten

1. **Funktionen streichen:** Nach `ir.Lower` bestimmt `analysis` die
   erreichbaren Funktionen; `Module.Funcs` behält nur diese, in der
   bisherigen Reihenfolge. Name Section, `wasmpascal.lines`, Importe
   (in Reihenfolge der ersten Verwendung) und Funktionsindizes richten sich
   danach. Die Stringkonstanten gestrichener Rümpfe bleiben in diesem
   Schritt noch im Datensegment.
2. **Nur erreichbare Rümpfe übersetzen:** `ir.Lower` legt weiter für jede
   Routine eine `Func` an (Signaturen braucht jeder Aufruf), übersetzt
   Rümpfe aber über eine Arbeitsliste erst, wenn ein Aufruf oder ein
   Tabelleneintrag sie erreicht. Dann entfallen auch die Konstanten toter
   Rümpfe, und das Übersetzen wird schneller (Browser-Compiler,
   `pascal serve`). Die Reihenfolge in `Module.Funcs` bleibt die der
   Deklaration, nicht die der Arbeitsliste.

### Tests

- Größe: „Hallo Welt“ und ein Programm mit `uses Dos, Crt` werden
  deutlich kleiner; ein Test hält eine Obergrenze fest (Wert beim
  Umsetzen messen und im Bericht nennen).
- Eine ungenutzte Routine fehlt in der Name Section, eine über `@` oder
  eine typisierte Konstante adressierte ist da; eine ungenutzte Routine mit
  Typfehler ergibt weiterhin den Fehler.
- Ein Programm ohne Dateizugriff importiert keine `path_*`-Aufrufe.
- Alle bisherigen Tests (WASI, `gojs`, Frame-Ablage, `TestWebCompiler`)
  bleiben grün.

### Doku

- `PLAN.md`: Bewusste Vereinfachungen (Satz zu Optimierungen), Etappe
  abhaken.
- `CLAUDE.md`: Pipeline um den Schritt Erreichbarkeit ergänzen.
- `README.md`: Größe kleiner Module erwähnen, falls sie dort vorkommt;
  `CHANGELOG.md` (Unreleased).

**Fertig, wenn:** kleine Programme deutlich kleinere Module ergeben, der
Größentest und alle bisherigen Tests grün sind und die Module weiterhin
deterministisch und byte-gleich zum Browser-Compiler sind.

- *Erledigt (Nov 28, 2026).* `analysis.Reachable`/`Prune` (Wurzeln: Hauptprogramm,
  `SuspendAction`/`ResumeAction`/`ErrorExit`, Funktionstabelle; Kanten:
  `ir.Call`), aufgerufen in `compiler.Compile` zwischen `ir.Lower` und
  `codegen.Generate`. `ir.Lower` übersetzt Rümpfe lazy über eine Arbeitsliste
  (`pending`/`enqueue`/`drain`; `emit` und `tableIndex` tragen Aufrufe und
  Tabelleneinträge nach), sodass auch die Stringkonstanten toter Rümpfe
  entfallen. Gemessen (windows/amd64): „Hallo Welt“ 33.363 → 4.545 Byte
  (166 → 24 Funktionen, 20 → 4 WASI-Importe, keine `path_*` mehr), mit
  `uses Crt, Dos` 42.539 → 10.100 Byte (210 → 50 Funktionen). Tests:
  `TestReachablePrune` (analysis), `TestPruneModuleSize`/`TestPruneImports`/
  `TestPruneNameSection`/`TestPruneDeadCodeStillChecked` (compiler),
  `testdata/etappe18/` (toter Typfehler, adressierte Routine). Globale
  Variablen und typisierte Konstanten bleiben wie geplant; die Typprüfung
  läuft unverändert vor dem Lowering.

## Etappe 19: `PChar`, Unit `Strings` und initialisierte Variablen ✅

**Ziel:** Nullterminierte Strings wie in Turbo Pascal 7 (Typ `PChar`, die
erweiterte Syntax dafür und die Unit `Strings`) stehen Programmen zur
Verfügung, damit sich Texte über 255 Bytes verarbeiten lassen. Außerdem
lassen sich Variablen bei der Deklaration initialisieren: globale wie in
Delphi, lokale als eigene Erweiterung.

**Entscheidungen (nach Rückfrage):**

- `PChar` und die Unit `Strings` im Umfang von TP 7; die erweiterte Syntax
  (in TP 7 `{$X+}`) ist immer an, wie schon Funktionsaufrufe als
  Anweisung. `string` bleibt der ShortString mit 255 Bytes; keine
  automatische Umwandlung zwischen `string` und `PChar` (wie TP 7, anders
  als Delphi).
- `var A: Integer = 5;` für globale Variablen (Delphi) und für lokale
  Variablen (eigene Erweiterung). Das Beispiel aus der Rückfrage
  (`var a: int = 5;`) ist so gemeint; `int` gibt es in Pascal nicht.
- `library` und `exports` rücken auf Etappe 20.

### `PChar` und erweiterte Syntax

| Thema | Festlegung |
| --- | --- |
| Typ | `PChar = ^Char` wird von der Implementation der System-Unit in ihr Interface verschoben (heute nur intern). Bytes, nicht Zeichen: UTF-8 bleibt Byte-Folge, `#0` beendet den String. |
| Literale | Ein String-Literal (auch `Char`-Konstante oder `#`-Folge) und allgemein jeder konstante String-Ausdruck (`'a' + 'b'`, benannte Konstanten wie `const S = 'x'`) ist zuweisungsverträglich mit `PChar`; eine `WideChar`-Konstante (`#$20AC`) wird dabei zu UTF-8. Erlaubt als Wert, als Wertparameter, als typisierte Konstante (`const Gruss: PChar = 'Hallo';`). Der Compiler legt es nullterminiert ins Datensegment; gleiche Literale dürfen sich den Speicher teilen. Schreiben darüber ergibt Runtime error 216 (siehe Schreibschutz). `''` ergibt einen Zeiger auf `#0`, nicht `nil`. |
| Null-basierte `Char`-Arrays | Ein `array[0..N] of Char` ist zuweisungsverträglich mit `PChar` (ergibt die Adresse des ersten Elements) und kann überall stehen, wo ein `PChar`-Wert erwartet wird, etwa `StrCopy(Buf, 'x')`. Arrays mit anderer Untergrenze nicht. |
| Indizierung | `P[I]` ist `P^` an Byte-Versatz `I` (0-basiert, `I` jede Ganzzahl außer `Int64`), lesbar und schreibbar; keine Bereichsprüfung. Lesen prüft `P` auf `nil` (216), Schreiben prüft die Zieladresse `P + I < RoEnd` (siehe Schreibschutz). |
| Zeigerarithmetik | `P + N`, `N + P`, `P - N` ergeben `PChar`; `P - Q` ergibt den Abstand in Bytes als `LongInt` (TP: `Word`); `Inc(P[, N])`, `Dec(P[, N])`. Nur für `PChar`, nicht für andere Zeigertypen (wie TP 7). Vergleiche wie bei Zeigern (`=`, `<>`, `nil`). |
| Ein-/Ausgabe | `Write`/`WriteLn` mit einem `PChar` (oder null-basierten `Char`-Array) schreibt bis `#0`, mit Breite wie bei Strings (Breite in Bytes); `nil` schreibt nichts (`// TP-ANNAHME`). `Read`/`ReadLn` in ein `PChar` gibt es nicht (Puffergröße unbekannt). Ob TP 7 null-basierte Arrays in `Write` zuließ, beim Umsetzen gegen das Handbuch prüfen; falls nicht, trotzdem erlauben und als Abweichung notieren. |
| Speicher | Wie in TP von Hand: `StrNew`/`StrDispose`, `GetMem`/`FreeMem`. Zugriffe über `nil` ergeben Runtime error 216 (bestehende Prüfung). Ein Literal bleibt für die ganze Laufzeit im Datensegment; eine neue Zuweisung an die `PChar`-Variable überschreibt nur den Zeiger. |
| Schreibschutz für Literale (nach Rückfrage) | Alle `PChar`-Literale liegen am Anfang des Datensegments ab `DataBase`, vor allen übrigen Daten; das Ende dieses Bereichs (`RoEnd`) steht fest, bevor der erste Rumpf übersetzt wird. Weil `ir.Lower` seit Etappe 18 Rümpfe lazy übersetzt und Daten dabei verschränkt vergibt, sammelt die Typprüfung dazu alle `PChar`-Literale in `check.Info`, und `ir.Lower` legt sie in einem Vorlauf an (Literale aus totem Code bleiben dabei im Modul, nur wenige Bytes). Die freigehaltene Seite 0 kommt dafür nicht in Frage: Unter `gojs` schreibt `wasm_exec.js` ab Adresse 4096 Argumente und Umgebung dorthin. Jeder **Schreib**zugriff über einen Zeiger (`P^ := …`, `P[I] := …`, auch über andere Zeigertypen) prüft statt `Adresse = 0` jetzt `Adresse < RoEnd` (vorzeichenlos) und ergibt Runtime error 216; `nil` ist darin enthalten, die Prüfung kostet also keinen zusätzlichen Befehl. Lesen bleibt unverändert. `Move` und `FillChar` prüfen ihren Zielbereich (`Ziel < RoEnd` bei Länge > 0 → 216). Die Unit `Strings` ist dadurch automatisch abgedeckt, weil sie mit diesen Zugriffen geschrieben ist. Dafür bekommt `designator` im IR einen Schreibmodus (heute prüft jede Dereferenzierung gleich auf `nil`, ohne Lesen und Schreiben zu unterscheiden): Ziele von Zuweisungen, `Inc`/`Dec`, `Read`/`ReadLn`, die Ausgabeparameter von `Str` und `Val` sowie die Ziele von `FillChar` und `Move`. **Lücken** (Abweichung, dokumentieren): Schreiben über einen `var`-Parameter, dem `T^` übergeben wurde, über untypisierte Parameter (`BlockRead(F, T^, N)` usw.) und über Felder in `with P^ do X := …` (die Adresse entsteht beim Eintritt in `with`) wird nicht geprüft. Gilt für globale und lokale Variablen gleich. |
| Ungültiges Freigeben | `FreeMem`, `Dispose` und `StrDispose` mit einer Adresse außerhalb des Heaps (unter dem Heap-Anfang oder ab `HeapPtr`, etwa ein Literal, eine globale Variable oder ein lokales Array) ergeben Runtime error 204 („Invalid pointer operation“) wie in TP, statt den Speicher still in die Freiliste zu hängen (heute keine Prüfung in `_FreeMem`). `nil` bleibt bei `StrDispose` erlaubt. Gilt für alle Programme, nicht nur für `PChar`. |

### Unit `Strings` (`rtl/strings.pas`, Pascal)

Alle 21 Routinen aus TP 7, Signaturen wie dort, aber Längen und Größen als
`Integer` statt `Word` (nach Rückfrage; `Integer` hat hier 32 Bit), damit
Strings über 64 KB richtig gemessen werden:

| Routine | Wirkung |
| --- | --- |
| `StrLen(Str: PChar): Integer` | Anzahl Bytes bis `#0` |
| `StrEnd(Str: PChar): PChar` | Zeiger auf das abschließende `#0` |
| `StrMove(Dest, Source: PChar; Count: Integer): PChar` | `Count` Bytes kopieren, Überlappung erlaubt |
| `StrCopy(Dest, Source: PChar): PChar` | kopieren samt `#0` |
| `StrECopy(Dest, Source: PChar): PChar` | wie `StrCopy`, Ergebnis zeigt auf das neue Ende |
| `StrLCopy(Dest, Source: PChar; MaxLen: Integer): PChar` | höchstens `MaxLen` Bytes, immer mit `#0` |
| `StrPCopy(Dest: PChar; Source: string): PChar` | ShortString → `PChar` |
| `StrCat(Dest, Source: PChar): PChar` | anhängen |
| `StrLCat(Dest, Source: PChar; MaxLen: Integer): PChar` | anhängen, Ergebnis höchstens `MaxLen` Bytes |
| `StrComp(Str1, Str2: PChar): Integer` | Vergleich byteweise, < 0, 0, > 0 |
| `StrIComp(Str1, Str2: PChar): Integer` | ohne Groß-/Kleinschreibung (ASCII) |
| `StrLComp(Str1, Str2: PChar; MaxLen: Integer): Integer` | höchstens `MaxLen` Bytes |
| `StrLIComp(Str1, Str2: PChar; MaxLen: Integer): Integer` | beides |
| `StrScan(Str: PChar; Chr: Char): PChar` | erstes Vorkommen oder `nil` |
| `StrRScan(Str: PChar; Chr: Char): PChar` | letztes Vorkommen oder `nil` |
| `StrPos(Str1, Str2: PChar): PChar` | erstes Vorkommen von `Str2` oder `nil` |
| `StrUpper(Str: PChar): PChar` | an Ort und Stelle groß (ASCII) |
| `StrLower(Str: PChar): PChar` | an Ort und Stelle klein (ASCII) |
| `StrPas(Str: PChar): string` | `PChar` → ShortString, nach 255 Bytes abgeschnitten |
| `StrNew(Str: PChar): PChar` | Kopie auf dem Heap (`StrLen + 1` Bytes); `nil` oder `''` ergibt `nil` wie in TP |
| `StrDispose(Str: PChar)` | gibt eine Kopie aus `StrNew` frei (`StrLen + 1` Bytes; `nil` erlaubt) |

Ungenutzte Routinen fallen durch Etappe 18 aus dem Modul.

### Initialisierte Variablen

```pascal
var
  Zaehler: Integer = 5;
  Name: string[20] = 'Anna';
  Punkt: record X, Y: Integer end = (X: 1; Y: 2);
  Primzahlen: array[1..4] of Byte = (2, 3, 5, 7);
  Gruss: PChar = 'Hallo';

procedure P;
var
  I: Integer = 10;      { eigene Erweiterung: bei jedem Aufruf neu }
begin
  …
end;
```

| Thema | Festlegung |
| --- | --- |
| Syntax | `Name: Typ = Wert;` im `var`-Abschnitt, genau ein Name je Deklaration (`var A, B: Integer = 5;` → neue Nummer 911 „Only one variable can be initialized“, wie Delphi). |
| Wert | Wie bei typisierten Konstanten: konstanter Ausdruck, Strukturwert in Klammern für Records und Arrays, Mengen, `nil`, `@Routine`, Routine an Prozedurvariable, String-Literal an `PChar`. Keine Laufzeitausdrücke. Nicht für Dateitypen. |
| Global (Delphi) | Variable im Datensegment mit dem Anfangswert statt im BSS, normal beschreibbar (anders als typisierte Konstanten, die schreibgeschützt sind, siehe Erweiterungen). In Programmen und im `interface` wie im `implementation`-Teil von Units. Der Wert gilt ab Programmstart, vor allen Initialisierungsteilen. |
| Lokal (eigene Erweiterung) | Die Zuweisung geschieht **bei jedem Aufruf** der Routine, vor ihrem ersten Befehl, in der Reihenfolge der Deklaration (also kein „statisches“ Verhalten wie bei typisierten Konstanten in TP 4.0). Einfache Typen als `store`, strukturierte als Kopie aus einer Vorlage im Datensegment. Gilt auch für verschachtelte und anhaltefähige Routinen (der Wert landet im Frame) und bei Rekursion je Aufruf. |
| `Char`-Arrays | Ein String-Literal ist als Anfangswert eines `array[L..H] of Char` erlaubt (wie bei typisierten Konstanten). Es muss genau so viele Zeichen haben, wie das Array Elemente hat, sonst Error 26 – dieselbe Regel wie bei typisierten Konstanten, die unverändert bleibt. Ein null-basierter Puffer bekommt sein `#0` also ausdrücklich: `Buf: array[0..5] of Char = 'Hallo'#0;`. Lokale Arrays werden dabei bei jedem Aufruf aus der Vorlage kopiert, sind also jedes Mal frisch. |
| Lokale `PChar` mit Literal | `T: PChar = 'Hallo'` setzt bei jedem Aufruf nur den **Zeiger** auf das Literal im Datensegment; der Text selbst wird nicht erneuert. Die Adresse bleibt nach dem Ende der Routine gültig (sicher als Ergebnis). Schreiben über `T` (`T[0] := 'h'`) ergibt Runtime error 216 (Schreibschutz für Literale). Für veränderbare Puffer ein lokales `Char`-Array mit Anfangswert nehmen (Doku mit Beispiel). |
| Unverändert | Variablen ohne Anfangswert verhalten sich wie bisher. |

### Umsetzung (Hinweise)

- Parser: `= Wert` nach dem Typ einer Variablendeklaration (`ast.VarDecl`
  bekommt `Value`); Error 911 bei mehreren Namen. `PChar`-Ausdrücke brauchen
  keine neue Syntax.
- Typprüfung: Verträglichkeit Literal/null-basiertes Array → `PChar`,
  `P[I]` und Arithmetik nur für `PChar`, `Write` mit `PChar`; Anfangswerte
  über `typedConst` (decl.go) prüfen und auswerten.
- IR: zuerst die `PChar`-Literale aus `check.Info` ab `DataBase` ablegen
  (`RoEnd`), dann alles Übrige; `designator` mit Schreibmodus für die
  Prüfung `< RoEnd`. Globale Anfangswerte ins Datensegment (wie typisierte
  Konstanten, aber beschreibbar); lokale als Zuweisungen am Anfang des Rumpfs (bei
  anhaltefähigen Routinen vor dem ersten Basisblock, nicht nach dem
  Fortsetzen erneut).
- RTL: `PChar` ins Interface von `system.pas`, `_WritePChar`; neue
  `rtl/strings.pas` (über `rtl.FS` eingebettet, auch im Browser-Compiler);
  die internen Verwendungen von `PChar(Ptr(0, …))` dürfen auf die neue
  Arithmetik umgestellt werden.

### Tests

- `testdata/etappe19/pchar.pas`: Literale, typisierte Konstante, null-basiertes
  Array als Puffer, `P[I]` lesen und schreiben, `P + N`, `P - Q`, `Inc`/`Dec`,
  `Write` mit und ohne Breite, `nil`, ein Text über 255 Bytes auf dem Heap
  (zusammengesetzt mit `StrCat`, Länge mit `StrLen`).
- `testdata/etappe19/strings.pas`: alle 21 Routinen mit Grenzfällen (leere
  Strings, `MaxLen` 0, Überlappung bei `StrMove`, nicht gefunden → `nil`,
  `StrNew('')` → `nil`, `StrPas` über 255 Bytes).
- `testdata/etappe19/initvar.pas`: globale Anfangswerte aller Arten
  (einfach, String, Record, Array, Menge, `PChar`, Prozedurvariable),
  Änderung und erneutes Lesen, Units mit initialisierten Variablen und
  Initialisierungsteil (Wert schon vorher gesetzt); lokale Anfangswerte bei
  zwei Aufrufen (jedes Mal neu), Rekursion, verschachtelte Routine,
  anhaltefähige Routine mit `ReadLn` (`.in`).
- `testdata/etappe19/schreibschutz.pas` (mehrere kleine Programme mit `*.out`):
  `T[0] := 'h'` auf ein Literal aus einer globalen, einer lokalen Variable
  und einer typisierten Konstante, `StrCopy` auf ein Literal, `Move` und
  `FillChar` auf ein Literal ergeben je Runtime error 216 mit Zeile; Lesen
  über dieselben Zeiger und Schreiben in ein `Char`-Array mit Anfangswert
  gehen; `Move` mit Länge 0 auf ein Literal geht.
- `testdata/etappe19/freigabe.pas`: `StrDispose` auf ein Literal, `FreeMem` auf
  eine globale Variable und `Dispose` auf die Adresse eines lokalen Arrays
  ergeben je Runtime error 204 (drei kleine Programme mit `*.out`);
  `StrDispose(nil)` geht.
- Fehlertests: mehrere Namen (911), Laufzeitausdruck als Anfangswert,
  Literal mit falscher Länge für ein `Char`-Array (26),
  Datei mit Anfangswert, Arithmetik mit `^Integer`, `P[I]` auf anderem
  Zeigertyp, Array mit Untergrenze 1 an `PChar`, `string`-Variable an
  `PChar`.
- Alle neuen Programme auch unter `gojs` und mit dem Browser-Compiler
  (byte-gleich).

### Doku

- `PLAN.md`: Tabelle der Erweiterungen (`PChar` und `Strings` aus TP 7,
  initialisierte globale Variablen aus Delphi, lokale als eigene
  Erweiterung); Abschnitt zu Strings im Zeichensatz-Teil um `PChar`
  ergänzen; die Etappe mit Erledigt-Notiz nach `docs/etappen.md`
  verschieben und in der Übersichtstabelle eine Zeile ergänzen.
- `docs/units.md`: Unit `Strings` vollständig, `PChar` in den Grundlagen,
  initialisierte Variablen.
- `docs/abweichungen.md`: Zeilen für Etappe 19 (`P - Q` als `LongInt`,
  Längen als `Integer` (32 Bit) statt `Word`, Runtime error 204, Schreibschutz für Literale und seine Lücken, `Write(nil)`, lokale
  Anfangswerte je Aufruf, keine Umwandlung `string` ↔ `PChar`).
- `README.md` (Umfang), `CLAUDE.md` (Erweiterungsliste), `CHANGELOG.md`.

**Fertig, wenn:** Programme mit `PChar` und der Unit `Strings` Texte über
255 Bytes aufbauen, durchsuchen und ausgeben können; globale und lokale
Variablen mit Anfangswert verhalten sich wie festgelegt; alle bisherigen
Tests sind unter WASI, `gojs` und mit dem Browser-Compiler grün.

- *Erledigt (Nov 29, 2026).* `PChar` im Interface der System-Unit; die erweiterte Syntax gilt für jeden Zeiger auf `Char` (`types.IsPChar`) und null-basierte `Char`-Arrays (`types.IsZeroCharArray`). Typprüfung: konstante String-Ausdrücke und Arrays an `PChar`, `P[I]`, `P ± N`, `N + P`, `P - Q` (auch gegen ein Array), Vergleiche, `Inc`/`Dec`, `Write`; `check.Info.PCharLits`/`PCharOrder` sammeln die Literale. IR: Vorlauf legt die Literale ab `DataBase` an (`roEnd`), `designatorW`/`target` für Schreibziele, `checkPtr` (lesend `= 0`, schreibend `< RoEnd`), `checkRange` für `FillChar`/`Move`; `_WritePChar`; `_FreeMem` prüft den Heap-Bereich (204). `rtl/strings.pas` mit allen 21 Routinen. Initialisierte Variablen: `ast.VarDecl.Value`, Error 911 im Parser, Werte über `typedConst`; global im Datensegment (beschreibbar), lokal je Aufruf aus einer Vorlage (`localInits`). Abweichungen von den Hinweisen: Die Schreibprüfung gilt auch ohne `PChar`-Literale (`RoEnd` = `DataBase`), Schreiben in die freie Seite 0 ergibt also immer 216. `Write` mit null-basierten `Char`-Arrays ist erlaubt, ohne dass ich das gegen das Handbuch von TP 7 prüfen konnte (`// TP-ANNAHME`). Klammerausdrücke mit Selektoren wie `(P + 2)^` gehen nicht (der Parser erlaubt Selektoren nur hinter Bezeichnern, wie bisher). Tests: `testdata/etappe19/` (`pchar`, `strtest`, `initvar` mit `initeinheit` und `.in`, sechs Schreibschutz- und drei Freigabe-Programme, acht Fehlerfälle), Parser-Golden-Test `39_initvar`; die Programme laufen unter WASI, `gojs` und mit Frame-Ablage.

## Etappe 20: Nur noch das Ziel `wasip1` ✅

**Ziel:** Das Ziel `gojs` fällt weg, mit Browser-Demo, Browser-Compiler und
allem, was nur dafür da war. Übrig bleibt ein Ziel, das `wasip1` heißt
(WASI Preview 1, wie `GOOS=wasip1`). Alle Programme laufen danach wie
bisher unter WASI; der Sprachumfang ändert sich nicht. Version 0.5.0.

**Entscheidungen:**

- **Name:** Das Ziel heißt `wasip1`. Der alte Name `wasi` wird als Alias
  weiter angenommen: in der CLI (`-target wasi`), in `pascal serve`
  (`"target": "wasi"`) und in der Go-API (`compiler.TargetWASI` als
  veraltetes Alias). `gojs` ist danach ein unbekanntes Ziel.
- **CLI:** Der Parameter `-target` bleibt, obwohl es nur noch eine
  Auswahl gibt. Standard ist `wasip1`.
- **Bedingtes Symbol:** Nur noch `WASIP1` wird definiert, auch bei
  `-target wasi`. `WASI` und `GOJS` gibt es nicht mehr, `{$IFDEF WASI}` in
  vorhandenen Programmen greift also nicht mehr. Das ist eine Abweichung
  und steht in `docs/abweichungen.md` und `CHANGELOG.md`.
- **Scheduler bleibt:** Anhaltepunkte, anhaltefähige Funktionen,
  Dispatch-Schleife und Treiberschleife in `_start` bzw. `_exit` bleiben
  unverändert. Es fallen nur die Teile weg, die allein `gojs` brauchte
  (`resume`, `globalRoot`, `ResumeAction`). Ob der Scheduler ohne `gojs`
  ganz entfallen kann, prüft eine spätere Etappe.
- **`web/` entfällt ganz**, ebenso `cmd/pascaljs`, die Node-Werkzeuge und
  die Beispiele unter `web/beispiele/`.
- Der Compiler bleibt WASM-tauglich: Die Builds von `./compiler/...` mit
  `GOOS=js` und `GOOS=wasip1` werden weiter geprüft, damit sich das Paket
  `compiler` einbetten lässt (Arbeitsregel unverändert).

### Go-API

```go
type Target int

const (
    // TargetWASIP1 erzeugt ein Modul für WASI Preview 1.
    TargetWASIP1 Target = iota

    // Deprecated: TargetWASI ist der alte Name von TargetWASIP1.
    TargetWASI = TargetWASIP1
)
```

- `Options.Target` bleibt. Der Wert 1 (bisher `TargetGoJS`) und alle
  anderen sind ein Fehler „unbekanntes Ziel“.
- `runner`: Doku-Kommentare nennen `TargetWASIP1`; das Modul `gojs` ist
  für `Options.Imports` nicht mehr reserviert.
- `internal/compilereq`: `target` ist `"wasip1"` (Standard), `"wasi"`
  (Alias) oder leer; alles andere, auch `"gojs"`, ergibt die Antwort
  „unbekanntes target“.

### Was entfallen ist

| Bereich | Entfällt |
| --- | --- |
| Verzeichnisse | `web/` (Demo, `loader.js`, `terminal.js`, `wasm_exec.js`, `node-run.js`, `node-compile.js`, `beispiele/`), `cmd/pascaljs/` |
| `compiler` | `TargetGoJS`, Zielsymbol `GOJS` (`targetSymbol` liefert `WASIP1`), Feld `GoJS` an `check` und `codegen` |
| `check` | Regeln „`external` unter `gojs` nur in der System-Unit“ (902) und „Modul `gojs` reserviert“ (910); Intrinsics `_GoSetSP`, `_GoArgc`, `_GoArgv` (`universe.go`, `builtin.go`) |
| `ir`, `analysis` | `HostGlobal` mit `GlobalGoSP`/`GlobalArgc`/`GlobalArgv`, `Module.ResumeAction` und ihre Wurzel in `analysis` |
| `codegen` | `gojsExports` (`run`, `resume`, `getsp`, `mem`), die Globalen `globalGoSP` bis `globalRoot` (die übrigen rücken nach; `__rt_*` werden über den Namen gefunden) |
| `rtl/system.pas` | Importe aus `gojs`, der ganze `{$IFDEF GOJS}`-Teil (Konsole, Zeileneingabe, Uhr, Argumente, `_GoResumeAction`), die `{$IFNDEF GOJS}`-Klammer um den WASI-Teil, der `GOJS`-Zweig im Initialisierungsteil. Was nur wegen zweier Ziele da war, ist vereinfacht: `ArgStride`/`EnvStride` sind Konstanten (immer 4), `InputPending` entfällt (Aufruf bei `Read` entfällt), `MemGrown` ist leer. Kommentare über „beide Ziele“ angepasst |
| `rtl/dos.pas` | Hinweis auf `web/loader.js` im Kopf |
| `runner` | `"gojs"` in `reservedModules` |
| Tests | `harness_gojs_test.go` (`TestProgramsGoJS`, `TestGoJSWithoutFiles`), `webcompiler_test.go`, der `gojs`-Teil von `filemode_test.go`, Feld `node` im Harness, die Markierung `name.wasi` (`testdata/etappe17/extern.wasi`, `fehler/widerspruch.wasi`) samt Auswertung, `testdata/etappe17/fehler/gojsmodul.*`, der `gojs`-Fall in `compiler_test.go` (external unter gojs) |
| Sonstiges | `web/*.wasm` in `.gitignore` |

### Tests

- `testdata/etappe20/zielsymbol.pas`: gibt aus, welche der Symbole
  `WASIP1`, `WASI` und `GOJS` definiert sind (nur `WASIP1`).
- `testdata/etappe20/gojsimport.pas`: `external 'gojs' name 'x'` ist ein
  normaler Import (Test-Importe aus `internal/wasmtest.Imports`).
- `compiler`: `TestTarget` – `TargetWASI` und `TargetWASIP1` erzeugen
  byte-gleiche Module; `Target(1)` ergibt „unbekanntes Ziel“. `Example`
  mit `TargetWASIP1`.
- `cmd/pascal`: `build`/`check` ohne `-target`, mit `-target wasip1` und
  mit `-target wasi` gelingen und erzeugen dasselbe Modul; `-target gojs`
  endet mit Exit-Code 2 und „unbekanntes Ziel“, ebenso bei `run`.
- `compilereq` und `serve`: `""`, `"wasi"` und `"wasip1"` liefern dasselbe
  Modul wie `compiler.Compile`; `"gojs"` ergibt eine Fehlerantwort.
- `runner`: Imports im Modul `gojs` sind erlaubt (früher „reserviert“);
  `wasi_snapshot_preview1` bleibt reserviert.
- Alle bisherigen Testprogramme laufen unverändert; ihre `*.out` ändern
  sich nicht.
- Prüfung am Ende: `grep -rni 'gojs\|wasm_exec\|loader\.js\|pascaljs'`
  findet nur noch geschichtliche Stellen in `docs/etappen.md`,
  `CHANGELOG.md`, als „überholt“ markierte Zeilen in
  `docs/abweichungen.md` und die neuen Tests (gojs als unbekanntes Ziel
  bzw. normales Importmodul).

**Fertig, wenn:** es kein Ziel `gojs` und kein `web/` mehr gibt;
`pascal build`/`run`/`check`/`serve` mit `wasip1` (Standard) und dem Alias
`wasi` funktionieren; nur `WASIP1` definiert ist; alle bisherigen
Testprogramme mit unveränderter Ausgabe grün sind und die Cross-Builds von
`./compiler/...` weiter gelingen.

- *Erledigt (Nov 29, 2026).* Umsetzung wie geplant: `compiler.TargetWASIP1`
  mit `TargetWASI` als deprecated Alias, `targetSymbol()` liefert `WASIP1`,
  jeder andere `Target`-Wert ist „unbekanntes Ziel“. `check` ohne
  `GoJS`-Feld und ohne die gojs-Regeln für `external` (902/910) sowie ohne
  die Intrinsics `_GoSetSP`/`_GoArgc`/`_GoArgv`; `ir`/`analysis` ohne
  `HostGlobal`/`SetHostGlobal` und `ResumeAction`; `codegen` ohne
  `gojsExports` und die Globalen 9–12 (die übrigen sind nachgerückt,
  `__rt_*` werden über den Namen gefunden). `rtl/system.pas` ohne
  `{$IFDEF GOJS}`-Teile; `ArgStride`/`EnvStride` sind Konstanten 4
  (Lazy-Marker jetzt über `ArgPtrs`/`EnvPtrs`), `InputPending` und der
  Aufruf bei `Read` entfallen, `MemGrown` bleibt leer. `web/` und
  `cmd/pascaljs` gelöscht, ebenso die gojs-Tests; `runner` ohne reserviertes
  Modul `gojs`; `compilereq` akzeptiert `""`/`"wasip1"`/`"wasi"`. CLI:
  `-target` mit Standard `wasip1`, `wasi` als Alias, alles andere Exit-Code 2
  mit „unbekanntes Ziel“. Neue Tests: `testdata/etappe20/zielsymbol.pas` und
  `gojsimport.pas`, `TestTarget` im Paket `compiler`, Target-Fälle in
  `cmd/pascal` und `compilereq`, gojs-Import in `runner_test.go`. Alle Tests
  grün (`go test ./...`), `go vet` sauber, beide Cross-Builds von
  `./compiler/...` gelingen; alle bisherigen `*.out` unverändert.

## Etappe 21: Scheduler entfernen ✅

**Ziel:** Ohne `gojs` (Etappe 20) hat das Anhalten und Fortsetzen keinen
Zweck mehr: Unter WASI setzt `_start` nach jedem Anhaltepunkt sofort fort,
und `fd_read` und `poll_oneoff` blockieren ohnehin. Der Scheduler kostet aber
viel: Das Hauptprogramm und alles, was schreibt, liest, `Delay` oder `Halt`
erreicht, ist anhaltefähig. Solche Routinen werden als Dispatch-Schleife
übersetzt, legen alle Variablen im Frame ab und prüfen nach jedem Aufruf das
Global `globalState`. Zudem liest jedes `Write` auf die Konsole die Uhr.
Nach der Etappe sind die Anhaltepunkte gewöhnliche Aufrufe. Die
Dispatch-Schleife bleibt nur für Routinen mit `goto`. Das Verhalten der
Programme ändert sich nicht. Gehört noch zu Version 0.5.0 (unveröffentlicht).

**Entscheidungen:**

- **Anhaltepunkte werden direkte Aufrufe:**
  - `Delay` wartet über `poll_oneoff`, mit einer neuen Routine `_Sleep(MS)`
    im Interface von `rtl/system.pas` (Name mit `_`, RTL ohne Dopplungen).
    `rtl/crt.pas` ruft sie auf.
  - `Read` auf `Input` liest direkt über `fd_read`.
  - `Terminate` ruft `_ProcExit(Code)` direkt.
  - Die Zeitscheibe bei Ausgaben fällt weg (`YieldMs`, `LastYield`, `NowMs`
    in `_WriteEnd`). Die Konsole wird weiterhin nach jedem `Write`/`WriteLn`
    geleert.
- **`_start`** ist das Hauptprogramm selbst, ohne Treiberschleife. Schon heute
  gilt das ohne System-Unit.
- **`_exit(code, line)`** bleibt als Export, denn `runner` ruft ihn nach einem
  Trap. Er setzt den Schatten-Stack zurück und ruft `_ErrorExit` direkt.
  Exit-Prozeduren dürfen danach weiterhin `ReadLn` und `Delay` benutzen; sie
  blockieren dann einfach (`testdata/etappe16/exitdelay.pas` bleibt grün).
- **Abbruch über `ctx`** hängt nicht am Scheduler. `runner` nutzt
  `WithCloseOnContextDone` von wazero, das auch in Schleifen ohne
  Anhaltepunkt greift. Ein Test bestätigt das: eine Endlosschleife ohne
  Ausgabe, mit Abbruch über `ctx`.
- **Auswertungsreihenfolge bleibt:** Aufrufe stehen in der IR weiter nur auf
  Anweisungsebene. Die Abweichung „Funktionsaufrufe vor dem übrigen Ausdruck“
  (`docs/abweichungen.md`, Etappe 4) bleibt bestehen; nur ihre Begründung
  ändert sich. Eine Rückkehr zur TP-Reihenfolge wäre ein eigener Umbau in
  `ir.Lower` und ist nicht Teil dieser Etappe.
- **`ForceFrame` bleibt** als Testhilfe (`TestForceFrame`): Jede Variable
  muss sich weiter in den Frame legen lassen. Die Arbeitsregel
  „Codegenerator auf den Scheduler auslegen“ wird dazu umformuliert und
  begründet das mit `goto` und Static Links statt mit dem Scheduler.

### Was entfällt

| Bereich | Entfällt |
| --- | --- |
| `check` | Intrinsic `_Suspend` (`BSuspend` in `universe.go`, `builtin.go`) |
| `ir` | `Suspend`, `Func.Suspendable`, `FuncSig.Suspendable`, `Module.SuspendAction` und die Suche danach in `lower.go`; Kommentare zu „anhaltefähig“ (`lower.go`, `localInits`; Entwurfsregeln im Kopf von `ir.go` ohne Scheduler) |
| `analysis` | `MarkSuspendable`, `hasSuspend`, die Wurzel `SuspendAction` in `Prune`; `TestMarkSuspendable*`. Paketkommentar ohne Anhaltefähigkeit |
| `codegen` | in `dispatch.go`: Zustände `stateNormal`/`stateUnwinding`/`stateRewinding`, `resumePoint`, Segmente vor Aufrufen, `unwind`, `suspend`, `driver`, `driverFor`, `suspendHalt`. `exitDriver` wird zu einer kleinen Hülle ohne Schleife. In `codegen.go`: `stateSlot`, der Fall `f.Suspendable` in `layout`, die Prüfung auf `stateRewinding` im Prolog, `analysis.MarkSuspendable`. Die Globalen `globalState` bis `globalResume` und ihre Exporte `__sched_*` |
| `rtl/system.pas` | `_Suspend`, `Suspend`, `_SuspendAction`, die Konstanten `Suspend*`, `YieldMs`, `LastYield`; `NowMs`, falls nichts anderes es braucht. Kopfkommentar (Intrinsics, unterste Schicht) und Abschnitt „Scheduler“ |
| `rtl/crt.pas` | `_Suspend(2, MS)` in `Delay`, Kopfkommentar zu Anhaltepunkten |

`dispatch.go` behält nur die Dispatch-Schleife für `goto`.
`isDispatch(f)` ist dann `f.HasGoto`. Segmente gibt es nur noch an
Blockgrenzen; Locals bleiben WASM-Locals.

### Tests

- Alle bisherigen Testprogramme laufen mit unveränderter Ausgabe. Dazu
  gehören die Programme, die früher den Scheduler prüften:
  `etappe8/anhalten`, `etappe8/zeitscheiben`, `etappe8/readkey`,
  `etappe16/anhalten` und `etappe16/exitdelay`. Sie bleiben als
  Regressionstests für Rekursion mit Eingabe, lange Ausgaben, indirekte
  Aufrufe und Exit-Prozeduren.
- `TestDelayWaits` bleibt (Kommentar: wartet über `poll_oneoff`).
- Neu in `compiler`: Ein übersetztes Programm mit `ReadLn`, `Delay` und
  `Halt` exportiert nur noch `memory`, `_start`, `_exit` und `__rt_*`,
  keine `__sched_*`.
- Neu in `runner`: Eine Endlosschleife ohne Ausgabe endet bei Abbruch von
  `ctx` mit einem Fehler, nach kurzer Zeit.
- Neu in `codegen` oder `compiler`: Ein Programm ohne `goto`, das
  `WriteLn` und `ReadLn` benutzt, enthält keine Dispatch-Schleife
  (kein `br_table` im Hauptprogramm).
- `TestForceFrame` bleibt grün.
- Im Bericht stehen Modulgröße und Laufzeit vorher und nachher für einige
  Testprogramme, zum Beispiel `etappe8/zeitscheiben` und eines mit viel
  Rechenarbeit. Das ist eine Messung, kein Akzeptanzkriterium.
- Prüfung am Ende: `grep -rn 'Suspend\|unwind\|rewind\|__sched'` in
  `compiler/`, `rtl/` und `runner/` findet nichts mehr.

### Doku

- `PLAN.md`:
  - Abschnitt „Scheduler und anhaltefähige Prozeduren“ wird zu „`goto` und
    `label`“, mit kurzem Hinweis, dass es bis Etappe 20 einen Scheduler gab.
  - Vereinfachungen: `goto` „über eine Dispatch-Schleife“ (ohne Verweis auf
    den Scheduler).
  - Speicheraufteilung: Schatten-Stack ohne „Frames anhaltefähiger
    Prozeduren“.
  - Repo-Struktur: `analysis/` ohne Anhaltefähigkeit.
  - Arbeitsregel zum Codegenerator, wie unter Entscheidungen.
  - Die Etappe mit Erledigt-Notiz nach `docs/etappen.md`, Zeile in der
    Übersichtstabelle, „Zweiundzwanzig Etappen (0 bis 21)“.
- `CLAUDE.md`:
  - Arbeitsregel zum Codegenerator.
  - Pipeline: `analysis` ohne `MarkSuspendable`, `codegen` mit
    Dispatch-Schleife nur für `goto`.
  - Liste der Intrinsics ohne `_Suspend`.
  - Prozedurale Typen ohne „anhaltefähig“.
  - Unterste RTL-Schicht ohne „Anhaltepunkte“.
- `docs/abweichungen.md`:
  - Zeilen 8 „Anhaltepunkte“, „Fortsetzen“ und „WASI-Treiber“ als
    „überholt durch Etappe 21“.
  - Zeile 4 „Auswertungsreihenfolge“: neue Begründung.
  - Zeile 16 „Exit-Prozeduren“: „dürfen anhalten“ wird „dürfen `ReadLn`
    und `Delay` benutzen“.
- `docs/units.md`: Stellen, die bei `Delay`, `ReadKey`, `Write` oder `Halt`
  vom Anhalten sprechen.
- `README.md`, falls dort der Scheduler erwähnt ist.
- `CHANGELOG.md` unter 0.5.0:
  - Scheduler entfernt.
  - Keine `__sched_*`-Exporte mehr.
  - Kleinere und schnellere Module.
  - Keine Änderung der Sprache.

**Fertig, wenn:** es keine anhaltefähigen Funktionen, keinen Intrinsic
`_Suspend` und keine `__sched_*`-Globalen mehr gibt; die Dispatch-Schleife
nur noch Routinen mit `goto` betrifft; alle Testprogramme mit unveränderter
Ausgabe grün sind; `Delay` wartet und Abbruch über `ctx` weiter
funktioniert.

- *Erledigt (Nov 29, 2026).* Umsetzung wie geplant. `rtl/system.pas`: neue
  Interface-Routine `_Sleep(MS)` mit demselben `poll_oneoff`-Aufruf wie
  vorher `_SuspendAction` (keine neuen WASI-Importe); `Terminate` ruft
  `_ProcExit` direkt; `Read` auf `Input` leert vor dem Lesen `Output` (wie
  vorher beim Anhalten) und liest dann direkt; `_WriteEnd` leert nur noch
  die Konsole. Entfallen sind `Suspend`, `_SuspendAction`, `NowMs`,
  `LastYield`, `YieldMs` und die Konstanten `Suspend*`. `rtl/crt.pas`:
  `Delay` ruft `_Sleep`. `check` ohne `_Suspend`, `ir` ohne `Suspend`,
  `Suspendable` und `SuspendAction`, `analysis` nur noch mit `Reachable` und
  `Prune` (der Aufrufgraph `Callers` diente nur `MarkSuspendable` und ist mit
  ihm entfallen). `codegen`: `_start` ist das Hauptprogramm selbst, `_exit`
  eine kleine Funktion (`exitFunc`: Schatten-Stack zurücksetzen,
  `_ErrorExit` rufen); die Globalen 5–8 und ihre Exporte `__sched_*` sind
  weg; `dispatch.go` enthält nur noch die Dispatch-Schleife für `goto`, ein
  Segment je Basisblock.
- *Gefundener Fehler:* Ein Hilfswert, dessen Adresse genommen wird
  (`fnState.addressed`, etwa der Index bei `for C in S` mit
  `WideChar`-Laufvariable, der an `UTF8Next` geht), landete in einem
  WASM-Local, wenn die Routine nicht anhaltefähig war: interner Fehler
  „Variable … liegt nicht im Speicher“. Er bestand schon in 0.4.0 (in einer
  Funktion ohne Ein- und Ausgabe), fiel aber nicht auf, weil fast jede Routine
  mit `for … in` auch schrieb und damit alles im Frame lag. `layout` legt
  adressierte Hilfswerte jetzt in den Frame; Test
  `testdata/etappe21/widecharfor.pas`.
- *Neue Tests:* `compiler/etappe21_test.go` (`TestNoSchedulerExports`,
  `TestLocalsWithoutScheduler` über den Testhaken `Options.inspect`,
  `TestEndlessLoopCancel`, `TestNoSuspendIntrinsic`); `TestForceFrame`
  nimmt auch `etappe20` und `etappe21` mit. `TestMarkSuspendable*` entfallen.
- *Messung* (linux/amd64, `pascal run` samt Übersetzung, bestes von drei):
  97 Testprogramme zusammen 943.367 → 677.652 Byte (−28 %), Hallo-Welt
  4.574 → 2.657 Byte; reine Rechenarbeit (`Fib(34)`) 0,086 → 0,084 s,
  300.000 `WriteLn` 0,98 → 0,80 s (−19 %; vorher je Ausgabe ein
  `clock_time_get` und die Dispatch-Schleife).
- Alle Tests grün (`go test ./...`), `go vet` sauber, beide Cross-Builds von
  `./compiler/...` gelingen; alle bisherigen `*.out` unverändert.

## Etappe 22: Objekte im Stil von Turbo Pascal 5.5/6.0 ✅

**Ziel:** Objektorientierte Programmierung wie in Turbo Pascal 5.5, ergänzt
um die kleinen Zusätze aus TP 6.0 und TP 7 (`inherited`, `private`,
`public`, `Fail`). Die Schlüsselwörter
`object`, `constructor`, `destructor` und `inherited` sind schon reserviert. Danach
darf sich TPWA „Turbo Pascal 5.5“ (mit Teilen von 6.0 und 7) nennen.

**Entscheidungen (nach Rückfrage, Nov 29, 2026):**

- OOP im Stil von TP: `object`-Typen als Werttypen (statisch oder über
  Zeiger auf dem Heap), keine Delphi-Klassen (`class`, Referenzsemantik,
  Properties, Exceptions).
- Umfang TP 5.5 plus aus TP 6.0 `inherited`, `private` und `Fail` und aus
  TP 7 `public` (nach Rückfrage).
  **Nicht** aufgenommen: `protected` und `published` (Delphi; nach
  Rückfrage verworfen), `dynamic` (TP 7), `asm` (TP 6), Methodenzeiger, Methoden als Prozedurvariable, Exporte von
  Methoden.
- Bitgenaues Speicherlayout wie TP ist nicht nötig (wie überall in TPWA),
  aber die Lage des VMT-Felds folgt der TP-Regel, weil Vererbung sie
  braucht (siehe Layout).

### Sprache

```pascal
type
  PFigur = ^TFigur;
  TFigur = object
    X, Y: Integer;
    constructor Init(AX, AY: Integer);
    destructor Done; virtual;
    procedure Zeige; virtual;
    procedure Verschiebe(DX, DY: Integer);
  private
    Sichtbar: Boolean;
  end;

  PKreis = ^TKreis;
  TKreis = object(TFigur)
    R: Integer;
    constructor Init(AX, AY, AR: Integer);
    procedure Zeige; virtual;
  end;

constructor TKreis.Init(AX, AY, AR: Integer);
begin
  inherited Init(AX, AY);
  R := AR
end;

var
  F: PFigur;
begin
  F := New(PKreis, Init(1, 2, 3));
  F^.Zeige;          { ruft TKreis.Zeige }
  Dispose(F, Done)
end.
```

| Thema | Festlegung |
| --- | --- |
| Objekttyp | `object [(Vorfahr)]` mit Feldern, dann Methoden-Köpfen (`procedure`, `function`, `constructor`, `destructor`); Felder vor Methoden wie in TP 5.5. Nur auf oberster Ebene von Programmen und Units (nicht lokal in Routinen), wie in TP. |
| Methoden | Implementierung als `procedure Typ.Name(…)`; im Rumpf sind Felder und Methoden ohne Präfix sichtbar, `Self` ist der implizite `var`-Parameter. Methoden können überall stehen, wo Routinen auf oberster Ebene stehen; in Units Kopf im Objekttyp im `interface`, Rumpf im `implementation`-Teil. |
| Vererbung | Einfachvererbung; Felder des Vorfahren dürfen nicht neu deklariert werden; Methoden dürfen überdeckt werden. Ein Nachfahre ist zuweisungsverträglich mit dem Vorfahren (Wertzuweisung kopiert nur die Felder des Vorfahren), ein Zeiger auf den Nachfahren mit einem Zeiger auf den Vorfahren, ein Nachfahre als `var`-Argument für einen Vorfahren-Parameter. Nicht umgekehrt. |
| `virtual` | Eine einmal virtuelle Methode bleibt in allen Nachfahren virtuell und muss dort mit **gleicher** Signatur und wieder `virtual` überschrieben werden (Fehler sonst, wie TP). Statische Methoden dürfen beliebig überdeckt werden. |
| Konstruktor | Jeder Objekttyp mit virtuellen Methoden braucht mindestens einen Konstruktor; der Konstruktor setzt das VMT-Feld, bevor sein Rumpf läuft. Konstruktoren sind nie virtuell. Ein Aufruf einer virtuellen Methode auf einem Objekt, dessen VMT-Feld 0 ist (nie konstruiert), ergibt Runtime error 210 („Object not initialized“), immer geprüft (TP nur bei `{$R+}`). |
| Destruktor | `destructor` darf virtuell sein (üblich `Done; virtual;`); mehrere erlaubt. |
| `New`/`Dispose` erweitert | `New(P, Init(…))` legt das Objekt an und ruft den Konstruktor; `P := New(PTyp, Init(…))` als Funktion (Typ ist der Zeigertyp); `Dispose(P, Done)` ruft den Destruktor und gibt danach so viel Speicher frei, wie die VMT des **tatsächlichen** Typs angibt (polymorph, wie TP). Ohne VMT die Größe des statischen Typs. |
| `Fail` (TP 6.0) | Nur in Konstruktoren: gibt bei `New` angelegten Speicher frei, das Ergebnis von `New` ist `nil`; beim Aufruf als Methode eines statischen Objekts gibt der Konstruktor `False` zurück (Konstruktoren sind in Ausdrücken `Boolean`, wie TP). |
| `inherited` (TP 6.0) | `inherited Name(…)` ruft die Methode des direkten Vorfahren statisch auf; in TP 5.5 schrieb man `Vorfahr.Name(…)`, das bleibt erlaubt. |
| Sichtbarkeit | Abschnitte `private` (TP 6.0) und `public` (TP 7) in beliebiger Reihenfolge und beliebig oft. Innerhalb jedes Abschnitts stehen wie in TP 7 erst die Felder, dann die Methoden; ein neuer Abschnitt darf wieder mit Feldern beginnen. Ohne Abschnitt am Anfang ist alles `public`. **`private`:** nur in der Unit (bzw. dem Programm) sichtbar, in der der Typ deklariert ist (keine Schranke je Typ, wie TP). **`public`:** überall sichtbar. Überschriebene virtuelle Methoden dürfen ihre Sichtbarkeit nicht verringern. `private` und `public` sind Standarddirektiven, keine reservierten Wörter (nur im Objekttyp wirksam). |
| `Self` | Implizit in jeder Methode; `with Self do` und Übergabe als Parameter erlaubt. |
| `TypeOf` | `TypeOf(X)` bzw. `TypeOf(Typ)` liefert die Adresse der VMT als `Pointer` (für Typvergleiche); nur für Typen mit VMT, sonst Fehler. |
| `SizeOf` | `SizeOf(Typ)` statisch; `SizeOf(X)` bzw. `SizeOf(Self)` bei Typen mit VMT aus der VMT (tatsächliche Größe), wie TP. |
| Konstanten und Anfangswerte | Typisierte Konstanten und initialisierte Variablen eines Objekttyps sind erlaubt (Felder wie Records; das VMT-Feld setzt der Compiler, wie TP 5.5). |
| `with` | `with Obj do` öffnet Felder und Methoden. |
| Externe Grenze | Objekte und Methoden sind an `external`/`exports` nicht erlaubt (Error 909). |

**Layout:**

- Felder wie bei Records, Vorfahren-Felder zuerst.
- Das VMT-Feld (`i32`, Adresse der VMT) liegt direkt hinter den Feldern des
  ersten Typs der Kette, der virtuelle Methoden oder einen Konstruktor
  einführt; Nachfahren hängen ihre Felder dahinter an. So bleibt jeder
  Vorfahr ein Präfix seiner Nachfahren (TP-Regel).
- VMT im Datensegment (schreibgeschützt wie Literale, Etappe 19): Größe
  der Instanz (`Integer`), negierte Größe (Prüfwert wie TP), danach je
  virtueller Methode ein Index in die Funktionstabelle (`i32`), Reihenfolge
  wie in TP (Vorfahren zuerst, neue virtuelle Methoden angehängt).
- Aufruf einer virtuellen Methode: VMT-Feld laden (0 → 210), Index aus der
  VMT laden, `call_indirect` mit der Signatur der Methode (`Self` als erste
  Adresse). Statische Methoden und `inherited` sind direkte Aufrufe.
- Konstruktor: versteckter Parameter mit der VMT-Adresse des gewünschten
  Typs (0 bei Aufruf als Methode eines schon konstruierten Objekts über
  `inherited`, dann VMT-Feld nicht ändern) und bei `New` die Anforderung,
  Speicher anzulegen; Ergebnis `Boolean` bzw. der Zeiger.

### Umsetzung (Hinweise)

- `types`: `Object` (Vorfahr, Felder, Methoden mit Sichtbarkeit, VMT-Slots,
  VMT-Feld-Offset); Methoden als `Proc` mit Empfänger.
- `parser`/`ast`: `object`-Typ mit Abschnitten `private`/`public`, Methodenköpfe mit
  `virtual`, qualifizierte Methodenrümpfe `Typ.Name`, `inherited`,
  erweiterte `New`/`Dispose`, `Fail`.
- `check`: Sichtbarkeit (Felder/Methoden im Methodenrumpf, `private` je
  Unit), Verträglichkeit Nachfahr → Vorfahr, Regeln für `virtual`,
  Konstruktor-Pflicht, Fehler 210 nicht zur Übersetzungszeit.
- `ir`/`codegen`: VMTs im Datensegment, Methodenaufrufe statisch und
  virtuell, Konstruktor-/Destruktor-Protokoll, polymorphes `Dispose`.
- `analysis` (Etappe 18): Die VMT eines Typs ist erreichbar, sobald einer
  seiner Konstruktoren erreichbar ist; ihre Einträge sind dann Wurzeln.
- Fehlernummern: die von TP 5.5/6.0, soweit vorhanden (gegen das Handbuch
  prüfen), sonst neue ab 912.

### Tests

- `testdata/etappe22/figuren.pas`: Vererbung über drei Stufen, statische
  und virtuelle Methoden, polymorphe Liste über `PFigur`, `inherited` und
  `Vorfahr.Methode`, `New` als Prozedur und als Funktion, polymorphes
  `Dispose` (Speicher über `MemAvail` geprüft), `TypeOf`-Vergleich,
  `SizeOf(Self)`.
- `testdata/etappe22/statisch.pas`: Objekte als globale und lokale
  Variablen ohne Heap, Wertzuweisung Nachfahr → Vorfahr, `var`-Parameter,
  `with`, typisierte Konstante und initialisierte Variable eines
  Objekttyps.
- `testdata/etappe22/fail.pas`: `Fail` bei `New` (Ergebnis `nil`, kein
  Speicherverlust) und bei statischem Aufruf (`False`).
- `testdata/etappe22/unit_*.pas`: Objekttyp in einer Unit mit `private`-
  und `public`-Abschnitten (mehrfach, Felder nach `public`); `private` von
  außen ist ein Fehler, auch in der Methode eines Nachfahren in einer
  anderen Unit, innerhalb der Unit erlaubt; `public` überall; Verringern
  der Sichtbarkeit beim Überschreiben ein Fehler; Feld nach einer Methode
  im selben Abschnitt ein Fehler.
- `testdata/etappe22/nichtinit.pas`: virtueller Aufruf ohne Konstruktor →
  Runtime error 210 mit Zeile.
- Fehlertests: virtuelle Methode mit anderer Signatur überschrieben, Feld
  des Vorfahren neu deklariert, Objekttyp mit `virtual` ohne Konstruktor,
  `Fail` außerhalb eines Konstruktors, Vorfahr → Nachfahr zugewiesen,
  lokaler Objekttyp, Objekt an `external`.
- Erreichbarkeit: Methoden eines nie konstruierten Typs fehlen im Modul.

### Doku

- `PLAN.md`: Tabelle der Erweiterungen bzw. Sprachumfang „TP 5.5 + Teile
  von 6.0“, Typabbildung (Objekte, VMT), Absatz zu den reservierten Wörtern
  (jetzt mit Bedeutung).
- `docs/units.md` oder neues `docs/objekte.md`: Objekte mit Beispiel,
  Layout, `New`/`Dispose`, Fehler 210.
- `docs/abweichungen.md`: Zeilen für Etappe 22 (210 immer geprüft,
  Layout, nicht aufgenommene TP-7-Teile).
- `README.md`, `CLAUDE.md`, `CHANGELOG.md`; `vscode/` Syntax-Highlighting
  für `object`, `virtual`, `private`, `public`, `inherited`
  prüfen.

**Fertig, wenn:** ein typisches TP-5.5-Programm mit Objekthierarchie,
virtuellen Methoden, Konstruktoren und polymorphem `Dispose` unverändert
läuft; die Zusätze aus TP 6.0 und 7 funktionieren; alle bisherigen Tests sind grün.

- *Erledigt (Nov 30, 2026).* Umsetzung wie geplant, Referenz in
  [objekte.md](language.md#objekte).
  - `types`: `Object` (Vorfahr, Felder samt geerbten als Präfix, eigene
    Methoden, `Virtuals` als VMT-Slots, `VMTOffset`, `Module` für
    `private`), `Method`; `Proc.Method` und `Proc.Self`; `Field.Private`.
    Methoden stehen in keinem Scope, nur in ihrem Objekttyp.
  - `parser`/`ast`: `ObjectType` (Abschnitte über `FieldGroup.Private` und
    `ProcDecl.Private`), `ProcDecl.Kind`, `Recv` (Typ.Name) und `Virtual`,
    `InheritedExpr` als Anfang eines Designators.
  - `check` (`object.go`): Objekttypen nur in Typdeklarationen der
    obersten Ebene; Bezeichner ohne Präfix lösen in der Reihenfolge with →
    lokale Bezeichner der Methode → Felder und Methoden über Self →
    übrige Scopes auf (`memberLookup`); Felder über Self laufen wie with
    (`Info.WithRecs` zeigt auf den Bezeichner aus `Info.Self`).
    Methodenaufrufe sind `Call` mit `Method`, `Recv`, `Static` und `VMT`.
    `New`/`Dispose` mit zweitem Argument, `New` als Funktion, `TypeOf`,
    `Fail`, `SizeOf` aus der VMT.
  - `ir` (`lower_object.go`): Methoden bekommen Self (Adresse), Konstruktoren
    zusätzlich die VMT und ein Boolean-Ergebnis; der Prolog setzt das
    VMT-Feld, wenn die übergebene VMT nicht 0 ist. Virtuelle Aufrufe laden
    das VMT-Feld (0 → Runtime error 210), den Slot und rufen über
    `CallIndirect`. VMTs liegen nach den PChar-Literalen im
    schreibgeschützten Bereich; ihre Slots füllt `vmtAddr` erst, wenn ein
    Konstruktor (oder eine typisierte Konstante) die VMT braucht – dann
    werden die virtuellen Methoden Wurzeln der Erreichbarkeit. Der
    Codegenerator brauchte keine Änderung.
  - Fehlernummern wie TP 5.5/6.0: 131, 147–154; neu 912 (Sichtbarkeit
    verringert) und 913 (virtuell ohne Konstruktor). Für Etappe 27 bleibt
    damit die nächste freie Nummer.
  - Tests: `testdata/etappe22/` (`figuren`, `statisch`, `fail`,
    `mischung`, `nichtinit`, `unit_ok` mit Unit `geom`, Fehlertests zu
    `private` und zur Sichtbarkeit, 13 Fehlertests unter `fehler/`),
    `compiler/etappe22_test.go` (Erreichbarkeit), Parser-Golden
    `40_objekte`, Symbol-Golden `objekte` (Layout und Slots),
    `TestForceFrame` auch über `etappe22`.
  - Annahmen (`// TP-ANNAHME`, in `docs/abweichungen.md`): Feld nach
    Methode ist Error 5; Objekttyp außerhalb einer Typdeklaration der
    obersten Ebene Error 148; 913 für virtuelle Methoden ohne Konstruktor;
    `inherited Init` und Aufrufe über Self lassen das VMT-Feld unverändert;
    ein scheiternder geerbter Konstruktor meldet nur `False`; Zuweisung und
    Wertparameter kopieren die Größe des Zieltyps samt VMT-Feld.

## Etappe 22a: Kompatibilität mit Turbo Pascal 6.0 ✅

**Ziel:** Die kleinen Lücken zu Turbo Pascal 6.0 schließen. Danach
sprechen README und `docs/` von einem Turbo-Pascal-6.0-Compiler.

**Entscheidungen (nach Rückfrage, Nov 30, 2026):**

- **`SetTextBuf(var F: Text; var Buf [; Size: Word])`** wie in TP: Die
  Textdatei benutzt danach `Buf` als Puffer (Größe `Size`, sonst
  `SizeOf(Buf)`). Das Laufzeit-Record bekommt dafür `BufSize` und
  `BufPtr`; `Assign` stellt den eingebauten Puffer (256 Byte) ein.
- **`TextRec` und `FileRec`** in der Unit Dos, dazu `TextBuf` und die
  Konstanten `fmClosed`, `fmInput`, `fmOutput`, `fmInOut`. Es sind die
  Laufzeit-Records selbst (`_TTextRec`, `_TFileRec` im Interface der
  System-Unit); Felder wie in TP, soweit TPWA sie hat (`Handle`, `Mode`,
  `BufSize`, `BufPos`, `BufEnd`, `BufPtr`, `Name`, `Buffer` bzw. `RecSize`).
  `Name` ist ein `string` statt `array[0..79] of Char`; die Zeiger auf
  Treiberroutinen (`OpenFunc` usw.) und `UserData` fehlen.
- **`{$V-}`:** Ein `var`-Parameter vom Typ String nimmt jede
  String-Variable, gleich welcher Maximallänge (wie TP). Mit `{$V+}`
  (Voreinstellung) bleibt es bei Error 26.
- **Bewusste Abweichungen** (in `docs/abweichungen.md`): die Direktiven
  `far`, `near` und `assembler` sowie die `asm`-Anweisung (TP 6.0) ergeben
  Error 902 statt eines Folgefehlers; Turbo Vision fehlt; dazu wie bisher
  `KeyPressed`, `WhereX`/`WhereY`, `Window`, keine Bereichsprüfung mit
  `{$R+}` und schreibgeschützte typisierte Konstanten.

**Tests:** `testdata/etappe22a/` (eigener Puffer für Ein- und Ausgabe,
`SetTextBuf` mit und ohne `Size`, `TextRec`/`FileRec` lesen,
`{$V-}`/`{$V+}`, Error 902 für `far`, `near`, `assembler`, `asm`).

**Doku:** README und `docs/` auf „Turbo Pascal 6.0“, `docs/units.md`
(`SetTextBuf`, `TextRec`, `FileRec`), `docs/abweichungen.md`; dabei die
Doku auf Redundanzen und veraltete Stellen prüfen.

- *Erledigt (Nov 30, 2026).* Umsetzung wie geplant.
  - Laufzeit: `_TTextRec`, `_TFileRec`, `_TTextBuf`, `_PTextBuf` und
    `_fmClosed` … `_fmInOut` stehen im Interface von `rtl/system.pas`; die
    Unit Dos nennt sie `TextRec`, `FileRec`, `TextBuf` und `fmClosed` usw.
    Das Textrecord hat hinter `Name` die Felder `BufSize` und `BufPtr`
    (536 statt 528 Byte, `types.TextRecSize`), damit liegen `Handle`,
    `Mode` und `Name` weiter an denselben Offsets wie im Dateirecord.
    Alle Pufferzugriffe gehen über `BufPtr`/`BufSize`; `Assign` auf eine
    Textdatei ruft `_AssignText` (eingebauter Puffer), `SetTextBuf`
    `_SetTextBuf`, das noch nicht geschriebene Ausgabe vorher leert
    (`// TP-ANNAHME`).
  - `SetTextBuf` ist eine Standardprozedur des Compilers (zwei oder drei
    Argumente; bei einem untypisierten Puffer ist `Size` Pflicht,
    `// TP-ANNAHME`).
  - `{$V}`: Der Lexer gibt den Schalter wie `{$I}` an jedes Token, der
    Parser an jede Anweisung (`StmtBase.StrictVarStrings`); die Typprüfung
    erlaubt bei `{$V-}` jede String-Variable für einen String-`var`-
    Parameter. `ast.StmtBaseOf` ersetzt die gleichartigen Fallunterscheidungen
    in `ast` und `ir`.
  - `far`, `near` und `assembler` ergeben Error 902 an der Direktive; eine
    `asm`-Anweisung ebenfalls, wenn auf `asm` nichts folgt, was eine
    Anweisung mit einem Bezeichner `asm` fortsetzt (`asm` bleibt ein
    normaler Bezeichner).
  - Vordefiniertes Symbol `VER60` statt `VER50` (wie in Etappe 16 von
    `VER40` auf `VER50`).
  - Doku: README und `docs/` sprechen von Turbo Pascal 6.0.
    `docs/abweichungen.md` ist nach Themen statt nach Etappen gegliedert und
    enthält nur noch den aktuellen Stand; überholte Zeilen (gojs, Browser,
    Scheduler, Zwischenstände) und rein interne Notizen stehen nur noch
    hier in den Etappen. Veraltete Angaben korrigiert: Größe von `Text`,
    Modulgrößen im README, „halten das Programm an“, Herkunftsangaben
    „aus TP 4.0/5.0“.
  - Tests: `testdata/etappe22a/` (`textbuf`, `varstr`, `asmname`, Fehler
    `varstreng`, `far`, `near`, `assembler`, `asm`), `TestForceFrame` auch
    über `etappe22a`; `etappe16/direktiven` prüft jetzt `VER60`. In den
    Symbol-Golden-Dateien ändert sich nur `SizeOf(Text)`.

## Etappe 23: Ziel `win32` – Backend-Gerüst, Encoder, PE ✅

- IR auf WASM-spezifische Annahmen prüfen und neutral machen, wo nötig
  (z. B. `CallIndirect` = Aufruf über Code-Adresse statt Tabellenindex,
  `FuncRef` = Adresse, `HeapBase`/`MemSize`/`Grow` als Laufzeitdienste).
  Das WASM-Backend muss danach byte-gleiche Module liefern wie vorher
  (Vergleichstest über alle `testdata`).
- `obj`, `pe` und der x86-Encoder mit tabellengetriebenen Tests (Befehl →
  erwartete Bytes, Werte aus dem Intel-Handbuch; kein externer
  Disassembler nötig).
- Codegenerator für eine Teilmenge: `i32`-Arithmetik und -Vergleiche,
  Kontrollfluss aus dem CFG (direkte Sprünge, auch `goto`), lokale
  Variablen im Frame, Aufrufe, `Halt` über `ExitProcess`, Ausgabe einer
  Konstante über `WriteFile` auf `STD_OUTPUT_HANDLE`.
- `{$APPTYPE}` lesen (Lexer/Compiler) und als `Subsystem` in den
  PE-Kopf schreiben; Test: das Feld im erzeugten Kopf für CONSOLE, GUI und
  ohne Direktive, Error 17 für einen anderen Wert, unter `wasip1` keine
  Wirkung.
- `compiler.TargetWin32`, CLI `pascal build -target win32` (Ausgabe
  `name.exe`), `pascal run` lehnt `win32` ab („mit pascal build bauen und
  direkt starten“). `pascal serve` mit `"target": "win32"` liefert die
  `.exe` in Base64 wie bisher das Modul.
- **Fertig, wenn:** ein Programm mit Schleife, `if` und `Halt(3)` als
  `.exe` unter Windows (bzw. Wine) läuft und Exit-Code 3 liefert; der
  Encoder-Test deckt alle benutzten Befehle ab; das WASM-Backend ist
  unverändert.

Die gemeinsamen Entscheidungen der Etappen 23–26 (Ziel, CPU, Windows 2000,
Architektur `x86` → `obj` → `pe`, Speichermodell, `{$APPTYPE}`,
`PWideChar`, Rückrufe) stehen weiter in PLAN.md.

- *Erledigt (Nov 30, 2026).* Umsetzung wie geplant, mit diesen
  Entscheidungen:
  - **IR neutral:** Nur die Lage des Datensegments war fest
    (`ir.DataBase`); sie ist jetzt `ir.Options.DataBase` bzw.
    `Module.DataBase` (wasip1 weiter 65536, win32 `pe.FirstSectionVA` =
    0x401000, weil `.data` der erste Abschnitt der `.exe` ist). Adressen von
    Daten bleiben absolute Konstanten in der IR; die `.exe` wird nie
    verschoben (feste Basis, keine `.reloc`). Die Schreibprüfung
    (Etappe 19) war „Adresse < RoEnd“; unter win32 liegen Stack und Heap
    unter dem Datensegment, deshalb dort „Adresse < 64 KB oder DataBase ≤
    Adresse < RoEnd“ (`fnState.readOnly`). `CallIndirect` und
    prozedurale Werte bleiben Tabellenindizes (die Tabelle in `.rdata`
    enthält die Code-Adressen, Importe darin über eine Sprungstelle
    `jmp [IAT]`); `HeapBase`, `MemSize` und `Grow` braucht win32 nicht,
    weil die Laufzeit dort eigene `_HeapBase`/`_MemSize`/`_MemGrow` über
    `VirtualAlloc` hat, die die Intrinsics überdecken.
  - **Byte-gleiches WASM:** Alle 109 übersetzbaren Testprogramme ergeben
    ohne Zeilentabelle (`-nolines`) dieselben Module wie vorher. Mit
    Zeilentabelle unterscheiden sie sich nur, weil sich durch den neuen
    `{$IFDEF WIN32}`-Teil die Zeilennummern in `rtl/system.pas`
    verschieben (einmalige Prüfung mit Prüfsummen, kein dauerhafter
    Test).
  - **Pakete:** `compiler/internal/x86` (`asm.go` Encoder mit Marken und
    Relocations, `gen.go` Codegenerator), `compiler/internal/obj`
    (Abschnitte, Relocations `Abs32`/`Rel32`, Importe),
    `compiler/internal/pe` (PE32: DOS-Kopf, COFF, Optional Header mit
    Subsystem und Stack-Reserve aus `{$M}`, `.data`, `.text`, `.rdata`,
    `.idata` mit IAT/ILT; Betriebssystem- und Subsystem-Version 5.0,
    `NX_COMPAT`, ohne `LARGE_ADDRESS_AWARE`).
  - **Codegenerator (Teilmenge):** `i32`-Arithmetik, Vergleiche, div/mod,
    Schieben, Laden/Speichern mit 8/16/32 Bit, Kontrollfluss direkt aus dem
    CFG (auch `goto`, ohne Dispatch-Schleife), Frames über `ebp` mit
    Static Links, Stack-Proben für Frames ab 4 KB, direkte, indirekte und
    Import-Aufrufe, `Copy` (als `memmove`) und `Fill`. Die interne
    Aufrufkonvention entspricht `stdcall` (Argumente von rechts, der
    Aufgerufene räumt ab, Ergebnis in `eax`; `esi`/`edi` gesichert). Alles
    andere (`Int64`, Real, Mengen, Parameter über 32 Bit …) ergibt
    Error 902 „win32: … ab Etappe 24“ an der Routine.
  - **Vorläufig bis Etappe 26:** `ir.Trap` beendet mit
    `ExitProcess(Fehlernummer)` ohne Meldung und Exit-Prozeduren; `ir.Line`
    wird nicht ausgewertet; Zugriffsverletzung und Stapelüberlauf enden mit
    dem Ausnahmecode von Windows.
  - **Laufzeit:** `rtl/system.pas` hat unter `{$IFDEF WIN32}` Importe aus
    `kernel32.dll` (`GetStdHandle`, `WriteFile`, `ReadFile`,
    `VirtualAlloc`, `Sleep`, `ExitProcess`), die Konsole über die
    Standard-Handles und den Heap (256 MB reserviert, Commit in 64 KB).
    Die WASI-Aufrufe sind dort Platzhalter mit ENOSYS; Dateien, Uhr,
    Argumente und Umgebung folgen in Etappe 25.
  - **API und Werkzeuge:** `compiler.TargetWin32` (Wert 1),
    `compiler.Result.Exe`, Symbol `WIN32`; CLI `pascal build -target win32`
    schreibt `name.exe`, `pascal run` lehnt `win32` ab, `pascal check`
    geht; `pascal serve` antwortet mit `exe` statt `wasm`.
  - **Tests:** `TestEncode` (69 Befehle, Bytes aus dem Intel-Handbuch, beim
    Schreiben mit GNU `as` gegengeprüft), `TestLabels`, `TestRelocs`,
    `pe.TestWrite` (mit `debug/pe`), `compiler/etappe23_test.go`
    (`{$APPTYPE}`, Symbol, Importe, 902), `ExampleCompile_win32`, neuer
    Harness-Zweig `TestProgramsWin32` für `testdata/etappe23/` (`halt3`,
    `kontrollfluss`, `daten`: dieselbe `*.out` wie unter wasip1; läuft
    direkt unter Windows bzw. WSL, sonst mit Wine, sonst übersprungen;
    geprüft auf Windows 11 über WSL und mit Wine 10.0), CLI und `serve`.
    Von allen Testprogrammen übersetzen 22 schon für win32 (die übrigen
    melden 902); davon liefern alle ohne Laufzeitfehler dieselbe Ausgabe,
    die mit Laufzeitfehler die richtige Nummer als Exit-Code.

## Etappe 24: Ziel `win32` – vollständiger Codegenerator ✅

- Registerzuteilung nach TinyCC-Art: Wertestapel, Werte erst bei Bedarf in
  Register (`eax`, `ecx`, `edx`, `ebx`, `esi`, `edi`), Ausweichen in
  Frame-Slots; `ebp` als Frame-Zeiger.
- Interne Aufrufkonvention (frei wählbar, im Code dokumentieren): Argumente
  über den Stack, Static Link als versteckter erster Parameter, Ergebnis
  in `eax` (`i32`), `edx:eax` (`i64`), `xmm0` (`f32`/`f64`).
- `Int64` auf Registerpaaren (`add`/`adc`, `sub`/`sbb`, Vergleiche über
  beide Hälften, Schieben mit `shld`/`shrd`); Multiplikation, Division und
  Rest über eingebaute Hilfsroutinen, die der Codegenerator selbst erzeugt
  (wie `__alldiv`/`__allrem` bei MSVC).
- Gleitkomma mit SSE2 (`addsd`, `cvtsi2sd`, `cvttsd2si`, `sqrtsd` …);
  Rundungsarten, die SSE2 nicht direkt kann (`Round`, `Int`, `Frac`,
  `Floor`-artige IR-Operationen), über Hilfsroutinen; `Int64` ↔ `f64`
  über `fild`/`fistp`.
- Mengen mit SSE2 (`movdqu`, `pand`, `por`, `pandn`, `pxor`,
  Gleichheit über `pcmpeqb`/`pmovmskb`), `in` über `bt`.
- Prozedurvariablen und virtuelle Methoden (Etappe 22): Seit Etappe 23
  rufen beide über die Funktionstabelle in `.rdata` (Index → Code-Adresse,
  `call reg`); ob prozedurale Werte zu echten Code-Adressen werden, hier
  entscheiden (dann ändert sich auch die IR, siehe docs/etappen.md,
  Etappe 23). `nil` → 216.
- `Copy`/`Fill` mit `rep movsb`/`rep stosb`.
- **Fertig, wenn:** alle Testprogramme aus `testdata`, die nur Konsole und
  Arithmetik brauchen, unter `win32` dieselbe Ausgabe liefern wie unter
  `wasip1` (Harness-Zweig `TestProgramsWin32`, läuft unter Windows und
  unter Linux mit Wine, sonst übersprungen).

- *Erledigt (Nov 30, 2026).* Umsetzung wie geplant, mit diesen
  Entscheidungen und Abweichungen vom Plan:
  - **Wertestapel (nach Rückfrage wie geplant):** `x86/vstack.go`. Ein
    Ausdruck liefert einen Wert, der Konstante, Code-Adresse,
    Speicheroperand ohne Register (Variable, Konstante in `.rdata`,
    ausgelagerter Wert) oder Register ist (`Int64` zwei Register,
    Gleitkomma ein `xmm`-Register). Erst die Operation lädt ihn
    (`toReg`, `toReg64`, `toX`); sind alle passenden Register belegt,
    wandert der älteste nicht festgehaltene Wert in einen Slot des Frames.
    Speicheroperanden gehen direkt in Befehle (`add eax, [ebp-8]`,
    `addsd xmm0, [Konstante]`), Konstanten als Immediate, Ganzzahlvergleiche
    in Verzweigungen direkt als `cmp`/`jcc`. Über eine Anweisung hinweg
    bleibt nichts in Registern (geprüft nach jeder Anweisung). Variablen
    liegen immer im Frame; eine Zuteilung über Anweisungen hinweg gibt es
    nicht.
  - **Aufrufkonvention:** wie `stdcall`, abweichend vom Plan mit
    Gleitkomma-Ergebnis in `ST0` statt `xmm0` und mit gesicherten
    `ebx`/`esi`/`edi` (der Prolog sichert nur die benutzten). Damit sind
    eigene Routinen, Importe und spätere Rückrufe (Etappe 25) ohne Hüllen
    austauschbar. Parameter: `Int64` und `Double` mit 8 Byte; `Single`- und
    `Comp`-Parameter kommen als `Double` und werden im Prolog in ihr
    Speicherformat umgewandelt.
  - **Prolog:** Größe des Frames, Seitenprüfung für Frames ab 4 KB (als
    Sprung an das Ende der Routine) und gesicherte Register werden nach der
    Routine eingetragen, weil ausgelagerte Werte den Frame noch vergrößern.
  - **Int64:** Registerpaare, `add`/`adc`, `sub`/`sbb`, `shld`/`shrd`
    (Weite mod 64 wie WASM), Vergleiche über beide Hälften mit Sprüngen.
    Hilfsroutinen im Maschinencode (`x86/runtime.go`, nur die benutzten):
    `$mul64`, `$div64`/`$rem64` (bitweise Division der Beträge; MinInt64
    div −1 ist Laufzeitfehler 207 wie unter wasip1), `$memmove`, `$ftrunc`.
  - **Gleitkomma:** SSE2; Vergleiche mit `ucomisd` wie unter WASM (mit NaN
    nur `<>` wahr). `Trunc`/`Int`/`Frac` (IR `TruncF`) über `$ftrunc` mit
    x87 und Rundungsmodus „abschneiden“; `Int64`/`Comp` ↔ `Double` über
    `fild`/`fistp` (zur geraden gerundet, außerhalb `$8000000000000000`
    wie beim Speichern von Comp). `Round` bildet die IR schon aus `Trunc`
    und ±0,5, eine eigene Hilfsroutine braucht es nicht. Real → LongInt
    außerhalb des Bereichs ist Laufzeitfehler 207 wie der Trap unter
    wasip1; ebenso MinInt div −1, MinInt mod −1 ist 0.
  - **Mengen:** `SetOp`/`SetCmp` mit `movdqu`, `por`, `pand`, `pandn`,
    `pcmpeqb`, `pmovmskb`. `in` erzeugt die IR schon als Laden und
    Schieben; `bt` wird nicht gebraucht.
  - **Prozedurale Werte (nach Rückfrage): echte Code-Adressen.** Neuer
    IR-Ausdruck `ir.FuncRef{Index}` (wasip1: `i32.const` Index, win32:
    Adresse mit Relocation) und `Module.CodeRefs` (Stellen im
    Datensegment mit einem Tabellenindex: typisierte Konstanten,
    initialisierte Variablen, VMT-Slots), die win32 durch die Code-Adresse
    ersetzt (Relocation aus `.data` nach `.text`). Indirekte Aufrufe sind
    `call reg`/`call [mem]`; die Funktionstabelle entfällt unter win32.
    Importe als prozeduraler Wert zeigen auf eine Sprungstelle `jmp [IAT]`.
    Das WASM-Backend liefert für alle 115 Programme mit `*.out` ohne
    Zeilentabelle (`-nolines`) dieselben Module wie vorher; mit ihr
    verschieben sich nur die Zeilennummern von `rtl/system.pas`.
  - **`.rdata`:** enthält jetzt die Konstanten des Codes (Double-Werte,
    16-Byte-Masken für `Abs` und Vorzeichen).
  - **Laufzeit:** `SysRead` unter win32 wertet das Ende einer Pipe
    (`ERROR_BROKEN_PIPE`, `ERROR_HANDLE_EOF`) als Dateiende statt als
    E/A-Fehler (neuer Import `GetLastError`).
  - **Tests:** `TestEncode` um 66 Befehle erweitert (Int64, SSE2, x87;
    Bytes mit GNU `as` erzeugt), `TestLabels` mit Code-Adressen und
    nachgetragenem Sprung, `TestRelocs` mit `.rdata`;
    `compiler/etappe24_test.go` (alles übersetzbar, Code-Adressen in
    `.data`); `TestCompileWin32` übersetzt alle Testprogramme für win32
    (läuft auch ohne Windows/Wine). `TestProgramsWin32` läuft jetzt über
    alle `testdata`-Programme mit `*.out`: 64 liefern dieselbe Ausgabe
    (geprüft unter Windows 11 über WSL und mit Wine), übersprungen werden
    die mit `.args`/`.env` oder einem Laufzeitfehler in der `*.out`
    (Etappe 26) und die Liste `win32Skip` mit Grund (Dateien, Unit Dos,
    `ParamStr(0)`: Etappe 25; Exit-Prozeduren nach Laufzeitfehlern:
    Etappe 26; Test-Importe des Hosts; Zielsymbol). Neue Programme in
    `testdata/etappe24/`: `int64`, `real`, `register` (Auslagern,
    Byte-Register, feste Register), `mengen`, `prozwerte`, `frames`
    (Seitenprüfung, verschachtelte Routinen, Rekursion).

## Etappe 25: Ziel `win32` – Windows-Schicht der Laufzeit, DLLs, Rückrufe ✅

- Seit Etappe 24 ist die interne Aufrufkonvention mit `stdcall`
  verträglich (Ergebnis in `eax`/`edx:eax`/`ST0`, `ebx`/`esi`/`edi`
  gesichert) und prozedurale Werte sind Code-Adressen: Eigene Routinen der
  obersten Ebene mit `stdcall` taugen ohne Hülle als Rückruf.
- Die Testprogramme in `win32Skip` (`win32_test.go`) mit Dateien, Unit
  `Dos`, `ParamStr` und Umgebung laufen danach auch unter `win32`.

- `external` unter `win32`: `external 'kernel32.dll' name 'WriteFile'`
  erzeugt einen Eintrag in der Importtabelle; der Modulname ist der
  DLL-Name (ohne Endung wird `.dll` angehängt). Neue Standarddirektiven
  `stdcall` und `cdecl` hinter dem Kopf; Vorgabe unter `win32` ist
  `stdcall` (Windows-API). Typen an der Grenze wie in Etappe 17, dazu:
  `Int64` als zwei Doppelworte, `Single`/`Double` als 4 bzw. 8 Byte auf dem
  Stack, Gleitkomma-Ergebnis aus `ST0`. Ein Import aus
  `wasi_snapshot_preview1` unter `win32` ist ein Fehler (902).
- Die unterste Schicht der Laufzeit (die heutigen WASI-Deklarationen in
  `system.pas`) bekommt unter `{$IFDEF WIN32}` eine Fassung in Pascal über
  `kernel32.dll` (ab Windows 2000): `WriteFile`/`ReadFile` (Konsole und Dateien),
  `CreateFileW` (Pfade UTF-8 → UTF-16 mit `MultiByteToWideChar`),
  `SetFilePointer`, `SetEndOfFile`, `GetFileInformationByHandle`,
  `FindFirstFileW`/`FindNextFileW`, `DeleteFileW`, `MoveFileW`,
  `CreateDirectoryW`/`RemoveDirectoryW`/`SetCurrentDirectoryW`,
  `GetCommandLineW` (Zerlegung in Argumente selbst, nach den Regeln von
  `CommandLineToArgvW`), `GetEnvironmentStringsW`,
  `GetSystemTimeAsFileTime`, `GetTimeZoneInformation` (Ortszeit statt
  `UTC_OFFSET_MIN`), `Sleep`, `ExitProcess`, Zufall aus
  `CryptAcquireContextW`/`CryptGenRandom` (`advapi32.dll`, ab Windows 2000;
  `RtlGenRandom` gibt es erst ab XP). Die Schichten
  darüber (`Assign`, `FindFirst`, `GetEnv` …) bleiben unverändert.
- Pfade: relativ zum aktuellen Verzeichnis; `/` und `\` gelten beide.
- Start: Konsole auf UTF-8 und VT-Verarbeitung schalten (siehe oben); bei
  `{$APPTYPE GUI}` nicht, dann sind `Input` und `Output` nicht geöffnet
  (E/A-Fehler 104/105).
- `PWideChar` mit erweiterter Syntax, `StringToWideChar` und
  `WideCharToString` (unter beiden Zielen; Tests auch unter `wasip1`).
- `stdcall`/`cdecl` hinter eigenen Routinen und in prozeduralen Typen:
  Prolog und Epilog nach der Konvention (`ret n` bei `stdcall`), Register
  `ebx`, `esi`, `edi`, `ebp` sichern, Richtungsflag gelöscht.
- **Fertig, wenn:** alle Testprogramme aus `testdata` (Dateien,
  Verzeichnisse, `Dos`, `Crt`, `Strings`) unter `win32` dieselbe Ausgabe
  liefern wie unter `wasip1`; ein Testprogramm ruft Funktionen aus einer Windows-DLL
  (`kernel32.dll`, `GetTickCount`, `stdcall`) und aus einer DLL außerhalb
  der Windows-API (`msvcrt.dll`, `strlen` und `abs`, `cdecl`) direkt auf;
  ein Testprogramm übergibt einen Umlaut-String über `StringToWideChar` an
  eine `…W`-Funktion (`SetEnvironmentVariableW`/`GetEnvironmentVariableW`)
  und liest ihn mit `WideCharToString` zurück; ein Rückruf (`EnumWindows`
  oder `qsort` aus `msvcrt.dll` mit `cdecl`-Vergleichsfunktion) läuft; ein
  GUI-Programm schreibt in eine Datei und bekommt für `WriteLn` ohne Datei
  `IOResult` = 105.

- *Erledigt (Nov 30, 2026).* Umsetzung wie geplant, mit diesen
  Entscheidungen und Abweichungen:
  - **Pfade (nach Rückfrage): nativ.** Namen gehen unverändert an Windows
    (UTF-8 → UTF-16): relativ zum Arbeitsverzeichnis, `/` am Anfang ist die
    Wurzel des aktuellen Laufwerks, Laufwerke und UNC-Pfade gehen. `ChDir`
    ändert das Arbeitsverzeichnis des Prozesses, `GetDir`/`FExpand`
    liefern Windows-Pfade (`GetCurrentDirectoryW`, `GetFullPathNameW`).
    Die Schicht darüber bleibt; unter win32 ist nur `HostPath` die
    Identität. Drei Tests des virtuellen Wurzelverzeichnisses
    (`verzeichnis`, `verzeichnisse`, `fexpand`) laufen deshalb nur unter
    wasip1; `testdata/win32/pfade` prüft die nativen Pfade.
  - **Sprache:** `stdcall`/`cdecl` als Direktiven (keine reservierten
    Wörter) hinter dem Kopf, im prozeduralen Typ direkt oder nach `;`;
    `types.Signature.Conv`, `SameProcSig` vergleicht sie (26). Eigene
    Routinen mit Konvention: nur oberste Ebene (902), Typen an der Grenze
    wie `external` (909), kein `Comp`-Ergebnis; ein prozeduraler Typ an der
    Grenze braucht eine Konvention. `external` ohne Direktive gilt als
    `stdcall` (auch beim Vergleich zweier Deklarationen, 910). Eine
    abweichende Direktive bei der Definition einer `forward`- oder
    Interface-Routine ist 131.
  - **IR und Codegenerator:** `ir.Options.Win32` (Modulname + `.dll`,
    `wasi_snapshot_preview1` ist 902), `Host.Cdecl`, `FuncSig.Cdecl`,
    `Func.Conv`. Aufrufe von Routinen mit Konvention übergeben unter win32
    `Single` als 4 Byte und `Comp` als `Int64` (wie `external`); die
    aufgerufene Routine liest sie dort direkt im Speicherformat. Bei
    `cdecl` räumt der Aufrufer ab (`add esp, n`), die Routine endet mit
    `ret`. Weil die interne Konvention seit Etappe 24 `stdcall` entspricht,
    brauchen Rückrufe keine Hülle.
  - **Laufzeit (`rtl/system.pas`, `{$IFDEF WIN32}`):** dieselben
    `Sys…`-Routinen wie unter WASI über `CreateFileW`, `SetFilePointer`,
    `SetEndOfFile`, `GetFileSize`, `GetFileInformationByHandle`,
    `GetFileAttributesExW`, `FindFirstFileW`/`FindNextFileW`,
    `DeleteFileW`, `MoveFileExW` (ersetzt ein Ziel wie POSIX-`rename`),
    `CreateDirectoryW`, `RemoveDirectoryW`; Windows-Fehler werden auf
    WASI-Fehlernummern abgebildet (`WinErrno`), damit `IoError` gleich
    bleibt. Uhr aus `GetSystemTimeAsFileTime`/`GetTickCount`, Ortszeit der
    Unit Dos aus `GetTimeZoneInformation` (`_TzOffsetMin`), Argumente aus
    `GetCommandLineW` nach den Regeln von `CommandLineToArgvW`
    (`ParamStr(0)` aus `GetModuleFileNameW`), Umgebung aus
    `GetEnvironmentStringsW` ohne die `=`-Einträge. `FindFirst` liest das
    Verzeichnis beim Öffnen ganz ein: Ein offenes Suchhandle verhindert
    unter Windows `RmDir`, und TP kennt kein `FindClose`. Die WASI-Stubs
    aus Etappe 23 entfallen.
  - **Start:** Die Laufzeit liest das Subsystem aus dem PE-Kopf der
    eigenen `.exe`. Konsole: `SetConsoleOutputCP`/`SetConsoleCP` 65001 und
    `ENABLE_VIRTUAL_TERMINAL_PROCESSING` auf stdout/stderr, soweit Windows
    es kann; GUI: `Input` und `Output` nicht geöffnet (104/105).
  - **Nicht gebraucht:** `CryptGenRandom` – `Randomize` nimmt wie bisher
    die Uhr. Ein Dateiende einer Pipe auf stdin ist Dateiende (seit
    Etappe 24).
  - **`PWideChar`:** in `rtl/system.pas` (`PWideChar = ^WideChar`,
    `StringToWideChar`, `WideCharToString` in reinem Pascal, UTF-8-Dekoder
    `DecodeFull` jetzt auch für Zeichen ab U+10000). Erweiterte Syntax über
    `types.IsPWideChar`/`CharPtrElem`: `P[I]`, `P ± N`, `Inc`/`Dec`,
    `P - Q` in Elementen, null-basierte `WideChar`-Arrays verträglich.
  - **Tests:** `compiler/etappe25_test.go` (Prüfungen der Konventionen
    unter beiden Zielen, DLL-Namen, WASI-Import 902),
    `testdata/etappe25/pwidechar` (beide Ziele), `testdata/win32/`
    (`dllaufruf`: `GetTickCount`, `strlen`, `abs`, `pow`, `_abs64`, `qsort`
    mit `cdecl`-Rückruf, eigene `stdcall`-Routine mit `Single`;
    `umgebung`: Umlaute und Emoji über `SetEnvironmentVariableW`/
    `GetEnvironmentVariableW` und `GetEnv`; `pfade`; `gui`: Exit-Code
    104 + 105 nach Datei schreiben und lesen; `argumente` mit `.args`).
    Die Harness reicht `.args` an die `.exe`, legt die `.exe` außerhalb des
    Arbeitsverzeichnisses ab und nimmt `win32/` nur für dieses Ziel.
    `TestProgramsWin32`: 85 Programme mit gleicher Ausgabe (Windows 11 über
    WSL; Stichprobe der neuen und der Dateitests mit Wine 10.0);
    übersprungen nur noch die mit Laufzeitfehler in der `*.out` und
    `win32Skip` (virtuelle Pfade, `ParamStr(0)`, Umgebung des Systems,
    Exit-Prozeduren nach Laufzeitfehlern, Test-Importe, Zielsymbol).

## Etappe 26: Ziel `win32` – Laufzeitfehler, Exit-Prozeduren, Feinschliff ✅

- Ausnahmen über `SetUnhandledExceptionFilter` (ab Windows 2000;
  Vectored Exception Handler gibt es erst ab XP): Zugriffsverletzung → 216,
  Ganzzahl-Division durch 0 und Überlauf bei `idiv` → 200, Stack-Überlauf →
  202. Bei 202 läuft der Filter auf dem fast erschöpften Stack: nur die
  Meldung (ohne Exit-Prozeduren) und `ExitProcess`; `SetThreadStackGuarantee`
  gibt es erst ab Vista/Server 2003 SP1 (Abweichung, dokumentieren). Ist ein
  Debugger angehängt, ruft Windows den Filter nicht; dann meldet der
  Debugger die Ausnahme (dokumentieren). Danach dieselbe Abfolge wie heute:
  Exit-Prozeduren, Meldung „Runtime error NNN at datei.pas(zeile) in
  Routine“ aus `__rt_*` und der Zeilentabelle, Exit-Code. Bei
  `{$APPTYPE GUI}` erscheint die Meldung in einer `MessageBoxW`; weil die
  automatischen Tests sie nicht bestätigen können, prüft ein Test nur den
  Exit-Code mit einer Testvariable der Laufzeit, die die Box unterdrückt
  (z. B. `TPWA_NOMSGBOX=1`), die Box selbst wird von Hand geprüft.
- Zeilentabelle: wie `tpwa.lines`, als Daten in `.rdata`.
- `{$M}`: Stackgröße in `SizeOfStackReserve`, Heap-Reserve.
- Optional: `pascal build -target win32 -map` schreibt eine Map-Datei
  (Routine → Adresse) zur Fehlersuche.
- Doku: `README.md` (Ziel `win32`, Anforderungen SSE2, Windows 2000 oder neuer, VT-Konsole),
  `PLAN.md` (Architektur mit beiden Backends), `docs/abweichungen.md`
  (rohe Escape-Sequenzen ohne VT, Speicherreserve, Stack-Überlauf),
  `docs/units.md` (`stdcall`/`cdecl`, DLL-Importe, Rückrufe, `PWideChar`,
  `StringToWideChar`/`WideCharToString`, `{$APPTYPE}`), ein kleines
  GUI-Beispiel (Fenster mit Fensterprozedur) in `demos/`, `CHANGELOG.md`.
- **Fertig, wenn:** alle Fehler-Testprogramme unter `win32` dieselbe
  Meldung und denselben Exit-Code liefern wie unter `wasip1`; der
  Compiler als `wasip1`-Modul (bzw. `GOOS=js`) erzeugt byte-gleiche
  `.exe`-Dateien wie nativ; alle Tests sind grün.

- *Erledigt (Nov 30, 2026).* Umsetzung wie geplant, mit diesen
  Entscheidungen:
  - **Fehlerstelle wie unter wasip1:** `ir.Line`, der Eintritt in eine
    Routine und die Rückkehr aus Aufrufen (nicht in Laufzeitroutinen)
    schreiben Datei, Zeile und Routine in `_RtFile`, `_RtLine`, `_RtFunc`
    der System-Unit (`Module.RtFile` …, über `lowerer.rtlVar`). Die
    Namentabelle (Anzahl Dateien und Routinen, Zeiger auf ShortStrings)
    liegt in `.rdata`, ihre Adresse trägt der Codegenerator in die
    initialisierte Variable `_RtNames` ein. `-nolines` lässt alles weg
    (`x86.Options.NoLines`).
  - **Traps:** jeder `ir.Trap` und die Fehler der Hilfsroutinen
    (Real → LongInt, MinInt div −1, MinInt64 div −1) rufen
    `_ErrorTrap(Code)` (`Module.ErrorTrap`, Wurzel der Erreichbarkeit). Es
    hält die Stelle fest und läuft wie `_exit` unter wasip1 durch
    `_ErrorExit`; ein Fehler in einer Exit-Prozedur ruft es erneut, die
    Kette läuft weiter. `Terminate` gibt unter win32 die Meldung selbst aus
    (Standardausgabe wie TP, mit Zeilenumbruch davor, wenn die Ausgabe
    nicht am Zeilenanfang steht, wie die Harness unter wasip1) und endet
    mit `ExitProcess(ExitCode)`.
  - **Stapelüberlauf:** statt nur über die Ausnahme prüft der Prolog jeder
    Routine `esp − Frame` gegen eine Grenze (das Hauptprogramm setzt sie
    aus `{$M}` mit 64 KB Rest) und meldet 202 an der Deklaration der
    Routine wie unter wasip1. Danach entfällt die Grenze, damit
    Exit-Prozeduren und Meldung laufen. Der Ausnahmefilter
    (`SetUnhandledExceptionFilter`, eigene `stdcall`-Routine als Rückruf)
    bleibt für alles andere: Zugriffsverletzung 216, Division durch 0 200,
    Stapelüberlauf trotzdem 202 (nur Meldung).
  - **GUI:** `MessageBoxW` über `LoadLibraryW`/`GetProcAddress` (kein
    fester Import von `user32.dll`) und eine Prozedurvariable mit
    `stdcall`; `TPWA_NOMSGBOX=1` unterdrückt die Box (Name nach Rückfrage
    aus Etappe 23 übernommen).
  - **Nicht umgesetzt:** `-map` (optional) und eine Heap-Reserve aus
    `{$M}` (wie unter wasip1 nur die Stackgröße).
  - **Tests:** `TestProgramsWin32` ohne Ausnahme für Laufzeitfehler: 115
    Programme mit gleicher Meldung, Ausgabe und Exit-Code (Windows 11 über
    WSL; Fehlerprogramme stichprobenhaft mit Wine 10.0), neu
    `testdata/etappe26/zugriff` (Zugriff außerhalb des Speichers, beide
    Ziele) und `testdata/win32/guifehler`. `TestWin32ExeFromWasmCompiler`
    übersetzt mit `cmd/pascal` als wasip1-Modul (wazero) und vergleicht
    die `.exe` byteweise mit der nativen. `compiler/etappe26_test.go`:
    Namentabelle mit und ohne `-nolines`, das GUI-Beispiel
    `demos/fenster.pas` bleibt übersetzbar. Die Meldungsbox und das
    Beispielfenster sind von Hand zu prüfen.

## Etappe 27: `PWideChar` wie `PChar`, `LongWord`/`Cardinal`, `Integer` = `LongInt` ✅

**Ziel:** `PWideChar` bekommt dieselben Erleichterungen wie `PChar`
(Literale, Anfangswerte, `Write`, Schreibschutz, Routinen wie in der Unit
`Strings`), damit sich die `…W`-Funktionen der Windows-API ohne
`StringToWideChar`-Umweg aufrufen lassen. Dazu kommt der vorzeichenlose
32-Bit-Typ `LongWord` (Delphi), auch als `Cardinal`, für `DWORD`-Werte,
Flags ab `$80000000`, Prüfsummen und Hashes. Außerdem werden `Integer` und
`LongInt` derselbe Typ (wie in Delphi). Alles unter beiden Zielen.

**Entscheidungen (nach Rückfrage, Dec 1, 2026):**

- Beides in einer Etappe; Bibliotheken rücken auf Etappe 28.
- Ein String-Literal als Anfangswert eines `WideChar`-Arrays muss die
  Länge des Arrays **genau** treffen (gezählt in UTF-16-Elementen), wie
  heute bei `Char`-Arrays (`typedConst`, Etappe 19; der damals erwogene
  Rest mit `#0` wurde nicht umgesetzt). Sonst Error 26 wie bei `Char`.
- `LongWord` mit den Mischregeln von Delphi (siehe unten); `Cardinal` ist
  derselbe Typ unter zweitem Namen.
- `Integer` und `LongInt` werden ebenso derselbe Typ (nach Rückfrage,
  Dec 1, 2026); heute ist ein `Integer` als Argument für einen
  `var`-Parameter vom Typ `LongInt` Error 26 (siehe unten).

#### `PWideChar`

Stand nach Etappe 25: `PWideChar = ^WideChar` mit `P[I]`, `P ± N`,
`P - Q`, `Inc`/`Dec` in Elementen zu 2 Byte und null-basierten
`WideChar`-Arrays als `PWideChar`. Neu:

| Thema | Festlegung |
| --- | --- |
| Literale | Ein konstanter String-Ausdruck (Literal, `#`-Folge, benannte String-Konstante, `'a' + 'b'`) ist zuweisungsverträglich mit `PWideChar` – als Wert, Wertparameter (`MessageBoxW(0, 'Text', 'Titel', 0)`), typisierte Konstante und Anfangswert (`T: PWideChar = 'Hallo';`). Der Compiler wandelt UTF-8 nach UTF-16 (ab U+10000 als Surrogatpaar), hängt `#0` an und legt das Ergebnis wie die `PChar`-Literale in den schreibgeschützten Bereich vor `RoEnd` (unter beiden Zielen; unter `win32` ist das der Datenabschnitt, den Schreibschutz leistet die Prüfung im Code), auf 2 Byte ausgerichtet. Gleiche Literale dürfen sich den Speicher teilen; `''` ist ein Zeiger auf `#0`. Ohne `PWideChar`-Zusammenhang bleibt ein Literal ein String bzw. `PChar` wie bisher. |
| Zeichenkonstanten | Eine `Char`-Konstante (`'a'`, `#65`) und eine `WideChar`-Konstante (`#$20AC`) an `PWideChar` ergeben ein Literal aus einem Element plus `#0`, wie `Char`-Konstanten bei `PChar`. |
| Anfangswerte für `WideChar`-Arrays | `A: array[0..4] of WideChar = 'Hallo';` (typisierte Konstante oder initialisierte Variable): Länge in UTF-16-Elementen genau gleich der Array-Länge, sonst Error 26. Auch mit einer Liste `('H', 'a', …)` wie bisher. |
| Schreibschutz | wie bei `PChar` (Etappe 19): Schreiben über einen `PWideChar` in ein Literal ergibt Runtime error 216, mit denselben Lücken. |
| `Write`/`WriteLn` | mit `PWideChar` oder null-basiertem `WideChar`-Array: UTF-16 bis `#0` als UTF-8 ausgeben (Surrogatpaare zusammengesetzt, einzelne Surrogate als U+FFFD); Breite in Zeichen (Codepoints) wie bei `WideChar` – anders als bei `PChar`, wo sie Bytes zählt (in `docs/units.md` vermerken); `nil` schreibt nichts. Kein `Read`. |
| Routinen | neue Unit **`WideStrUtils`** (`rtl/widestrutils.pas`, Pascal): die 21 Gegenstücke zur Unit `Strings` mit vorangestelltem `W` (`WStrLen`, `WStrEnd`, `WStrMove`, `WStrCopy`, `WStrECopy`, `WStrLCopy`, `WStrPCopy`, `WStrCat`, `WStrLCat`, `WStrComp`, `WStrIComp`, `WStrLComp`, `WStrLIComp`, `WStrScan`, `WStrRScan`, `WStrPos`, `WStrUpper`, `WStrLower`, `WStrPas`, `WStrNew`, `WStrDispose`). Längen und Größen als `Integer` in **Elementen**; `WStrScan`/`WStrRScan` mit `WideChar`; `WStrPCopy` und `WStrPas` wandeln wie `StringToWideChar`/`WideCharToString` (UTF-8 ↔ UTF-16, `WStrPas` schneidet nach 255 Bytes an einer Zeichengrenze ab); Groß-/Kleinschreibung nur ASCII; `WStrNew`/`WStrDispose` mit `(WStrLen + 1) * 2` Bytes und Runtime error 204 wie `StrDispose`. Der Unit-Name und die Namen folgen Delphis `WideStrUtils`; beim Umsetzen abgleichen, Abweichungen in den Signaturen notieren. |

#### `LongWord` und `Cardinal`

| Thema | Festlegung |
| --- | --- |
| Wertebereich, Darstellung | 0..4294967295; WASM `i32` bzw. ein 32-Bit-Register, im Speicher 4 Byte. `Cardinal` ist derselbe Typ (identisch, auch für `var`-Parameter). |
| Art | Ganzzahl- und Ordinaltyp: Arithmetik, Bitoperationen, Vergleiche, `Inc`/`Dec`, `Succ`/`Pred`, `Ord`, `Low`/`High`, `for`, `case`, Teilbereiche. Nicht als Mengenbasis (Error wie bei anderen großen Typen). |
| Teilbereiche, Array-Index | Ein Teilbereich, dessen Obergrenze größer als `MaxLongInt` ist (z. B. `0..$FFFFFFFF` oder `3000000000..4000000000`), hat den Basistyp `LongWord`; sonst bleibt der Basistyp wie bisher. Als Indextyp eines Arrays gehen `LongWord`-Teilbereiche, deren Array in die Größengrenze passt; `array[LongWord] of …` ist zu groß (Error 22 wie andere zu große Strukturen). |
| `case`, `for` | `case`-Marken ab `$80000000` werden vorzeichenlos sortiert und verglichen (auch Bereiche wie `$80000000..$FFFFFFFF`). Eine `for`-Schleife bis `High(LongWord)` bzw. abwärts bis 0 endet richtig, ohne Überlauf in die Gegenrichtung (wie heute bei `MaxLongInt`). |
| Vorzeichenlos | Vergleiche (`lt_u` usw. bzw. `jb`/`ja`), `div`/`mod` (`div_u`/`rem_u` bzw. `div`), `shr` logisch; Umwandlung nach `Int64` und Real ohne Vorzeichenerweiterung; Division durch 0 → 200. |
| Ergebnistyp | `LongWord` mit `LongWord`, `Byte` oder `Word` → `LongWord` (Überlauf modulo 2³²). `LongWord` mit einem Typ mit Vorzeichen (`ShortInt`, `SmallInt`, `Integer`, `LongInt`) → Rechnung in `Int64`, Ergebnis `Int64` (Delphi-Regel). Mit `Int64` → `Int64`. Unäres Minus auf `LongWord` → `Int64`. **Konstanten zählen nach ihrem Wert:** Eine nicht-negative Ganzzahlkonstante neben einem `LongWord`-Operanden ist `LongWord` (wie in Delphi), damit `W + 1`, `W and $FF` oder `W > 0` in 32 Bit ohne Vorzeichen rechnen; nur eine negative Konstante (`W + (-1)`, `W > -1`) macht die Rechnung zu `Int64`. Das gilt auch für benannte untypisierte Konstanten. |
| Standardfunktionen | `Ord`, `Succ`, `Pred`, `Low` und `High` liefern bei `LongWord` den Typ `LongWord` (`High(LongWord)` = 4294967295); `Abs` und `Sqr` auf `LongWord` liefern `LongWord` (`Sqr` modulo 2³²). `Trunc` und `Round` liefern weiter `LongInt` (Ergebnis über `MaxLongInt` ist wie bisher Runtime error 207); Real-Werte über `MaxLongInt` lassen sich deshalb nicht direkt in ein `LongWord` runden (in `docs/abweichungen.md` vermerken). |
| Zuweisung | Variablen und Ausdrücke anderer Ganzzahltypen und `Int64` → `LongWord` implizit, abgeschnitten auf 32 Bit (kein Überlaufcheck, wie bei den übrigen Ganzzahltypen); `LongWord` → kleinere Typen abgeschnitten; `LongWord` → Real implizit (vorzeichenlos). **Konstanten** werden dagegen wie heute geprüft (`B := 300` für ein `Byte` ist Error 76): eine Konstante außerhalb 0..4294967295 als Wert für `LongWord` – Zuweisung, Wertparameter, typisierte Konstante, Anfangswert, `case`-Marke – ist Error 76 (`W := -1`, `P(-1)`, `const C: LongWord = 4294967296;`); `$80000000`..`$FFFFFFFF` sind dort erlaubt (siehe Konstanten). Ein `LongWord`-Wert über `MaxLongInt` als Konstante für `LongInt` ist ebenfalls 76. |
| Konstanten | Ganzzahlkonstanten 2147483648..4294967295 (dezimal, heute `Int64`) und `$80000000`..`$FFFFFFFF` (heute `LongInt` mit negativem Wert) sind im `LongWord`-Zusammenhang (Zuweisung, Wertparameter, Vergleich mit einem `LongWord`, `case`-Marke, typisierte Konstante) Werte von `LongWord`; sonst bleibt alles wie bisher. Konstantenausdrücke mit `LongWord`-Operanden falten nach den Regeln oben; Überlauf außerhalb 0..2³²−1 bei expliziter `LongWord`-Konstante ist Error 76. `LongWord(x)` als Typumwandlung. |
| Ein-/Ausgabe | `Write` (mit Breite), `Read`, `Str`, `Val` vorzeichenlos; `file of LongWord` 4 Byte. |
| Grenze nach außen | `external`/`exports`: wie `LongInt` (`i32`); unter `win32` wie `DWORD`. |
| Laufzeit | Bestehende Signaturen und Felder der Laufzeit bleiben unverändert (kein Umbau auf `LongWord` in dieser Etappe). |
| Umsetzung | In der IR bleibt `LongWord` ein `i32`; neu sind nur vorzeichenlose Varianten der Vergleiche, `div`/`mod` und der Umwandlungen (Erweiterung nach `Int64` mit Nullen statt mit Vorzeichen, nach Real über `Int64`). `widen` und die Real-Umwandlung müssen dafür den Quelltyp kennen. Beide Codegeneratoren brauchen die neuen Operationen (WASM `lt_u`/`div_u`/`rem_u`/`extend_i32_u`, x86 `jb`/`ja`/`div`). |

#### `Integer` = `LongInt`

Heute sind `Integer` und `LongInt` zwei verschiedene Typen mit gleichem
Bereich und gleicher Größe: Ein `Integer` als Argument für einen
`var`-Parameter vom Typ `LongInt` (und umgekehrt) ist Error 26, ebenso
verschiedene Parametertypen bei prozeduralen Typen und `forward`-Köpfen.
Wie in Delphi (`LongInt = Integer`) werden beide **derselbe Typ**:

| Thema | Festlegung |
| --- | --- |
| Identität | `Integer` und `LongInt` sind identisch – für `var`-Parameter, Zeigertypen (`^Integer` = `^LongInt`), prozedurale Typen (gleiche Signatur), `forward`- und Interface-Köpfe (131 nur noch bei echten Unterschieden), Methoden beim Überschreiben, `file of`, Mengen- und Array-Vergleiche, Typumwandlungen. Wie `Cardinal`/`LongWord`. |
| Rechnen | Die Regel „Ergebnistyp `LongInt`, wenn ein Operand `LongInt` ist, sonst `Integer`“ entfällt; es gibt nur noch einen 32-Bit-Typ mit Vorzeichen. Ergebnisse, Bereiche, Größen und das erzeugte Modul bleiben gleich. |
| Name | Für Meldungen und die Symbol-Golden-Tests (`*.sym`) gilt der Name, unter dem der Typ deklariert ist, bzw. ein fester Name (beim Umsetzen festlegen, Golden-Diffs prüfen); `LongInt` und `Integer` bleiben beide vordefinierte Bezeichner. |
| Gleich wichtig | Auch `SmallInt` und `Integer` bleiben **verschieden** (`SmallInt` hat 16 Bit); nur gleich große, gleich vorzeichenbehaftete Typen werden zusammengelegt. `Word`/`LongWord` und `Byte` bleiben eigene Typen. |

#### Tests

- `testdata/etappe27/pwidechar_literal.pas`: Literale als Wert,
  Wertparameter, typisierte Konstante und Anfangswert (global, lokal),
  Zeichen ab U+10000 als Surrogatpaar (`WStrLen` zählt 2), `''`,
  `#$20AC`, `Write` mit und ohne Breite, `nil`; Schreiben in ein Literal →
  216.
- `testdata/etappe27/widestrutils.pas`: alle 21 Routinen mit Grenzfällen
  wie `testdata/etappe19/strings.pas`.
- `testdata/etappe27/widechar_array.pas`: `array[0..4] of WideChar =
  'Hallo'` und als initialisierte Variable; als `PWideChar` übergeben und
  ausgegeben. Fehlertests: Literal zu kurz und zu lang (26), auch mit
  Surrogatpaar.
- `testdata/etappe27/longword.pas`: Grenzen (`High(LongWord)`,
  Überlauf modulo 2³²), vorzeichenlose Vergleiche und `div`/`mod`/`shr`,
  gemischte Ausdrücke mit `Integer` (Ergebnis `Int64`, z. B.
  `W - I < 0` möglich), Konstanten `$FFFFFFFF` und `4294967295` im
  `LongWord`-Zusammenhang und außerhalb, `Cardinal` als `var`-Argument
  für `LongWord`, `for`, `case`, `Write`/`Str`/`Val`/`Read`, Datei, eine
  kleine CRC32-Berechnung mit bekannter Prüfsumme.
- `testdata/win32/`: `MessageBoxW` bzw. `SetEnvironmentVariableW` mit
  Literalen statt `StringToWideChar`; `GENERIC_READ = $80000000` als
  `LongWord`-Konstante an `CreateFileW`.
- `testdata/etappe27/longword.pas` außerdem: `W + 1`, `W and $FF`,
  `W > 0` bleiben `LongWord` (z. B. `High(LongWord) + 1 = 0`), `W + (-1)`
  wird `Int64`; `case` mit Marken ab `$80000000` und Bereich
  `$80000000..$FFFFFFFF`; `for` bis `High(LongWord)` und abwärts bis 0;
  Teilbereich `0..$FFFFFFFF` und `3000000000..4000000000`;
  `Ord`/`Succ`/`Pred`/`Abs`/`Sqr` mit `LongWord`.
- `testdata/etappe27/integer_longint.pas`: `Integer`-Variable an
  `var`-Parameter `LongInt` und umgekehrt, `^Integer` an `^LongInt`,
  prozedurale Typen mit `Integer`/`LongInt` in der Signatur zuweisbar,
  `forward` mit `Integer` und Definition mit `LongInt`; Ausgabe gleich
  unter beiden Zielen.
- Fehlertests: `set of LongWord`, `const C: LongWord = -1;` und
  `= 4294967296`, `W := -1`, `P(-1)` für einen `LongWord`-Wertparameter
  (76), String-Variable an `PWideChar` (26), `SmallInt` an
  `var`-Parameter `Integer` (weiter 26), `array[LongWord] of Byte` (22).
- Alle neuen Programme unter `wasip1` und `win32` mit gleicher Ausgabe;
  der Compiler als `wasip1`-Modul erzeugt byte-gleiche `.exe`
  (`TestWin32ExeFromWasmCompiler`); `GOOS=js` baut weiter.

#### Doku

- `PLAN.md`: Tabelle der Erweiterungen (`LongWord`/`Cardinal` aus Delphi,
  Literale und `WideStrUtils` bei `PWideChar`), Typabbildung.
- `docs/units.md`: Abschnitt `PWideChar` erweitert, Unit `WideStrUtils`,
  `LongWord`/`Cardinal` in den Grundtypen mit den Mischregeln.
- `docs/abweichungen.md`: Zeilen für Etappe 27 (Delphi-Regeln für
  gemischte Ausdrücke, Konstanten im `LongWord`-Zusammenhang, Literale als
  UTF-16, Namen in `WideStrUtils`, Real → `LongWord` nur bis `MaxLongInt` über `Trunc`/`Round`);
  die Zeile zu `PWideChar` aus Etappe 25 anpassen; die Zeile „Ganzzahltypen“
  (Etappen 1, 14): `Integer` ist `LongInt`, die Ergebnistyp-Regel entfällt.
- `CLAUDE.md`: Typabbildung (`Integer, LongInt` ein Typ, `LongWord`/
  `Cardinal` als `i32` ohne Vorzeichen).
- `README.md`, `CLAUDE.md`, `CHANGELOG.md`; `vscode/` (Typnamen).

**Fertig, wenn:** Windows-API-Aufrufe mit `PWideChar`-Literalen und
`LongWord`-Flags ohne Umwege funktionieren; `WideStrUtils` ist vollständig;
`LongWord` rechnet und vergleicht vorzeichenlos nach den Mischregeln;
`Integer` und `LongInt` sind derselbe Typ; alle bisherigen Tests sind unter
beiden Zielen grün.

- *Erledigt (Dec 1, 2026).* Umsetzung wie geplant, mit diesen
  Entscheidungen:
  - **`Integer` = `LongInt`:** `types.LongInt` ist dasselbe Objekt wie
    `types.Integer`; `LongInt` ist ein zweiter vordefinierter Name. In
    Meldungen und `*.sym` heißt der Typ `Integer` (weniger Golden-Diffs, wie
    Delphi). Der Test `etappe22/fehler/virtsignatur` nimmt jetzt `Word`
    statt `LongInt`, weil beide sonst gleich wären.
  - **`LongWord`:** `types.LongWord` (`KLongWord`, `Cardinal` als zweiter
    Name), `types.IsLongWord`. Die Regel steht einmal in
    `check.IntDomain` (Ergebnis- und Vergleichstyp: Integer, LongWord oder
    Int64), die IR nutzt sie für alle Operationen mit `LongWord`
    (`intBinary`). Hex-Literale `$80000000`..`$FFFFFFFF` tragen
    `Value.Hex32` und gelten über `check.U32Value` im
    `LongWord`-Zusammenhang positiv; gefaltete 32-Bit-Ausdrücke mit einem
    solchen Operanden behalten die Markierung, wenn das Ergebnis negativ
    ist (`GENERIC_READ or GENERIC_WRITE`). Konstantenausdrücke in
    `LongWord` falten modulo 2³² (`High(LongWord) + 1` = 0).
  - **IR und Codegeneratoren:** neue Operationen `LtU`, `LeU`, `GtU`,
    `GeU`, `DivU`, `RemU` (WASM `lt_u` …, x86 `jb`/`ja`/`div`);
    `coerce` erweitert `LongWord` mit Nullen nach `Int64` und Real;
    `for` und `case` vergleichen bei `LongWord` ohne Vorzeichen. Laufzeit:
    `_ValLongWord`; `Write`/`Str` über die `Int64`-Routinen, `Read` über
    `_ReadInt64`.
  - **`PWideChar`:** Literale über `check.Info.PWideLits`/`PWideOrder`,
    abgelegt hinter den `PChar`-Literalen vor `RoEnd` (UTF-16 mit `#0`,
    auf 2 Byte ausgerichtet); `WideChar`-Arrays aus Strings in
    `typedConst`; `_WritePWideChar` in `rtl/system.pas`; Unit
    `rtl/widestrutils.pas` in Pascal.
  - **Tests:** `testdata/etappe27/` (`integer_longint`, `smallint_var`,
    `longword` mit CRC32, `longword_read`, `pwidechar_literal`,
    `widechar_array`, `wstrtest`, `wfr_dispose`, Fehlertests in `fehler/`),
    `testdata/win32/literale` (Literale an `…W`-Funktionen,
    `GENERIC_READ or GENERIC_WRITE` an `CreateFileW`). Alle unter wasip1
    und win32 mit gleicher Ausgabe (Windows 11 über WSL, neue Programme
    auch mit Wine 10.0); `TestProgramsWin32` 123 Programme.

## Etappe 28: Leere Klammern `()` und Unit `Windows` ✅

**Ziel:** Zwei Erleichterungen, vor allem für Programme mit der
Windows-API: Routinen ohne Parameter dürfen wie in Delphi (und C) mit
leeren Klammern deklariert und aufgerufen werden, und eine eingebaute Unit
`Windows` bringt die wichtigsten Deklarationen für Fenster und Nachrichten
mit, sodass die Demos `demos/fenster.pas` und `demos/notepad.pas` (bis auf
die Standarddialoge) ohne eigene `external`-Liste auskommen.

**Entscheidungen (nach Rückfrage, Dec 2, 2026):**

- Leere Klammern unter beiden Zielen.
- Die Unit `Windows` gibt es nur beim Ziel `win32`. Unter `wasip1` ist sie
  nicht vorhanden: `uses Windows` meldet denselben Fehler wie jede fehlende
  Unit (`Error 15: File not found (Windows.pas)`). Eine eigene `windows.pas`
  im Programmverzeichnis oder in einem `-I`-Pfad ist unter beiden Zielen
  möglich und verdeckt unter `win32` die eingebaute (wie bei `Crt`).
- Nur die `…W`-Namen der API (`MessageBoxW`, `CreateWindowExW`), keine
  Namen ohne Suffix und keine `…A`-Funktionen; Funktionen ohne
  A/W-Variante behalten ihren Namen (`ShowWindow`, `TranslateMessage`).
- `BOOL = LongInt` (keine neuen Booleschen Typen): `if
  SetWindowTextW(...) <> 0 then`.
- Umfang dieser Etappe: Fenster und Nachrichten (`user32.dll`, dazu
  `GetModuleHandleW` aus `kernel32.dll`) und – nach zweiter Rückfrage,
  damit `demos/notepad.pas` umgestellt werden kann – alles, was der
  Editor aus `user32.dll`, `gdi32.dll` und `kernel32.dll` braucht: Menüs,
  Edit-Steuerelement, Zwischenablage, Tastenzustand, Schriften, Dateien
  und die Umwandlung UTF-8 ↔ UTF-16. Übriges GDI, Prozess/Konsole und
  weitere Dateifunktionen folgen bei Bedarf später.
- Die Standarddialoge aus `comdlg32.dll` (`GetOpenFileNameW`,
  `GetSaveFileNameW`, `ChooseFontW` mit `TOpenFileName`/`TChooseFont`)
  gehören **nicht** in die Unit; `demos/notepad.pas` deklariert sie weiter
  selbst (Delphi hätte dafür die Unit `CommDlg`).

#### Leere Klammern

| Thema | Festlegung |
| --- | --- |
| Deklaration | `procedure P();`, `function F(): Integer;` ist dasselbe wie ohne Klammern: in Programmen und Units, bei `forward`, im Interface, bei `external`, bei Methoden, Konstruktoren und Destruktoren im Objekttyp und bei ihrer Implementierung (`procedure TObj.M();`), in prozeduralen Typen (`procedure()`, `function(): Integer`, auch mit `stdcall`/`cdecl`). Kopf und Definition passen zueinander, ob mit oder ohne `()` (kein Error 131). |
| Aufruf | `P()`, `F()`, `Obj.M()`, `Self.M()`, `inherited M()`, `Obj.Init()`, `New(P, Init())`, `Dispose(P, Done())`, Prozedurvariable `PV()`, Funktionsvariable `X := FV()`. |
| Prozedurale Werte | Ohne Klammern bleibt alles wie in TP 5.0: `PV := Proc` weist die Routine zu, bei einer Funktion als Wert eines prozeduralen Typs ebenso. Mit Klammern wird **immer aufgerufen**: `PV := GetProc()` weist das Ergebnis von `GetProc` zu; `PV := Proc()` mit einer Prozedur `Proc` ist ein Fehler (kein Wert, Error 42 wie heute bei einem Prozeduraufruf im Ausdruck). `@F()` ist ein Fehler (Adresse eines Ergebnisses). |
| Standardroutinen | Alle Standardroutinen, die sich ohne Argumente aufrufen lassen, nehmen auch `()`: `WriteLn()`, `ReadLn()`, `Random()`, `ParamCount()`, `Halt()`, `Exit()`, `Break()`, `Continue()`, `ClrScr()`, `IOResult()` usw. |
| Fehler | `()` bei einer Routine mit Pflichtparametern: dieselbe Meldung wie bei zu wenigen Argumenten heute. `()` hinter einer Variablen, die keine Routine ist, hinter einem Typ (Typumwandlung braucht ein Argument) oder einer Konstanten: Error 42 bzw. die bisherige Meldung für den Fall. |
| Herkunft | Wie in Delphi (Erweiterung gegenüber TP 6.0); in `docs/abweichungen.md` und der Tabelle der Erweiterungen eintragen. |

#### Unit `Windows`

| Thema | Festlegung |
| --- | --- |
| Datei und Suche | `rtl/win32/windows.pas`, eingebettet wie die übrigen Units, aber nur beim Ziel `win32` im Suchpfad – nach Programmverzeichnis und `-I`, wie `crt.pas`. Unter `wasip1` liegt sie nicht im Suchpfad. |
| Typen | `DWORD`, `UINT`, `WPARAM` = `LongWord`; `LPARAM`, `LRESULT`, `BOOL` = `LongInt`; `ATOM` = `Word`; `THandle`, `HWND`, `HINST`, `HMODULE`, `HICON`, `HCURSOR`, `HBRUSH`, `HMENU`, `HDC` = `LongWord`; `TPoint`, `TRect`, `TMsg`, `TWndClassW`, `TWndClassExW`, `TPaintStruct`, `TCreateStructW` mit Feldnamen wie in Delphi; `PRect` usw. wo die API Zeiger nimmt; `TWndProc = function(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;`, `TTimerProc`. |
| Funktionen (`user32.dll`) | Fensterklassen und Fenster: `RegisterClassW`, `RegisterClassExW`, `UnregisterClassW`, `CreateWindowExW`, `DestroyWindow`, `ShowWindow`, `UpdateWindow`, `MoveWindow`, `SetWindowPos`, `GetClientRect`, `GetWindowRect`, `InvalidateRect`, `SetWindowTextW`, `GetWindowTextW`, `GetWindowTextLengthW`, `EnableWindow`, `SetFocus`, `GetDlgItem`, `GetWindowLongW`, `SetWindowLongW`. Nachrichten: `GetMessageW`, `PeekMessageW`, `TranslateMessage`, `DispatchMessageW`, `PostMessageW`, `SendMessageW`, `PostQuitMessage`, `DefWindowProcW`. Zeichnen im Rahmen von `WM_PAINT` (alles in `user32.dll`): `BeginPaint`, `EndPaint`, `DrawTextW`, `FillRect`, `GetSysColorBrush`. Sonstiges: `MessageBoxW`, `MessageBeep`, `LoadCursorW`, `LoadIconW`, `SetTimer`, `KillTimer`, `GetSystemMetrics`, `GetKeyState`. Menüs: `CreateMenu`, `CreatePopupMenu`, `AppendMenuW`, `SetMenu`, `DrawMenuBar`, `EnableMenuItem`, `CheckMenuItem`. Zwischenablage: `IsClipboardFormatAvailable`. |
| Funktionen (`gdi32.dll`) | Schriften: `CreateFontW`, `CreateFontIndirectW`, `DeleteObject`, `GetObjectW` mit `TLogFontW` (`LOGFONTW`, 92 Byte). |
| Funktionen (`kernel32.dll`) | `GetModuleHandleW`; Dateien: `CreateFileW`, `ReadFile`, `WriteFile`, `GetFileSize`, `CloseHandle`; Umwandlung: `MultiByteToWideChar`, `WideCharToMultiByte`. |
| Konstanten | `WM_*` (u. a. `CREATE`, `DESTROY`, `CLOSE`, `QUIT`, `PAINT`, `SIZE`, `COMMAND`, `TIMER`, `KEYDOWN`, `KEYUP`, `CHAR`, `MOUSEMOVE`, `LBUTTONDOWN`/`UP`, `RBUTTONDOWN`/`UP`, `SETTEXT`, `USER`), `WS_*` und `WS_EX_*` (die üblichen), `CS_*`, `CW_USEDEFAULT`, `SW_*`, `MB_*` und `ID*`-Ergebnisse, `IDC_*`, `IDI_*`, `COLOR_*`, `DT_*`, `PM_*`, `GWL_*`, `SM_*`, `SWP_*`, häufige `VK_*`; für Steuerelemente `ES_*`, `EM_*`, `EN_*` und `WM_CUT`/`COPY`/`PASTE`/`CLEAR`/`UNDO`; Menüs `MF_*`, `WM_INITMENUPOPUP`; Zwischenablage `CF_TEXT`, `CF_UNICODETEXT`; Schriften `FW_*`, `DEFAULT_CHARSET`, `WM_SETFONT`; Dateien `GENERIC_*`, `FILE_SHARE_*`, `CREATE_*`, `OPEN_*`, `FILE_ATTRIBUTE_NORMAL`, `INVALID_HANDLE_VALUE`; `CP_UTF8`. Werte ab `$80000000` als `LongWord`-Konstanten (Etappe 27). |
| Hilfsroutinen | In Pascal in der Unit: `LoWord`, `HiWord`, `MakeLong`, `MakeIntResourceW` (wie Delphi). |
| Typen an der Grenze | Alle Deklarationen mit `stdcall` und einfachen Typen; Strings über `PWideChar` (Literale seit Etappe 27). |

#### Tests

- `testdata/etappe28/klammern.pas` (beide Ziele): Deklaration und Aufruf
  mit `()` bei Prozeduren, Funktionen, `forward`, Interface einer Unit,
  Methoden, Konstruktoren (`New(P, Init())`), `inherited M()`,
  prozeduralen Typen und Variablen (`PV := Proc` vs. `PV := GetProc()`),
  Standardroutinen (`WriteLn()`, `Random()`, `ParamCount()`).
- Fehlertests: `PV := Proc()` mit einer Prozedur, `P()` mit
  Pflichtparametern, `X()` mit einer Variablen, `Integer()`, `@F()`;
  Parser-Golden-Test für `()` in Kopf und prozeduralem Typ.
- `testdata/etappe28/fehler/windows.pas` (nur wasip1): `uses Windows` →
  Error 15. `testdata/etappe28/eigene/` (beide Ziele): eine eigene
  `windows.pas` im Programmverzeichnis wird gefunden.
- `testdata/win32/fenster_nachrichten.pas`: Konsolenprogramm, das mit der
  Unit `Windows` eine Fensterklasse registriert, ein unsichtbares Fenster
  anlegt, Nachrichten an die eigene Fensterprozedur schickt (`SendMessageW`,
  `PostMessageW`, `SetTimer` mit kurzem Intervall), sie über eine
  `PeekMessageW`-Schleife abholt, `SetWindowTextW`/`GetWindowTextW` prüft
  und das Fenster wieder schließt; Ausgabe über `WriteLn` (läuft unter
  Windows und Wine ohne Bedienung). `MessageBoxW` nur übersetzt.
- `demos/fenster.pas` mit `uses Windows` neu geschrieben, weiter in
  `TestWin32FensterBeispiel` übersetzt.
- `demos/notepad.pas` auf `uses Windows` umgestellt: eigene Typen,
  Konstanten und `external`-Deklarationen für `user32`, `gdi32` und
  `kernel32` entfallen, nur die `comdlg32`-Dialoge mit ihren Records bleiben
  im Programm; weiter übersetzt im bestehenden Test, Verhalten von Hand
  geprüft (Öffnen, Speichern, Schrift, Menüs).

#### Doku

- `PLAN.md`: Tabelle der Erweiterungen (leere Klammern, Unit `Windows`).
- `docs/units.md`: leere Klammern bei Routinen; Abschnitt Unit `Windows`
  (Typen, Funktionen, Konstanten, Beispiel), Hinweis „nur `win32`“.
- `docs/abweichungen.md`: leere Klammern (Delphi), Unit `Windows` (Umfang,
  nur `…W`, `BOOL = LongInt`, nur `win32`).
- `README.md`, `CLAUDE.md`, `CHANGELOG.md`; `vscode/` falls nötig.

**Fertig, wenn:** Routinen und prozedurale Typen mit `()` unter beiden
Zielen übersetzen und sich wie ohne Klammern verhalten (mit `()` wird immer
aufgerufen); `demos/fenster.pas` kommt mit `uses Windows` ohne eigene
`external`-Deklarationen aus, `demos/notepad.pas` nur noch mit denen für
`comdlg32`; alle bisherigen Tests sind unter beiden
Zielen grün.

- *Erledigt (Dec 2, 2026).* Umsetzung wie geplant, mit diesen
  Entscheidungen:
  - **Leere Klammern:** nur im Parser (`params()` liefert eine leere,
    aber vorhandene Liste; `CallExpr` ohne Argumente); Typprüfung und IR
    brauchten keine Änderung. `PV := Proc()` mit einer Prozedur meldet wie
    heute `X := Proc` Error 143 (nicht 42, wie im Plan vermutet); zu wenige
    Argumente bleiben Error 87, `()` hinter einer Variablen 142.
    `procedure P();` als Definition eines `forward`-Kopfs mit Parametern ist
    131 (die leere Liste gilt als angegeben).
  - **Unit `Windows`:** `rtl/win32/windows.pas`, eingebettet über
    `//go:embed *.pas win32/*.pas`; `loadUnits` gibt dem eingebetteten
    Loader beim Ziel win32 den Suchpfad `win32` mit. Die Deklarationen
    passen zu den Importen der Laufzeit (gleiche Signaturart, sonst
    Error 910). `IDC_*`/`IDI_*` sind Zahlen, `LoadCursorW` braucht
    `MakeIntResourceW` (Zeigerkonstanten gibt es nicht). Text im Fenster
    über `DrawTextW` aus `user32`, ohne `gdi32`.
  - **Demos:** `demos/fenster.pas` mit `uses Windows` ohne eigene
    Deklarationen, `demos/notepad.pas` nur noch mit den drei
    `comdlg32`-Funktionen und ihren Records.
  - **Tests:** `testdata/etappe28/` (`klammern` mit Unit `KlammerUnit`,
    Fehlertests, `windows_wasip1`, `eigene/` mit eigener `windows.pas`),
    Parser-Golden `41_klammern`, `testdata/win32/fenster_nachrichten`
    (unsichtbares Fenster, `SendMessageW`, `PostMessageW`, Timer,
    `PeekMessageW`/`GetMessageW`; Windows 11 über WSL und Wine 10.0
    gleich). `TestProgramsWin32` 126 Programme. Die Demos sind von Hand zu
    prüfen.

## Etappe 29: `LongBool` und kleine Sprachmittel aus TP 7 und Delphi ✅

**Ziel:** Der `BOOL`-Typ der Windows-API lässt sich ohne `<> 0` benutzen,
und einige kleine, oft vermisste Sprachmittel kommen dazu: `Exit(Wert)`,
`Assigned`, `Include`/`Exclude` und Aufzählungen mit festen Werten. Alles
unter beiden Zielen.

**Entscheidungen (nach Rückfrage, Dec 2, 2026):**

- Neuer Typ `LongBool` (Delphi) mit 4 Byte; `Boolean` bleibt 1 Byte (ein
  4-Byte-`Boolean` wurde verworfen: Speicherbedarf großer Arrays,
  `FillChar`-Muster, Abweichung von TP/Delphi, C-`bool`). Kein `ByteBool`
  und `WordBool`.
- Die Unit `Windows` setzt `BOOL = LongBool` (inkompatibel für Programme,
  die heute `BOOL`-Ergebnisse mit `<> 0` vergleichen).
- Dazu `Exit(Wert)` (Delphi 2009), `Assigned` (BP 7/Delphi),
  `Include`/`Exclude` (TP 7) und Aufzählungen mit festen Werten
  (Delphi 6). **Nicht** aufgenommen: Binärliterale (`%1010`) und
  Zifferntrenner (`1_000_000`).
- Bibliotheken rücken auf Etappe 30.

#### `LongBool`

| Thema | Festlegung |
| --- | --- |
| Darstellung | 4 Byte, Ausrichtung 4; als Wert `i32` bzw. 32-Bit-Register, wie `BOOL` der Windows-API. |
| Wahrheitswert | Jeder Wert ungleich 0 ist `True`. Beim **Lesen** wird normalisiert (`i32.ne 0` bzw. `test r, r` / `setne`), danach gilt wie bei `Boolean` 0 oder 1. Damit sind `-1` der API und `FillChar`-Muster unproblematisch. |
| Schreiben | `True` wird als 1 gespeichert (`TRUE` in Windows), `False` als 0. |
| Verträglichkeit | `Boolean` ↔ `LongBool` in beide Richtungen implizit bei Zuweisungen, Wertparametern, Ergebnissen, typisierten Konstanten und Anfangswerten. `var`-Parameter verlangen den gleichen Typ. `LongBool(x)` als Typumwandlung aus Ordinalwerten (ungleich 0 → `True`). |
| Ausdrücke | in `if`, `while`, `until`, mit `not`, `and`, `or`, `xor` (Ergebnis `Boolean`, Kurzschluss wie bei `Boolean`); Vergleiche `=`, `<>` vergleichen die Wahrheitswerte (`LongBool(2) = True` ist wahr), auch gemischt mit `Boolean`. |
| Weiteres | `Ord` liefert 0 oder 1; `Low`/`High` sind `False`/`True`; `Write`/`Str` geben `TRUE`/`FALSE` aus; `SizeOf(LongBool)` = 4; `file of LongBool` 4 Byte. Nicht als Mengenbasis, Array-Index, `for`-Laufvariable oder `case`-Selektor (Fehler wie bei Real-Typen), damit es einfach bleibt. |
| Aufrufgrenze | wie `LongInt` (`i32`) bei `external`, `stdcall`/`cdecl`-Rückrufen und später `exports`; das Ergebnis einer externen Funktion wird erst beim Lesen normalisiert. |

**`Boolean` an der Aufrufgrenze (kleine Zugabe):** Liefert eine externe
Funktion `Boolean`, nimmt der Compiler wie in C nur das unterste Byte
(`test al, al` / `setne` unter `win32`, `i32.and 0xFF` + `ne 0` unter
`wasip1`); C-Compiler lassen die oberen Bits von `eax` bei `bool`
undefiniert. Ebenso werden `Boolean`-**Parameter** beim Eintritt in eine
eigene `stdcall`/`cdecl`-Routine normalisiert (unterstes Byte, 0 → `False`,
sonst `True`), weil fremder Code sie bei Rückrufen mit beliebigen oberen
Bits oder anderen Werten als 1 übergeben kann; Routinen ohne
`stdcall`/`cdecl` bleiben unverändert. In die andere Richtung übergibt TPWA
`Boolean` immer als 0 oder 1 im vollen 32-Bit-Wort (Parameter an externe
Funktionen, Ergebnisse eigener Rückrufe). Faustregel in der Doku:
`LongBool` für `BOOL` der Windows-API, `Boolean` für `bool` aus C.

**Unit `Windows`:** `BOOL = LongBool`; alle Funktionen mit `BOOL` bleiben,
wie sie sind, und werden dadurch direkt benutzbar (`if not ShowWindow(…)`,
`InvalidateRect(W, nil, True)`); die `BOOL`-Felder in `TPaintStruct` usw.
passen weiter. **Ausnahme:** `GetMessageW` liefert `LongInt` (Wert `-1`
bedeutet Fehler). `demos/fenster.pas`, `demos/notepad.pas` und
`testdata/win32/*` anpassen.

#### `Exit(Wert)`

- In Funktionen: `Exit(X)` setzt das Ergebnis wie `Result := X` (gleiche
  Verträglichkeitsregeln) und verlässt die Funktion; Exit-Prozeduren,
  `Fail` usw. unverändert.
- In Prozeduren, Konstruktoren, Destruktoren und im Hauptprogramm ist ein
  Wert ein Fehler (Error 122 bzw. passende TP-Nummer prüfen); `Exit()`
  mit leeren Klammern ist wie `Exit` (Etappe 28).
- In verschachtelten Routinen gilt es für die eigene Routine.

#### `Assigned`

`Assigned(P)` für Zeiger, typisierte Zeiger, `PChar`/`PWideChar`,
Objektzeiger und Prozedurvariablen: `True`, wenn nicht `nil` (bei
Prozedurvariablen wie `@P <> nil`, ohne Aufruf). Andere Argumente → Error
26. Auch als Konstantenausdruck nicht (immer zur Laufzeit).

#### `Include` und `Exclude`

`Include(S, X)` und `Exclude(S, X)` (TP 7): `S` eine Mengenvariable
(auch Feld, Array-Element, `var`-Parameter), `X` verträglich mit der
Basis; setzt bzw. löscht genau ein Bit (unter `win32` `bts`/`btr`, unter
`wasip1` Laden–Oder/Und–Speichern). Liegt `X` außerhalb der Basis, wie bei
`S := S + [X]` (keine Bereichsprüfung). Nicht mit Konstanten oder
Ausdrücken als `S` (Error 122).

#### Aufzählungen mit festen Werten

```pascal
type
  TFarbe = (Rot = 1, Gruen, Blau = 4, Weiss = 7);   { Gruen = 2 }
```

| Thema | Festlegung |
| --- | --- |
| Werte | `Name = Konstantenausdruck` (Ganzzahl, auch negativ, auch ein früherer Name derselben Aufzählung); ohne Angabe Vorgänger + 1, der erste 0. Doppelte Werte sind erlaubt (wie Delphi). |
| Wertebereich | `Low` = kleinster, `High` = größter Wert; dazwischen sind auch nicht benannte Werte gültig (`TFarbe(3)`). Speichergröße nach dem Bereich wie bei Teilbereichen (1, 2 oder 4 Byte, Etappe 14). |
| Verhalten | Ordinaltyp: `Ord`, `Succ`/`Pred` (über Lücken hinweg auf den nächsten Ordinalwert), `Inc`/`Dec`, `for` (über alle Werte von `Low` bis `High`, auch Lücken), `case`, Array-Index (`Low..High`), Teilbereiche. Mengen nur, wenn der Bereich in 0..255 liegt. |
| Ohne feste Werte | unverändert. |

#### Tests

- `testdata/etappe29/longbool.pas`: Zuweisungen in beide Richtungen,
  `LongBool(2)`, `LongBool(-1)` und ein `FillChar`-Muster als `True`,
  Vergleiche gemischt mit `Boolean`, `not`/`and`/`or`/`xor`, `Ord`,
  `Write`, `SizeOf`, Record mit `LongBool`-Feld, `var`-Parameter, Datei.
- `testdata/etappe29/exitwert.pas`, `assigned.pas`, `inclexcl.pas`,
  `aufzaehlung.pas` (Lücken, doppelte und negative Werte, `Succ`/`Pred`,
  `for`, `case`, Array-Index, Menge, Größe 1/2/4 Byte).
- `testdata/win32/`: `ShowWindow`/`IsWindow` mit `LongBool` in `if`;
  Rückruf `EnumWindows` mit `LongBool`-Ergebnis; `GetMessageW` mit
  `LongInt`. Ein `cdecl`-Rückruf mit `Boolean`-Parameter, der über eine
  Prozedurvariable mit einem Wert wie `$102` aufgerufen wird (Typumwandlung
  auf einen prozeduralen Typ mit `LongInt`-Parameter), sieht `False`; mit
  `$01` bzw. `$FF` `True`. Ein Aufruf einer C-Funktion mit `bool`-Ergebnis (wenn eine
  passende in `msvcrt.dll` fehlt: nur der Codegenerator-Test auf
  `test al, al`).
- Fehlertests: `Exit(1)` in einer Prozedur, `Assigned(5)`, `Include` auf
  eine Konstante, `set of LongBool`, `case` über `LongBool`, Menge über
  eine Aufzählung mit Werten über 255, `LongBool` an `var Boolean`.
- Alle neuen Programme unter `wasip1` und `win32` mit gleicher Ausgabe.

#### Doku

- `PLAN.md`: Tabelle der Erweiterungen (`LongBool`, `Exit(Wert)`,
  `Assigned`, Aufzählungen mit Werten aus Delphi; `Include`/`Exclude` aus
  TP 7), Typabbildung (`LongBool`).
- `docs/units.md`: Grundtypen, Standardroutinen, Unit `Windows` (`BOOL`,
  `GetMessageW`), Faustregel `LongBool`/`Boolean` an DLL-Grenzen.
- `docs/abweichungen.md`: Zeilen für Etappe 29 (Normalisierung beim Lesen,
  `Ord(LongBool)`, Einschränkungen, Ergebnis-Normalisierung von `Boolean`
  über das unterste Byte).
- `README.md`, `CLAUDE.md`, `CHANGELOG.md` (**inkompatibel:** `BOOL` in der
  Unit `Windows`); `vscode/` (Typname `LongBool`, `Assigned`, `Include`,
  `Exclude`).

**Fertig, wenn:** die Demos ohne `<> 0` bei `BOOL` auskommen; `LongBool`
verhält sich wie festgelegt; die vier kleinen Sprachmittel funktionieren;
alle bisherigen Tests sind unter beiden Zielen grün.

- *Erledigt (Dec 3, 2026).* Umsetzung wie geplant, mit diesen
  Entscheidungen:
  - **`LongBool`:** `types.LongBool` (`KLongBool`, Bereich 0..1, Größe 4)
    ist ein Ordinaltyp, `host` macht ihn mit `Boolean` verträglich;
    `types.IsBool` für Bedingungen, `not`, `and`/`or`/`xor`, `Write`. Die
    IR normalisiert jeden nicht konstanten `LongBool`-Wert beim Lesen
    (`fnState.expr` → `x <> 0`); Konstanten (`LongBool(2)`) normalisiert
    schon die Typprüfung. Mengenbasis, Array-Index, `for` und `case` sind
    ausdrücklich ausgeschlossen (Errors 29, 104, 39).
  - **`Boolean` an der Grenze:** nicht über `test al, al` im
    Codegenerator, sondern in der IR für beide Ziele
    (`lowByteBool`: `(x and 255) <> 0`) nach `HostCall` und nach
    `CallIndirect` mit `stdcall`/`cdecl` sowie für `Boolean`-Parameter am
    Anfang eigener Routinen mit Konvention. Der Plan erwartete für `$102`
    als Parameter `False`; nach der Regel „unterstes Byte“ ist es `True`
    (`$02`), `$100` ist `False` – so im Test.
  - **`Exit(Wert)`:** nur in Funktionen (nicht in Konstruktoren); sonst
    meldet die Argumentprüfung Error 89 wie bei zu vielen Argumenten.
    Lowering über `assignTo` an die Ergebnisvariable, dann Sprung zum
    Ausgang.
  - **`Assigned`:** `exprNoCall`, Zeiger und prozedurale Typen; sonst 26.
  - **`Include`/`Exclude`:** Laden–Oder/Und–Speichern des Bytes unter beiden
    Zielen (kein `bts`/`btr`), mit Sprung um den Zugriff, wenn das Element
    außerhalb 0..255 liegt; eine Konstante als Menge ist Error 122.
  - **Aufzählungen mit festen Werten:** `ast.EnumType.Values`,
    `types.Enum.Values`/`Lo`/`Hi`/`Explicit`; `Bounds`, `Size` und
    `FormatOrd` richten sich nach den Werten. Ohne feste Werte bleibt alles
    wie bisher.
  - **Unit `Windows`:** `BOOL = LongBool`, `GetMessageW` liefert
    `LongInt`; dazu `IsWindow`, `IsWindowVisible`, `EnumWindows` mit
    `TEnumWindowsProc`. `demos/notepad.pas` und
    `testdata/win32/fenster_nachrichten` ohne `<> 0` bei `BOOL`.
  - **Tests:** `testdata/etappe29/` (`longbool`, `exitwert`, `assigned`,
    `inclexcl`, `aufzaehlung`, `rueckruf_bool` unter beiden Zielen,
    Fehlertests in `fehler/`), `testdata/win32/longbool_api`
    (`IsWindow`/`IsWindowVisible`, `EnumWindows` mit `LongBool`-Rückruf,
    `Boolean`-Ergebnis von `abs` aus `msvcrt`: nur das unterste Byte). Alle
    unter wasip1 und win32 gleich, die win32-Tests auch mit Wine;
    `TestProgramsWin32` 133 Programme. `vscode/`: Typname `LongBool`
    (die Grammatik kennt keine Standardroutinen, deshalb kein `Assigned`
    usw.).

## Etappe 30: Ressourcen in der `.exe` – `{$R}`, `{$ICON}`, `{$MANIFEST}`, `{$INCLUDE}` ✅

**Ziel:** Programme für `win32` können Ressourcen mitbringen: fertige
`.res`-Dateien (wie in TPW, BP 7 und Delphi), ein Programmsymbol direkt aus
einer `.ico`-Datei und ein Windows-Manifest (z. B. DPI-Bewusstsein,
Common Controls v6, unterstützte Windows-Versionen). Damit werden die Demos
unter Windows 10/11 scharf statt hochskaliert angezeigt, ohne
`SetProcessDPIAware` dynamisch zu laden. Dazu `{$INCLUDE}` als lange Form
von `{$I}`.

**Entscheidungen (nach Rückfrage, Dec 3, 2026):**

- Neue Direktiven `{$R datei}` (auch `{$RESOURCE datei}`), `{$ICON datei}`,
  `{$MANIFEST datei}` und `{$INCLUDE datei}`. `{$ICON}` und `{$MANIFEST}`
  sind eigene Erweiterungen (Delphi nimmt dafür `.res`-Dateien bzw.
  Projektoptionen); `{$R}` und `{$INCLUDE}` wie Delphi.
- Etappe vor den Bibliotheken; diese rücken auf Etappe 31.

#### Direktiven

| Direktive | Festlegung |
| --- | --- |
| `{$INCLUDE datei}` | gleichbedeutend mit `{$I datei}` (Suche, `.pas` ohne Endung, Error 9 bei Zyklus, Grenzen). `{$I+}`/`{$I-}` bleiben der Schalter für die E/A-Prüfung; `{$INCLUDE+}` ist ein Fehler in der Direktive. Unter beiden Zielen. |
| `{$R datei}`, `{$RESOURCE datei}` | bindet eine 32-Bit-`.res`-Datei ein. Ohne Endung wird `.res` angenommen; `{$R *.res}` (bzw. `*`) bedeutet wie in Delphi „Name der aktuellen Quelltextdatei mit `.res`“. `{$R+}`/`{$R-}` bleibt der (wirkungslose, für `{$IFOPT}` mitgeführte) Schalter der Bereichsprüfung: Ein Argument, das nur aus `+` oder `-` besteht, ist der Schalter, alles andere ein Dateiname. Mehrfach erlaubt, auch in Units. |
| `{$ICON datei}` | bindet eine `.ico`-Datei als Programmsymbol ein (Gruppe `MAINICON`, siehe unten). Ohne Endung `.ico`. Höchstens einmal je Programm. |
| `{$MANIFEST datei}` | bindet eine XML-Datei als Anwendungsmanifest ein (`RT_MANIFEST`, ID 1). Ohne Endung `.manifest`. Höchstens einmal je Programm. |
| Dateinamen | wie bei `{$I}`: relativ zur Datei mit der Direktive, über das `fs.FS` der Optionen, `\` gilt als `/`; Namen mit Leerzeichen in Hochkommas (`{$R 'mein programm.res'}`). Fehlt die Datei: Error 15 („File not found“), ungültiger Name: Error 14. |
| Ziel `wasip1` | `{$R}`, `{$ICON}` und `{$MANIFEST}` werden angenommen und ohne Wirkung übergangen (die Dateien werden nicht gelesen), damit derselbe Quelltext für beide Ziele übersetzt. |
| Bibliotheken, Units | In Units erlaubt (Delphi-Units bringen oft `{$R}` mit); gesammelt wird über das ganze Programm in Übersetzungsreihenfolge. `{$ICON}`/`{$MANIFEST}` in mehreren Units: neue Nummer 915 („Duplicate resource“). |

#### Ressourcen

- **`.res`-Format:** das 32-Bit-Format von `rc.exe`, `windres -O res` und
  `brcc32`: Folge von Einträgen aus Kopf (`DataSize`, `HeaderSize`, Typ
  und Name jeweils als `0xFFFF`+Nummer oder UTF-16-Zeichenkette, auf 4 Byte
  ausgerichtet, `DataVersion`, `MemoryFlags`, `LanguageId`, `Version`,
  `Characteristics`) und Daten (auf 4 Byte aufgefüllt); der erste, leere
  Eintrag wird übersprungen. 16-Bit-`.res` (Windows 3.x) und fehlerhafte
  Dateien: neue Nummer 914 („Invalid resource file“, mit Dateiname und
  Grund). Typen und Inhalte werden nicht geprüft, nur übernommen.
- **`{$ICON}`:** Die `.ico`-Datei (Kopf `ICONDIR`, je Bild ein
  `ICONDIRENTRY` mit Größe und Lage) wird zerlegt: jedes Bild als
  `RT_ICON` (3) mit fortlaufenden Nummern ab der kleinsten freien
  (Zusammenstöße mit Symbolen aus `.res`-Dateien vermeiden), dazu eine
  `RT_GROUP_ICON` (14) namens `MAINICON` (wie Delphi) mit `GRPICONDIR` und
  `GRPICONDIRENTRY` (Verweis über die Nummer statt Dateilage). Der Explorer
  zeigt die erste Symbolgruppe als Programmsymbol; benannte Einträge stehen
  vor nummerierten, `MAINICON` liegt damit vorn. PNG-Bilder im `.ico` sind
  erlaubt (ab Vista); für Windows 2000/XP braucht es BMP-Bilder (Doku).
  Ungültige `.ico`: 914.
- **`{$MANIFEST}`:** Inhalt unverändert als `RT_MANIFEST` (24), Nummer 1
  (`CREATEPROCESS_MANIFEST_RESOURCE_ID`), Sprache neutral (0). Der Compiler
  prüft nur, ob die Datei wohlgeformtes XML ist (`encoding/xml`), sonst 914.
- **Zusammenführen:** Alle Ressourcen (aus `.res`, `{$ICON}`,
  `{$MANIFEST}`) bilden eine Menge aus (Typ, Name, Sprache); doppelte
  Einträge sind Error 915 mit Typ, Name und den beiden Quellen. Die
  Reihenfolge der Ausgabe ist sortiert und damit deterministisch.
- **Grenzen:** Ressourcen zählen für eine neue Grenze
  `compiler.Limits.MaxResourceBytes` (Vorgabe 16 MB, `pascal serve`:
  `maxResourceBytes`).

#### PE-Ausgabe

- Neuer Abschnitt `.rsrc` (initialisierte Daten, nur lesbar) als letzter
  Abschnitt, Eintrag `IMAGE_DIRECTORY_ENTRY_RESOURCE` (Index 2) im
  Datenverzeichnis.
- Aufbau wie von Windows verlangt: Verzeichnisbaum mit drei Ebenen (Typ →
  Name → Sprache) aus `IMAGE_RESOURCE_DIRECTORY` und
  `IMAGE_RESOURCE_DIRECTORY_ENTRY`; in jeder Ebene erst die benannten
  Einträge (aufsteigend, Vergleich ohne Rücksicht auf Groß-/Kleinschreibung
  bei ASCII), dann die nummerierten (aufsteigend); Namen als
  `IMAGE_RESOURCE_DIR_STRING_U` (Länge + UTF-16); Blätter
  `IMAGE_RESOURCE_DATA_ENTRY` (RVA, Größe, Codepage 0); Daten auf 8 Byte
  ausgerichtet.
- Neues Paket oder Datei `compiler/internal/pe/rsrc.go` mit eigenen
  Tests (Baum für bekannte Eingaben Byte für Byte; Rundweg: `.res` lesen →
  `.rsrc` schreiben → mit eigenem kleinem Leser wieder auslesen).
- Ohne Ressourcen bleibt die `.exe` wie bisher (kein leerer `.rsrc`).

#### Laufzeit und Unit `Windows`

- **`HInstance`** (Delphi) als Variable der System-Unit unter `win32`
  (Handle des Programms, `GetModuleHandleW(nil)` beim Start), damit
  `LoadIconW(HInstance, 'MAINICON')` ohne eigenen Aufruf geht. Unter
  `wasip1` nicht vorhanden.
- Unit `Windows`: `LoadImageW`, `LR_*`/`IMAGE_ICON`, `LoadStringW`,
  `FindResourceW`/`LoadResource`/`LockResource`/`SizeofResource` und die
  `RT_*`-Nummern, soweit für die Tests und Demos nötig.

#### Demos

- `demos/notepad.pas` und `demos/fenster.pas` bekommen `{$ICON …}` (ein
  kleines, selbst erstelltes Symbol unter `demos/`, mit BMP-Bildern
  16×16 und 32×32, damit es auch unter Windows 2000 erscheint) und
  `{$MANIFEST …}` mit einer Beispieldatei `demos/tpwa.manifest`:
  `dpiAware` `true/pm` und `dpiAwareness` `PerMonitorV2`, Common Controls v6
  (`Microsoft.Windows.Common-Controls` 6.0.0.0), `supportedOS` für
  Vista bis Windows 10/11, `requestedExecutionLevel asInvoker`. Das
  dynamische `SetProcessDPIAware` in `notepad.pas` entfällt; die Umrechnung
  von Schrift und Fenstergröße über `GetDeviceCaps` bleibt.
- Fensterklassen laden das Symbol mit `LoadIconW(HInstance, 'MAINICON')`.

#### Tests

- Lexer: `{$INCLUDE}` wie `{$I}`, `{$R+}`/`{$R-}` als Schalter,
  `{$R datei}`/`{$R *.res}`/`{$R 'mit leer.res'}` als Dateien,
  `{$INCLUDE+}` als Fehler.
- `pe`: Ressourcenbaum (Reihenfolge benannt/nummeriert, Namen, Sprache,
  Ausrichtung), Datenverzeichnis, keine `.rsrc` ohne Ressourcen.
- `testdata/etappe30/`: kleine `.res` (mit `windres`/`rc.exe` einmalig
  erzeugt und eingecheckt, Quelle `.rc` daneben; enthält eine
  Zeichenkettentabelle und eine benutzerdefinierte Ressource), `.ico` mit
  zwei BMP-Bildern und einem PNG-Bild, ein Manifest. Programme unter
  `win32` lesen ihre eigenen Ressourcen (`LoadStringW`,
  `FindResourceW`/`LoadResource`, `LoadIconW(HInstance, 'MAINICON')` ≠ 0)
  und geben das Ergebnis aus; dasselbe Programm unter `wasip1` übersetzt
  ohne Fehler (Direktiven übergangen).
- Fehlertests: fehlende Datei (15), 16-Bit-`.res` und kaputte `.res`
  (914), kaputte `.ico` (914), nicht wohlgeformtes Manifest (914), zwei
  `{$ICON}` (915), `.res` mit `MAINICON` plus `{$ICON}` (915), doppelte
  Ressource aus zwei `.res` (915), `MaxResourceBytes` überschritten.
- `pascal serve`: neues Feld für Binärdateien (z. B. `"binaryFiles":
  {"name": "<base64>"}`), weil `files` nur Text (UTF-8) aufnimmt; Test mit
  `{$ICON}`.
- Die `.exe` aus dem Compiler als WASM-Modul bleibt byte-gleich mit der
  nativen, auch mit Ressourcen.
- Von Hand: Explorer zeigt das Symbol; Notepad und Fenster sind bei 125 %
  scharf; Steuerelemente erscheinen im Stil von Windows 10/11.

#### Doku

- `PLAN.md`: Direktiven-Absatz (`{$INCLUDE}`, `{$R}`, `{$ICON}`,
  `{$MANIFEST}`), Architektur (`.rsrc`), Tabelle der Erweiterungen.
- `docs/units.md`: Abschnitt „Ressourcen“ mit Beispielen (`.rc` → `.res`
  mit `windres`/`rc.exe`, `{$ICON}`, Manifest-Vorlage für DPI und Common
  Controls), `HInstance`.
- `docs/abweichungen.md`: Zeilen für Etappe 30 (`{$ICON}`/`{$MANIFEST}` als
  Erweiterungen, `MAINICON`, keine 16-Bit-`.res`, Direktiven unter
  `wasip1` ohne Wirkung, keine Prüfung der Ressourceninhalte).
- `README.md`, `CLAUDE.md`, `CHANGELOG.md`, `vscode/` (Direktiven im
  Highlighting, falls dort einzeln aufgeführt).

**Fertig, wenn:** eine `.exe` mit `.res`-Ressourcen, Symbol und Manifest
entsteht, die ihre Ressourcen zur Laufzeit findet; die Demos sind mit
Manifest unter Windows 11 bei 125 % scharf; `{$INCLUDE}` funktioniert unter
beiden Zielen; alle bisherigen Tests sind grün.

- *Erledigt (Dec 4, 2026).* Umsetzung wie geplant, mit diesen
  Entscheidungen:
  - **Lexer:** `lexer.Resource` (Art, Name mit Standardendung und
    aufgelöstem `*`, Verzeichnis der Datei, Stelle), abrufbar über
    `Lexer.Resources()`. Der Lexer liest und sucht die Dateien nicht; nur
    ein leerer Name ist dort Error 14. `{$R *}` nimmt den Namen der Datei,
    in der die Direktive steht (auch in einer Include-Datei). Hochkommas
    gelten für alle Dateinamen-Direktiven, auch `{$I 'a b.inc'}`; `''`
    steht für ein Hochkomma. `{$R +}` mit Leerzeichen ist der Schalter;
    `{$INCLUDE+}`, `{$RESOURCE -}`, `{$ICON-}` usw. sind Error 17 („file
    name expected“).
  - **Compiler (`compiler/resources.go`):** Unter `wasip1` werden die
    Direktiven nicht einmal aufgelöst (eine fehlende Datei fällt dort nicht
    auf). Unter `win32` sammelt `compile` die Direktiven aller Units (in
    Ladereihenfolge) und danach des Programms, sucht sie mit
    `source.Loader.Resolve` des Loaders der jeweiligen Datei, prüft die
    Grenze über die Dateigröße vor dem Lesen und zerlegt sie. Auch `Check`
    meldet diese Fehler. Error 915 steht an der späteren Direktive und nennt
    die Herkunft der ersten mit Stelle (`… from b.res, already from a.res at
    p.pas(3,1)`).
  - **Doppelte Ressourcen:** Schlüssel (Typ, Name, Sprache), Namen ohne
    Rücksicht auf Groß-/Kleinschreibung bei ASCII (wie `FindResourceW`).
    Zusätzlich (über den Plan hinaus) stoßen `MAINICON` aus `{$ICON}` und
    das Manifest mit gleichnamigen Ressourcen **jeder** Sprache zusammen,
    sonst würde etwa eine `.res` mit `MAINICON` in Sprache 1033 neben
    `{$ICON}` übersehen.
  - **Grenze:** `Limits.MaxResourceBytes` (16 MB) meldet Error 905
    („more than 16 MB of resources“); der Plan nannte keine Nummer.
  - **`pe`:** `res.go` mit `ParseRes`, `ParseIcon` (Bild ist BMP mit
    `BITMAPINFOHEADER`/V4/V5 oder PNG, sonst 914; fehlen Ebenen und
    Farbtiefe im `ICONDIRENTRY`, kommen sie aus dem Bild), `Icon.Group`,
    `CheckManifest` (genau ein Wurzelelement; die Kodierung wird nicht
    umgewandelt) und `SortResources`; `rsrc.go` legt erst alle
    Verzeichnisse (Ebene für Ebene), dann die Blätter, die Namen und die
    Daten (auf 8 Byte) ab. `.rsrc` ist initialisierte, nur lesbare Daten
    und der letzte Abschnitt; `pe.Options.Resources`.
  - **Nebenbefund behoben:** `source.lookupFold` konnte unter WASI die
    Wurzel (nur vorab geöffnete Verzeichnisse) nicht auflisten; damit fand
    der Compiler als WASM-Modul (`pascal` unter wasmtime/wazero) weder
    `{$I}`-Dateien noch Units neben dem Programm. Jetzt gilt für ein nicht
    lesbares Verzeichnis der exakte Name (`TestResolveUnlistableRoot`).
  - **Laufzeit:** `HInstance: LongWord` im Interface von `rtl/system.pas`
    unter `{$IFDEF WIN32}`, gesetzt beim Start. Unit `Windows`: `HRSRC`,
    `HGLOBAL`, `LoadImageW`, `DestroyIcon`, `LoadStringW`, `FindResourceW`,
    `LoadResource`, `LockResource`, `SizeofResource`, `RT_*`, `IMAGE_*`,
    `LR_*`, `SM_CXICON` usw.
  - **Demos:** `demos/tpwa.ico` (16×16 und 32×32, je 256 Farben und
    32 Bit, alles BMP) erzeugt `go run demos/tpwa_ico.go` (auch
    `testdata/etappe30/test.ico` mit zwei BMP- und einem PNG-Bild);
    `demos/tpwa.manifest` wie geplant. `notepad.pas` ohne
    `MakeDpiAware` und ohne eigene Variable `HInstance`; beide Demos laden
    `MAINICON`. Unter Windows 11 geprüft: Das Manifest wird angenommen,
    `IsProcessDPIAware` liefert `True`.
  - **`pascal serve`:** `binaryFiles` (Name → Base64), Name nicht zugleich
    in `files`; `limits.maxResourceBytes`.
  - **Tests:** Lexer (`TestIncludeLongForm`, `TestResourceDirectives`,
    Fehler), `pe` (Baum Byte für Byte, Rundweg mit `test.res`,
    Datenverzeichnis, keine `.rsrc` ohne Ressourcen, Fehler in `.res`,
    `.ico`, Manifest), `testdata/etappe30/` (`include`, `ohnewirkung` unter
    beiden Zielen), `testdata/win32/ressourcen` (liest Zeichenketten,
    `TEXT`, `RCDATA`, `MAINICON`, Bilder, Manifest, `HInstance`; die `.out`
    stammt aus einem Lauf unter Windows), Fehlertests
    `testdata/win32/*.err` mit neuem `TestErrorsWin32`,
    `TestResourcesWASI`, `TestDemoResources`, `TestResourcesOnlyInRsrc`,
    `MaxResourceBytes` in `TestLimitsConfigurable`, `TestBinaryFiles`
    (`compilereq`); `TestWin32ExeFromWasmCompiler` auch mit
    `win32/ressourcen`. Die `.res`-Dateien entstehen aus den `.rc` daneben
    mit `i686-w64-mingw32-windres --preprocessor=cpp -O res`.
  - **Offen (von Hand):** Explorer-Symbol und Schärfe der Demos bei 125 %
    unter Windows 10/11 ansehen.

### Etappe 31: Bibliotheken mit `library` und `exports` ✅

> **In Etappe 46 wieder entfernt:** `library`, `exports` und die Go-API dafür
> (`runner.Load` usw.) gibt es nicht mehr; TPWA übersetzt nur Programme.

**Ziel:** Aus Pascal-Quelltext entsteht ein WASM-Modul als WASI-Reactor (nur
Ziel `wasip1`), dessen Routinen ein Host (Go über `runner.Load`, `node:wasi`,
wasmtime …) aufrufen kann. Unter `win32` gibt es keine `.dll` mit Exporten
(`library` mit `-target win32` ist Error 902 in `Compile` und `Check`).

**Entscheidungen (nach Rückfrage, Nov 29/30 & Dec 6, 2026):**

- Exporte gibt es nur in Bibliotheken (`library`), nicht in Programmen oder
  Units (`exports` dort und in lokalen Prozeduren ist Error 5); `index` und
  `resident` aus BP 7 melden Error 902.
- Qualifizierte Namen (`[UnitName.]Routine`) in `exports` wie in TP/BP 7;
  ohne `name` gilt der unqualifizierte Routinenname in deklarierter
  Schreibweise.
- `begin … end.` in einer `library` ist Pflicht wie in Delphi (`begin` darf
  nicht weggelassen werden).
- Exportnamen sind case-sensitive eindeutig, dürfen nicht leer sein
  (`name ''`) und nicht mit internen Exporten kollidieren (`memory`, `_*`),
  sonst Error 916 (`ErrInvalidExportName`).
- An der Export-Grenze nur einfache Typen (Error 909); keine strukturierten
  Wertparameter/Ergebnisse, keine prozeduralen Typen (Funktionstabelle ist
  privat) und keine Dateien/Objekte (auch nicht als `var`).

- *Erledigt (Dec 6, 2026).* Umsetzung wie geplant:
  - **AST & Parser:** `ast.Program.Library`, `ast.ExportDecl`; `library` am
    Dateianfang und `exports` im Deklarationsteil auf oberster Ebene als
    Direktiven (`library` und `exports` bleiben normale Bezeichner;
    `const`/`type`/`var`-Abschnitte brechen bei `exports <Ident>` ab).
  - **Typprüfung (`check`):** `Info.Exports`, Prüfung auf Top-Level-Routine
    (Builtins, Methoden, Variablen → Error 143), `exportBoundaryKind` (909),
    Exportnamen-Prüfung (916). Nebenbei behoben: `namedType` löst bei
    `System.Typ` nun ebenfalls `SystemIntf` auf (`System.PChar`,
    `System.PWideChar`).
  - **IR, Erreichbarkeit & WASM-Codegen:** `ir.Module.Library`,
    `ir.Module.Exports`, `ir.Module.Done` (`_Done`); Exporte als Wurzeln in
    `ir.Lower` (`enqueue`) und `analysis.Reachable`. `_initialize` statt
    `_start`, endet mit `_Done` ohne `_Halt(0)`. Jede exportierte
    Pascal-Routine bekommt eine dünne Export-Hülle (`codegen.exportFunc`,
    geteilt bei Mehrfachexport): wandelt `Single` (`f32` ↔ `f64`) und `Comp`
    (`i64` ↔ `f64`), normalisiert eingehende `Boolean`-Parameter
    (`lowByteBool`) und leert `Output` (`_Done`) vor der Rückkehr.
    Re-exportierte `external`-Routinen werden direkt als Import exportiert
    (auch ohne Aufruf in Pascal).
  - **Compiler, Runner & CLI:** `compiler.Result.Library`, Error 902 für
    `library` unter `TargetWin32` in `Compile` und `Check`. In `runner`:
    `Load`, `Library` (`Call`, `Memory`, `Exports`, `Close`), `ExitError`,
    Wert-Helfer `EncodeI32`/`DecodeI32` … `EncodeF64`/`DecodeF64` (ohne
    `wazero/api` in der öffentlichen API); `Run` weist Bibliotheken ab,
    `Load` weist Programme ab. `pascal run` meldet bei Bibliotheken einen
    Fehler mit Hinweis auf `pascal build`.
  - **Tests:** Harness-Zweig für `*.calls` in `harness_test.go` (`win32_test.go`
    überspringt `*.calls`), `testdata/etappe31/` (`mathe` mit `HilfsUnit` und
    allen erlaubten Typen inkl. Re-Export, `ausgabe` mit Host-Reihenfolge,
    `ReadLn` und `Delay`, `fehler`, `halt`, `initfehler`, `systemtyp` unter
    beiden Zielen, 17 Fehlertests unter `fehler/`),
    `testdata/win32/fehler_library`, Parser-Golden `43_library`,
    `compiler/etappe31_test.go` (Erreichbarkeit, `TargetWin32`, `ForceFrame`),
    `runner/library_test.go`, `runner/example_test.go` (`ExampleLoad`,
    `ExampleExitError`, `ExampleEncodeF64`), `TestCLILibrary` in `cmd/pascal`.
  - **Doku:** neues docs/bibliotheken.md, `PLAN.md`,
    `README.md`, `docs/abweichungen.md`, `testdata/README.md`, `CLAUDE.md`,
    `CHANGELOG.md`.

## Etappe 32: `{$M}` mit einer bis drei Zahlen, `heapmax` ohne feste Grenze ✅

**Ziel:** Seit Etappe 31 (`USize`, vorzeichenlose Adressen) reicht der Heap
unter `wasip1` bis knapp 4 GB, `heapmax` aus `{$M}` ist aber noch auf 1,5 GB
begrenzt (`lexer.MaxHeapSize`, aus der Zeit, als Adressen als `LongInt`
positiv bleiben mussten). Diese feste Grenze entfällt: Der Compiler prüft
nur noch, ob der Wert in den Adressraum des Ziels passt; wie viel Heap es
wirklich gibt, entscheidet die Laufzeit. Dazu bekommt `heapmin` wieder eine
Bedeutung wie in TP, und `{$M}` nimmt auch eine oder zwei Zahlen an.

**Entscheidungen (nach Rückfrage, Dec 6, 2026):**

- `{$M stack}`, `{$M stack,heapmax}` und `{$M stack,heapmin,heapmax}`. Die
  Form mit zwei Zahlen folgt Free Pascal (`{$M StackSize,HeapSize}`); in
  Delphi bedeuten zwei Zahlen dagegen kleinste und größte Stackgröße.
  **Inkompatibel** zu 0.10.0, wo die zweite Zahl `heapmin` war.
- Keine feste Obergrenze für `heapmax` im Compiler, nur die Breite der
  Adressen (`USize`). `heapmax` ist eine Obergrenze, keine Zusage: Gibt es
  weniger Speicher, endet der Heap eben früher (Runtime error 203 bei der
  Anforderung, die nicht mehr passt, wie bisher).
- `heapmin` ist wie in TP der Heap, den das Programm beim Start mindestens
  braucht. Ist er nicht zu bekommen, bricht das Programm vor der ersten
  Anweisung mit Runtime error 203 ab (TP/DOS: „Program too big to fit in
  memory“).

### Direktive

| Form | Bedeutung |
| --- | --- |
| `{$M stack}` | nur die Stackgröße; Heap wie ohne `{$M}` |
| `{$M stack,heapmax}` | Stackgröße und Obergrenze des Heaps (wie Free Pascal); `heapmin` = 0 |
| `{$M stack,heapmin,heapmax}` | wie TP |

- Zahlen dezimal oder hexadezimal (`$`), wie bisher. Mehr als drei Zahlen,
  leere Teile (`{$M 16384,,655360}`), negative Werte oder `heapmin` über
  `heapmax`: Error 17 wie bisher.
- Stackgröße: unverändert (größer 0, höchstens `Limits.MaxStackSize`).
- `heapmax` und `heapmin` dürfen bis `High(USize)` des Ziels gehen (auf
  beiden 32-Bit-Zielen 4294967295), größer: Error 17 („heap size above
  4294967295“). Weil der Lexer das Ziel nicht kennt, liefert er die Werte
  als `uint64` samt Stelle (`HeapMin`, `HeapMax`, `HeapPos`), und
  `compiler.go` prüft sie gegen `types.Layout` (mit `Layout64` später ohne
  Änderung größer). `lexer.MaxHeapSize` entfällt.
- `heapmax` 0 bleibt „kein Heap“; `{$M 16384,0,655360}` ergibt weiter
  640 KB wie unter DOS.
- Gilt weiter nur im Hauptprogramm; in Units und Bibliotheken ohne Wirkung
  (wie bisher).

### Laufzeit

Der Compiler trägt neben `_HeapMax`/`_HasHeapMax` auch `_HeapMin`
(`USize`, Vorgabe 0) in die Laufzeit ein. Die Obergrenze `HeapLimit` ist
wie bisher `HeapPtr + heapmax`, höchstens das Ende des verfügbaren
Bereichs.

| Ziel | Verhalten |
| --- | --- |
| `wasip1` | Verfügbar ist `HeapTop - _HeapBase` (`HeapTop = $FFFF0000`). Ein größeres `heapmax` wird stillschweigend auf diesen Bereich gekürzt (`MemAvail`/`MaxAvail` zählen nie über ihn hinaus). Der Heap wächst wie bisher bei Bedarf mit `memory.grow`; scheitert es (Laufzeitumgebung mit kleinerer Speichergrenze), Runtime error 203 bei dieser Anforderung. Ist `heapmin` > 0, wächst der Speicher beim Start in der Initialisierung der System-Unit gleich um so viele Seiten, dass `heapmin` Byte bereitstehen; liegt `heapmin` über dem verfügbaren Bereich oder scheitert `memory.grow`: Runtime error 203. |
| `win32` | Die Reserve (`VirtualAlloc` mit `MEM_RESERVE`) wird **beim Start** angelegt, nicht erst beim ersten Zugriff. Versucht wird `heapmax` auf 64 KB aufgerundet (ohne `heapmax` wie bisher 256 MB); scheitert es, wird die Größe halbiert (auf 64 KB abgerundet), bis die Reserve gelingt, aber nicht unter `heapmin` (auf 64 KB aufgerundet, mindestens 64 KB). Gelingt nicht einmal das: Runtime error 203. Die tatsächliche Größe begrenzt `HeapLimit`, `MemAvail` und `MaxAvail`. Behebt nebenbei, dass eine gescheiterte Reserve heute `HeapRes = 0` hinterlässt und `_HeapBase` 0 liefert. `heapmin` wird zusätzlich gleich bereitgestellt (`MEM_COMMIT`), damit er wirklich zugesagt ist; scheitert das: 203. |

- Der Fehler beim Start erscheint ohne Stelle (`Runtime error 203`, wie
  ein Fehler vor der ersten Anweisung, `ErrLine` = 0), Exit-Code 203. Es
  laufen noch keine Exit-Prozeduren; unter `{$APPTYPE GUI}` wie üblich eine
  `MessageBoxW`.
- Doku-Hinweis für `win32`: Die Reserve kostet keinen Speicher, aber
  Adressraum. Ein `heapmax` nahe am ganzen Adressraum (mit
  `LARGE_ADDRESS_AWARE` unter 64-Bit-Windows bis 4 GB, unter 32-Bit-Windows
  2 GB) lässt für DLLs, Thread-Stacks und Windows selbst (z. B. `user32.dll`
  für die Fehlermeldung, GDI) wenig übrig; sinnvoll sind Werte bis etwa
  1 GB. Der Compiler verbietet nichts.

### Umsetzung

- `compiler/internal/lexer/lexer.go`: `{$M}` mit 1–3 Zahlen, Werte als
  `uint64` mit Stelle; `HeapMin()`, `HeapMax()` (−1/ok-Flag ohne Angabe),
  `HeapPos()`; `MaxHeapSize` entfällt.
- `compiler/compiler.go`: Prüfung gegen `layout` (Error 17 an der Stelle
  der Direktive), `ir.Options.HeapMin` neben `HeapMax`.
- `compiler/internal/ir/lower.go`: `_HeapMin` wie `_HeapMax` ins
  Datensegment schreiben (32/64 Bit nach `layout`).
- `rtl/system.pas`: `_HeapMin: USize = 0`; `wasip1`: Kürzen von
  `HeapLimit` auf `HeapTop`, Vorab-Wachstum für `heapmin`; `win32`: Reserve
  beim Start mit Halbieren, Commit von `heapmin`, Fehler 203 ohne Stelle.
  Reihenfolge in der Initialisierung: Heap vor allem anderen, das Speicher
  braucht.

### Tests

- Lexer: `{$M 65536}`, `{$M 65536,655360}` (heapmax), `{$M 65536,0,655360}`,
  `{$M $10000,$FFFFFFFF}`; Fehler 17 bei vier Zahlen, leerem Teil,
  `heapmin > heapmax`, negativen Werten. Compiler: `4294967296` als
  `heapmax` bzw. `heapmin` ergibt Error 17 an der Direktive.
- `testdata/etappe32` (beide Ziele):
  - `zwei.pas`: `{$M 1048576,655360}`, `MemAvail` = 655360, `GetMem`
    darüber hinaus ergibt 203.
  - `gross.pas`: `{$M 1048576,0,4000000000}` übersetzt und läuft;
    `MemAvail` > 0 und ≤ 4000000000 (unter `wasip1` gleich
    `HeapTop - HeapBase`, unter `win32` die gelungene Reserve).
  - `heapmin.pas`: `{$M 1048576,1048576,2097152}`, `MemAvail` = 2097152.
  - `zuviel.pas`: `{$M 1048576,4000000000,4000000000}` bricht unter beiden
    Zielen vor der ersten Ausgabe mit `Runtime error 203` und Exit-Code 203
    ab.
  - `nurstack.pas`: `{$M 65536}`, Heap wie ohne `{$M}`.
- Bestehende Tests (`testdata/etappe5/heapmax`, `heapnull`) unverändert
  grün; Lexer-Test für 1,5 GB anpassen.
- `testdata/win32`: `gross.pas` und `zuviel.pas` auch unter Windows
  (Halbieren wirklich ausgelöst: 4 GB passen nie). Hinweis in
  `testdata/README.md`: Mit dem Registry-Wert `AllocationPreference` =
  `0x100000` (Speicher von oben) lassen sich Adressen über 2 GB erzwingen.

### Doku

- `PLAN.md`: Direktiven-Absatz (oben), Größengrenzen (`{$M}` mit einer bis
  drei Zahlen, keine 1,5-GB-Grenze, `heapmin`), Speichermodell `win32`
  (Reserve beim Start, Halbieren).
- `docs/abweichungen.md`: Zeilen „Heap“ und „Ziel `win32`“; neue Zeile
  `{$M}` (Formen, Free Pascal statt Delphi bei zwei Zahlen, `heapmin` als
  Startbedingung, `// TP-ANNAHME` für den Fehler ohne Stelle).
- `docs/units.md`: `MemAvail`/`MaxAvail`, Hinweis zum Adressraum unter
  `win32`.
- `CLAUDE.md`, `CHANGELOG.md` (**Inkompatibel:** zweite Zahl ist jetzt
  `heapmax`), `docs/etappen.md` nach Abschluss.

**Fertig, wenn:** `{$M}` mit einer, zwei und drei Zahlen wie beschrieben
wirkt, `heapmax` bis 4294967295 übersetzt, ein unerreichbarer `heapmin`
unter beiden Zielen Runtime error 203 beim Start ergibt, die Reserve unter
`win32` bei zu großem `heapmax` kleiner ausfällt statt zu scheitern, und
alle Tests (auch unter Windows) grün sind.

### Umgesetzt (Stand Dec 7, 2026)

- **Lexer:** `{$M}` mit 1–3 Zahlen; `HeapMin() uint64`,
  `HeapMax() (uint64, bool)`, `HeapPos()`; Heapwerte über `parseUint`
  (dezimal oder `$`, bis 64 Bit, darüber „heap size above
  18446744073709551615“). `MaxHeapSize` entfällt. Eine spätere `{$M}`
  ersetzt alle drei Werte (auch `heapmin` auf 0).
- **Compiler:** `checkHeapSize` prüft gleich nach dem Parsen gegen
  `High(USize)` des Ziel-Layouts (`targetLayout`, beide Ziele
  `Layout32`); Error 17 an der Direktive. `ir.Options.HeapMin`/`HeapMax`
  sind `uint64`; `ir.Lower` schreibt `_HeapMin` (nur wenn > 0) und
  `_HeapMax` über `putUSize`.
- **Laufzeit:** `HeapInit` in der Initialisierung der System-Unit vor allem
  anderen: unter `win32` zuerst `HeapReserveInit` (Reserve beim Start,
  Halbieren auf 64 KB abgerundet bis `heapmin`, mindestens 64 KB;
  `RoundPages` kappt bei `$FFFF0000`, damit das Aufrunden nicht
  überläuft); dann `HeapLimit` wie bisher, Vorab-Wachstum um `heapmin` über
  `_MemGrow` (unter `win32` der Commit). Scheitert etwas: `_RunError(203)`.
  Weil Laufzeitroutinen die Fehlerstelle nicht pflegen, ist sie noch 0: die
  Meldung kommt ohne Stelle, `ErrorAddr` = `Ptr(0, 1)`, Exit-Code 203; die
  Kette der Exit-Prozeduren ist noch leer. Unter `win32` steht `LastOut`
  jetzt schon vor `HeapInit` auf `#10` (sonst eine Leerzeile vor der
  Meldung). `_HeapBase` reserviert nicht mehr träge, sondern liefert nur
  `HeapRes`.
- **Tests:** Lexer (`TestHeapMax` mit `HeapMin`/`HeapPos`, Fehler bei vier
  Zahlen, leeren Teilen, negativen Werten, `heapmin > heapmax`, über
  64 Bit), `compiler/etappe32_test.go` (`TestHeapSizeLimit`: 4294967295
  geht, 4294967296 als `heapmax`/`heapmin` Error 17 an der Direktive, beide
  Ziele; `TestHeapMinStartupError`: Exit-Code 203, keine Stelle, keine
  Ausgabe), `testdata/etappe32/` unter beiden Zielen (`zwei`, `gross`,
  `heapmin`, `zuviel`, `nurstack`, dazu `zwei_null` für die inkompatible
  Bedeutung von `{$M stack,0}`), `testdata/win32/heapreserve` (Halbieren
  wirklich ausgelöst, `MemAvail` < 4000000000 und Vielfaches von 64 KB;
  unter WSL geprüft). Exit-Code 203 von `zuviel.exe` unter Windows (WSL)
  von Hand geprüft.
- **Abweichungen vom Plan:** `zuviel.pas` nimmt `$FFFFFFFF` statt
  4000000000 für `heapmin`: 4000000000 liegt unter `wasip1` unter
  `HeapTop - HeapBase`, wazero ließe den Speicher (Grenze 65536 Seiten)
  wirklich auf fast 4 GB wachsen. Ebenso ist `MemAvail` in `gross.pas`
  unter `wasip1` gleich `heapmax` (4000000000), nicht
  `HeapTop - HeapBase`, weil `heapmax` kleiner ist; die Ausgabe prüft daher
  nur Grenzen, das Halbieren unter `win32` prüft
  `testdata/win32/heapreserve`.

## Etappe 33: Erste Optimierungen – Fehlerstellen, Sprünge, Befehlsauswahl `win32` ✅

**Ziel:** Kleinerer und schnellerer Code, vor allem unter `win32`, ohne
Registerzuteilung über Anweisungen hinweg und ohne Änderung des Verhaltens.
Laufzeitfehler melden weiter dieselbe Stelle; einzige gewollte Änderung:
Fehler in einer Schleifenbedingung melden die Zeile der Bedingung (bisher
die zuletzt ausgeführte Anweisung des Rumpfs, siehe Teil 1). Es geht um
die einfachen, sicheren Gewinne; größere Umbauten (Registervariablen,
Zeilentabelle über Code-Adressen) kommen später.

**Ausgangslage** (gemessen an `eef6824`, `demos/notepad.pas` für `win32`,
gezählt mit `objdump`; Werte an `e0bdd86` in Klammern):

| Messung | Wert |
| --- | --- |
| `.text` mit Fehlerstellen / mit `-nolines` | 37 731 / 27 471 Byte (37 169 / 26 909): Das Vormerken der Stellen macht 27 % des Codes aus |
| Speicherbefehle für Stellen | 1 026 zu je 10 Byte = genau die 10 260 Byte Unterschied: 432 Datei, 432 Zeile, 162 Routine. Je Anweisung 2 (Datei, Zeile); nach jedem `Call`/`CallIndirect` 3 (Datei, Zeile, Routine), auch nach Aufrufen der Laufzeit, die die Stelle nie ändert; im Prolog 1 (Routine) |
| Nach `HostCall` (`external`) | keine Wiederherstellung, auf beiden Zielen (`x86/instr.go`, `codegen.go`): Nach `DispatchMessageW` gilt noch die Stelle der Fensterprozedur |
| Sprünge mit 32-Bit-Abstand, die in 8 Bit passen | 732, etwa 2 570 Byte (783, 2 729 Byte) |
| `jcc` gefolgt von `jmp` / Sprung auf ein `jmp` / `jmp` direkt nach `jmp` | 271 / 214 / 93 (273 / 219 / 97) |
| `nop`-Füllung im Prolog (Platz für Stackprüfung und gesicherte Register) | 275 Befehle, 567 Byte (263 Befehle) |
| `sub esp,imm32` / `lea eax,[esp-imm32]` (Stackprüfung), deren Wert in 8 Bit passt | 60 von 75 / 50 von 64, je 3 Byte zu viel |
| Aufrufergebnis in Hilfsvariable speichern und gleich wieder laden | etwa 170 (an `e0bdd86`) |
| `imul` mit Zweierpotenz / `cmp reg,0` | 28 / 99 (23 / 99) |

Beispiel aus einer Summenschleife (`T := T + X[I] * 2`):
`mov eax,[ebp-8]` / `sub eax,1` / `imul eax,eax,4` / `mov ecx,[ebp+8]` /
`add ecx,eax` / `mov ecx,[ecx]` / `imul ecx,ecx,2` / `mov eax,[ebp-0xc]` /
`add eax,ecx` / `mov [ebp-0xc],eax`, davor zwei Stellen-Speicherbefehle.
Ziel: `mov eax,[ebp-8]` / `mov ecx,[ebp+8]` / `mov ecx,[ecx+eax*4-4]` /
`add ecx,ecx` / `add [ebp-0xc],ecx` und ein Stellen-Speicherbefehl.

Bestehendes Verhalten, das Teil 1 berücksichtigen muss (geprüft an
`eef6824`):

- Geprüfte Fehler (`ir.Trap` ohne `KeepPos`: Division durch 0, `nil`,
  E/A-Prüfung nach Aufrufen) setzen ihre Stelle selbst. Die vorgemerkte
  Stelle zählt nur für Fehler **in** Laufzeitroutinen (`_RunError`,
  `KeepPos`) und für Abbrüche der Hardware (WASM: Speicherzugriff außerhalb,
  Überlauf bei `div`, Gleitkomma → Ganzzahl; `win32`: Zugriffsverletzung,
  `idiv`-Überlauf, Stapelüberlauf über die Guard-Page).
- `ir.Line` steht nur am Anfang einer Anweisung. Schleifenköpfe (`while`,
  `until`) haben keins: `while Ln(R) > -100 do begin R := R - 1; Foo end`
  meldet heute `Runtime error 207 at …(Zeile von Foo)` statt der Zeile des
  `while`.
- Nur die System-Unit ist Laufzeit (`Func.RTL`); `Crt`, `Dos`, `Strings`,
  `Windows` pflegen ihre Stellen wie Programme. Die Stubs der
  Funktionstabelle für `external` (`lowerer.tableFunc`) tragen ebenfalls
  `RTL: true`.
- Ihre `external`-Routinen (WASI, 43 aus `kernel32.dll`) rufen nie zurück.

**Entscheidungen (nach Rückfrage, Dec 6, 2026; ergänzt Dec 8, 2026):**

- Optimierungen sind immer an. Neue Option `compiler.Options.NoOptimize`
  und `pascal build -noopt` schalten sie zur Fehlersuche ab (wie `-nolines`
  bisher). Ergebnis bleibt deterministisch; der als WASM übersetzte
  Compiler erzeugt weiter byteweise dieselben Dateien.
- Über eine Anweisung hinweg bleibt weiter nichts in Registern (bis auf das
  Weiterreichen von Aufrufergebnissen, siehe unten).
- Stellen werden nicht mehr an jeder Anweisung gesetzt, sondern erst vor
  dem ersten Befehl, der eine braucht (Teil 1). Das ersetzt die bisher
  geplanten Einzelregeln (Wiederherstellung nur nach bestimmten Aufrufen,
  entfällt vor `Line` oder `Jump`), die bei Schleifenköpfen falsche
  Routinen gemeldet hätten.
- Fehler in Schleifenbedingungen melden künftig die Zeile der Bedingung
  (wie TP, das die Code-Adresse der Bedingung meldet). Betroffene
  erwartete Ausgaben werden angepasst und im Bericht genannt.
- `external`-Routinen der System-Unit gelten als „ruhig“ (kein Rückruf);
  alle anderen nicht.
- WASM: Die Stellentabelle kommt als Version 2 in den bestehenden Abschnitt
  `tpwa.lines`, kein neuer Abschnitt; `runner` versteht Version 1 (alte
  Globale) und 2.
- Der WASM-Encoder bleibt, wie er ist (siehe „Nicht in dieser Etappe“).

### 1. Fehlerstellen als eine Nummer, nur wo nötig (beide Ziele)

**Stellennummer:**

- Statt Datei, Zeile und Routine in drei Variablen merkt der Code eine
  **Stellennummer** vor: ein Speicherbefehl (`win32`) bzw. ein `global.set`
  (`wasip1`) statt zwei oder drei. Die Nummer zeigt in eine Tabelle aus
  (Datei, Zeile, Routine); 0 = keine Stelle. Vergeben werden die Nummern
  in `ir` (siehe `ir.PlacePos`) in der Reihenfolge des ersten Auftretens
  (`Module.Funcs`, dann Blöcke und Befehle; deterministisch); die Tabelle
  steht in `Module.Positions`.
- `win32`: `_RtPos` ersetzt `_RtFile`/`_RtLine`/`_RtFunc`; die Tabelle
  liegt in `.rdata` (je Eintrag Datei-, Routinen-Index und Zeile, je 4
  Byte), ihre Adresse kommt wie die Namentabelle in `_RtNames`
  (Kopf um Anzahl und Lage der Stellen erweitert). `CatchPos` liest die
  Stelle über die Tabelle; `_ErrorTrap` übergibt `ErrLine` statt
  `_RtLine` an `_ErrorExit`.
- `wasip1`: Global `__rt_pos` statt `__rt_file`/`__rt_line`/`__rt_func`.
  `tpwa.lines` bekommt Version 2: wie bisher Dateien und Routinen, danach
  die Stellen (Anzahl, je Eintrag Datei, Zeile, Routinen-Index als
  ULEB128); nicht im Speicher. `runner` liest sie wie bisher aus den
  Bytes des Moduls (`customSection`, nicht über wazero). Anzupassen sind
  `runtimeError` (`rterror.go`), `errorExit` (`runner.go`, liest heute
  `__rt_line` für das Argument `line` von `_exit`) und `library.go`. Module
  mit Version 1 und den drei alten Globalen meldet `runner` weiter richtig.
- Der Eintrag der Routine im Prolog entfällt (jede Stelle enthält sie);
  der Überlauf-Pfad im Prolog (Fehler 202 an der Deklaration) setzt seine
  Stelle wie bisher selbst.

**Stellen nur, wo sie gebraucht werden (`ir.PlacePos`):**

Neuer Durchgang `ir.PlacePos(m)` nach `ir.Simplify` und
`analysis.KeepsPos`. `ir.Line` wird zur reinen Markierung „ab hier gilt
diese Anweisung“ und erzeugt selbst keinen Code; `PlacePos` setzt
`SetPos{ID}` genau dort, wo eine Stelle gebraucht wird und die bekannte
nicht passt. Die Codegeneratoren übersetzen nur noch `SetPos` (keine
eigene Logik nach Aufrufen mehr, `afterCall` entfällt).

- **Eine Stelle braucht** (vor dem Befehl muss die eigene gelten):
  - ein `Call` einer Laufzeitroutine, jeder `CallIndirect` und jeder
    `HostCall` (der Aufgerufene setzt keine eigene Stelle);
  - ein Befehl, den die Hardware abbrechen kann: `Load`/`Store`/`Copy`/
    `Fill` über eine berechnete Adresse (Zeiger, `var`-Parameter, Element
    mit variablem Index; nicht eine Variable in Frame oder Datensegment),
    ganzzahliges `div`/`mod`, Gleitkomma → Ganzzahl;
  - ein `ir.Trap` ohne `KeepPos` (wie bisher mit eigener Stelle).
  - Ein `Call` einer eigenen Routine braucht keine: Sie setzt vor ihrem
    ersten Bedarf ihre eigene Stelle. (`TP-ANNAHME`: Ein Stapelüberlauf
    über die Guard-Page beim Übergeben der Argumente meldet dann die
    zuletzt gesetzte Stelle.)
- **Bekannte Stelle** als Vorwärts-Datenfluss je Routine: am Eintritt
  unbekannt; `SetPos` macht sie bekannt; nach einem Aufruf, der die Stelle
  ändern kann, wieder unbekannt; am Blockanfang bekannt, wenn alle
  Vorgänger dieselbe liefern. Gebraucht wird jeweils die Stelle der
  zuletzt markierten Anweisung (`Line`) auf dem Weg dorthin; ist sie
  bekannt, entfällt `SetPos`. So fallen weg: Stellen für Anweisungen ohne
  Bedarf (`I := I + 1`), mehrfaches Setzen in einer Zeile, die
  Wiederherstellung nach Aufrufen ohne folgenden Bedarf.
- **Schleifenköpfe:** Das Lowering markiert den Block der Bedingung von
  `while` und `until` mit `Line` an der Stelle der Bedingung. Weil `Line`
  keinen Code mehr erzeugt, kostet das nur dort etwas, wo die Bedingung
  eine Stelle braucht.
- **Aufrufe, die die Stelle nicht ändern:** Neue Analyse
  `analysis.KeepsPos(m)`. Eine Laufzeitroutine (`fn.RTL`, ohne `Host`,
  kein Stub `$wrap`) lässt die Stelle unverändert, wenn alles, was sie
  (transitiv) aufruft, Laufzeitroutinen oder `external`-Routinen der
  System-Unit sind und sie keine indirekten Aufrufe enthält
  (`CallIndirect`, prozedurale Werte, virtuelle Methoden). Damit ändern
  `WriteLn`, Zeichenketten, Mengen, Heap usw. die Stelle nicht; `_Halt`
  (Exit-Prozeduren über prozedurale Werte) dagegen schon. `external`-
  Routinen außerhalb der System-Unit (Unit `Windows`, Programme) gelten
  als ändernd (Rückrufe wie `DispatchMessageW` → Fensterprozedur); das
  behebt nebenbei die fehlende Wiederherstellung nach `HostCall`.
- `-noopt`: `SetPos` an jeder `Line` und nach jedem Aufruf, auch nach
  `HostCall` (das bisherige Verhalten plus diese Korrektur). `-nolines`
  wie bisher: keine Stellen, keine Tabelle.
- Wenn ein Laufzeitfehler in einer Laufzeitroutine auftritt, wird wie
  bisher die Stelle des Aufrufs im Programm gemeldet.

### 2. Kontrollfluss aufräumen (IR, beide Ziele)

Neuer Durchgang `ir.Simplify(fn)` nach dem Lowering (nicht bei
`NoOptimize`):

- `Branch` mit gleichem Ziel in beiden Zweigen oder mit konstanter
  Bedingung wird `Jump` (z. B. der erste Vergleich bei
  `for I := 1 to 10`, `while True do`).
- Sprünge auf leere Blöcke (keine Befehle außer `Line`, nur `Jump`) gehen
  direkt ans Ziel (Ketten auflösen, Zyklen aus leeren Blöcken stehen
  lassen). Eine `Line` darin wandert nicht mit; sie erzeugt ohnehin keinen
  Code.
- Ein Block mit genau einem Vorgänger, der unbedingt zu ihm springt, wird
  an diesen angehängt.
- Unerreichbare Blöcke fallen weg.

Im Lowering (`forStmt`, nicht bei `NoOptimize`): Ein konstanter
Anfangswert wird direkt der Laufvariable zugewiesen statt über eine
Hilfsvariable; eine konstante Grenze wird direkt verglichen (keine
Hilfsvariable). Die Auswertungsreihenfolge von TP bleibt erhalten: erst
Anfangswert und Grenze auswerten, dann zuweisen (wichtig bei
`for I := 1 to I + 5`).

Die Struktur für WASM (`codegen/structure.go`) und die Dispatch-Schleife
für `goto` arbeiten auf dem vereinfachten Graphen; die Reduzierbarkeit
bleibt erhalten.

### 3. Sprünge und Prolog (`win32`, Assembler)

- **Kurze Sprünge:** `Jmp`/`Jcc` merken sich ihr Ziel; `Asm.Finish` wählt
  in einer Relaxation (Start: alles kurz, lange Sprünge so lange
  verlängern, bis alles passt) `EB`/`7x` mit 8-Bit-Abstand, wo es reicht.
  Marken, Fixups, absolute Marken-Adressen (prozedurale Werte, Rückrufe)
  und Relocations werden verschoben. Alles, was auf eine Code-Stelle
  zeigt, muss über Marke, Fixup oder Relocation laufen, nicht über eine
  gespeicherte Byte-Position (prüfen: `PatchJmp`, `subAt`, `checkAt`,
  `probeAt`, `saveAt`, `traps`; `Asm.Offset` erst nach `Finish` benutzen:
  `CodeRefs` in `.data` und `f.Entry` in `gen.go`).
- **Prolog ohne Füllung:** Der Platz für Stackseiten-Prüfung und
  gesicherte Register wird als „löschbar“ markiert (`Asm.Reserve(n)`);
  was am Ende der Routine nicht gebraucht wird, entfernt `Finish` beim
  Verschieben mit. Statt `nop` keine Bytes.
- **Kurze Konstanten im Prolog:** `sub esp,imm8` (`83 EC`) und die
  Stackprüfung `lea eax,[esp-disp8]`, wenn der Wert in 8 Bit passt; bei
  Frame-Größe 0 kein `sub`. Beides steht erst am Ende der Routine fest und
  läuft daher ebenfalls über `Asm.Reserve` (lange Form reservieren,
  Überschuss entfernen).
- **Blockreihenfolge:** Nach einem `Branch` folgt, wenn möglich, ein noch
  nicht platzierter Nachfolger, der nur diesen Vorgänger hat (`Then` vor
  `Else`), damit der Sprung durchfällt statt `jcc` + `jmp`; sonst
  Reihenfolge der IR. Schleifenköpfe: Rumpf direkt nach dem Kopf.

### 4. Befehlsauswahl (`win32`)

| Muster | Bisher | Neu |
| --- | --- | --- |
| `x * 2^k` (auch negative Zweierpotenz, 0, 1) | `imul` | `shl` / `add r,r` / `neg`; `* 3, 5, 9` als `lea r,[r+r*2]` usw. `x` wird auch bei `* 0` ausgewertet. Nur Multiplikation; Division nicht (Rundung bei negativen Werten). |
| Array-Element `base + (i - lo) * s`, `s` ∈ {1, 2, 4, 8} | `sub`, `imul`, `add`, Zugriff | ein Speicheroperand `[base + i*s - lo*s]` (SIB; der Versatz rechnet modulo 2³²); auch für `Addr` von Elementen und mit konstantem `i` als reiner Versatz |
| Vergleich mit 0 (`=`, `<>`, `<`, `>=`) | `cmp r,0` | `test r,r` (auch ohne Vorzeichen richtig: `test` löscht CF) |
| `x := x op e` für skalare Variable in Frame/Datensegment, `op` ∈ `+ - and or xor` (auch `Inc`/`Dec`) | laden, rechnen, speichern | `add [x], r/imm` usw.; `±1` als `add`/`sub` mit 8-Bit-Konstante. Nur Ganzzahlen bei gleicher Speichergröße (bei `Byte`/`Word` dieselben unteren Bits wie bisher); nicht für `Boolean` (`or`/`and` mit Kurzschluss sind Verzweigungen). `x` wird wie bisher erst nach `e` gelesen (`T := T + F`, `F` ändert `T`: heute 101, bleibt so). |
| Ergebnis eines Aufrufs in einer Hilfsvariable (`Temp`), die genau einmal im direkt folgenden Befehl oder im Terminator gelesen wird | `mov [t],eax` / `mov eax,[t]` | bleibt in `eax` bzw. `edx:eax`, als festgehaltener Wert; die Hilfsvariable bekommt keinen Slot. Zählung der Lesezugriffe je `Temp` beim Layout. Nicht für Gleitkomma: Das Ergebnis kommt in `ST0` und geht ohnehin über den Speicher nach `xmm`. Ein `SetPos` dazwischen stört nicht (Speicherbefehl mit Konstante). |
| Konstante 0 in Register | `mov r,0` | `xor r,r` (nur wo die Flags nicht gebraucht werden) |

Alle Muster gelten für die passenden Speichertypen (`MemI8` … `MemI32`);
`Int64` und Gleitkomma bleiben, wie sie sind, bis auf das Weiterreichen
von `Int64`-Ergebnissen. Bereichsprüfungen gibt es nicht (`{$R+}` wird
ignoriert, docs/abweichungen.md); sie spielen für die Muster keine Rolle.

### Nicht in dieser Etappe

- Registervariablen (skalare Locals ohne Adresse in `ebx`/`esi`/`edi`),
  gemeinsame Teilausdrücke, Einbetten kleiner Routinen, eine Zeilentabelle
  über Code-Adressen statt Speicherbefehlen (spart die Stellen ganz,
  braucht aber ein Durchlaufen der `ebp`-Kette, auch durch Hilfsroutinen,
  die `ebp` als Register nutzen). Mögliche nächste Etappe.
- **WASM-Encoder** (`compiler/internal/wasm`) mit `bytes.Buffer` und
  `Grow()`-Vorschätzung statt vieler kleiner Appends: kein Gewinn.
  `Encode` hängt schon an wachsende `[]byte` an (amortisiert wie
  `bytes.Buffer`) und kostet beim Übersetzen von
  `testdata/etappe14/ganzzahl16.pas` etwa 1 % der Rechenzeit (Profil an
  `eef6824`; Lexer etwa 38 %, Typprüfung 18 %, `codegen.Generate` 3 %).
  Ändert nichts am erzeugten Code. Der größte Posten im Lexer (Map-Literale
  in `Lexer.next`, bei jedem Satzzeichen neu aufgebaut) ist schon vor
  dieser Etappe behoben (Tabellen `pairSymbols`/`singleSymbols`): 13,6 →
  8,3 ms und 8,4 → 4,5 MB je Übersetzung. Danach liegen Parser und
  Typprüfung vorn (`check.(*checker).record` allein knapp ein Viertel des
  Speichers), im Lexer noch `strings.ToLower` und `skipTrivia` mit je etwa
  4 %. Weitere Arbeit an der Übersetzungszeit wäre eine eigene Etappe.

### Tests

- Alle bestehenden Tests unverändert grün, unter `wasip1` und unter
  Windows (`testdata/win32`), einschließlich aller erwarteten
  Fehlermeldungen mit Datei, Zeile und Routine; Ausnahme nur Fehler in
  Schleifenbedingungen (siehe Entscheidungen), jede Änderung einer
  erwarteten Ausgabe im Bericht begründen. `TestPrograms` (wasip1) und
  `TestProgramsWin32` laufen zusätzlich mit `NoOptimize`; die Ausgaben
  müssen gleich sein. `TestForceFrame` bleibt grün.
- `x86/asm_test.go`: kurze und lange Sprünge (Grenzen −128/+127),
  Relaxation mit Ketten, die erst durch Verlängerung eines anderen
  Sprungs zu lang werden, entfernte Reserve vor einer Marke, absolute
  Marken-Adressen und Relocations nach dem Verschieben; Kodierung von SIB
  mit Versatz, `test`, `shl`, `lea` mit Faktor, `add [m],imm8`,
  `sub esp,imm8`.
- `ir`: `Simplify` an kleinen Graphen (Ketten, gleiche Zweige, konstante
  Bedingung, Zyklus aus leeren Blöcken, Anhängen); `PlacePos` (Anweisung
  ohne Bedarf, zwei Anweisungen in einer Zeile, Aufruf einer eigenen
  Routine vor und nach Bedarf, Zusammenführung mit gleicher und
  verschiedener Stelle, Schleifenkopf); `analysis.KeepsPos`
  (Laufzeitroutine mit indirektem Aufruf, mit `external` der System-Unit,
  mit `external` außerhalb, Stub der Funktionstabelle, transitiv).
- `runner`: Modul mit `tpwa.lines` Version 1 (alte Globale) und Version 2.
- `testdata/etappe33` (beide Ziele, Ausgabe wie erwartet):
  - `mult.pas`: Multiplikation mit 0, 1, −1, 2, −2, 3, 5, 9, 1024,
    `$40000000`, Überlauf (gleiche Bits wie `imul`), `Byte`/`Word`/`ShortInt`;
    `F * 0` ruft `F` auf.
  - `index.pas`: Arrays mit Untergrenze 0, 1, −5, 1000; Elemente mit 1,
    2, 4, 8 (`Int64`, `Double`) und 12 Byte (kein SIB); `var`-Parameter,
    Zeiger auf Arrays, zweidimensional, `Addr` eines Elements.
  - `rmw.pas`: `x := x + 1` usw. für globale, lokale, `Byte`-, `Word`-,
    Teilbereichsvariablen mit Überlauf, `Inc`/`Dec` mit Schrittweite,
    `T := T + F` mit `F`, das `T` ändert.
  - `forkonst.pas`: konstante und variable Grenzen, leere Schleifen,
    `downto`, Grenze ändert sich im Rumpf (wirkt nicht, wie TP),
    `for I := 1 to I + 5`.
  - `stellen.pas`: Laufzeitfehler (a) direkt nach einem Aufruf einer
    Laufzeitroutine in derselben Anweisung, (b) nach einem Aufruf einer
    eigenen Routine in derselben Anweisung, (c) in einer Laufzeitroutine
    (`Str`-Index, Heap), (d) in einer Methode über einen virtuellen Aufruf,
    (e) zweite Anweisung in derselben Zeile nach einem Aufruf, (f) in einer
    `ExitProc`, (g) in einer `while`-Bedingung, nachdem der Rumpf mit dem
    Aufruf einer eigenen Routine endete, (h) in einer `until`-Bedingung,
    (i) über einen Zeiger in einer Anweisung ohne Aufruf nach einer
    Anweisung ohne Bedarf; jeweils erwartete Meldung mit Datei, Zeile,
    Routine.
  - `win32`: Fehler in einer Fensterprozedur während `DispatchMessageW`
    (Stelle der Fensterprozedur), danach ein Fehler in einer
    Laufzeitroutine in derselben Anweisung des Aufrufers (Stelle des
    Aufrufers).
- Größe: Test `TestCodeSize` übersetzt `demos/notepad.pas`,
  `demos/fenster.pas` und einige `testdata` für `win32` und vergleicht die
  `.text`-Größe mit `testdata/etappe33/size.golden` (nur kleiner oder
  gleich erlaubt; `-update` schreibt neu). So fallen spätere
  Verschlechterungen auf.
- Laufzeit: `testdata/bench` mit Sieb des Eratosthenes, Bubblesort,
  rekursivem Fibonacci, `string`-Verkettung und einer `Real`-Schleife; von
  Hand unter Windows vor und nach der Etappe gemessen (Tabelle in
  `docs/etappen.md`), nicht Teil der automatischen Tests.

### Doku

- `docs/abweichungen.md`: Zeile „Laufzeitfehler“ (Stellennummer,
  `tpwa.lines` Version 2, `__rt_pos`, Zeile der Bedingung bei Schleifen),
  neue Zeile „Optimierungen“ (was der Compiler tut, `-noopt`).
- `README.md` und Hilfe von `pascal` (`cmd/pascal`): `-noopt` neben
  `-nolines`; `serve` (`internal/compilereq`) bekommt kein Feld dafür
  (es kennt auch `nolines` nicht), übersetzt also immer optimiert.
- `PLAN.md` (Abschnitt `win32` und Laufzeitfehler), `CLAUDE.md`
  (Pipeline: `Simplify`, `KeepsPos`, `PlacePos`; Laufzeitfehler),
  `CHANGELOG.md` (WASM-Module exportieren `__rt_pos` statt der drei
  Globalen, `tpwa.lines` Version 2 – betrifft eigene Hosts, die sie
  lesen), `docs/etappen.md` mit Messwerten vorher/nachher.

**Fertig, wenn:** alle Tests unter beiden Zielen und unter Windows grün
sind (auch mit `-noopt` gleich), Fehlermeldungen stimmen (unverändert bis
auf Schleifenbedingungen), `notepad.exe` mit Fehlerstellen höchstens
27 900 Byte `.text` hat (heute 37 731, also gut 26 % weniger; grob
geschätzt: Stellen −6 000 bis −7 000, Sprünge −2 600, `jcc`+`jmp` −500,
Ergebnisse weiterreichen −1 000, Prolog −900) und die Benchmarks unter
Windows nicht langsamer, die Schleifen-Benchmarks spürbar schneller sind.

### Umgesetzt (Stand Dec 8, 2026)

**Pipeline:** `ir.Lower` → `analysis.Prune` → `ir.PlacePos(m,
analysis.KeepsPos(m), optimize)` (nicht bei `NoLines`) → `ir.Simplify` je
Routine (nicht bei `NoOptimize`) → `codegen` bzw. `x86`. Abweichend vom Plan
läuft `PlacePos` **vor** `Simplify`: So stehen die Markierungen (`Line`)
noch in ihren Blöcken, und leere Blöcke dürfen danach samt Markierung
verschwinden.

**Teil 1, Fehlerstellen:**

- `ir/pos.go`: `SetPos{ID}`, `PosEntry`, `Module.Positions` und
  `Module.PosID` (Nummern ab 1 in der Reihenfolge des ersten Auftretens);
  `Func.PosID` (Deklaration, für Fehler 202 im Prolog), `Trap.PosID`.
  `placeOpt` ist ein Vorwärts-Datenfluss mit gewünschter Stelle (keine,
  geerbt, Stelle, Konflikt) und „gilt schon“; bei einem Konflikt an einem
  Zusammenfluss wird die Stelle am Ende der Vorgänger gesetzt. `placeAll`
  (`-noopt`) setzt sie an jeder `Line` und nach jedem Aufruf.
- Eine Stelle brauchen jeder `Call` (abweichend vom Plan **auch** der einer
  eigenen Routine: Ein Stapelüberlauf über die Guard-Page beim Übergeben
  der Argumente nennt so die Anweisung des Aufrufers, die geplante
  `TP-ANNAHME` entfällt), `CallIndirect`, `HostCall`, `Load`/`Store`/
  `Copy`/`Fill`/`SetOp`/`SetCmp` über eine Adresse außer Variable,
  Frame-Basis oder Konstante (jeweils mit festem Versatz), `div`/`mod`
  aller Breiten, Gleitkomma → Ganzzahl und ein `Branch`, dessen Bedingung
  so etwas enthält. Danach gilt die Stelle nicht mehr nach `CallIndirect`,
  `HostCall` ohne `Host.Quiet` und `Call` einer Routine, die nicht
  `KeepsPos` ist.
- `analysis.KeepsPos`: größter Fixpunkt über die Laufzeitroutinen
  (`Func.RTL`, ohne `Host`). **Korrektur zur Ausgangslage:** Laufzeit
  (`Func.RTL`) sind alle eingebetteten Units (System, Crt, Dos, Strings,
  WideStrUtils, Windows), nicht nur die System-Unit. „Ruhig“
  (`Host.Quiet`) sind aber nur die `external`-Routinen der System-Unit
  (`lowerer.systemMode`, `// TP-ANNAHME`); `SendMessageW` aus der Unit
  `Windows` ruft zurück (`testdata/win32/rueckruf_stelle`).
- Markierungen für Schleifen: Kopf von `while` und `for … in`,
  Bedingung von `until` (setzt auch `s.at`, damit `Trap`s der Bedingung
  ihre Zeile tragen), Weiterzählen von `for`. Fehler in der Bedingung
  melden jetzt deren Zeile (`stelle_g`: Zeile des `while` statt 20,
  `stelle_h`: Zeile des `until` statt 18).
- WASM: Globale `__rt_code`, `__rt_pos` (statt Datei, Zeile, Routine),
  `tpwa.lines` Version 2 mit Stellentabelle; der Prolog setzt keine
  Routine mehr. `runner/rterror.go` liest Version 1 (alte Globale) und 2;
  `errorExit` übergibt die Zeile aus der Tabelle an `_exit`.
- `win32`: `_RtPos` in `rtl/system.pas`; Kopf der Namentabelle mit
  Anzahl der Dateien, Routinen und Stellen und der Adresse der
  Stellentabelle (je Eintrag Datei, Routine, Zeile als `LongInt`);
  `CatchPos` liest daraus, `_ErrorTrap` gibt `ErrLine` an `_ErrorExit`.
- Behoben: Nach `HostCall` wurde die Stelle nicht wiederhergestellt
  (`rueckruf_stelle` meldete vorher die Fensterprozedur, Zeile 18).

**Teil 2, Kontrollfluss:** `ir/simplify.go` wie geplant (konstante
Bedingungen auch als Vergleich zweier Konstanten, `constCond`; gleiche
Ziele nur, wenn die Bedingung nicht abbrechen kann). `forStmt` nimmt
konstante Anfangs- und Endwerte direkt (`forBound`, nicht bei
`NoOptimize`).

**Teil 3, Assembler `win32`:**

- `x86/relax.go`: Mit `Asm.Relax` merken sich `Jmp`/`Jcc` ihre Stelle;
  `Finish` beginnt mit allen kurz, verlängert, bis alles passt, setzt den
  Puffer neu zusammen und verschiebt Marken, Fixups (auch absolute) und
  Relocations. Eine Stelle im behaltenen Teil eines reservierten Bereichs
  wandert mit dessen Anfang (`PatchJmp` der Seitenprüfung).
- `Asm.Reserve(n)`/`Keep`/`ReserveAt` für den Prolog: `lea eax,[esp-…]`
  (disp8 oder disp32), `sub esp` (fehlt bei 0, sonst imm8 oder imm32),
  Sprung zur Seitenprüfung (nur ab 4096 Byte), `push ebx/esi/edi`.
  `gen.fillReserve` schreibt ohne Optimierung die alte lange Form:
  `-noopt` erzeugt byteweise denselben Code wie vor Teil 3 (an notepad
  geprüft).
- Blockreihenfolge (`blockOrder`): auf jeden Block möglichst ein noch
  nicht platzierter Nachfolger; bei `Branch` zuerst der mit größerer
  Schleifentiefe (`loopDepth`: natürliche Schleifen aus den
  Rückwärtskanten einer Tiefensuche), damit bei `for` das Weiterzählen
  vor dem Ausgang kommt, dann einer, der nicht nur abbricht, dann `Then`.
  Zusätzlich zum Plan: Blöcke, die nur mit einem festen Laufzeitfehler
  abbrechen, gehen an gemeinsame Stellen am Ende der Routine
  (`sharedTrap`, Schlüssel Stelle und Fehlernummer); der Sprung dorthin
  ersetzt `jcc` über den Abbruch hinweg.

**Teil 4, Befehlsauswahl `win32`:**

- Multiplikation mit Konstanten (`mulConst`): 0 (`xor`, `x` wird
  ausgewertet), ±1, ±2ⁿ (`add r,r`, `shl`, `neg`), 3, 5, 9
  (`lea r,[r+r*2]` usw.); `0 - x` als `neg`.
- `test r,r` statt `cmp r,0` für **alle** Bedingungen: `test` löscht CF
  und OF wie `cmp r,0`.
- Array-Elemente: **abweichend vom Plan ohne SIB-Operand.** Der Index
  wird im Register mit dem Faktor multipliziert (`shl`, `lea`, sonst
  `imul`), Basis, Untergrenze und Konstanten im Index (`A[J+1]`) gehen in
  den Versatz: `mov eax,[J]` / `shl eax,2` / `mov eax,[eax+A-4]`; bei
  Basis im Register oder im Frame ein `add`. Die SIB-Form
  `[eax*4+A-4]` war in den Messungen auf AMD Zen 2 deutlich langsamer
  (Bubblesort ohne Stellen 0,42 s gegenüber 0,38 s). Der Encoder kann
  SIB (`Mem.WithIndex`); benutzt wird es für `lea` bei `* 3, 5, 9`.
- Rechnen im Speicher: **nur über Adressen** (`Store` mit gleicher
  Adresse wie das `Load`, etwa `A[I] := A[I] + 1`, `P^.X := P^.X or 4`,
  Records), dort wird die Adresse nur einmal berechnet; das Kürzen auf
  Byte/Word (`and 255`, `Ext8` …) fällt dabei weg. Für einfache
  Variablen (`Set`, auch `Inc`/`Dec` und das Weiterzählen von `for`)
  **abweichend vom Plan nicht**: Schleifenzähler werden gleich wieder
  geladen, und Zen 2 reicht `mov [x],r` → `mov r,[x]` per Memory Renaming
  ohne Wartezeit weiter, `inc [x]` nicht. Eine reine Zählschleife wurde so
  10 % langsamer (1,08 s statt 0,99 s), der Gewinn an Code wäre gut 1 %.
  ±1 als `inc`/`dec` (kürzer als `add`/`sub` mit imm8).
- Aufrufergebnisse (`x86/forward.go`): Eine Hilfsvariable (`Temp`, voller
  32- oder 64-Bit-Speichertyp, nie adressiert, genau einmal geschrieben
  und gelesen, und zwar im nächsten Befehl oder im Abschluss des Blocks)
  bekommt keinen Platz im Frame; das Ergebnis bleibt als Registerwert
  stehen (`gen.pending`).
- `xor r,r` statt `mov r,0` nur bei `Fill` (Flags sicher frei); allgemein
  nicht, weil Folgen wie `add`/`adc` und Vergleiche die Flags zwischen
  zwei Befehlen brauchen und der Gewinn klein ist (8 Stellen in notepad).

**Tests:** `ir/pos_test.go`, `ir/simplify_test.go`,
`analysis.TestKeepsPos`, `runner/rterror_test.go` (Version 1, 2,
unbekannt, abgeschnitten), `x86/asm_test.go` (Kodierung von SIB, `test`,
`shl`, `lea` mit Faktor, Rechnen im Speicher mit 1/2/4 Byte, `inc`/`dec`;
gegen GNU `as` geprüft; `TestRelax`, `TestRelaxBounds` für +127/−128,
`TestRelaxChain`, `TestReserve` mit und ohne `Relax`),
`TestProgramsNoOpt` und `TestProgramsWin32NoOpt` (alle Programme ohne
Optimierung, gleiche Ausgaben), `TestCodeSize`
(`testdata/etappe33/size.golden`, `codesize_test.go`),
`testdata/etappe33/` (`stelle_a` … `stelle_i` statt eines `stellen.pas`,
`forkonst`, `mult`, `index`, `rmw`; Erwartungen von `forkonst`, `mult`,
`index`, `rmw` mit dem Compiler vor der Etappe erzeugt),
`testdata/win32/rueckruf_fehler` und `rueckruf_stelle`,
`testdata/bench/` (ohne `.out`, nur von Hand).

**Messung `.text` unter `win32`** (Byte; `-nolines` in den letzten beiden
Spalten):

| Programm | vorher | `-noopt` | nachher | vorher ohne Stellen | nachher ohne Stellen |
| --- | --- | --- | --- | --- | --- |
| `demos/notepad.pas` | 37731 | 33288 | 24000 | 27471 | 21323 |
| `demos/fenster.pas` | 14147 | 14194 | 10423 | 13377 | 10203 |
| `testdata/etappe14/ganzzahl16.pas` | 28889 | 25166 | 18052 | 22569 | 17572 |
| `testdata/etappe17/int64.pas` | 41432 | 35819 | 26373 | 32152 | 25443 |
| `testdata/etappe22/figuren.pas` | 24648 | 21815 | 15860 | 19788 | 14940 |
| `testdata/etappe33/index.pas` | 28418 | 25955 | 18847 | 23678 | 18105 |

notepad schrittweise: Teil 1 30258, Teil 2 29349, Teil 3 25978 (kurze
Sprünge, Prolog) und 24831 (Blockreihenfolge, gemeinsame Abbrüche), Teil 4
24000 (−36 %, Ziel war ≤ 27900). `-noopt` ist bei `fenster` etwas größer
als vorher, weil jetzt auch nach `HostCall` die Stelle gesetzt wird.

**Messung `.wasm`** (Byte, ganze Datei): `ganzzahl16` 13190 → 10717,
`int64` 19947 → 16292, `figuren` 10006 → 8354, `index` 13149 → 10951
(`-noopt`: 11622, 17633, 8837, 12121).

**Laufzeit `win32`** (`testdata/bench`, Sekunden, bestes von 5, AMD Ryzen 7
3800X, Windows über WSL; vorher = `a41695d`):

| Programm | vorher | nachher | vorher ohne Stellen | nachher ohne Stellen |
| --- | --- | --- | --- | --- |
| `sieb` | 1,16 | 1,12 | 0,88 | 0,96 |
| `bubble` | 0,70 | 0,85 | 0,40 | 0,40 |
| `fib` | 0,64 | 0,62 | 0,63 | 0,63 |
| `strings` | 1,77 | 1,79 | 1,75 | 1,80 |
| `real` | 0,98 | 1,00 | 0,99 | 0,99 |

Das Ziel „Schleifen spürbar schneller“ ist **nicht** erreicht:

- `bubble` mit Stellen: Den Unterschied macht die Lage von `_RtPos`. Mit
  den Speicherbefehlen der Stellen auf eine andere Adresse gepatcht (BSS
  hinter den Variablen des Programms) läuft dasselbe Programm in 0,38 s,
  das von vorher in 0,40 s. Jede Adresse auf der ersten Seite des
  Datensegments (`$401000`–`$401FFF`, dort liegt `_RtPos`, dahinter
  beginnt das Array) ist gleich langsam, Adressen auf der Seite der
  Schleifenvariablen oder im Frame sind schnell; Wert und Reihenfolge der
  Speicherbefehle spielen keine Rolle. Die Ursache in der CPU ist nicht
  geklärt.
- `sieb` ohne Stellen: Die Markierungsschleife ist etwa 9 % langsamer,
  unabhängig von der Lage des Codes (mit verschobenem Code geprüft).
  `-noopt` ist so schnell wie vorher; `[eax+A]` statt `add eax,A` /
  `[eax]` kostet etwa 6 %, der Rest ist offen.

Offen für eine spätere Etappe: Stellen ohne Speicherbefehle (Tabelle über
Code-Adressen, siehe „Nicht in dieser Etappe“) und Registervariablen; mit
Schleifenzählern im Register verschwinden die Effekte von Memory Renaming
und Speicherbefehlen in der Schleife.

## Etappe 34: Optimierungen II – Stellen über Code-Adressen, Registervariablen, Schleifen `win32` ✅

**Ziel:** Die Schleifen-Benchmarks unter `win32` spürbar schneller machen;
das hat Etappe 33 nicht erreicht. Sie baut auf deren Ergebnis auf (Branch
`feature/opt`, `93f63ce`): `ir.PlacePos`, `ir.Simplify`,
`analysis.KeepsPos`, Relaxation, `blockOrder` mit `loopDepth`,
gemeinsame Abbrüche, `forward.go`. Der WASM-Code ändert sich nicht.

**Ausgangslage** (an `93f63ce`, `testdata/bench` für `win32`):

- In den inneren Schleifen steht je Anweisung ein Speicherbefehl für die
  Stelle (`mov [_RtPos],imm32`), weil jeder Array-Zugriff mit variablem
  Index eine Stelle braucht (Bubblesort: vier je Durchlauf, Sieb: einer).
  Etappe 33 hat gemessen, dass gerade diese Speicherbefehle auf der ersten
  Seite des Datensegments bremsen (`bubble` 0,85 s statt 0,38 s, wenn
  `_RtPos` woanders liegt).
- Alle Variablen liegen im Speicher, auch Schleifenzähler; in
  `testdata/bench` sind es globale Variablen des Hauptprogramms. Jede
  Anweisung lädt sie neu (`mov eax,[J]` dreimal im Rumpf von Bubblesort).
- `for` und `while` kosten je Durchlauf zwei Sprünge (`je` zum Ausgang
  nicht genommen, `jmp` zurück zum Kopf), `while` mit der Bedingung oben.
- `Seed mod 100000` und andere Divisionen durch Konstanten laufen über
  `idiv` (20–40 Takte).

**Entscheidungen (Vorschlag, Dec 8, 2026; vor Beginn bestätigen):**

- Wie in Etappe 33 wird jeder Teil einzeln unter Windows gemessen (AMD
  Ryzen 7 3800X); was messbar langsamer macht, fällt weg oder wird
  eingeschränkt und im Bericht begründet.
- `-noopt` erzeugt weiter byteweise den Code von Etappe 33 mit `-noopt`.
- Nur `win32`. `win64` übernimmt die Verfahren in den Etappen 37 und 40.

### 1. Stellen über Code-Adressen statt Speicherbefehlen (`win32`)

Abbrüche der Hardware passieren im eigenen Code; ihre Adresse steht in
`ExceptionRecord.ExceptionAddress`. Eine Tabelle von Code-Adressen zu
Stellennummern ersetzt dafür die Speicherbefehle, ohne die `ebp`-Kette
abzulaufen.

- **Tabelle:** Der Codegenerator merkt sich beim Erzeugen an jeder
  Markierung (`ir.Line`) und an jedem Blockanfang eine Marke und die dort
  geltende Stellennummer (die „gewünschte Stelle“ aus dem Datenfluss von
  `PlacePos`; 0 bei einem Konflikt am Zusammenfluss), am Anfang des
  Prologs die Stelle der Deklaration (`Func.PosID`), am Anfang jeder
  Laufzeitroutine 0. Nach `Finish` (Relaxation) entsteht daraus eine nach
  Adressen sortierte Tabelle in `.rdata` (Einträge mit gleicher Nummer
  hintereinander zusammengefasst; je Eintrag Versatz in `.text` und
  Nummer, je 4 Byte), Adresse und Länge im Kopf von `_RtNames`.
- **Laufzeit:** `ExceptionFilter` sucht `ExceptionAddress` binär in der
  Tabelle. Liegt sie in `.text` und ergibt eine Nummer ≠ 0, gilt diese
  Stelle; sonst wie bisher `_RtPos` (Abbruch in einer Laufzeitroutine
  oder in einer DLL). Stapelüberlauf über die Guard-Page beim Übergeben
  von Argumenten trifft den `push`/`call` im Aufrufer und meldet so seine
  Anweisung.
- **`ir.PlacePos` mit Zieloption** `HardwarePC` (nur `win32`, später
  `win64`): Dann brauchen `Load`/`Store`/`Copy`/`Fill`/`SetOp`/`SetCmp`
  über Adressen, `div`/`mod`, Gleitkomma → Ganzzahl und der `Call` einer
  eigenen Routine **keine** Stelle mehr. Eine Stelle brauchen weiter:
  `Call` einer Laufzeitroutine (`_RunError` und Abbrüche darin),
  `CallIndirect`, `HostCall` und `Trap` mit `KeepPos`. `Copy`/`Fill`, die
  der Codegenerator als `rep movs`/`rep stos` im eigenen Code erzeugt,
  sind damit abgedeckt.
- Geprüfte Fehler (`Trap` mit eigener Nummer) ändern sich nicht.
  `wasip1` bleibt bei Speicherbefehlen (eine WASM-Laufzeit liefert keine
  verlässliche Code-Adresse).
- `_RtPos` bekommt eine eigene Cache-Zeile (64 Byte ausgerichtet) am Ende
  des BSS, nicht auf der ersten Seite des Datensegments neben
  Programmdaten. Messen, ob das allein `bubble` mit `-noopt` schneller
  macht.
- `-nolines`: keine Tabelle. `-noopt`: Speicherbefehle wie bisher; die
  Tabelle gibt es trotzdem (der Filter sucht nur, wenn sie da ist).

### 2. Registervariablen (`win32`)

- **Register:** `ebx`, `esi`, `edi` (bleiben über Aufrufe, Rückrufe und
  `external` erhalten; der Prolog sichert sie schon über `Asm.Reserve`).
  Höchstens drei je Routine; der Wertestapel behält mindestens `eax`,
  `ecx`, `edx`. `rep movs`/`rep stos` (`Copy`, `Fill`) sichern belegte
  `esi`/`edi` mit `push`/`pop`.
- **Kandidaten:** skalare 32-Bit-Variablen (`Integer`, `LongWord`,
  Zeiger, `PChar`, prozedurale Werte; nicht `Byte`/`Word`/`Boolean`,
  `Int64`, Gleitkomma): lokale Variablen, Werteparameter, Laufvariablen,
  `Temp`s, das Funktionsergebnis, **und globale Variablen des
  Hauptprogramms, die nur im Rumpf des Hauptprogramms vorkommen** (in
  keiner Routine, auch nicht in Exit-Prozeduren); das trifft die
  Schleifenzähler typischer TP-Programme. Nicht, wenn die Adresse
  genommen wird (`Addr`, `var`-Argument, `@`, `absolute`, `FillChar`/
  `Move`/`BlockRead` auf sie), eine verschachtelte Routine sie über den
  Static Link anspricht oder die Routine `goto` über eine Dispatch-
  Schleife übersetzt.
- **Auswahl:** Gewicht = Lese- und Schreibzugriffe × 8^Schleifentiefe
  (`loopDepth` aus Etappe 33), bei Gleichstand Reihenfolge der
  Deklaration; nur Variablen mit Zugriffen in einer Schleife oder
  mindestens vier Zugriffen. Die Analyse kommt zielunabhängig nach
  `compiler/internal/analysis` (`RegCandidates(fn, maxInt, maxFloat)`),
  damit `win64` sie mit mehr Registern übernimmt.
- **Muster mit Registervariablen:** `inc`/`dec`/`add reg,imm`,
  `cmp reg,imm`, Index im Register (`shl` in ein freies Register, dann
  `[r+A]`), Weiterreichen von Aufrufergebnissen direkt in das Register.
- Ein Werteparameter in einem Register wird im Prolog aus dem Frame
  geladen. Am Ende des Hauptprogramms und bei `Halt` ist nichts
  zurückzuschreiben (nur Variablen ohne Zugriff von außen).

### 3. Schleifen und Werte im Block (`win32`)

- **Schleifen rotieren** (Blockreihenfolge): Der Block mit der Bedingung
  (`while`) bzw. das Weiterzählen mit Endvergleich (`for`) kommt hinter
  den Rumpf, davor einmal ein Sprung hinein; je Durchlauf bleibt ein
  bedingter Sprung zurück. Gilt für natürliche Schleifen mit einem
  Kopf, dessen Bedingung keine Stelle braucht oder sie schon hat.
- **Werte im Block merken:** Der Wertestapel weiß, welches Register
  gerade den Wert welcher Variable hält (nach Laden und nach Speichern).
  Ein weiteres Lesen derselben Variable im selben Block nimmt das
  Register, solange nichts dazwischen sie ändern kann: kein Speichern in
  sie, kein Aufruf (bei globalen Variablen und solchen mit Adresse), kein
  `Store`/`Copy`/`Fill` über eine Adresse (bei Variablen mit genommener
  Adresse). Beseitigt `mov [x],eax` / `mov eax,[x]` und das doppelte
  Laden im Schleifenende (`mov eax,[I]` / `cmp` / … / `mov eax,[I]`).
- **Vergleiche mit Speicher:** `cmp byte [m],0` statt `movzx` + `test`,
  `cmp [m],imm`/`cmp r,[m]`, wo der Wert sonst nicht gebraucht wird.

### 4. Division durch Konstanten (`win32`)

- `div`/`mod` mit konstantem Divisor für 32-Bit-Ganzzahlen (mit und ohne
  Vorzeichen): Zweierpotenzen über `sar` mit Korrektur für negative
  Werte (Rundung zur 0 wie TP) bzw. `shr`/`and`; sonst Multiplikation mit
  der „magischen Zahl“ (`imul`/`mul` mit `edx`, Verfahren nach Hacker's
  Delight / Granlund–Montgomery), `mod` als `x - q * c`. Divisor 0 bleibt
  der Fehler 200 wie bisher, ±1 ohne Rechnung (`-1`: `neg`, `Low(LongInt)
  div -1` wie bisher).
- `Int64`/`QWord` und Gleitkomma nicht in dieser Etappe.

### Nicht in dieser Etappe

Gemeinsame Teilausdrücke über Anweisungen, Herausziehen
schleifeninvarianter Ausdrücke, Einbetten kleiner Routinen,
Registervariablen für `Byte`/`Word`/`Boolean` und `Double` (keine
gesicherten `xmm` unter `win32`), Optimierungen im WASM-Code.

### Tests

- Alle Tests unter `wasip1` und Windows grün, auch mit `-noopt`
  (`TestProgramsWin32NoOpt`), einschließlich aller Fehlermeldungen; die
  WASM-Module sind byte-gleich wie an `93f63ce` (Vergleich über alle
  `testdata`).
- `testdata/etappe34` (beide Ziele, gleiche Ausgabe):
  - `stellen_pc.pas`: Zugriffsverletzung über `nil`-Zeiger im Rumpf
    einer Schleife ohne Aufrufe, `idiv` durch 0 in einer Variablen,
    Gleitkomma → Ganzzahl, Stapelüberlauf durch Rekursion mit vielen
    Argumenten, Fehler in der zweiten von zwei Anweisungen einer Zeile,
    Fehler direkt nach Rückkehr aus einer eigenen Routine, Fehler in
    einer Laufzeitroutine (Stelle des Aufrufers), in einer Schleifen-
    bedingung; jeweils die erwartete Meldung.
  - `regvar.pas`: Zähler in Registern in Routinen und im Hauptprogramm,
    Rekursion (Sichern), verschachtelte Routine liest Variable des
    Äußeren (darf nicht ins Register), `var`-Argument, `@`, `absolute`,
    globale Variable, die eine Exit-Prozedur liest, mehr als drei
    Kandidaten, `Copy`/`FillChar` während Register belegt sind,
    Rückruf über `EnumWindows` in einer Schleife mit Registervariablen
    (`testdata/win32`).
  - `divkonst.pas`: `div`/`mod` durch 1, −1, 2, −2, 3, 7, 10, 100000,
    $40000000, `High(LongInt)`, mit negativen Dividenden,
    `Low(LongInt)`, `LongWord`-Werte über 2³¹, gegen die Ausgabe unter
    `wasip1`.
  - `schleifen.pas`: `while`, `repeat`, `for`/`downto` mit `Break`/
    `Continue`, leere Schleifen, Schleifen mit Bedingung, die eine Stelle
    braucht.
- `x86`: Encoder-Tests für `cmp [m],imm8`, `mul`/`imul` mit `edx`,
  `sar`/`shr` mit Korrektur; Test, dass die Stellentabelle sortiert ist und
  jede Marke nach der Relaxation auf einen Befehlsanfang zeigt.
- `analysis`: `RegCandidates` (alle Ausschlussgründe, Gewichtung,
  Gleichstand, globale Variablen des Hauptprogramms).
- `TestCodeSize`: `size.golden` neu; zusätzlich die Größe von `.rdata`
  (Tabelle) im Bericht nennen.

### Doku

`docs/abweichungen.md` (Zeile „Optimierungen“: Registervariablen,
Stellen über Code-Adressen unter `win32`), PLAN.md („Laufzeitfehler“),
CLAUDE.md (Pipeline, `HardwarePC`), CHANGELOG, `docs/etappen.md` mit
Messwerten je Teil (`.text`, `.rdata`, Benchmarks mit und ohne Stellen).

**Fertig, wenn:** alle Tests grün sind (auch `-noopt`), die Fehlermeldungen
stimmen, `bubble` und `sieb` mit Stellen unter `win32` mindestens 25 %
schneller laufen als an `93f63ce` (heute 0,85 s und 1,12 s) und keines der
Benchmark-Programme langsamer ist, und `.text` von `notepad.exe` nicht
wächst (heute 24 000 Byte).

### Umgesetzt (Stand Dec 9, 2026)

**Teil 1, Stellen über Code-Adressen:**

- `ir.PlacePos(m, keeps, ir.PosOptions{Optimize, HardwarePC})`;
  `HardwarePC` setzt `compiler.go` für `win32`. Dann vergibt
  `markPositions` (Vorwärts-Datenfluss über die Markierungen) `Line.ID`
  und `Block.PosID` (gewünschte Stelle am Blockanfang, 0 bei Konflikt,
  `ir.PosCaller` = −1 vor der ersten Markierung einer Routine). Ohne
  `HardwarePC` bleiben beide 0: WASM unverändert.
- Mit `HardwarePC` brauchen Befehle, die die Hardware abbricht, und der
  `Call` einer eigenen Routine keine vorgemerkte Stelle mehr
  (`needOnConflict`). Weiter vorgemerkt (`needAlways`): `Call` einer
  Laufzeitroutine, `CallIndirect`, `HostCall` und **abweichend vom Plan**
  `div`/`mod` mit `Int64` (die Hilfsroutine `$div64` meldet 200 selbst
  über `_RtPos`).
- `x86`: `markPC` am Prolog (`Func.PosID`), an jedem Blockanfang
  (`Block.PosID`), an jeder `Line` (`Line.ID`), 0 vor Thunks und
  Hilfsroutinen, **−2 vor `$memmove`** (Abbruch in der Hilfsroutine ohne
  Frame: Stelle über die Rücksprungadresse an `[esp]`, abweichend vom
  Plan, der `rep movs` im eigenen Code annahm). Nach der Relaxation
  sortiert und zusammengefasst (`pcTable`), in `.rdata` hinter der
  Stellentabelle. Kopf der Namentabelle jetzt acht Wörter: Dateien,
  Routinen, Stellen, Zeiger auf die Stellen, Zeiger auf die Tabelle,
  Anzahl Einträge, Anfang und Länge von `.text`; die Namen folgen ab
  Versatz 32. Fehler, die der Code selbst meldet (207 bei `Trunc`/`Round`
  usw.), nehmen die aktuelle Stelle (`curPos`) statt der vorgemerkten.
- Laufzeit: `PCPos`, `FaultPos`, `TakeFaultPos` in
  `rtl/win32/pcpos.inc`, eingebunden mit `{$I}` an Stelle einer
  Leerzeile; die Änderungen in `system.pas` sind zeilenneutral, damit die
  Stellen der Laufzeit unter `wasip1` (in `tpwa.lines`) gleich bleiben.
  `FaultPos` liest `Eip`, `Ebp`, `Esp` aus dem `CONTEXT`; −1 folgt der
  `ebp`-Kette (höchstens 64 Ebenen), −2 nimmt `[esp]`.
- `_RtPos` liegt auf einer eigenen, auf 64 Byte ausgerichteten Zeile am
  Ende des BSS (`ir.Lower`, nur `win32`), auch mit `-noopt`.
- Stapelüberlauf (202) meldet weiter die Deklaration der Routine (Prüfung
  im Prolog, Etappe 26); `stellen_pc_d` gibt `Tief` einen lokalen Puffer,
  damit auch unter `wasip1` der Schatten-Stack überläuft und nicht der
  WASM-Aufrufstapel (der den Aufruf meldet).

**Teil 2, Registervariablen:**

- `analysis.Regs` (`NewRegs` einmal je Modul: Zugriffe aus fremden
  Routinen, genommene Adressen) und `RegCandidates`/`Candidates` wie
  geplant; Werteparameter brauchen ohne Schleife **sechs** statt vier
  Zugriffe (sie werden zusätzlich im Prolog geladen; `Fib` mit vier
  Zugriffen auf `N` wurde sonst langsamer). `absolute` gibt es nicht
  (Error 902), entfällt also als Test. Der Ausschluss bei `goto` über
  eine Dispatch-Schleife entfällt: Die gibt es nur im WASM-Codegenerator.
- `x86/regvar.go`: `ebx`, `esi`, `edi` in dieser Reihenfolge; in
  Routinen mit `Int64` zwei (ein `Int64`-Vergleich braucht vier Register,
  das Ergebnis kommt dazu in die untere Hälfte von x statt in ein fünftes
  Register; mit `-noopt` wie bisher). Lesen liefert einen Wert `lRVar`,
  den niemand verändert (`readReg` für reines Lesen, `toReg` kopiert);
  `gen.avail` nimmt die Register aus der Zuteilung. `Set` mit
  `inc`/`dec`/`add r,imm` usw. direkt im Register (`rmwReg`).
  `Copy`/`Fill` sichern belegte `esi`/`edi` (`copyAround`).
- Weitergereichte Aufrufergebnisse (`forward.go`) bleiben ausgeschlossen.
- Stresstest während der Entwicklung: jede geeignete Variable als
  Kandidat, alle Programme unter `win32` grün; mit drei Registern in
  Routinen mit `Int64` gehen `etappe17/int64` und andere die Register aus.

**Teil 3, Schleifen und Werte:**

- `rotateLoops` am Ende von `blockOrder`: Kopf bzw. Weiterzählen hinter
  den Rumpf, ein Sprung hinein, innere Schleifen zuerst; nur wenn der
  Ausgang nicht in einen kalten Block führt. `branch` springt bei keinem
  folgenden Ziel bevorzugt in die tiefere Schleife.
- Werte im Block (`x86/cache.go`): Ein Wert trägt die Variable, deren
  Wert sein Register hält (`val.src`), beim Freigeben entsteht der
  Eintrag. Ungültig bei Speichern in die Variable, jedem Aufruf (auch
  Hilfsroutinen), Schreiben über eine Adresse (für globale und solche mit
  genommener Adresse), Schreiben über einen `var`-Parameter, Ändern des
  Registers (`own`, `clobber`, `evict`). Über Blockgrenzen nur von einem
  einzigen, schon übersetzten Vorgänger. Test `merken.pas`.
- `cmp [m],imm` (mit 1, 2, 4 Byte; bei vorzeichenlosen Bytes und Words
  mit Bedingungen ohne Vorzeichen) und `cmp byte [m],0` für Boolean in
  Bedingungen. Bei der Laufzeit neutral, spart Code.
- **Verworfen:** Index mit Skala im Adressteil (`[ebx*4+A]` statt
  `mov eax,ebx` / `shl eax,2` / `[eax+A]`). Obwohl kürzer, auf dem Ryzen
  3800X messbar langsamer (`bubble` 0,32 → 0,41 s, `sieb` 0,81 → 0,92 s),
  unabhängig von der Lage des Codes (mit Verschiebungen bis 56 Byte
  geprüft). Vermutlich die längere Latenz der Adressrechnung mit Index auf
  dem Weg zu falsch vorhergesagten Sprüngen; nicht weiter untersucht.

**Teil 4, Division durch Konstanten:** `x86/divconst.go` wie geplant
(`magicS`/`magicU` nach Hacker's Delight, Zweierpotenzen mit Korrektur,
Divisor über 2³¹ ohne Vorzeichen über `cmp`/`setae`); `TestDivConst`
rechnet die Befehlsfolgen in Go gegen die Division von Go nach.

**Messungen** (beste von 7 Läufen in s, `testdata/bench` für `win32`,
Ryzen 7 3800X, Windows über WSL; Zwischenstände in Reihenfolge der
Umsetzung):

| Programm | `93f63ce` | Teil 1 | + Teile 2, 4, Rotation | + Werte merken | fertig |
| --- | --- | --- | --- | --- | --- |
| `sieb` | 1,19 | 0,98 | 0,81 | 0,81 | 0,81 |
| `bubble` | 0,94 | 0,40 | 0,33 | 0,33 | 0,32 |
| `fib` | 0,62 | 0,62 | 0,63 | 0,63 | 0,63 |
| `strings` | 1,80 | 1,72 | 1,82 | 1,80 | 1,78 |
| `real` | 1,08 | 1,08 | 1,12 | 1,02 | 1,02 |

Ohne Stellen (`-nolines`): `sieb` 0,99 → 0,82, `bubble` 0,40 → 0,32,
`fib` 0,62 → 0,63, `strings` 1,82 → 1,78, `real` 1,10 → 1,02. Mit
`-noopt` (nur `_RtPos` verlegt): `sieb` 1,33 → 0,84, `bubble` 0,85 → 0,40.
`fib` ist abwechselnd gemessen gleich (±0,5 %; der Code von `Fib` ist
kürzer, zwei `mov [_RtPos]` je Aufruf fallen weg). `strings` hängt um
±3 % von der Lage des Codes ab (Verschieben um 0–56 Byte: 1,78–1,84 s);
die 1,72 nach Teil 1 ließen sich mit keiner Kombination der Teile wieder
erreichen.

Ziele: `sieb` −32 %, `bubble` −66 % mit Stellen (Ziel −25 %), kein
Programm langsamer. **Codegröße** (`.text`): `notepad` 24 000 → 22 205,
`fenster` 10 423 → 10 252, `int64` 26 373 → 25 174, `index` 18 847 →
17 294 (`size.golden` neu). `.rdata` von `notepad` 3 748 → 7 716 Byte
(Tabelle 349 Einträge = 2 792 Byte, dazu Stellen für die Markierungen).

**Prüfungen:** alle WASM-Module unter `testdata` und `demos` (181
Programme) byte-gleich mit `93f63ce`, auch mit Stellen. Mit `-noopt`
unterscheidet sich der Code unter `win32` (disassembliert, Adressen
gleichgesetzt) nur in den neuen Routinen aus `pcpos.inc` und ihrem
Aufruf im Ausnahmefilter. `TestPCTable` prüft an vier Programmen, dass die
Tabelle aufsteigend ist und jeder Eintrag auf einen Befehlsanfang zeigt
(`objdump`, sonst übersprungen).

## Etappe 35: `QWord`, `Integer`/`Cardinal` plattformabhängig, `MSWINDOWS` (alle bestehenden Ziele) ✅

**Ziel:** Ein vorzeichenloser 64-Bit-Typ `QWord`, bevor es `win64` gibt,
und eine Unit `Windows` mit zeigergroßen Typen, damit Programme, Laufzeit
und Unit schon unter `wasip1` und `win32` 64-Bit-tauglich geschrieben
werden können. Dazu werden `Integer` und `Cardinal` plattformabhängig
und ersetzen `USize` (Entscheidung Dec 9, 2026). `NativeInt`/`NativeUInt`
gibt es nicht (Entscheidung Dec 8, 2026). Unter `wasip1` und `win32`
ändert sich am erzeugten Code nichts.

**Typen:**

| Name | `wasip1`/`win32` | `win64` | Bemerkung |
| --- | --- | --- | --- |
| `QWord` | 64 Bit, 0..18446744073709551615 | gleich | neuer Grundtyp (`types.UInt64`, bisher nur intern als `USize` unter `Layout64`, wird umbenannt) |
| `UInt64` | = `QWord` | gleich | zweiter Name wie in Delphi |
| `Integer` | = `LongInt` (32 Bit) | = `Int64` | plattformabhängig, ersetzt `Layout.PtrDiff` |
| `Cardinal` | = `LongWord` (32 Bit) | = `QWord` | plattformabhängig, ersetzt `USize` (`Layout.USize`) |
| `LongInt`, `LongWord` | 32 Bit | 32 Bit | fest; bisher waren `Integer` = `LongInt` und `Cardinal` = `LongWord` überall |
| `USize` | – | – | **entfällt** (inkompatibel zu 0.10.0) |

**`Integer` und `Cardinal` plattformabhängig:**

- **Typidentität:** `Integer` ist auf 32-Bit-Zielen derselbe Typ wie
  `LongInt` (wie heute, auch für `var`-Parameter), unter `Layout64`
  derselbe wie `Int64`; `Cardinal` entsprechend `LongWord` bzw. `QWord`.
  `types.Layout` bekommt `Integer` und `Cardinal` statt `USize` und
  `PtrDiff`; `universe.go` trägt die Namen je Layout ein. Grundtypen sind
  nur noch die festen Typen: `types.Integer` (heute 32 Bit mit dem Namen
  „Integer“) wird `types.LongInt` mit dem Namen „LongInt“, und `Integer`
  ist wie `Cardinal` nur ein zweiter Name (auf 32 Bit für `LongInt` bzw.
  `LongWord`, unter `Layout64` für `Int64` bzw. `QWord`). Meldungen nennen
  deshalb den festen Typ: „LongInt“ statt „Integer“ (z. B. bei Error 26
  „Type mismatch“), unter `win64` „Int64“. Betroffene erwartete Ausgaben
  und Check-Tests (`check_test.go`: `x + 1` ergibt `LongInt`) werden
  angepasst und im Bericht genannt.
- **Was mitwandert** (alles, was heute `USize` bzw. `PtrDiff` ist, und was
  `Integer` liefert): `SizeOf`, `Ofs`, `MemAvail`, `MaxAvail`, Größen bei
  `GetMem`/`FreeMem`/`Move`/`FillChar`, Längen in `Strings`/`WideStrUtils`
  → `Cardinal`; `P - Q` → `Integer`; `MaxInt` = `High(Integer)`. Was heute
  `Integer` liefert (`Length`, `Pos`, `Ord` von Ganzzahlen, `Random`,
  Indizes …), wird unter `win64` 64 Bit breit. `Trunc`/`Round` liefern
  `Integer` statt `LongInt` (auf 32 Bit dasselbe).
- **Konstanten und gemischte Operanden:** Die Regeln aus Etappe 27 und
  dieser Etappe gelten für die tatsächlichen Typen; dadurch bleibt
  `Integer` mit `Cardinal` auf beiden Breiten `Int64`. Die Regel `Hex32`
  gilt im Zusammenhang mit `Cardinal` (bisher `USize`): `$FFFFFFFF` ist
  dort auf beiden Breiten 4294967295, sonst −1, auch in einem `Integer`
  unter `win64`.
- **Laufzeit:** `rtl/system.pas`, `crt.pas`, `dos.pas`, `strings.pas`,
  `widestrutils.pas`, `rtl/win32/windows.pas` und die Demos ersetzen
  `USize` durch `Cardinal`. Wo die Breite fest sein muss, steht
  `LongInt`/`LongWord`: Felder von Betriebssystem-Strukturen (WASI,
  Windows), Parameter und Ergebnisse von `external`-Routinen, die in C
  `int`/`unsigned`/`DWORD` sind, Dateiformate. Die Durchsicht der 68
  Stellen mit `Integer` in `rtl/system.pas` geschieht hier, auch wenn sie
  sich erst unter `win64` auswirkt. `TFileRec`/`TTextRec` und ihre
  Größen in `types` prüfen (Felder, die `Integer` sind, wachsen unter
  `Layout64`).
- **`external`:** Bei C-Funktionen entspricht `int` → `LongInt`,
  `unsigned`/`DWORD` → `LongWord`, `INT_PTR`/`SSIZE_T` → `Integer`,
  `UINT_PTR`/`SIZE_T` → `Cardinal`. Unter `win64` ist ein als `Integer`
  deklariertes Ergebnis einer C-Funktion, die `int` liefert, falsch (die
  obere Hälfte von `rax` ist undefiniert). In docs/abweichungen.md und
  docs/units.md deutlich nennen.
- **Folgen unter `win64`** (in docs/abweichungen.md): `Integer` rechnet
  modulo 2⁶⁴ statt 2³², `SizeOf(Integer)` = 8, Arrays aus `Integer`
  brauchen doppelt so viel Speicher, typisierte Dateien und `BlockRead`/
  `BlockWrite` mit `Integer` sind zwischen den Zielen nicht austauschbar
  (dafür `LongInt`), `div`/`mod` mit 64 Bit ist auf älteren CPUs
  langsamer.
- `testdata`, Demos, VS-Code-Erweiterung (`USize` raus, Test der
  Grammatik), README, CLAUDE.md und docs ohne `USize`; `testdata/usize`
  wird `testdata/cardinal`.
- Wertebereich von `QWord` passt nicht in `Basic.Lo`/`Hi` (`int64`):
  Prüfungen über eine Hilfe `types.InRange(t, v)` mit Sonderfall
  `KUInt64` statt direkter Vergleiche mit `Hi`.

**Konstanten:**

- Dezimale Literale von 9223372036854775808 bis 18446744073709551615 sind
  Konstanten vom Typ `QWord`; `types.Value` bekommt dafür eine Kennung
  `U64` (der Wert steht als Bitmuster in `Int`). Größer: Error 76
  („Constant out of range“) wie bisher bei zu großen Zahlen.
- Hex-Literale `$8000000000000000`..`$FFFFFFFFFFFFFFFF` bleiben `Int64`
  (negativ, wie Free Pascal), gelten aber im Zusammenhang mit `QWord`
  ohne Vorzeichen, genau wie die bestehende Regel `Hex32` für
  `$80000000`..`$FFFFFFFF` und `LongWord` (Kennung `Hex64`). So geht
  `Q := $FFFFFFFFFFFFFFFF` ohne Typumwandlung, anders als in Free Pascal.
- Konstantenausdrücke mit `QWord` rechnen ohne Vorzeichen
  (`div`, `mod`, `shr`, Vergleiche); Überlauf ergibt wie bei `Int64`
  Error 76.
- `High(QWord)` = 18446744073709551615, `Low(QWord)` = 0.

**Ausdrücke** (in die Tabelle der gemischten Operanden aus Etappe 27
einordnen):

| Operanden | Ergebnis |
| --- | --- |
| `QWord` mit `QWord`, `LongWord`, `Word`, `Byte` oder einer Konstante ≥ 0 | `QWord`, modulo 2⁶⁴; `div`/`mod`/`shr` ohne Vorzeichen |
| `QWord` mit einem Typ mit Vorzeichen (`ShortInt` … `Int64`) | `Int64` (dieselben Bits bei `+ - *`, `div`/`mod` mit Vorzeichen); es gibt keinen breiteren Typ. Wer ohne Vorzeichen rechnen will, wandelt mit `QWord(…)` um. |
| Vergleich `QWord` mit Typ mit Vorzeichen | mathematisch richtig (negativer Wert ist kleiner), nicht über die Bits |
| `QWord` mit `Real`/`Double`/`Single` | Gleitkomma; Umwandlung `QWord` → `f64` exakt gerundet |
| `QWord` → `Int64`/kleinere Typen und umgekehrt | Zuweisung wie zwischen den anderen Ganzzahltypen (Bits abschneiden bzw. erweitern, keine Prüfung, `{$R}` gibt es nicht) |

- `Ord`, `Succ`, `Pred`, `Inc`, `Dec`, `Odd`, `Abs` (ohne Wirkung), `for`
  mit `QWord`-Laufvariable (auch bis `High(QWord)` ohne Endlosschleife),
  `case` mit `QWord`-Selektor. Als Indextyp von Arrays und Basistyp von
  Mengen wie `Int64` nicht erlaubt. Teilbereiche mit Grenzen über
  `High(Int64)`: Error 76 (später möglich).
- `Write`/`WriteLn`, `Str`, `Val`, `Read`/`ReadLn` mit `QWord` (neue
  Laufzeitroutinen `_WriteQWord`, `_StrQWord`, `_ValQWord` in reinem
  Pascal über `DivUL`/`RemUL`).
- `external` und `stdcall`/`cdecl`-Rückrufe: `QWord` an der Grenze wie
  `Int64` (Error 909 bleibt für alles andere).

**Backends:**

- `wasip1`: `i64.div_u`, `rem_u`, `shr_u`, `lt_u` … (schon im IR),
  `f64.convert_i64_u`; `f64` → `QWord` gibt es nur über `Trunc`/`Round`
  (Ergebnis `Int64`), keine neue Umwandlung.
- `win32`: Hilfsroutinen für `DivUL`/`RemUL` (wie die vorhandenen für
  `Int64`, ohne Vorzeichen), Vergleiche ohne Vorzeichen über `edx:eax`
  (obere Hälfte ohne Vorzeichen), `QWord` → `f64` über `fild` und
  Korrektur um 2⁶⁴, wenn das oberste Bit gesetzt ist.

**Symbole und Unit `Windows`:**

- `MSWINDOWS` unter `win32` (und später `win64`), wie in Delphi und Free
  Pascal. Die Laufzeit unterscheidet danach `{$IFDEF MSWINDOWS}`
  (Windows allgemein) von `{$IFDEF WIN32}`/`{$IFDEF CPU32}` (nur 32 Bit).
- Unit `Windows`: zeigergroße Typen mit den Namen des Windows-SDK:
  `UINT_PTR`, `ULONG_PTR`, `SIZE_T` = `Cardinal`; `INT_PTR`, `LONG_PTR`
  = `Integer` (ohne `{$IFDEF}`). Darauf aufbauend
  `THandle`, `HWND`, `HINST`, `HMODULE`, `HICON`, `HCURSOR`, `HBRUSH`,
  `HMENU`, `HDC`, `HFONT`, `HGDIOBJ`, `HRSRC`, `HGLOBAL`, `WPARAM` =
  `UINT_PTR`; `LPARAM`, `LRESULT` = `LONG_PTR`; `UINT`, `DWORD` bleiben
  `LongWord`. Unter `win32` dieselben Typen wie bisher,
  die Demos laufen unverändert; neu `GetWindowLongPtrW`/
  `SetWindowLongPtrW` (unter `win32` die Einsprungpunkte
  `GetWindowLongW`/`SetWindowLongW`, die `…Ptr…`-Namen gibt es in der
  32-Bit-`user32.dll` nicht). `HInstance` in der System-Unit wird
  `Cardinal`. Alle C-`int`-Parameter und -Ergebnisse der Unit sind
  `LongInt` (heute schon: die Unit benutzt `Integer` nirgends).
- VS-Code-Erweiterung: `QWord`, `UInt64` als Typen hervorheben.

**Tests:** `testdata/etappe35` (beide Ziele, gleiche Ausgabe):
Literale (dezimal, hex, Grenzen, Error 76 bei 18446744073709551616 und
`Q := -1` als Konstante), Rechnen nahe `High(QWord)` und 2⁶³ (Überlauf
modulo 2⁶⁴, `div`/`mod`/`shr` großer Werte), gemischte Operanden und
Vergleiche (`QWord` gegen −1), Umwandlung nach `Double`
(`High(QWord)` → `1.8446744073709552E+0019`, 2⁶³ + 1 rundet), `Str`/`Val`/
`Read`, `for` bis `High(QWord)`, `case`, `SizeOf(LONG_PTR)` aus der Unit
`Windows` (nur `win32`), `SizeOf(Integer)`/`SizeOf(Cardinal)`/
`High(Cardinal)`, `SizeOf` und `MemAvail` als `Cardinal`, `$FFFFFFFF` in
`Cardinal` und in `Integer`, `external` mit `QWord` (wasip1:
`internal/wasmtest`; win32: kleine Test-DLL oder `kernel32`-Funktion mit
64-Bit-Wert, z. B. `GetTickCount64` geht erst ab Vista, daher
`QueryPerformanceFrequency` über einen Zeiger). Fehlertests für Indextyp
und Menge; Error 3 („Unknown identifier“) für `USize`. Check-Tests für
die Tabelle der gemischten Operanden. `TestLayout64CheckAndIR` erweitert:
`Integer` = `Int64`, `Cardinal` = `QWord`, `LongInt` bleibt 4 Byte,
`SizeOf`/`Ofs`/`MemAvail` sind `QWord`, `P - Q` ist `Int64`; die ganze
Laufzeit übersetzt mit `Layout64` bis zur IR. Alle bisherigen `testdata`
unter `wasip1` und `win32` unverändert (byte-gleiche Module bis auf
verschobene Zeilennummern der Laufzeit).

**Doku:** `docs/abweichungen.md` (Typen, Literale, gemischte Operanden,
Abweichung zu Free Pascal bei Hex-Literalen, `Integer`/`Cardinal` je
Ziel und Abweichung zu Delphi, Zeile 27 ohne `USize`), `docs/units.md`
(`Cardinal` statt `USize` überall, Unit `Windows`: neue Typen, Hinweis zu
C-`int`), PLAN.md „Typabbildung“ und „Größengrenzen“ (`MemAvail` …
`Cardinal`), CHANGELOG (**Inkompatibel:** `USize` entfällt).

**Fertig, wenn** (ohne `UInt64`, siehe unten): `QWord` und `UInt64` unter `wasip1` und `win32` mit
gleichen Ergebnissen laufen, `USize` nirgends mehr vorkommt, `Integer`/
`Cardinal` unter `Layout64` 64 Bit breit sind, die Unit `Windows`
mit den zeigergroßen Typen übersetzt, die Demos unverändert laufen und
alle Tests grün sind.

### Umgesetzt (Stand Dec 9, 2026)

**Entscheidung bei der Umsetzung:** `UInt64` als zweiter Name für `QWord`
entfällt (Vorgabe Dec 9, 2026); auch die VS-Code-Erweiterung hebt nur
`QWord` hervor.

**Typen:**

- `types.Integer` heißt `types.LongInt` („LongInt“), `types.UInt64` heißt
  `types.QWord` (`KQWord`, `Hi` = −1 als Bitmuster). `types.Layout` hat
  `Integer`/`Cardinal` statt `USize`/`PtrDiff`; `universe.go` trägt
  `Integer`, `Cardinal` je Layout ein, `MaxInt` = `High(Integer)`.
  `types.InRange` prüft Bereiche (QWord: jedes Bitmuster).
- Meldungen und `.sym`-Dateien nennen `LongInt` statt `Integer` (sechs
  `.sym`-Dateien, nur diese Umbenennung; `check_test.go`). Fehlertexte
  nennen keine Typnamen, `.err`-Dateien bleiben gleich.
- `Length`, `Pos`, `IOResult`, `ParamCount`, `Random(n)`, `Trunc`,
  `Round`, `P - Q` liefern `Integer`; `SizeOf`, `Ofs`, `MemAvail`,
  `MaxAvail` und Größen `Cardinal`. Die Laufzeit-Hilfen, die der Compiler
  mit 32-Bit-Werten aufruft (`_StrAssign`, `_StrCmp`, `_StrCopy`,
  `_StrDelete`, `_StrInsert`, `_SetRange`, `_IOResult`), haben feste
  `LongInt`-Parameter; der Code von `Val` legt `Code` als `Integer` an.
  `irTypeErrors` (Test) prüft unter `Layout64` Argumente, Ergebnisse und
  Zuweisungen der IR auf gleiche Werttypen.

**Konstanten:** `Value.U64` (jede Konstante vom Typ `QWord`, gesetzt in
`checker.record`) und `Value.Hex64`; `check.U64Value` liefert den Wert
im `QWord`-Zusammenhang, `foldIntOp` faltet `+ - *` mit den
mathematischen Werten (`math/big`) und Bereichsprüfung, `div`/`mod`/`shl`/
`shr` mit `QWord` ohne Vorzeichen; `compareConst` vergleicht mathematisch.
**Abweichend vom bisherigen Verhalten** sind Dezimalkonstanten über
`High(QWord)` Error 76 statt Real-Konstanten (wie im Plan).

**Ausdrücke:** `check.IntDomain` mit `QWord` (siehe Tabelle);
`ir.mixedCompare` vergleicht `QWord` mit einem Typ mit Vorzeichen über
`q < 0` (als `Int64`) plus Vergleich in `Int64`; `ir.ULToF` für `QWord`
→ `Double` (`f64.convert_i64_u`; `win32`: `fild` plus 2⁶⁴ als Single,
eine Rundung); `case` mit `Int64`/`QWord` (**über den Plan hinaus** auch
`Int64`: sonst übersetzt unter `Layout64` schon `rtl/system.pas` nicht, weil
`case` mit `Integer` dort `Int64` ist; der Fehlertest
`etappe17/fehler/fall` entfällt). Marken im `QWord`-Zusammenhang über
`U64Value` (`$FFFFFFFF` = 4294967295).

**Laufzeit:** `_StrQWord`, `_WriteQWord`, `_ValQWord`, `_ReadQWord` in
`rtl/qword.inc`, eingebunden mit `{$I}` hinter dem letzten `end;` vor dem
Hauptteil von `system.pas` (zeilenneutral). `win32`: `$divu64`/`$remu64`
(`emitDivMod64` ohne Vorzeichenbehandlung). Alle `{$IFDEF WIN32}` der
Laufzeit (`system.pas`, `dos.pas`) sind `{$IFDEF MSWINDOWS}`; die Trennung
in 32-Bit-Spezifisches folgt mit `win64` (Etappe 36).

**Unit `Windows`:** `UINT_PTR`, `ULONG_PTR`, `SIZE_T` = `Cardinal`;
`INT_PTR`, `LONG_PTR` = `Integer`; Handles, `WPARAM` = `UINT_PTR`;
`LPARAM`, `LRESULT` = `LONG_PTR`; `GetWindowLongPtrW`/`SetWindowLongPtrW`
(unter `CPU32` die Einsprungpunkte ohne `Ptr`). `HInstance` ist
`Cardinal`.

**Tests:** `testdata/etappe35` (`qword`, `qword_read`, `extern_qword`
nur `wasip1`, Fehler `index`, `menge`, `negativ`, `teilbereich`,
`usize`, `zugross`), `testdata/win32/qword_win` (`SizeOf(LONG_PTR)`,
`QueryPerformanceFrequency`/`Counter` mit `var QWord`,
`GetWindowLongPtrW`), `testdata/cardinal` (vorher `usize`),
Check-Tests der gemischten Operanden, `TestLayout64CheckAndIR`
(`compiler/layout64_test.go`, vorher `usize_test.go`) mit `Integer` =
`Int64`, `Cardinal` = `QWord`, `MaxInt`, `P - Q`, `High(Cardinal)` und
breiterem Programm samt `irTypeErrors`, `TestTargetDefines` mit
`MSWINDOWS`. Ausgaben unter `wasip1` und `win32` gleich (auch `-noopt`).

**Vergleich mit Etappe 34 (`ce1b845`):** Alle 362 Module aus `testdata`
und Demos (beide Ziele) sind mit `-nolines` byte-gleich. Mit
Zeilentabelle steht `qword.inc` zusätzlich in der Dateitabelle von
`tpwa.lines` bzw. der Namentabelle (10 Byte, danach verschobene
Dateiindizes), weil der Compiler für jede deklarierte Routine die Datei
einträgt, auch wenn ihr Code nicht erreicht wird.

**Offen für Etappe 36:** Mengen mit 64-Bit-Elementen (`[1..I]`,
`I in [..]` mit `Integer` unter `Layout64`, heute Error 26),
weitere Breitenfragen beim Übersetzen aller `testdata` für `win64`
(`TestLowerWin64`).

### Etappe 36: `win64` – Gerüst, Laufzeit für 64 Bit, Encoder, PE32+, erstes `.exe` ✅

**Erledigt (Dec 9, 2026).**

- **Ziel und Symbole:** `compiler.TargetWin64 = 2` (`types.Layout64`),
  Symbole `MSWINDOWS`, `WIN64`, `CPU64`, `CPUX64`, `CPUX86_64` (ohne
  `WIN32`/`CPUX86`). CLI `pascal build`/`check -target win64` (`-o a.exe`
  ohne `-target` bleibt `win32`; `pascal run` lehnt `win64` ab),
  `pascal serve`/`compilereq` nimmt `"target": "win64"`. `library` unter
  `win64` ist Error 902.
- **Laufzeit für 64 Bit:** `rtl/win32/` → `rtl/windows/` (`windows.pas`,
  `pcpos.inc`), in `rtl/rtl.go` und `loadUnits` für beide Windows-Ziele.
  In `rtl/system.pas`: `_TFileRec`/`_TTextRec` mit `Handle: Integer`
  (und `Access: Integer`, damit `Handle`/`Mode`/`Name` auf 32 und 64 Bit
  an denselben Offsets liegen; `Layout64.FileRecSize = 288`,
  `TextRecSize = 560`; 32-Bit-Layout unverändert), Windows-API-Handles als
  `Integer`, `SetFilePointer.DistanceHigh` als `Cardinal`, `WriteFile`/
  `ReadFile`-Länge als `LongWord` (passend zu `DWORD` in `windows.pas`),
  `_MemGrow` liefert `Integer`, `HeapReserve = $100000000` (4 GB) und
  `MaxHeapAddr = $7FFFFFFF0000` unter `CPU64`, `_RtNames`-Kopf (56 Byte
  mit 8-Byte-Zeigern) und `pcpos.inc` (`PLongWord` für 32-Bit-Offsets,
  64-Bit-`CONTEXT`-Offsets `$F8`/`$A0`/`$98`) mit `{$IFDEF CPU64}`.
- **64-Bit-Lücken aus Etappe 35 geschlossen:** `check.boundaryKind` nutzt
  `'I'` für Zeiger/Adressen unter `Layout64`; Mengen mit 64-Bit-Ganzzahlen
  (`I in S`, `[lo..hi]`, `Include`/`Exclude`, `for i in s` und `for w in str`
  mit `UTF8Next`) in `check/expr.go`, `ir/lower.go`, `ir/lower_expr.go`,
  `ir/lower_builtin.go` behoben. `ir.Options.Win32` → `Options.Windows`.
- **`compiler/internal/native`:** gemeinsamer Code-Puffer `Buf` (Marken,
  Fixups, Relaxation, `Reserve`/`Keep`/`FillReserve`), `BlockOrder`/
  `RotateLoops`/`Reachable`/`OnlyMarks` und `TempCounts`/`ForwardTemps`.
  `x86` stützt sich komplett darauf; alle 378 `win32`-`.exe`-Dateien aus
  `testdata` (mit und ohne `-noopt`) sind byte-gleich zum Stand vor der
  Etappe.
- **`obj` und `pe`:** `obj.Abs64`, `obj.RVA32`, `obj.Import.Ordinal`;
  `pe.Write` mit `Options.PE64` (PE32+, Magic `0x20B`, Machine `0x8664`,
  `ImageBase64 = 0x140000000`, `FirstSectionVA64 = 0x140001000`, OS/Subsys
  6.1, 64-Bit-Stack/Heap, 8-Byte-IAT/ILT mit Ordinal-Bit 63, `.pdata` im
  Verzeichnis `IMAGE_DIRECTORY_ENTRY_EXCEPTION` samt Sortierprüfung,
  `.rsrc`).
- **`compiler/internal/amd64`:** vollständiger Encoder (`asm.go`,
  `RAX`–`R15`, `XMM0`–`XMM15`, REX, ModRM/SIB, `[rip+disp32]` mit
  `immBytes`-Korrektur, 8/16/32/64 Bit, `movzx`/`movsx`/`movsxd`, ALU,
  `imul`/`mul`/`div`/`idiv`, `cdq`/`cqo`, Shifts, `setcc`/`cmovcc`,
  `jmp`/`jcc`/`call`, SSE2 inkl. 64-Bit-Konvertierungen) mit über 120
  tabellengetriebenen Tests (`asm_test.go`, plus optionaler `objdump`-Gegenprobe).
  Teilmengen-Codegenerator (`gen.go`, `unwind.go`): `i32`/`i64`-Arithmetik
  und Vergleiche, CFG, Microsoft-x64-Aufrufe (fester Ausgabebereich ab
  `[rsp+0]`, 32-Byte-Schattenbereich, 16-Byte-Ausrichtung, volle Register
  beim Aufruf, Erweiterung beim Empfang), `rbp`-Frame mit kanonischem
  Prolog/Epilog und lückenlosem `.pdata`/`.xdata` (inkl. Hilfsroutinen
  `$memmove`/`$memset` mit gesicherten `rsi`/`rdi` und Import-Thunks),
  Static Links, Stackprüfung und 4-KB-Proben, `Trap` vorläufig über
  `ExitProcess`; alles andere meldet Error 902 („ab Etappe 37“).
- **Tests:** `TestLowerWin64` (alle `testdata` für `win64` bis IR +
  `irTypeErrors`, ohne die 3 ausdrücklichen 32-Bit-Tests `integer_longint`,
  `longword`, `adressen`), `TestLayout64CheckAndIR` und `TestFileRecSizes`
  auch mit `WIN64`, `TestTargetDefines`, `TestWritePE64`/`TestCheckPDataErrors`,
  `TestEncode`/`TestLabelsAndRipRel`/`TestEncodeObjdump`,
  `compiler/etappe36_test.go`, `ExampleCompile_win64`, CLI- und
  `compilereq`-Tests, `TestCompileWin64` und `TestProgramsWin64` mit
  `testdata/win64/erstes.pas` (Schleife, `if`, `WriteLn`, `Halt(3)`) und
  `testdata/win64/teilmenge.pas` (6 Argumente, Static Links, indirekter
  Aufruf, 32-KB-Frame mit Stack-Proben, `Copy`/`Fill`, `Int64`/`QWord`) –
  nativ auf Windows amd64 mit und ohne `-noopt` bestanden.

### Etappe 37: `win64` – vollständiger Codegenerator mit Optimierungen ✅

**Erledigt (Dec 9, 2026).** Alle Programme mit `*.out` liefern unter
`win64` dieselbe Ausgabe wie unter `wasip1` (mit `name.win64.out`, wo die
Breite von `Integer` sie ändert), mit und ohne `-noopt`; auch die
Laufzeitfehler mit Stelle stimmen schon.

- **Codegenerator (`compiler/internal/amd64`)**, aufgebaut wie `x86`:
  `gen.go` (Ablage, Prolog/Epilog, Abbrüche, Namen- und Stellentabelle,
  Zusammensetzen), `vstack.go` (Wertestapel: Konstante, Code-Adresse,
  Speicheroperand oder Register; `rax`, `rcx`, `rdx`, `r8`–`r11` und
  `xmm0`–`xmm5`, Auslagern in 8-Byte-Slots), `expr.go` (Ganzzahlen mit 32
  und 64 Bit, Adressen, SSE2, Mengenvergleiche), `instr.go` (Anweisungen,
  Aufrufe, `Copy`/`Fill`, Mengen, Rechnen im Speicher), `cache.go`,
  `divconst.go`, `runtime.go`. Gesicherte Register bleiben unberührt
  (Registervariablen erst in Etappe 40).
- **Werte:** Ein `I32` im Register gilt nur in den unteren 32 Bit;
  `ExtS64` ist `movsxd`, `ExtU64` `mov r32, r32` und entfällt nach einem
  Laden mit 32 Bit oder weniger (bei `Byte`/`Word` auch `ExtS64`), `WrapL`
  ändert nur den Typ. Konstanten: 0 mit `xor r32, r32`, bis 32 Bit mit
  `mov r32, imm32`, mit Vorzeichen aus 32 Bit, Adressen in `.data` mit
  `lea [rip+…]`, sonst `mov r64, imm64`; 64-Bit-Operanden nur als `imm32`.
- **Aufrufe:** Microsoft x64 auch intern. Argumente ab dem fünften kommen
  beim Auswerten sofort in den festen Ausgabebereich `[rsp+8i]`, die
  ersten vier werden (mit Optimierung) gleich im Argumentregister
  berechnet (`gen.prefer`/`xprefer`), dann festgehalten; alles übrige wird
  vor dem Aufruf ausgelagert. Indirekte Aufrufe mit `call [m]` oder
  `call r`. Bei `cdecl` steht ein Gleitkommaargument zusätzlich im
  Ganzzahlregister (variable Argumentlisten in C). Ergebnisse in `rax` bzw.
  `xmm0`; an der Grenze (`stdcall`/`cdecl`) `Single` als `float` (Prolog
  und Ergebnis mit `cvtss2sd`/`cvtsd2ss`) und `Comp` als `Int64` im
  Ganzzahlregister. Der Prolog legt die Registerparameter in ihre
  Heimplätze ab `[rbp+16]`; `Single`/`Comp` ohne Grenze kommen als
  `Double` und werden in einen eigenen Platz umgewandelt.
- **Gleitkomma mit SSE2** (kein x87): `cvtsi2sd`/`cvttsd2si` mit 32 und 64
  Bit, `QWord` → `Double` über Halbieren mit Rundungsbit, `Trunc`/`Round`
  mit Prüfung auf den kleinsten Wert (207), `Comp` speichern mit
  `cvtsd2si` (zur geraden, außerhalb `$8000000000000000`), `Int`/`Frac`
  (`TruncF`) ohne SSE4.1 über `cvttsd2si` mit Vorzeichen, ab 2⁵² und NaN
  unverändert; Vergleiche mit `ucomisd` wie unter WASM (NaN nur bei `<>`
  wahr). Mengen mit 128-Bit-Befehlen wie `x86`.
- **Neuer IR-Befehl `FToIntL`:** `Trunc`/`Round` mit 64-Bit-`Integer`
  schneiden jetzt ab und brechen außerhalb des Bereichs mit 207 ab
  (bisher `FToL`, das rundet); unter `wasip1` `i64.trunc_f64_s`. Dazu der
  fehlende Name `ultof` in `opNames`.
- **Division:** `idiv`/`div` mit 32 und 64 Bit; `x div -1` als `neg` mit
  Prüfung auf Überlauf (`Low(Int64) div -1` und `Low(LongInt) div -1` →
  207 wie unter `wasip1`; im Plan stand irrtümlich 200), `x mod -1` = 0.
  Durch Konstanten wie `x86` (Zweierpotenzen, magische Zahlen nach
  Hacker's Delight), jetzt auch mit 64 Bit (`magicS`/`magicU` mit Breite,
  mit `imul`/`mul` 64 Bit und `rdx`; mit Vorzeichen für Divisoren aus 32
  Bit, ohne für Divisoren bis 2³¹ und Zweierpotenzen; Masken über 32 Bit
  über ein Register bzw. `mov r32, r32`).
- **Laufzeitfehler** wie `win32` nach Etappe 34: `ir.Trap` ist
  `mov ecx, Nummer; call _ErrorTrap; ud2` (ohne Laufzeit `ExitProcess`),
  `CodeVar` mit `and ecx, $FFFF`; `SetPos` als `mov dword [rip+_RtPos],
  imm32`; Tabelle der Code-Adressen und Namentabelle mit dem 64-Bit-Kopf
  aus Etappe 36 in `.rdata` (`_RtNames` mit `obj.Abs64`). Stapelüberlauf:
  Grenze löschen, Stelle der Routine vormerken, `_ErrorTrap(202)`.
- **Hilfsroutinen** `$memmove` und `$memset` als Blattroutinen ohne
  Stackzugriff (`rsi`/`rdi` in `r10`/`r11` gesichert), damit bei einem
  Abbruch die Rücksprungadresse an `[rsp]` steht (Eintrag −2 der Tabelle);
  ihr `.pdata`-Eintrag hat keine Unwind-Codes.
- **Optimierungen (nur ohne `-noopt`):** aus Etappe 33 kurze Sprünge,
  Prolog mit kurzem `sub`, Blockreihenfolge mit Schleifentiefe (über
  `native.BlockOrder`, auch das Rotieren der Schleifen), gemeinsame
  Abbrüche, Array-Elemente mit Index per `shl`/`lea` im Register und
  Basis, Untergrenze und Versatz im Operanden (`[rip+…]` lässt keinen
  Index zu, die Basis kommt per `lea` dazu; SIB nicht, wie geplant),
  `shl`/`lea` statt `imul`, `test r, r`, Rechnen im Speicher über Adressen
  (auch 8 Byte), Weiterreichen von Aufrufergebnissen (auch `xmm0`), `xor`
  für 0; aus Etappe 34 Werte im Block (32 und 64 Bit, `Double`),
  `cmp [m], imm` (auch `qword`), Division durch Konstanten. Dazu `cmp` +
  `jcc` direkt in `Branch` (auch mit `EqzL`) und `Copy`/`Fill` mit fester
  Länge bis 64 Byte als `mov`/`movdqu` (erst alle Teile laden, dann
  speichern; überlappende Teile am Ende; `Fill` nur mit konstantem Byte).
- **Messung** (`testdata/bench`, WSL, beste von drei Läufen, gleiche
  Ausgaben): `bubble` 0,21 s (win32 0,31 s), `fib` 0,20 s (0,62 s),
  `real` 0,34 s (1,11 s), `sieb` 0,48 s (0,79 s), `strings` 0,68 s
  (1,77 s). `.text` ist rund 15 % größer als unter `win32` (REX-Präfixe,
  längere Konstanten; `testdata/win64/size.golden`).
- **Tests:** `TestCompileWin64` über alle Programme mit `*.out`, mit und
  ohne `NoOptimize`; `TestProgramsWin64` und `TestProgramsWin64NoOpt` über
  alle `testdata` (Eingabe und Argumente wie `win32`, `win64Skip` mit
  denselben Gründen wie `win32Skip`: Pfade, `ParamStr(0)`, Umgebung,
  Test-Importe des Hosts, Zielsymbol). `name.win64.out` hat Vorrang:
  `cardinal/cardinal`, `etappe4/typen`, `etappe5/records`,
  `etappe5/adressen`, `etappe22/figuren`, `etappe22/mischung`,
  `etappe29/aufzaehlung`, `etappe33/forkonst`, `etappe35/qword`
  (`SizeOf`, `MaxInt`, `High(Cardinal)`, `CPU32`). Auf `LongInt`
  umgestellt (Ausgabe unter `wasip1`/`win32` unverändert):
  `etappe33/mult` (32-Bit-Überlauf), `etappe6/typdatei`,
  `etappe11/filemode`, `etappe22a/textbuf` (Dateien aus `LongInt`).
  Angepasst: `etappe27/integer_longint` (prüft mit dem Typ `TGleich`, der
  auf 32-Bit-Zielen `LongInt` und unter `CPU64` `Int64` ist, also jeweils
  mit `Integer` identisch; `LongInt` selbst bleibt 32 Bit), `etappe27/longword` (`C: LongWord`
  statt `Cardinal`), `etappe5/adressen` (`Integer(p)` statt
  `LongInt(p)`), `etappe5/heap203` (`GetMem` mit `High(Cardinal)` statt
  `$FFFF0000`, der unter `win64` gelingt), `etappe32/zuviel` (unter
  `CPU64` `High(Cardinal)` als heapmin). `TestLowerWin64` übersetzt damit
  alle Programme. Neu unter `testdata/win64`: `grenzen` (`Int64`/`QWord`
  an den Grenzen, Schieben um 63/64, `div`/`mod` durch alle kleinen
  Konstanten, `Low(Int64) div -1` → 207), `gleitkomma` (Umwandlungen,
  `Single`, `Comp`, `Int`/`Frac`, `Trunc` über 2⁶³ → 207), `argumente`
  (Rekursion mit sechs gemischten Argumenten, 13 Argumente, prozeduraler
  Wert, drei Ebenen mit Static Link), `adressen` (Daten über 4 GB, 600-MB-
  Block, `P - Q`, `Int64(Pointer)`, `Copy`/`Fill` 1..63 Byte und
  überlappend). `TestCodeSizeWin64` mit `testdata/win64/size.golden`
  (ohne `demos/notepad.pas` bis Etappe 38). Encoder-Tests für `orpd`,
  `movapd`, `andpd`/`xorpd`, `cvtsd2ss`/`cvtss2sd`, `pcmpeqb`, `pmovmskb`,
  `cvtsi2sd` aus dem Speicher, `ucomisd [m]`, `movdqu` mit Index,
  `call [m]`/`call r11`, `mul`/`imul` 32 Bit, `sbb`, `lea` mit Faktor 8,
  Schieben, `std`/`cld` (mit `objdump`-Gegenprobe);
  `TestDivConst32`/`TestDivConst64` rechnen die Befehlsfolgen der
  Division durch Konstanten nach (64 Bit gegen `bits.Mul64`).
  `TestWin64SubsetErrors` (Error 902 „ab Etappe 37“) entfällt.

**Offen für Etappe 38/39 (Stand Etappe 37):** Ausnahmen der CPU (Vectored Exception
Handler, `SetThreadStackGuarantee`) und die Prüfung der Fehlerstellen
(`TestPCTable` für `win64`); `demos/notepad.pas` übersetzt unter `win64`
noch nicht (Error 61 bei einer Typumwandlung, Unit `Windows`).

### Etappe 38: `win64` – Windows-Schicht der Laufzeit, DLLs, Rückrufe, Unit `Windows` ✅

**Erledigt (Dec 9, 2026).** Alle Windows-Tests laufen unter `win32` und
`win64` mit derselben Ausgabe (bis auf die Breite zeigergroßer Typen in
`name.win64.out`); beide Demos laufen als 32- und 64-Bit-Programme aus
demselben Quelltext. Die Windows-Schicht der Laufzeit (Dateien,
Verzeichnisse, Uhr, Argumente, Umgebung, Heap über `VirtualAlloc`), DLLs,
Rückrufe, GUI-Programme und Ressourcen in PE32+ brauchten unter `win64`
keine Änderung mehr: Das hatten die Etappen 35–37 schon geleistet.

- **Konsolenausgabe über `WriteConsoleW`** (Entscheidung dieser Etappe,
  gilt für `win32` und `win64`): `SysWrite` prüft für Handle 1 und 2 mit
  `GetConsoleMode`, ob es eine Konsole ist (je Aufruf, damit ein
  `SetStdHandle` wirkt), wandelt dann UTF-8 in Stücken bis 1020 Byte mit
  `MultiByteToWideChar` nach UTF-16 und schreibt mit `WriteConsoleW`;
  Dateien und Pipes gehen weiter über `WriteFile`. Eine am Ende
  unvollständige UTF-8-Folge wartet je Handle in `ConPend` auf den
  nächsten Aufruf und zählt schon als geschrieben. Damit hängt die
  Ausgabe nicht mehr von der Codepage ab, und die Konsole von Windows 7
  (die nach `WriteFile` bei Codepage 65001 Zeichen statt Bytes meldet)
  kann keine Wiederholung mehr auslösen. Code in `rtl/windows/console.inc`,
  per `{$I}` auf einer vorher leeren Zeile von `system.pas` (Zeilen
  unverändert). Jedes Programm mit Konsolenausgabe wird dadurch rund 1 KB
  größer (`size.golden` beider Ziele neu geschrieben).
- **Unit `Windows`:** `INVALID_HANDLE_VALUE` ist `THandle(-1)` statt
  `$FFFFFFFF` (als `LongInt` −1; der Vergleich mit einem 64-Bit-Handle
  war unter `win64` immer falsch). Die Strukturen stimmen mit dem SDK
  überein (Größen und Versätze getestet); `{$IFDEF WIN64}` war über
  `GetWindowLongPtrW`/`SetWindowLongPtrW` aus Etappe 35 hinaus nicht
  nötig.
- **Typprüfung:** Unter `win64` lässt sich eine ganzzahlige Konstante mit
  4 Byte in einen Zeiger umwandeln (`Pointer($12345678)`, wie Delphi;
  erweitert wie nach `Int64`), Variablen nicht (Error 61 bleibt).
- **Demos:** `notepad` mit `LPARAM(WBuf)` statt `LongInt(WBuf)` (der
  Fehler 61 aus Etappe 37), Kopfkommentare beider Demos mit dem Aufruf für
  `win64`. Geprüft per Fensterabfrage (`FindWindowW`, `WM_GETTEXT` über
  Prozessgrenzen, `WM_COMMAND` „Speichern“): Fenster, Titel, Laden einer
  UTF-8-Datei, Speichern mit CRLF, `WM_CLOSE` unter `win32` und `win64`
  (Windows 11 über WSL). Windows 7 nur von Hand.
- **Tests:** `testdata/win32` heißt jetzt `testdata/windows` und läuft
  unter beiden Windows-Zielen; die Harness wählt Programme über
  `forTarget` (`windows/` für beide Windows-Ziele, `win64/` nur `win64`,
  Namen auf `_win32`/`_win64` nur für dieses Ziel; Feld `harness.target`
  statt `win32`/`win64`). Umbenannt: `heapreserve` → `heapreserve_win32`,
  `fehler_library` → `fehler_library_win32` (dazu `_win64` mit „library
  under win64“); `ressourcen` fragt `MSWINDOWS` statt `WIN32` ab; Pfade in
  den `.err` auf `windows/`. `qword_win.win64.out` (Größen 8, `High` von
  `Cardinal`/`Low(Integer)`). Neu: `windows/konsole` (eigener
  Bildschirmpuffer per `CreateConsoleScreenBuffer` und `SetStdHandle`,
  Codepage 850, eine UTF-8-Folge über zwei `Write` verteilt, über 1020
  Byte am Stück, Rücklesen mit `ReadConsoleOutputCharacterW`; mit der
  alten Laufzeit kommen die Umlaute falsch an), `windows/strukturen`
  (Größen und Versätze gegen die SDK-Werte, `INVALID_HANDLE_VALUE`),
  `windows/rueckruf_neun` (`CopyFileExW` ruft eine Routine mit neun
  Argumenten, vier davon `Int64`, unter `win64` ab dem fünften über den
  Stapel), `windows/heapreserve_win64` (Reserve von 16 GB),
  `win64/zeiger_longint.err` (Error 61). `TestErrorsWin64` (auch für
  `win64/`), `TestCodeSizeWin64` jetzt mit `demos/notepad.pas`.

**Offen für Etappe 39:** Ausnahmen der CPU (Vectored Exception Handler,
`SetThreadStackGuarantee`) und die Prüfung der Fehlerstellen
(`TestPCTable` für `win64`). `win64Skip` enthält dieselben Gründe wie
`win32Skip`, die nicht am Codegenerator hängen (Pfade, `ParamStr(0)`,
Umgebung, Test-Importe des Hosts, Zielsymbol); sie bleiben.

### Etappe 39: `win64` – Laufzeitfehler, Exit-Prozeduren, Werkzeuge ✅

**Erledigt (Dec 9, 2026).** Laufzeitfehler unter `win64` melden Datei,
Zeile und Routine wie unter `win32`, auch bei Ausnahmen der CPU, mit und
ohne `-noopt`, ohne Stelle mit `-nolines`. Stellen, `_RtPos`, die Tabelle
der Code-Adressen und `ir.Trap` über `_ErrorTrap` kamen schon aus Etappe
37; diese Etappe bringt die Ausnahmebehandlung und die Tests. Version
0.12.0 (Etappen 36–39).

- **Vectored Exception Handler** (`rtl/windows/veh.inc`, per `{$I}` an das
  Ende von `ExceptionFilter`, Aufruf `InitVectored` auf der Zeile von
  `SetUnhandledExceptionFilter`; Zeilen von `system.pas` unverändert): Den
  Bereich des eigenen Codes liest `InitVectored` aus den PE-Köpfen des
  Programms (Abschnitt mit `IMAGE_SCN_CNT_CODE`, unabhängig von der
  Namentabelle, also auch mit `-nolines`). Ein Fehler (Schweregrad 3)
  mit `ExceptionAddress` darin geht sofort an `ExceptionFilter` (200, 202,
  216 mit der Stelle über die Code-Adresse); alles andere gibt der Handler
  weiter. Dazu `SetThreadStackGuarantee(32 KB)`. Beide Funktionen über
  `GetProcAddress`, daher für **beide** Windows-Ziele (das Problem der
  verschluckten Ausnahmen in Kernel-Rückrufen betrifft unter 64-Bit-Windows
  7 auch 32-Bit-Programme); unter Windows 2000 bleibt es beim Filter.
  `SetUnhandledExceptionFilter` bleibt für Ausnahmen in fremdem Code, die
  niemand fängt (216 an der vor dem Aufruf vorgemerkten Stelle).
  Jedes Programm wird dadurch unter `win32` 564 Byte, unter `win64` 700
  Byte größer (`size.golden` beider Ziele neu).
- **Unwind-Daten:** Jede Routine, Hilfsroutine und jeder Sprung zu einem
  Import hatte schon seit Etappe 36/37 einen `.pdata`-Eintrag; neu ist
  `TestUnwindWin64`, der für jeden Eintrag Prolog und Unwind-Codes
  gegeneinander prüft (`push rbp`, `mov rbp, rsp`, `sub rsp, n` gegen
  `UWOP_PUSH_NONVOL`, `UWOP_SET_FPREG`, `UWOP_ALLOC_SMALL/LARGE` an den
  Befehlsenden, Länge des Prologs, Epilog `lea rsp, [rbp+0]; pop rbp;
  ret`; Einträge ohne Codes beginnen nicht mit `push rbp`), mit Frames
  über 4 KB und über 512 KB, mit und ohne Optimierung; ein verfälschter
  Code fällt auf. Die Abwicklung selbst prüft `windows/ausnahme_dll`
  (Fehler in `ntdll` fünf Pascal-Frames tief bis zum Filter).
- **Tests:** `etappe39/div0_int64`, `etappe39/mod0_qword` (mit
  Exit-Prozedur), `etappe39/rekursion202` (Frames über 4 KB) auf allen
  Zielen; `windows/ausnahme_dll` (`lstrlenW` fängt selbst, `RtlMoveMemory`
  mit `nil` → 216 an der Aufrufstelle, Exit-Prozedur),
  `windows/paint_fehler` (Division durch 0 in `WM_PAINT`, erzwungen mit
  `RedrawWindow(RDW_INTERNALPAINT or RDW_UPDATENOW)` an einem Fenster
  außerhalb des Bildschirms), `windows/vectored` (ein eigener Filter wird
  bei einer Zugriffsverletzung im eigenen Code nicht mehr gerufen; Reserve
  32768; mit der alten Laufzeit schlägt der Test fehl),
  `windows/halt_rueckruf` (`Halt(5)` in einer Fensterprozedur, Exit-
  Prozedur, `ErrorAddr = nil`). `TestPCTableWin64` (Kopf mit
  8-Byte-Zeigern, Befehlsanfänge mit `objdump`), `TestNoLinesWin64` (60
  Programme mit Laufzeitfehler, Ausgabe ohne „ at …“), `TestWin32NoLines`
  auch für `win64`. Unter Windows 11 (WSL) verhalten sich `win32` und
  `win64` gleich; Windows 7 nur von Hand.
- **Werkzeuge und Doku:** README (Ziel `win64`, Voraussetzungen),
  `pascal serve`-Hilfe und `compilereq` (`exe` auch bei `win64`),
  docs/abweichungen.md (Zeilen „Ziel `win64`“ und Laufzeitfehler),
  PLAN.md „Architektur“ (drei Backends, `amd64`, `native`), CHANGELOG
  0.12.0, VS-Code-Erweiterung 0.12.0. Die Erweiterung hat keine Aufgaben
  (nur Syntax, Faltung und Formatierer), ein Ziel `win64` gab es dort
  nicht einzutragen.

**Nicht erreicht:** `win64Skip` ist nicht leer. Die neun Einträge sind
dieselben wie in `win32Skip` und hängen nicht am Codegenerator: native
Pfade statt des virtuellen Wurzelverzeichnisses (3), `ParamStr(0)` als
voller Pfad, Umgebungsvariablen von Windows, Test-Importe des Hosts (3)
und das Zielsymbol `WASIP1`.

### Etappe 40: `win64` – Registervariablen und weitere Geschwindigkeitsoptimierungen ✅

**Erledigt (Dec 10, 2026).** Baut auf `f68913d` (0.12.0) auf. Alle Tests
auf `wasip1`, `win32` und `win64` grün, auch mit `-noopt`; Ausgaben und
Fehlerstellen unverändert. `bubble` und `sieb` sind unter `win64` um 59 %
bzw. 83 % schneller, `fib` nur um 4 % (Ziel 20 % nicht erreicht, siehe
unten); kein Benchmark langsamer, `.text` von `notepad.exe` unter `win64`
4,7 % kleiner.

- **Teil 1, Registervariablen (`amd64/regvar.go`):** bis zu sieben
  Ganzzahl-, Zeiger- und prozedurale Variablen in `rbx`, `rsi`, `rdi`,
  `r12`–`r15`, bis zu zehn `Double` in `xmm6`–`xmm15`; Auswahl mit
  `analysis.Regs.CandidatesAll` (wie `Candidates`, aber alle skalaren
  Ganzzahltypen mit 1, 2, 4 und 8 Byte; `Byte`/`ShortInt`/`Word`/…
  erweitert im Register, nach jedem Schreiben neu erweitert; nicht
  `Single`/`Comp`), ohne weitergereichte Aufrufergebnisse. Im Wertestapel
  ist eine Registervariable der Ort `lRVar` (nur lesen: `readReg`/`readX`
  geben das Register selbst, `toReg`/`toX` kopieren). Muster: `inc`/`dec`/
  `add`/`sub`/`and`/`or`/`xor`/`imul` direkt im Register (`rmwReg`,
  `rmwRegX` mit `addsd` … auch `x := e + x`), `x := y ± c` als `lea`
  (`leaReg`), `imul r, x, imm` bzw. `lea r, [x+x*2]` aus einer
  Registervariable (`mulConstFrom`), `movsxd`/`mov r32` aus dem Register,
  Index im Register als `[base+reg*s+disp]`, `cmp reg, imm`. „Werte im
  Block“ (`cache.go`) lässt Registervariablen aus (immer gültig).
  Übernahme im Prolog: Parameter 0–3 aus `rcx`/`rdx`/`r8`/`r9` bzw.
  `xmm0`–`xmm3` (ihr Heimplatz bleibt unbeschrieben), weitere von ihrem
  Platz auf dem Stapel, im Hauptprogramm globale Variablen aus ihrem
  Platz.
- **Sichern ohne `push`:** `mov [rbp-k], r` bzw. `movapd [rbp-k], xmm`
  direkt nach `sub rsp, n`, oben im Frame (vor Stackprüfung und Proben,
  damit der Prolog der Unwind-Daten zusammenhängt); der Epilog lädt sie vor
  `lea rsp, [rbp+0]` zurück. **Abweichend vom Plan:** Die Versätze von
  `UWOP_SAVE_NONVOL`/`UWOP_SAVE_XMM128` sind vorzeichenlos und zählen vom
  Establisher Frame, mit `rbp` als Frame-Register (Versatz 0) also ab
  `rbp` aufwärts; Plätze unter `rbp` lassen sich so nicht beschreiben.
  Routinen mit Sicherungen haben deshalb **kein Frame-Register**
  (`UWOP_SET_FPREG` entfällt), die Versätze zählen ab `rsp` nach
  `sub rsp, n` (Frame plus Platz); ohne Sicherungen bleibt alles wie in
  Etappe 39. Die Stellen über Code-Adressen und `FaultPos` brauchen nur
  `rbp`, nicht die Unwind-Daten. `movapd` statt `movaps` (der Encoder hat
  nur die Form mit `66`, ein Byte länger). `TestUnwindWin64` prüft die
  neuen Codes und Prologe mit allen 17 Sicherungen (`regs.pas`).
- **Teil 2, Stellen bei Division (`ir.PlacePos`, alle Ziele):**
  `safeDivisor`: Konstante ≠ 0, mit Vorzeichen auch ≠ −1, braucht keine
  Stelle (`exprNeedsPos`, `needsRtPos`). Neue Option
  `PosOptions.InlineDiv64` (`compiler.go`: nur `win64`): `DivL`/`RemL`/
  `DivUL`/`RemUL` wie die 32-Bit-Division. Unter `bubble` fällt
  `mov dword [_RtPos], 2` vor `Seed mod 100000` weg.
- **Teil 3, seltene Blöcke (`native.BlockOrder`, `win32` und `win64`):**
  `native.Rare` (Abschluss `Trap` oder `Unreachable`); ein seltener
  Nachfolger eines `Branch` wird nie Durchfallweg, seltene Blöcke kommen in
  der Reihenfolge ihres ersten Auftretens vor die übrigen kalten Blöcke.
  Folgt ein seltener Block auf einen `Jump`, bleibt er dahinter. Die
  Erweiterung von `ForwardTemps` entfällt: Der seltene Block liest den
  Temp schon aus dem Register („Werte im Block“), nur das Speichern bleibt;
  ohne Umbau ging es nicht. Unter `win32` wird `.text` dadurch um 2–5
  Byte größer (lange `jcc` zu den Blöcken am Ende), messbar ist nichts.
- **Teil 4, Basis 0x400000 (`pe.ImageBase64`):** Mit Optimierung und
  wenn die Daten unter 2 GB enden (`abs32`), werden Elemente globaler
  Arrays als `[idx*s+A+disp]` bzw. `[base+idx*s+A+disp]` adressiert
  (`Mem.Abs`, SIB ohne Basis, `obj.Abs32`); Skalare bleiben RIP-relativ.
  Darüber bleibt es beim `lea` (`TestWin64HugeData`: zwei Arrays mit je
  1,6 GB). `pe.Write` lehnt unter PE32+ ein `Abs32` außerhalb
  0..0x7FFFFFFF ab (`TestWritePE64Abs32`). Mit `-noopt` gibt es keine
  SIB-Indizes (direkte Übersetzung). Geprüft unter Windows 11 (nativ und
  WSL); Windows 7, Wine64 und Debugger nicht.
- **Teil 5, Blätter:** Routinen ohne `Call`/`HostCall`/`CallIndirect` und
  ohne gesicherte Register haben keinen Ausgabebereich; ohne Locals
  entfällt `sub rsp` ganz. Vor `_ErrorTrap` (Abbruch, Stapelüberlauf)
  holt sich ein Blatt mit `sub rsp, 32` den Schattenbereich (kehrt nie
  zurück). **Einschränkung:** Mit Sicherungen gibt es kein
  Frame-Register, die Abwicklung rechnet dann ab `rsp`, und `sub rsp` im
  Rumpf würde sie verfälschen; solche Blätter behalten den Bereich.
  Messbar ist nichts (nur weniger Stapel).
- **Weiteres:** Lädt ein Ausdruck über eine Registervariable als Basis,
  bleibt das Laden faul (Operand `[reg+…]`); ein Index über eine Basis,
  die schon einen Index hat (`A[I] + J*3`), wird erst mit `lea`
  ausgerechnet (`flattenMem`, Fehler aus dem Stresstest). Endet ein Block
  mit `Ergebnis := Wert` und kehrt danach zurück (direkt oder über einen
  Block nur mit `Return`), rechnet `setReturn` den Wert gleich in `rax`/
  `xmm0` und springt zum Epilog, ohne Speichern und Neuladen; ein
  Return-Block, den so kein Vorgänger mehr erreicht, entfällt. Der
  Eintrittsblock weiß, dass `rcx`/`rdx`/`r8`/`r9`/`xmm0`–`xmm3` nach dem
  Ablegen noch die Parameter halten (`entryCache`).
- **Stresstest:** Mit allen geeigneten Variablen als Kandidaten (ohne
  Mindestzahl) liefen alle `win64`-Programme, `TestUnwindWin64`,
  `TestPCTableWin64`, `TestNoLinesWin64` und `TestErrorsWin64` durch.
- **Tests:** `testdata/etappe40` (alle Ziele): `regvar_exit` (Abbruch in
  einer Schleife mit Registervariablen, globale Variable der
  Exit-Prozedur bleibt im Speicher), `regvar_rekursion` (alle sieben
  Ganzzahlregister und `xmm6`–`xmm15`, Rekursion), `regvar_typen`
  (`Byte` über 255, `ShortInt`/`SmallInt` negativ, `Word`-Überlauf,
  `Boolean`, `Double`-Summe, Zeiger, mehr als 7 bzw. 10 Kandidaten),
  `regvar_zugriff` (verschachtelte Routine, `var`-Parameter, `@`, `with`,
  `goto` aus Schleifen), `regvar_halt`, `div_konst` (durch 1, −1, 7,
  100000 mit `Int64`, `LongInt`, `LongWord`, `QWord`, danach durch eine
  Variable 0 → 200 an der Zeile), `div_low_m1` (`Low(Int64) div -1` →
  207 an der Zeile), `ausgabe_fehler` (`WriteLn` in einer Schleife mit
  `{$I+}`, geschlossene Datei → 103), `arrays` (Untergrenzen 0, 1, −5,
  Elemente 1, 2, 4, 8, 12 Byte, Index im Register und im Speicher, Array
  am Ende der Daten). `windows/fensterproz_register` (Fensterprozedur und
  Schleife mit `SendMessageW`, Registervariablen auf beiden Seiten),
  `windows/ausnahme_register` (Ausnahme in `RtlMoveMemory` sechs Frames
  mit Sicherungen tief, Abwicklung bis zum Filter). Erwartete Ausgaben mit
  dem Compiler an `f68913d` erzeugt (`wasip1`, Windows-Tests unter `win32`
  und `win64`) und verglichen. `TestPlacePos` mit Division durch
  Konstanten, `TestPlacePosDiv64`, `TestBlockOrderRare`.
  `size.golden` beider Ziele neu.

**Messung** (bestes von 11–15 Läufen, Ryzen 7 3800X, Windows 11 nativ,
Sekunden mit rund 6 ms Start; jede Zeile `win64` außer der letzten
Gruppe):

| Stand | bubble | fib | real | sieb | strings |
| --- | --- | --- | --- | --- | --- |
| `f68913d` | 0,115 | 0,024 | 0,077 | 0,300 | 0,470 |
| + Teil 2 (Stellen) | 0,115 | 0,024 | 0,077 | 0,300 | 0,470 |
| + Teil 3 (seltene Blöcke) | 0,115 | 0,024 | 0,077 | 0,300 | 0,470 |
| + Teil 1 (Registervariablen) | 0,070 | 0,026 | 0,080 | 0,075 | 0,490 |
| + Teil 4 (Basis, SIB) | 0,050 | 0,024 | 0,078 | 0,052 | 0,463 |
| + faules Laden, `imul`/`lea` aus Registern | 0,048 | 0,023 | 0,077 | 0,052 | 0,462 |
| + Teil 5 (Blätter) | 0,048 | 0,024 | 0,078 | 0,052 | 0,470 |
| + Ergebnis direkt, Parameter im Cache | 0,048 | 0,023 | 0,077 | 0,051 | 0,462 |
| Vergleich am Ende: `f68913d` | 0,117 | 0,025 | 0,078 | 0,302 | 0,486 |
| Vergleich am Ende: Etappe 40 | 0,048 | 0,024 | 0,078 | 0,052 | 0,464 |
| `-nolines`: `f68913d` → Etappe 40 | 0,114 → 0,048 | 0,025 → 0,024 | 0,078 → 0,078 | 0,304 → 0,052 | 0,491 → 0,473 |
| `-noopt`: `f68913d` → Etappe 40 | 0,186 → 0,125 | 0,028 → 0,028 | 0,081 → 0,080 | 0,304 → 0,309 | 0,540 → 0,536 |
| `win32`: `f68913d` → Etappe 40 | 0,057 → 0,057 | 0,028 → 0,028 | 0,080 → 0,080 | 0,062 → 0,063 | 1,307 → 1,313 |

Teil 1 allein war bei `fib`, `real` und `strings` 1–4 % langsamer (Sichern
und Laden je Aufruf, Kopien aus den Registervariablen); Teil 4 und der
Feinschliff haben das ausgeglichen. Ohne SIB-Indizes (nur Teil 1) lag
`bubble` bei 0,064 s. Unter `-noopt` gewinnt `bubble` durch Teil 2
(keine Stelle vor `mod 100000`); `sieb` mit `-noopt` und `win32` liegen
im Rauschen (±2 %).

`.text` unter `win64` (`testdata/win64/size.golden`): `notepad` 27866 →
26553, `fenster` 13922 → 13167, `ganzzahl16` 22383 → 21132, `int64`
30229 → 28703, `figuren` 20181 → 18949, `forkonst` 16892 → 15606,
`index` 22791 → 20660, `mult` 16028 → 15092, `rmw` 17860 → 16383. Unter
`win32` 2–5 Byte mehr bei `notepad`, `figuren`, `index`, `rmw` (Teil 3).

**Nicht erreicht:** `fib` unter `win64` nur 4 % schneller (`Fib(37)` ohne
Start: 170 → 164 ms), nicht 20 %. `Fib` ist durch Aufruf und Rücksprung
begrenzt (rund 8 Takte je Aufruf). `N` hat vier Zugriffe und bleibt im
Speicher; mit `N` in `rbx` (Mindestzahl vier für Parameter) waren es
174 ms, weil `rbx` je Aufruf gesichert und geladen wird. Ausrichtung der
Routinen auf 16 Byte und `add rax, [m]` statt `mov`/`add` brachten
nichts bzw. waren langsamer (168 ms). Mehr bringt erst eine Zuteilung
über Lebensdauern oder das Einbetten kleiner Routinen (nicht in dieser
Etappe).

## Etappe 41: Schalter `{$O}` (Optimierung), `{$D}` (Zeilennummern) und `{$R}` (Bereichsprüfung) ✅

**Erledigt (Dec 10, 2026).** Baut auf `4420781` (Etappe 40) auf. Alle
Tests auf `wasip1`, `win32` und `win64` grün, auch mit `-noopt`; ohne
`{$R+}` sind alle Dateien byte-gleich (`size.golden` unverändert,
`TestRangeChecksOff`), `{$O-}`/`{$D-}`/`{$R+}` erzeugen auf allen drei
Zielen dieselben Dateien wie `-noopt`/`-nolines`/`-rangechecks`
(`TestSwitchSameAsOption`).

**Umgesetzt:**

- **Lexer:** `Force(c, on, opt)` legt einen Schalter für eine Option fest
  (`compiler.forceSwitches` für die Hauptdatei und jede Unit), danach ist
  jede abweichende Direktive Error 917 „{$O+} contradicts -noopt“.
  `FreezeSwitches` ruft der Parser nach dem Programm- bzw. Bibliothekskopf
  auf; ein späterer Wechsel von `O`, `D` oder `R` ist Error 917 „{$R+}
  after the program heading“, derselbe Stand bleibt erlaubt. `Switch(c)`
  liefert den Stand; `compiler.compile` setzt daraus `NoOptimize`,
  `NoLines` und `RangeChecks` für das ganze Programm. Vorgaben neu `O+`
  und `X+`; `{$IFOPT}` mit unbekanntem Buchstaben bleibt Error 17.
- **`ir/lower_range.go`:** `checkedValue` (Zuweisung, Wertparameter,
  Ergebnis samt `Exit(Wert)`, typisiertes `Write`), `checkedIndex`
  (Array- und String-Index), `checkedConv` (`Read` in Ganzzahl-,
  `Char`- und `WideChar`-Teilbereiche), `checkedStep` (`Succ`/`Pred`/
  `Inc`/`Dec` auf Teilbereiche und Aufzählungen), `Chr` gegen 0..255.
  Geprüft wird nur, wenn der Typ der Quelle den Bereich des Ziels
  verlassen kann (`needsRangeCheck`), mit einem vorzeichenlosen Vergleich
  `x − lo > hi − lo` (64 Bit für `Int64`, `QWord`, `LongWord`), dann
  `Trap` 201 über `fnState.check`; die Stelle setzt `ir.PlacePos`. Nicht in
  Routinen der Laufzeit (`Func.RTL`). Konstanten prüft weiter `check`
  (Error 76).
- **CLI:** `-rangechecks` für `build`, `run` und `check`; die Hilfe zu
  `-noopt`/`-nolines` nennt die Schalter. Die Option hieß zuerst
  `-rangecheck` und wurde vor der Freigabe in `-rangechecks` umbenannt.
- **`pascal serve -rangechecks`** (nach der ersten Fassung ergänzt):
  erzwingt die Bereichsprüfung für jede Anfrage über
  `compilereq.Settings` und `HandleWith`, die eine Anfrage nicht ändern
  kann; `{$R-}` in einer Anfrage ist dann Error 917 (`"kind": "source"`).
  Die Anfragen haben weiter keine Felder für Optimierung, Zeilen und
  Bereichsprüfung. Tests `TestServeRangeChecks`, `TestRangeChecks`
  (`compilereq`), `ExampleHandleWith`.

**Tests:** `testdata/etappe41` – je Art ein Programm, das mit 201 an der
richtigen Zeile endet (`index`, `index_var`, `stringindex`, `zuweisung`,
`teilbereich`, `aufzaehlung`, `parameter`, `ergebnis`, `chr`, `succ`,
`incdec`, `lesen`, `int64`), `ohnefehler` (läuft mit `{$R+}` durch),
`zeilen_aus` (`{$D-}`), `schalterliste` (`{$O-,D-,R+}`), `ifopt` (`D`,
`R`, `X` samt `{$X-}` ohne Wirkung; `O` im Go-Test, weil
`TestProgramsNoOpt` `-noopt` setzt), `gleich`, `unit_schalter`
(Schalter einer Unit wirken nur in `{$IFOPT}`), `spaet.err` (917).
`compiler/etappe41_test.go`: `TestSwitchConflict` (Optionen gegen
Direktiven in Programm und Unit, gleichlautende Schalter, später
Wechsel), `TestSwitchIfOpt` (`{$IFOPT}` sieht die Optionen in Programm
und Unit), `TestSwitchSameAsOption`, `TestRangeChecksOff`;
`ExampleOptions_rangeChecks`; CLI-Fälle in `TestCLI`.

Mit `-rangechecks` enden elf bestehende Testprogramme mit 201, alle an
gewollten Überläufen (`B := B + 1` bei 255, `LongInt := 3000000000`,
`Int64 := QWord 10 − 20`, `Bs[I] := I * 30` in ein `Byte`-Array).

**Messung** (`testdata/bench`, Windows, beste von 5 Läufen in s, gleiche
Ausgaben mit und ohne Prüfung):

| Ziel | bubble | fib | real | sieb | strings |
| --- | --- | --- | --- | --- | --- |
| `win32` | 0,052 | 0,023 | 0,076 | 0,059 | 1,312 |
| `win32 -rangechecks` | 0,083 | 0,023 | 0,076 | 0,074 | 1,306 |
| `win64` | 0,045 | 0,020 | 0,075 | 0,048 | 0,469 |
| `win64 -rangechecks` | 0,065 | 0,020 | 0,075 | 0,061 | 0,463 |

`bubble` und `sieb` prüfen in der inneren Schleife jeden Index; `fib`,
`real` und `strings` haben keine Prüfung im heißen Pfad.

**TP-ANNAHMEN und offene Punkte:** `Chr`, `Succ`/`Pred` und `Inc`/`Dec`
prüfen wie eine Zuweisung, `Succ`/`Inc` auf Ganzzahltypen (auch `Byte`)
nicht (das wäre Überlauf, `{$Q}`). Grenzen einer `for`-Schleife werden
nicht gegen den Typ der Laufvariable geprüft. Prüfungen in Schleifen
werden nicht herausgezogen (etwa `for I := 1 to 10` über
`array[1..10]`).


**Ziel:** Optimierung und Zeilennummern lassen sich im Quelltext
abschalten, so wie heute mit `-noopt` und `-nolines`; die
Bereichsprüfung lässt sich im Quelltext (`{$R+}`) und auf der
Kommandozeile (`-rangechecks`) einschalten. Ein Schalter, der der
Kommandozeile widerspricht, ist ein Compilerfehler.

**Entscheidungen (Dec 10, 2026):**

- **`{$O+}`/`{$O-}` ist die Optimierung** wie in Delphi (Vorgabe `O+`);
  `{$O-}` wirkt wie `-noopt` (`compiler.Options.NoOptimize`). In TP 6.0
  heißt `$O` „Overlay-Code“ (Vorgabe `O-`); Overlays gibt es in TPWA
  nicht, die Umdeutung steht in docs/abweichungen.md.
- **`{$D+}`/`{$D-}` sind die Zeilennummern** wie in TP und Delphi („Debug
  information“, die Zeilentabelle für Laufzeitfehler); `{$D-}` wirkt wie
  `-nolines` (`Options.NoLines`): Meldung ohne „ at …“, keine Name
  Section und kein `tpwa.lines` bzw. keine Namen- und Stellentabelle.
  `{$L}` bleibt der Schalter für lokale Symbole und wirkt wie bisher nur
  in `{$IFOPT}`.
- **`{$R+}`/`{$R-}` ist die Bereichsprüfung** wie in TP (Vorgabe `R-`,
  bestehende Programme ändern sich nicht); `{$R+}` wirkt wie die neue
  Option `-rangechecks` (`Options.RangeChecks`). Ein Verstoß ist Runtime
  error 201 an der Stelle. **Anders als TP** gilt der Schalter nicht
  örtlich (`{$R-}` … `{$R+}` um einzelne Anweisungen), sondern wie `{$O}`
  und `{$D}` für das ganze Programm.
- **Gilt für das ganze Programm**, nicht je Routine oder Anweisung
  (Relaxation, Namentabelle und `tpwa.lines` hängen am Modul; ein Stand
  je Anweisung bräuchte Schalter im Syntaxbaum). Maßgeblich ist der Stand
  in der Hauptdatei (Programm oder Bibliothek, samt `{$I}`-Dateien) nach
  dem Programmkopf, vor `uses`. Ein späterer `{$O±}`/`{$D±}`/`{$R±}` in
  der Hauptdatei, der den Stand ändert, ist ein Fehler (Error 917, siehe
  unten); in Units wirken die drei nur in `{$IFOPT}`. Die Bereichsprüfung
  gilt für das Programm und seine Units, nicht für die Laufzeit
  (`rtl/*.pas`, `Func.RTL`), die wie in TP ohne Prüfung übersetzt ist.
- **Widerspruch zur Kommandozeile:** Mit `-noopt` ist `{$O+}` ein Fehler,
  mit `-nolines` `{$D+}`, mit `-rangechecks` `{$R-}` (Error 917 an der
  Direktive, in der Hauptdatei und in Units; auch in einer Schalterliste
  wie `{$O+,F+}` alter Overlay-Units oder `{$R-,S-}` vieler
  Bibliotheks-Units). Der gleichlautende Schalter (`{$O-}` mit `-noopt`,
  `{$R+}` mit `-rangechecks`) ist erlaubt. Grundregel für spätere
  Schalter: Eine Direktive, die einer Option der Kommandozeile
  widerspricht, ist ein Fehler.
- **Keine Optionen `-opt`/`-lines`/`-norangechecks`:** Die Optionen gibt es
  nur für die Richtung weg von der Vorgabe; `NoOptimize`/`NoLines` bleiben
  `bool`, neu ist `RangeChecks bool`. Ohne Option entscheidet der
  Quelltext.
- **`{$IFOPT}`:** Die Vorgaben bekommen `O+` und `X+` (`O` und `X`
  fehlen heute in `defaultSwitches`, `{$IFOPT X+}` ist deshalb falsch).
  `-noopt`/`-nolines`/`-rangechecks` setzen `O-`/`D-`/`R+` schon zu Beginn
  jeder Datei, sodass `{$IFOPT}` die tatsächliche Einstellung sieht.
- **`{$X-}`** wird wie bisher hingenommen und hat keine Wirkung
  (Funktionsaufrufe als Anweisung bleiben erlaubt, docs/abweichungen.md);
  `{$IFOPT X-}` ist danach wahr. **`{$S}`** bleibt, wie es ist: Der
  Stapel wird immer geprüft, `{$S-}` wirkt nur in `{$IFOPT}`.
- **Laufzeit:** `rtl/*.pas` enthält weder `{$O}` noch `{$D}` noch `{$R}`;
  die Einstellung von Optimierung und Zeilen gilt auch für die Units und
  die Laufzeit (Stellen der Laufzeit unter `{$D-}` entfallen wie mit
  `-nolines`).
- **`pascal serve`:** die Anfragen haben keine Felder für Optimierung,
  Zeilen und Bereichsprüfung; die Direktiven wirken dort wie bei `build`.
  (Umgesetzt dazu: die Startoption `pascal serve -rangechecks`, siehe
  oben.)

**Was `{$R+}` prüft** (wie TP 6.0; was dort unklar ist, vor der Umsetzung
klären und als `TP-ANNAHME` markieren):

- Index eines Arrays gegen seine Grenzen (auch mehrdimensional und bei
  `var`-Parametern), Index eines Strings gegen die deklarierte
  Maximallänge (TP prüft `S[I]` gegen `High`, nicht gegen `Length`).
- Zuweisung an Variablen, Felder und Elemente eines Teilbereichs, einer
  Aufzählung, von `Char`/`WideChar`/`Boolean` und von Ganzzahltypen, die
  den Wert des Ausdrucks nicht fassen (`B := B + 1` mit `B: Byte = 255`
  → 201; ebenso `LongInt := Int64` und unter `win64` `LongInt :=
  Integer`); dasselbe für Wertparameter, Funktionsergebnisse und
  typisierte Ein- und Ausgabe (`Read` in einen Teilbereich).
- `Chr`, `Succ`, `Pred` und `Inc`/`Dec` auf Teilbereiche und Aufzählungen
  (TP-ANNAHME, ob TP 6.0 hier prüft).
- Nicht geprüft: Typumwandlungen (`Byte(I)` bleibt ein Kürzen wie in TP),
  Zeigerarithmetik, Mengen (Elemente außerhalb bleiben wie bisher),
  Überlauf beim Rechnen (`{$Q}` kam erst mit TP 7).
- Prüfungen mit konstantem Wert innerhalb der Grenzen entfallen schon beim
  Übersetzen; konstante Verstöße bleiben Error 76 wie bisher.

**Umsetzung:** Der Lexer führt `O`, `D` und `R` mit; `compiler.Compile`
liest den Stand nach dem Programmkopf (wie `{$M}`/`{$APPTYPE}`) und setzt
daraus `NoOptimize`/`NoLines`/`RangeChecks`. Die Prüfungen erzeugt
`ir.Lower` (Vergleich, `Trap` mit 201, Stelle über `ir.PlacePos`), damit
alle drei Ziele sie ohne eigenen Code bekommen; mit Registervariablen ist
das meist ein `cmp` gegen eine Konstante (vorzeichenlos für `0..n`).
Error 917 (`ErrSwitchConflict`, neu in `source`): Text etwa „{$O+}
contradicts -noopt“ bzw. „switch must not change after the program
heading“. CLI: `pascal build`/`run`/`check -rangechecks`.

**Tests** (`testdata/etappe41`, alle Ziele): `{$O-}` und `{$D-}` mit einem
Laufzeitfehler (Ausgabe ohne „ at …“ bei `{$D-}`, gleiche Ausgabe wie mit
`-nolines`); `{$R+}` je Art der Prüfung ein Programm, das mit 201 an der
richtigen Zeile endet (Index, String-Index, Zuweisung an `Byte`/
Teilbereich/Aufzählung, Parameter, Ergebnis, `Chr`/`Succ`, `Read`), dazu
eines, das mit `{$R+}` ohne Fehler durchläuft und dieselbe Ausgabe hat wie
ohne; `{$IFOPT O+}`/`{$IFOPT D+}`/`{$IFOPT R+}`/`{$IFOPT X+}` mit und ohne
Optionen, `{$X-}` ohne Wirkung, Schalterliste `{$O-,D-,R+}`, späterer
Wechsel → 917. Widersprüche mit Optionen in einem Go-Test (`-noopt` mit
`{$O+}` in Programm und Unit, `-nolines` mit `{$D+}`, `-rangechecks` mit
`{$R-}`, gleichlautende Schalter ohne Fehler); ein Vergleichstest, dass
`{$O-}`/`{$D-}`/`{$R+}` byte-gleich zu `-noopt`/`-nolines`/`-rangechecks`
übersetzen (alle drei Ziele). Ohne `{$R+}` bleiben alle Dateien
byte-gleich (`size.golden` unverändert). Benchmarks aus `testdata/bench`
mit `-rangechecks` messen (nur zur Information, Tabelle in
docs/etappen.md). CLI: Fehlermeldung bei `pascal build -noopt` mit
`{$O+}`.

**Doku:** docs/abweichungen.md (Zeile „Laufzeitprüfungen“: `{$R+}` wirkt
jetzt, für das ganze Programm; Zeile „Bedingte Übersetzung“: welche
Schalter wirken; Umdeutung von `$O`; Error 917), README (Optionen),
`pascal`-Hilfe zu `-noopt`/`-nolines`/`-rangechecks`, CLAUDE.md,
CHANGELOG.

**Fertig, wenn:** alle Tests grün sind, `{$O-}`/`{$D-}`/`{$R+}` dieselben
Dateien erzeugen wie `-noopt`/`-nolines`/`-rangechecks`, jeder
Widerspruch zur Kommandozeile mit Error 917 an der Direktive endet und
ohne `{$R+}` nichts anders übersetzt wird als vorher.

## Etappe 42: Unit `Dos` – `Exec`, `DosExitCode`, `SwapVectors`, `DiskFree`, `DiskSize`, `DosVersion` ✅

**Erledigt (Dec 10, 2026).** Baut auf `2fb9f51` auf. Alle Tests auf
`wasip1`, `win32` und `win64` grün.

**Entscheidungen (nach Rückfrage):**

- `procedure Exec(Path: PathStr; CmdLine: string)` wie TP: startet `Path`
  und wartet auf das Ende. Wie TP keine Suche über `PATH`, die Endung
  gehört zum Namen, ein relativer Pfad gilt ab dem aktuellen Verzeichnis.
- Unter `win32` und `win64` über `CreateProcessW` mit der Kommandozeile
  `"Path" CmdLine` (UTF-8 → UTF-16); das Kind erbt Handles, Umgebung und
  aktuelles Verzeichnis, schreibt also in dieselbe Konsole bzw. Umleitung.
  Danach `WaitForSingleObject` und `GetExitCodeProcess` (alles ab
  Windows 2000).
- `DosError` ist die Fehlernummer von Windows; deren kleine Nummern sind
  die von DOS (2 Datei, 3 Pfad, 5 Zugriff, 8 Speicher).
  `ERROR_BAD_EXE_FORMAT` (193) und `ERROR_EXE_MACHINE_TYPE_MISMATCH` (216)
  werden wie in TP 11.
- `function DosExitCode: LongInt` mit allen 32 Bit des Exit-Codes (TP:
  `Word`, im oberen Byte der Grund des Endes, den es unter Windows nicht
  gibt). 0 vor dem ersten `Exec` und nach einem Fehler.
- Unter `wasip1` lässt sich `Exec` übersetzen (derselbe Quelltext für alle
  Ziele), ein Aufruf ist aber Runtime error 1 („Invalid function number“,
  die Nummer von TP für eine fehlende DOS-Funktion; in Go endet `os/exec`
  unter `wasip1` mit `ENOSYS`). Gemeldet wird die Zeile des Aufrufers, weil
  die Laufzeit die Stelle nicht pflegt.
- `SwapVectors` ohne Wirkung, weil TP-Programme `Exec` fast immer zwischen
  zwei `SwapVectors` aufrufen.
- `DosVersion` liefert unter Windows die Version von Windows (`Lo` = Haupt-,
  `Hi` = Nebenversion; 6.1 = Windows 7, 10.0 = Windows 10 und 11) statt fest
  5.0; unter `wasip1` bleibt 5.0.

**Umsetzung:** alles in `rtl/dos.pas`, die Windows-Aufrufe unter
`{$IFDEF MSWINDOWS}` als eigene `external`-Deklarationen
(`CreateProcessW`, `WaitForSingleObject`, `GetExitCodeProcess`,
`CloseHandle`, `GetLastError`, `GetModuleHandleW`, `GetProcAddress`,
`GetVersion`). Ihre Signaturen passen an der Grenze zu denen in
`system.pas` und `windows.pas`, sonst wäre ein Programm mit `uses Dos,
Windows` Error 910. `TStartupInfoW` und `TProcessInformation` mit
`Cardinal` für Zeiger und Handles haben durch die natürliche Ausrichtung
die Größen des SDK (68/104 bzw. 16/24 Byte). `DosVersion` holt
`RtlGetVersion` aus `ntdll.dll` über `GetProcAddress`, weil `GetVersion`
ohne passendes Manifest ab Windows 8 immer 6.2 meldet; fehlt die Funktion,
gilt `GetVersion`. Gemessen unter Windows 11: `DosVersion` 10.0,
`GetVersion` 6.2.

**Tests:** `testdata/windows/exec` (beide Windows-Ziele): Das Programm
startet sich selbst (`ParamStr(0)`) als Kind, das eine Zeile schreibt und
mit `Halt(N)` endet; `DosExitCode` mit 0, 3, 70000 und −2 (alle 32 Bit),
`CmdLine` mit Leerzeichen und Anführungszeichen, `SwapVectors`, fehlende
Datei (2), fehlender Pfad (3), eine Textdatei als `.exe` (11).
`testdata/windows/dosversion`: Hauptversion ab 5, nicht 5.0.
`testdata/etappe42/exec` (nur `wasip1`, in `win32Skip`/`win64Skip`):
`DosVersion` 5.0, `DosExitCode` 0, `SwapVectors`, `Exec` → Runtime error 1.

**Doku:** docs/language.md (Abschnitt „Programme starten“ in der Unit Dos,
`DosError`, `DosVersion`, Laufzeitfehler 1), docs/abweichungen.md, PLAN.md,
CHANGELOG.

**Nachtrag (nach Freigabe, auf demselben Branch):** `DiskFree(Drive: Byte):
Int64` und `DiskSize(Drive: Byte): Int64` wie in TP, aber mit `Int64` statt
`LongInt` (nach Rückfrage, wie Delphi und Free Pascal). `Drive` 0 =
aktuelles Laufwerk (`GetDiskFreeSpaceExW` mit `nil`), 1..26 = `A:\`..`Z:\`,
alles andere und ein Laufwerk, das Windows nicht kennt oder ohne
Datenträger, −1. `DiskFree` ist der Platz, der dem Programm zur Verfügung
steht (bei Kontingenten weniger als insgesamt frei, `// TP-ANNAHME`, wie
`DiskFree` in Delphi). `SetErrorMode(SEM_FAILCRITICALERRORS)` um den
Aufruf, damit ein leeres Wechsellaufwerk keine Rückfrage von Windows
auslöst. Unter `wasip1` gibt es keine Laufwerke (WASI Preview 1 kennt kein
`statvfs`): immer −1, wie TP für ein ungültiges Laufwerk. Gemessen unter
Windows 11: Werte für C: wie `System.IO.DriveInfo` (`AvailableFreeSpace`,
`TotalSize`), ein nicht belegtes Q: −1.
Tests: `testdata/windows/diskfree` (Größe > 0, 0 ≤ frei ≤ Größe, Laufwerk 0
wie das aktuelle aus `GetDir`, 27 und 255 → −1, `SizeOf` 8),
`testdata/etappe42/diskfree` (nur `wasip1`: −1).

## Etappe 43: Unit `Crt` – `TextMode`, `LastMode`, Schwarzweiß-Modi und `NO_COLOR` ✅

**Erledigt (Dec 10, 2026)** auf dem Branch `feature/full-crt`. Baut auf
`1355590` (Version 0.12.0) auf. Alle Tests auf `wasip1`, `win32` und
`win64` grün.

`TextMode` setzt die Größe des Terminals über eine ANSI-Sequenz; die
Schwarzweiß-Modi und die Umgebungsvariable `NO_COLOR` schalten die
Farbsequenzen ab. Alles in `rtl/crt.pas` (und eine Hilfsroutine in
`rtl/system.pas`), ohne Änderung am Compiler, gleich für `wasip1`, `win32`
und `win64`.

**Entscheidungen (nach Rückfrage):**

- **Konstanten wie TP 6.0** im Interface von `rtl/crt.pas`: `BW40 = 0`,
  `CO40 = 1`, `BW80 = 2`, `CO80 = 3`, `Mono = 7`, `Font8x8 = 256`,
  `C40 = CO40`, `C80 = CO80`.
- **`procedure TextMode(Mode: Word)`** (zunächst `Integer`, auf Wunsch geändert, passend zu `LastMode`). Spalten aus `Lo(Mode)`,
  Zeilen aus dem Bit `Font8x8`:

  | Modus | Spalten × Zeilen | Farbe |
  | --- | --- | --- |
  | `BW40` | 40 × 25 | nein |
  | `CO40`, `C40` | 40 × 25 | ja |
  | `BW80` | 80 × 25 | nein |
  | `CO80`, `C80` | 80 × 25 | ja |
  | `Mono` | 80 × 25 | nein |
  | `… + Font8x8` | Zeilen 50 statt 25 | wie ohne |

  TP-ANNAHME: Andere Werte von `Lo(Mode)` gelten wie `CO80`. `Font8x8`
  wirkt auch bei 40 Spalten (40 × 50) und bei `Mono` (80 × 50; TP hatte auf
  MDA/Hercules keinen 8×8-Zeichensatz).
- **Ausgabe von `TextMode`:** `ESC[8;<Zeilen>;<Spalten>t` (xterm, Window
  Manipulation). Danach wie der BIOS-Moduswechsel in TP: Attribute zurück
  (`TextAttr := LightGray`; `ESC[0m` nur, wenn bisher Farben erlaubt waren),
  Bildschirm löschen, Cursor nach links oben (`ESC[2J`, `ESC[H`). Die echte
  Größe wird nicht gelesen und nicht geprüft: Terminals, die die Sequenz
  nicht kennen oder nicht zulassen (je nach Terminal und Einstellung, etwa
  bei maximiertem Fenster), behalten ihre Größe (Abweichung). Keine
  Windows-Konsolen-API (`SetConsoleScreenBufferSize` wäre eine spätere
  Option); die virtuelle Terminalverarbeitung ist unter Windows seit
  Etappe 25 eingeschaltet.
- **`LastMode: Word`**, Startwert immer `CO80`, unabhängig von der Größe des
  Terminals; beim Programmstart wird nichts ausgegeben. TP speichert bei
  jedem `TextMode(M)` den *neuen* Modus `M` in `LastMode` (`LastMode` ist der
  zuletzt gesetzte Modus); den vorherigen merkt sich ein Programm vor dem
  Wechsel selbst: `OrigMode := LastMode; TextMode(CO40); …
  TextMode(OrigMode)`. So umgesetzt (nach Rückfrage).
- **Farbe an oder aus:** intern `ColorOn` = `NO_COLOR` nicht gesetzt *und*
  Modus mit Farbe (`CO40`, `CO80`, unbekannte Werte). Ohne Farbe schreiben
  `TextColor`, `TextBackground`, `HighVideo`, `LowVideo` und `NormVideo`
  keine SGR-Sequenz (`ESC[…m`), auch keine für Helligkeit oder Blinken
  (TP-ANNAHME: so bleibt die Ausgabe auch in Dateien und Pipes sauber);
  `TextAttr` ändert sich trotzdem wie gewohnt. `ClrScr`, `ClrEol`,
  `InsLine`, `DelLine`, `GotoXY` und die Größe aus `TextMode` bleiben, sie
  sind keine Farben. Beim Wechsel von Farbe zu Schwarzweiß setzt das
  `ESC[0m` aus `TextMode` die Farben des Terminals zurück; nach dem Wechsel
  zurück zu `CO80` schreibt die nächste Farbänderung wieder die
  vollständigen Attribute.
- **`NO_COLOR`** (no-color.org): gesetzt und nicht leer → nie Farben, auch
  nicht nach `TextMode(CO80)`. Gelesen einmal im Initialisierungsteil der
  Unit, aus der Umgebung des Programms (WASI `environ_get` bzw.
  `GetEnvironmentStringsW`). Name wie bei `Dos.GetEnv`: zuerst exakt, dann
  ohne Rücksicht auf Groß-/Kleinschreibung.
- **Keine Dopplung:** Die Suche aus `Dos.GetEnv` wandert als
  `_GetEnv(const Name: string): string` nach `rtl/system.pas` (Deklaration
  auf einer vorhandenen Zeile im Interface, Rumpf per `{$I env.inc}` hinter
  einer vorhandenen Zeile, damit sich die Zeilen von `system.pas` nicht
  verschieben); `Dos.GetEnv` und `Crt` rufen sie.

**Umsetzung:** `rtl/crt.pas`: Konstanten, `LastMode`, `TextMode`; intern
`NoColorEnv` (einmal im Initialisierungsteil aus `_GetEnv('NO_COLOR')`) und
`ColorOn`, abgefragt in `ApplyAttr` und `NormVideo`. `TextMode` schreibt
`ESC[0m` nur, wenn vorher Farben an waren, damit beim Wechsel zu
Schwarzweiß keine Farbe stehen bleibt. `_GetEnv(const Name: string):
string` steht in `rtl/env.inc`, eingebunden hinter `_EnvStr` in
`rtl/system.pas`; die Deklaration steht auf der Zeile von `_EnvStr` im
Interface, die Zeilen von `system.pas` bleiben gleich. `Dos.GetEnv` ruft
`_GetEnv`, `UpperStr` in `rtl/dos.pas` ist entfallen. Die VS-Code-Grammatik
kennt `TextMode` und `LastMode`.

Die Windows-Testläufe (`exeEnv` in `win32_test.go`, auch für `win64`)
geben jetzt `name.env` an die `.exe` weiter (über WSL mit `WSLENV`) und
entfernen `NO_COLOR` aus der geerbten Umgebung; bisher bekamen die
Programme dort nur die Umgebung des Testprozesses. Geprüft auch mit
`NO_COLOR=1` in der Shell.

**Tests:** `testdata/etappe43/`

- `textmode.pas`: Werte der Konstanten, `LastMode` = 3 am Start, die
  Sequenzen für `CO80`, `CO40`, `BW80`, `BW40 + Font8x8`, `CO80 + Font8x8`,
  `Mono`, `C40`/`C80` und einen unbekannten Modus, `LastMode` nach jedem
  Wechsel, das Muster `OrigMode := LastMode … TextMode(OrigMode)`.
- `schwarzweiss.pas`: nach `TextMode(BW80)` keine SGR-Sequenzen aus
  `TextColor`, `TextBackground`, `HighVideo`, `LowVideo`, `NormVideo`;
  `TextAttr` stimmt trotzdem; `GotoXY`/`ClrScr` weiter; nach
  `TextMode(CO80)` wieder Farben.
- `nocolor.pas` + `nocolor.env` (`NO_COLOR=1`): keine SGR-Sequenzen, auch
  nicht nach `TextMode(CO80)`; die Größen-Sequenz bleibt.
- `nocolorleer.pas` + `nocolorleer.env` (`NO_COLOR=`): Farben wie gewohnt.
- Alle vier auf allen drei Zielen. Die bestehenden Crt-Tests bleiben
  unverändert.

**Doku:** docs/language.md (Crt: Konstanten, `LastMode`, `TextMode`,
`NO_COLOR`; `TextMode` aus „Nicht vorhanden“ gestrichen),
docs/abweichungen.md (Zeile Crt: `TextMode` nur Größe über ANSI, ohne
Rückmeldung; Schwarzweiß und `NO_COLOR` ohne SGR), PLAN.md (Absatz
„Weggelassen“), Kopfkommentar von `rtl/crt.pas`, CHANGELOG.

**Nicht enthalten:** Lesen der Terminalgröße (`ESC[18t` bräuchte eine
Antwort über die Eingabe im Raw-Mode), `Window`/`WindMin`/`WindMax`,
`CheckSnow`/`DirectVideo` (bleiben ohne Wirkung), Größenänderung über die
Windows-Konsolen-API.

Ebenfalls nach Rückfrage: `TextMode` löscht wie TP den Bildschirm und setzt
die Attribute zurück; `Mono` zählt wie `BW40`/`BW80` als Modus ohne Farbe.

## Etappe 44: `ReadKey` und `KeyPressed` über `KEYBOARD_IN` und die Windows-Konsole ✅

**Erledigt (Dec 10, 2026)** auf dem Branch `feature/full-crt`, nach Etappe 43.
Alle Tests auf `wasip1`, `win32` und `win64` grün; die Konsole unter Windows
über eine Pseudokonsole getestet, das Unix-Terminal von Hand unter WSL.

**Umsetzung und Abweichungen vom Plan** (der Plan folgt darunter
unverändert):

- `rtl/crt.pas`: Quelle der Tasten (`KbdFile`, `KbdConsole`, `KbdInput`),
  geöffnet in `OpenKbd`; Bytes über `KbdByte` (wasip1: `fd_read` mit
  `fd_fdstat_set_flags`, lässt sich die Datei nicht umschalten, gilt sie
  als immer bereit; Windows: `ReadFile`, `PeekNamedPipe`, `Read(Input, C)`),
  Zeichen über `ByteKey`, Konsolenereignisse über `ConsoleKey` und
  `SpecialScan`. Ausstehende Bytes in `OutBuf`, die von `KeyPressed`
  gelesene Taste in `NextCP`/`NextScan` (die Konsole lässt sie im Puffer).
- Compiler: `check.readKeyWide` in `compiler/internal/check/expr.go` neben
  `wideLiteral` (Zuweisung, Wertparameter, Vergleiche; ein Literal mit einem
  Zeichen außerhalb von ASCII gegenüber `ReadKey` macht den Vergleich zu
  `WideChar`). Erkannt wird das `ReadKey` der eingebauten Unit `Crt`.
  Getestet mit einem Go-Test (`check/readkey_test.go`) statt eines
  Symbol-Golden-Tests: dessen Harness kennt keine Units.
- `runner`: `Options.Keyboard` mit der Schnittstelle `Keyboard` (`Read`,
  `Ready`), `KeyboardPath`; `keyboard.go` legt die Datei über die Wurzel
  (`keyboardFS` um `sysfs.DirFS`, ohne `Dirs` eine leere Wurzel `emptyFS`)
  und erfüllt `PollableFile` (`SetNonblock`, `EAGAIN`, `Poll`), sonst lehnt
  wazero `fd_fdstat_set_flags` mit `NONBLOCK` ab.
- **`pascal run` ohne `golang.org/x/term`:** `x/term.MakeRaw` schaltet auch
  die Signale ab; Strg+C wirkte dann nach dem ersten `ReadKey` nicht mehr,
  solange das Programm rechnet. Stattdessen `cmd/pascal/term_unix.go` mit
  `golang.org/x/sys/unix` (schon Abhängigkeit von wazero): Raw-Mode wie
  `cfmakeraw`, aber mit `ISIG` und `OPOST`. Strg+C bleibt so SIGINT für
  den vorhandenen Handler, die Ausgabe braucht keine Umsetzung von `\n`.
  Unter Windows (`term_windows.go`) gibt es keinen Raw-Mode: `pascal run`
  liest die Tasten wie die Laufzeit mit `ReadConsoleInputW`, denn
  `ReadConsoleW` ohne Zeilenmodus verschluckt Esc, und mit
  `ENABLE_VIRTUAL_TERMINAL_INPUT` kämen Pfeile als Sequenzen. Zeichen ohne
  Alt (AltGr zählt), Alt+Ziffernblock beim Loslassen, Surrogatpaare als ein
  Zeichen.
- Tasten liest `pascal run` byteweise (Unix) bzw. ereignisweise (Windows):
  Vorausgetipptes bleibt im Terminal und geht an ein folgendes `ReadLn`.
  Escape-Sequenzen erkennt `byteKey` an weiteren Bytes, die mit dem ESC
  bereitstehen.
- Harness unter Windows: die Tasten liegen als `.keyboard` im
  Arbeitsverzeichnis, `KEYBOARD_IN=.keyboard` (relativ, gleich unter
  Windows, WSL und Wine).
- Tests: `testdata/etappe44/` (`tasten`, `breit`, `gemischt`,
  `ohnetastatur`, `ohnetaste`, `fehltdatei`), `etappe8/readkey` und
  `etappe8/zahlen` mit `.keys`, `testdata/windows/readkeypipe`,
  `runner/keyboard_test.go`, `ExampleKeyboard`, `cmd/pascal/hostio_test.go`,
  `console_windows_test.go` (`TestConsoleKeys`: Pseudokonsole mit
  win32-input-mode für `win32` und `win64`; `TestPascalRunConsole`: `pascal
  run` in der Pseudokonsole). Die Pseudokonsole braucht
  `STARTF_USESTDHANDLES` mit leeren Handles, sonst erbt das Kind die
  umgeleiteten Handles von `go test`.
- Von Hand unter WSL mit `script`: Raw-Mode ohne Echo, Sequenzen verworfen,
  `ReadLn` danach im Zeilenmodus, `KeyPressed`, Strg+C während einer
  Rechenschleife mit `ESC[0m` und Exit-Code 130, Terminal danach wieder im
  Zeilenmodus.

**Plan:**


`ReadKey` liest unter `wasip1` einzelne Tastendrücke ohne Enter, `KeyPressed`
kommt hinzu. Die Tasten liefert der Host über eine eigene Datei, deren Pfad
in der Umgebungsvariablen `KEYBOARD_IN` steht (z. B. `/.keyboard`); stdin
bleibt für `Read`/`ReadLn`. So geht beides gemischt (Menü mit `ReadKey`,
Eingaben mit `ReadLn`), und es braucht nur gewöhnliche WASI-Aufrufe
(`path_open`, `fd_read`, `fd_fdstat_set_flags`), keine eigenen Importe.
`pascal run` stellt die Datei über das Terminal im Raw-Mode bereit
(`golang.org/x/term`, nach Rückfrage freigegeben), der Playground
(eigenes Repository) über die Tastendrücke im Browser. Unter `win32` und
`win64` liest Crt die Tasten direkt aus der Konsole (`ReadConsoleInputW`),
mit Sondertasten wie TP; `KEYBOARD_IN` gilt dort ebenso und hat Vorrang.

**Entscheidungen (Dec 10, 2026; Vorschläge markiert):**

- **Format der Tastatur-Datei:** Bytes, wie sie ein Terminal im Raw-Mode
  (xterm/VT) sendet, aber **nur Tasten mit einem Byte** sowie Zeichen, die
  in UTF-8 mehrere Bytes brauchen. Tasten mit Escape-Sequenzen (Pfeile,
  Funktionstasten, Pos1, Entf, Alt+Taste …) werden nicht unterstützt;
  Vorschlag: der Host lässt sie weg (Sequenzen, die im selben Lesestück mit
  `ESC` beginnen, werden verworfen; ein `ESC` allein ist die Taste Esc). Die
  RTL zerlegt keine Sequenzen: Kommen doch welche an, liefert `ReadKey`
  ihre Bytes einzeln (`#27`, `'['`, `'A'`).
- **Übersetzung in TP-Codes in der RTL** (`rtl/crt.pas`), nur wo nötig:
  `$7F` (Rücktaste) → `#8`; `$00` (Strg+@, Strg+Leertaste) → `#0`, beim
  nächsten Aufruf `#3` (wie TP: Sondertaste mit Scancode 3). Alles andere
  unverändert: druckbares ASCII, Strg+A..Z = `#1`..`#26`, Enter `#13`, Tab
  `#9`, Esc `#27`, `$1C`..`$1F` = `#28`..`#31`, `$08` = `#8`, `$0A` = `#10`
  (wie Strg+J in TP).
- **UTF-8, nicht UTF-16:** Die Datei bleibt bei UTF-8 (Entscheidung
  Dec 10, 2026): Terminals liefern UTF-8, Steuertasten bleiben ein Byte,
  `name.keys` lässt sich einfach schreiben, und TPWA rechnet ohnehin
  überall mit UTF-8. UTF-16 brächte keinen größeren Umfang, weil Zeichen ab
  U+10000 in kein `WideChar` passen.
- **Eine Taste ist ein Zeichen:** Die RTL liest eine Taste immer ganz und
  merkt sie sich als Codepoint (`Word`, intern in `rtl/crt.pas`): ein
  Steuerbyte bzw. ASCII-Zeichen, oder das erste Byte eines UTF-8-Zeichens
  samt Folgebytes (gleich mitgelesen, blockierend). `ReadKey` gibt die
  UTF-8-Bytes dieses Zeichens nacheinander aus (ein `Char` bekommt also
  die Bytes wie beim Lesen eines Strings), `_ReadKeyW` den Codepoint selbst.
  Auch `$00` ist so ein Zeichen, das zwei Bytes ausgibt (`#0`, dann `#3`).
  Ungültige Bytes und Zeichen ab U+10000 ergeben U+FFFD (wie `Read(F, w)`),
  das Dateiende `#26`.
- **`ReadKey` mit `WideChar`:** Wird das Ergebnis von `ReadKey` zu einem
  `WideChar` (Zuweisung, Wertparameter, Vergleich mit einem `WideChar`), ruft
  der Compiler statt `ReadKey` die verborgene Funktion `_ReadKeyW: WideChar`
  der Unit `Crt`; sie liest ein ganzes UTF-8-Zeichen. `W := ReadKey` liefert
  so `'ä'` statt `'Ã'`. Umsetzung in `check` an denselben Stellen wie
  `wideLiteral` (Char → WideChar), erkannt am Bezeichner `ReadKey` der Unit
  `Crt` (eigene Erweiterung, nach Rückfrage; nach docs/abweichungen.md).
  Für `$00` liefert `_ReadKeyW` `#0`, der Scancode `#3` folgt beim nächsten
  Aufruf (über `ReadKey` oder `_ReadKeyW`). Der Ergebnistyp von `ReadKey`
  bleibt `Char`, sonst ginge `C := ReadKey` mit `C: Char` nicht mehr.
  TP-ANNAHME: Mischt ein Programm beides und stehen von einem Zeichen noch
  Bytes aus, verwirft `_ReadKeyW` sie und liest die nächste Taste (außer dem
  Scancode nach `#0`).
- **Öffnen erst bei Bedarf:** Die Datei wird beim ersten `ReadKey` bzw.
  `KeyPressed` geöffnet (nicht im Initialisierungsteil), damit Programme
  mit `Crt` ohne Tastatur auf jedem WASI-Host laufen. Ohne `KEYBOARD_IN`
  (fehlt oder leer) ist das Runtime error 1, dieselbe Nummer wie `Exec`
  unter `wasip1` („Invalid function number“; entschieden Dec 10, 2026); lässt
  sich die Datei nicht öffnen, der DOS-Fehler des Öffnens (2, 3, 5) als
  Laufzeitfehler. Gemeldet wird die Zeile des Aufrufers. Der Zeilenmodus von
  `ReadKey` über stdin (Etappe 8) entfällt unter `wasip1` (Abweichung,
  CHANGELOG: inkompatibel).
- **`KeyPressed`:** schreibt die Ausgabe (`Flush(Output)`, damit Schleifen
  ohne `Delay` den Bildschirm zeigen), schaltet die Datei auf nicht
  blockierend (`fd_fdstat_set_flags` mit `NONBLOCK`) und versucht, eine
  Taste zu lesen: `EAGAIN` → `False`; ein Byte → das ganze Zeichen lesen und
  merken, `True`; Dateiende → `True` (`ReadKey` liefert dann `#26`). Stehen
  von einem Zeichen noch Bytes aus, ist `KeyPressed` ohne Lesen `True`. Nicht über `poll_oneoff`: wazero prüft
  dabei für blockierende Dateien nur, ob stdin bereit ist. `ReadKey` schreibt
  ebenso vorher die Ausgabe (`Flush(Output)`, entschieden Dec 10, 2026: die
  Tastatur-Datei ist nicht stdin, ein `Write('Weiter? ')` davor bliebe sonst
  im Puffer) und schaltet vor dem Lesen wieder auf blockierend (nur bei
  Wechsel).
- **`pascal run`:** `runner.Options.Keyboard` (Schnittstelle mit
  blockierendem Lesen und „Taste da?“); der Runner legt die Datei als
  `/.keyboard` über das Wurzelverzeichnis (eigenes `experimental/sys.FS`
  um `sysfs.DirFS`, die Datei erscheint in keinem Verzeichnis, eigenes
  `sys.File` mit `SetNonblock` und `EAGAIN`) und setzt
  `KEYBOARD_IN=/.keyboard`, wenn `Env` keinen Wert dafür hat.
  `cmd/pascal` (einzige Stelle mit `golang.org/x/term`): ein Leser für
  `os.Stdin`; ist stdin ein Terminal, schaltet der erste Tastaturzugriff in
  den Raw-Mode, das nächste Lesen von stdin zurück in den Zeilenmodus, das
  Programmende (auch Laufzeitfehler und Abbruch) immer zurück. Im Raw-Mode
  wird `\n` der Ausgabe zu `\r\n` (Unix, `OPOST` aus) und Sequenzen
  werden wie oben verworfen. Strg+C (`$03`) beendet `pascal run` auch im
  Raw-Mode wie bisher (`ESC[0m`, Exit-Code 130; entschieden Dec 10, 2026);
  `ReadKey` sieht unter `pascal run` also nie `#3` (Abweichung). Ist stdin kein Terminal (Pipe,
  Datei), lesen Tastatur und stdin denselben Strom: `ReadKey` nimmt das
  nächste Byte, `ReadLn` die nächste Zeile.
- **`win32`/`win64` gleich in dieser Etappe** (entschieden Dec 10, 2026),
  gleicher Code in `rtl/crt.pas` unter `{$IFDEF MSWINDOWS}` mit eigenen
  `external`-Deklarationen (`GetStdHandle`, `GetConsoleMode`,
  `PeekConsoleInputW`, `ReadConsoleInputW`, `PeekNamedPipe`, `CreateFileW`).
  Codepoint, ausstehende Bytes und Scancode nach `#0` laufen über denselben
  Puffer wie unter `wasip1`, ebenso `_ReadKeyW`. Woher die Tasten kommen,
  in dieser Reihenfolge:
  1. `KEYBOARD_IN` gesetzt: aus dieser Datei (nativer Pfad), Format und
     Übersetzung wie oben; Fehler beim Öffnen wie oben (Runtime error 2, 3,
     5). `KeyPressed`: bei einer Pipe über `PeekNamedPipe`, bei einer Datei
     immer `True` (Daten oder Dateiende). Vor allem für Tests und
     Automatisierung (Vorschlag, angenommen Dec 10, 2026).
  2. stdin ist eine Konsole (`GetConsoleMode` gelingt): Tastenereignisse
     über `ReadConsoleInputW` (blockierend) und `PeekConsoleInputW`
     (`KeyPressed`). Die Konsole teilt einen Eingabepuffer zwischen
     Tastenereignissen und `ReadFile` mit Zeilenbearbeitung: Was vor einem
     `ReadLn` getippt wurde, bleibt erhalten, ohne Umschalten des Modus.
  3. sonst (Pipe, Datei): derselbe Strom wie stdin wie bei `pascal run`
     ohne Terminal: `ReadKey` nimmt das nächste Byte aus dem Puffer von
     `Input`, `ReadLn` die nächste Zeile; Übersetzung wie oben.
     `KeyPressed`: Bytes im Puffer von `Input`, sonst `PeekNamedPipe`
     (Daten oder geschlossene Pipe → `True`), bei einer Datei `True`. Ein
     GUI-Programm ohne stdin bekommt `#26`.

  Der Zeilenmodus von `ReadKey` (Etappe 8) entfällt auch unter Windows
  (CHANGELOG: inkompatibel). `ReadKey` und `KeyPressed` schreiben vorher die
  Ausgabe (`Flush(Output)`).
- **Übersetzung der Konsolen-Ereignisse** (nur Fall 2):
  - Nur `KEY_EVENT` mit `bKeyDown` zählt, `wRepeatCount`-mal. Loslassen,
    Umschalttasten allein (Shift, Strg, Alt, Feststell-, Num- und
    Rollen-Taste), Maus, Fokus, Menü und Fenstergröße verwirft `KeyPressed`
    aus dem Puffer (`ReadConsoleInputW`), damit sie sich nicht stauen.
  - Zeichen (`UnicodeChar` ≠ 0, nicht Alt ohne Strg): Codepoint wie oben;
    keine Übersetzung `$7F` → `#8` (Windows liefert für die Rücktaste schon
    `#8`, Strg+Rücktaste ergibt `#127` wie in TP). Surrogate ergeben U+FFFD
    wie Zeichen ab U+10000 in der Datei. AltGr (Strg+Alt) ergibt das
    Zeichen; Alt+Ziffernblock liefert sein Zeichen beim Loslassen von Alt.
  - Sondertasten: `#0`, dann der Scancode, wie TP. Grundlage ist
    `wVirtualScanCode` (Scancode der Taste, wie ihn das BIOS liefert): F1–F10
    59–68, Pos1 71, Pfeil hoch 72, Bild↑ 73, Pfeil links 75, Pfeil rechts
    77, Ende 79, Pfeil runter 80, Bild↓ 81, Einfg 82, Entf 83, Shift+Tab 15,
    Alt+Buchstabe der Scancode der Taste (Alt+Q 16 … Alt+M 50, physische
    Lage wie bei TP mit `KEYB`). Mit Umschalttasten nach Tabelle:
    Shift+F1–F10 84–93, Strg+F1–F10 94–103, Alt+F1–F10 104–113, Alt+1 bis
    Alt+= 120–131, Strg+Pfeil links/rechts 115/116, Strg+Ende 117,
    Strg+Bild↓ 118, Strg+Pos1 119, Strg+Bild↑ 132; Strg+@ (Strg+2) `#0#3`
    wie oben.
  - F11/F12 werden geliefert (entschieden Dec 10, 2026), mit den Codes von
    `INT 16h` Funktion 10h: F11/F12 133/134, Shift 135/136, Strg 137/138,
    Alt 139/140. TP-ANNAHME: Ebenso die übrigen erweiterten Codes dieser
    Funktion (Strg+Pfeil hoch/runter 141/145, Strg+Einfg/Entf 146/147,
    Strg+Tab 148, Alt+Pos1 151, Alt+Pfeil hoch 152, Alt+Bild↑ 153, Alt+Pfeil
    links/rechts 155/157, Alt+Ende 159, Alt+Pfeil runter 160, Alt+Bild↓ 161,
    Alt+Einfg/Entf 162/163). TP 6.0 liest mit Funktion 0 und bekäme sie
    nicht. Graue Tasten liefern immer `#0`, nicht `#$E0` wie Funktion 10h.
  - Strg+C beendet das Programm weiter, wie bei `pascal run`
    (entschieden Dec 10, 2026): `ENABLE_PROCESSED_INPUT` bleibt an, `ReadKey`
    sieht nie `#3`, `CheckBreak` bleibt ohne Wirkung. Abweichung zu
    `pascal run`: Windows beendet den Prozess selbst, ohne `ESC[0m`, ohne
    Exit-Prozeduren, Exit-Code `$C000013A`. Ein eigener Handler
    (`SetConsoleCtrlHandler`) läuft in einem anderen Thread, dort schlägt
    die Stapelprüfung im Prolog fälschlich an (202, `{$S-}` schaltet sie nicht
    ab); das bleibt einer späteren Etappe.
- **Plattformunterschied:** Unter Windows gibt es über die Konsole
  Sondertasten (Pfeile, F-Tasten, Alt+Taste), unter `wasip1` und mit
  `KEYBOARD_IN` nicht (Escape-Sequenzen werden verworfen); nach
  docs/abweichungen.md.

**Tests (zuerst):**

- Harness: `name.keys` (rohe Bytes) wird als `/.keyboard` ins Wurzelverzeichnis
  des Testfalls gelegt, `KEYBOARD_IN=/.keyboard` gesetzt. Die Windows-Läufe
  (`TestProgramsWin32`/`TestProgramsWin64`, auch unter Wine) setzen
  `KEYBOARD_IN` auf den Pfad von `name.keys`; dieselben Programme laufen so
  auf allen drei Zielen. Ausnahme: fehlendes `KEYBOARD_IN` (Runtime error 1)
  gibt es nur unter `wasip1` (`win32Skip`/`win64Skip`), Windows liest dann
  stdin.
- `testdata/windows/`: `ReadKey` und `KeyPressed` ohne `KEYBOARD_IN` mit
  Pipe als stdin (Bytes nacheinander, gemischt mit `ReadLn`, Dateiende).
- Konsole: Go-Test nur unter Windows (nicht Wine) mit Pseudokonsole
  (`CreatePseudoConsole`/`CreateProcessW` über `syscall`, nur Testcode),
  Eingabe im win32-input-mode (`ESC[vk;sc;uc;kd;cs;rc_`) mit Scancode und
  Umschalttasten: Zeichen, Umlaut, AltGr, Sondertasten mit und ohne
  Umschalttasten, F11/F12, `wRepeatCount`, `KeyPressed` ohne Verbrauch,
  `ReadKey` gemischt mit `ReadLn`. Zuerst ein kurzer Versuch, ob die
  Pseudokonsole diese Folgen als Tastenereignisse weitergibt; sonst
  Konsole nur von Hand unter Windows Terminal und conhost.
- `testdata/etappe44/`: Buchstaben, Strg+A/C/Z, Enter, Tab, Esc, `$7F` → `#8`,
  `$00` → `#0#3` (auch über `WideChar`), Umlaut und `€` als Bytes in `Char`
  und als `WideChar`, `Char` und `WideChar` gemischt (Rest verworfen),
  ungültiges UTF-8 und Zeichen ab U+10000 → `#$FFFD`, Dateiende → `#26`; `ReadKey` gemischt mit
  `ReadLn` (stdin aus `.in`); `KeyPressed` bis zum Dateiende; `WideChar` als
  Wertparameter und im Vergleich; fehlendes `KEYBOARD_IN` → Runtime error 1,
  fehlende Datei → Runtime error 2.
- `etappe8/readkey` und `etappe8/zahlen` bekommen eine `.keys`.
- Typprüfung: Symbol-Golden-Test für `W := ReadKey` (Aufruf von `_ReadKeyW`).
- `runner`: Tastatur aus einem Puffer (blockierend, `EAGAIN`, Dateiende,
  `/.keyboard` nicht im Verzeichnis, `KEYBOARD_IN` aus `Env` hat Vorrang),
  `Example`. `cmd/pascal`: Pipe als Tastatur und stdin; Raw-Mode von Hand
  unter Windows Terminal, conhost und einem Unix-Terminal.

**Doku:** docs/language.md (Crt: `ReadKey`, `KeyPressed`, `KEYBOARD_IN`,
Tabelle der Codes samt Sondertasten unter Windows, `WideChar`;
Laufzeitfehler 1/2), docs/abweichungen.md (Sondertasten nur unter Windows,
Strg+C unter Windows), `runner`-Doku, README (`pascal run`), Kopfkommentar
von `rtl/crt.pas`, PLAN.md, CHANGELOG.

**Nicht enthalten:** Sondertasten mit Escape-Sequenzen unter `wasip1` und
in `KEYBOARD_IN` (Pfeile, Funktionstasten, Alt+Taste), Strg+C/Strg+Break
unter Windows über einen eigenen Handler (`CheckBreak`), Änderungen
am Playground (eigenes Repository; braucht danach eine TPWA-Version mit
dieser Etappe; `fd_read`/`EAGAIN` für die Tastatur-Datei, bei `EAGAIN` kurz an
den Browser abgeben, damit Tastendrücke ankommen).

## Etappe 45: `case` mit Sprungtabellen (alle Ziele) ✅

**Erledigt (Dec 11, 2026).** Baut auf `a312fa5` auf. Alle Tests auf
`wasip1`, `win32` und `win64` grün, auch mit `-noopt`, bis auf
`windows/diskfree`: Dieser Test schlug auf dem Entwicklungsrechner (WSL)
schon an `a312fa5` fehl. Nachtrag: Es war ein Fehler des Tests, nicht von
`DiskFree`. Aus WSL liegt sein Verzeichnis unter `\\wsl.localhost\…` und damit
auf keinem Laufwerk; er wechselt jetzt vor dem Vergleich auf das
Systemlaufwerk.

**Umsetzung und Abweichungen vom Plan** (der Plan folgt darunter
unverändert):

- `ir.Switch` in `ir/ir.go`; Lowering in `ir/lower.go`: `caseLabels` (Marken
  kürzen, leere Bereiche weglassen), `planSwitch` (Schwellen und Tabelle),
  `caseSwitch`. Ohne Tabelle bleibt der Code byte-gleich (an drei Programmen
  für `win32`/`win64`, zweien für `wasip1` verglichen).
- **Vierte Schwelle `switchPerLabel`:** höchstens 64 Einträge je Marke.
  Sonst ergäben vier breite Bereiche wie `0..1000, 1001..2000, …` (acht
  Vergleiche) eine Tabelle mit 4096 Einträgen, unter `win64` 32 KB; ein
  Quelltext von wenigen KB könnte so die Ausgabe von `pascal serve`
  aufblähen. Die übrigen Schwellen wie geplant: ab vier Marken
  (darunter sind es höchstens sechs Vergleiche), Spanne bis 4096,
  mindestens jeder vierte Eintrag belegt.
- **Selektor ohne Hilfswert:** Mit 32 Bit steht der Ausdruck selbst in
  `Switch.Sel` (wie `Branch.Cond`) statt eines `Get` auf einen `Temp`; das
  spart eine Registervariable und ein Kopieren. `PlacePos` und `Simplify`
  behandeln einen Selektor, der abbrechen kann. Mit 64 Bit bleibt der
  `Temp`, weil `br_table` den Wert zweimal braucht.
- `BlockOrder`: Nach einem `Switch` folgt zuerst ein Ziel, das in der
  Schleife bleibt (größte Schleifentiefe), sonst das erste in
  IR-Reihenfolge.
- Native Sprungtabellen: `x86/switch.go` und `amd64/switch.go`
  (`switchTo`, `jumpTable`, `fillTables`). Unter `win64` absolut, wenn die
  Daten 256 MB unter der 2-GB-Grenze enden (`gen.absTables`), sonst und
  mit `-noopt` über `lea`.
- Der Test-Haken `compiler.Options.inspect` wirkt jetzt für alle Ziele.

**Tests:** `testdata/etappe45` (`typen`, `schwellen`, `marken`, `ablauf`,
`fehler`, `fehler_selektor`, `fehler_zeiger`, `fehler_bereich`,
`bytecode`; Erwartungen mit dem Compiler an `a312fa5` erzeugt),
`compiler/etappe45_test.go`, `ir/switch_test.go`, `TestBlockOrderSwitch`,
`TestForwardTempsSwitch`, `TestRegCandidatesSwitch`, Encoder-Tests,
`TestJumpTables` (`jumptable_test.go`: jeder Tabelleneintrag auf einem
Befehlsanfang, unter `win64` auch mit Daten knapp unter und über 2 GB).
Dazu `FuzzCompile` eine Minute ohne Befund.

**Messung** (`testdata/bench`, Sekunden, beste von 5 Läufen, Ryzen 7 3800X,
Windows-Programme aus WSL gestartet, Start etwa 0,05 s enthalten;
`wasip1` mit `pascal run`):

| Programm | `win32` vorher | nachher | `win64` vorher | nachher | `wasip1` vorher | nachher |
| --- | --- | --- | --- | --- | --- | --- |
| `interp` (512 Befehle) | 0,89 | 0,24 | 0,87 | 0,23 | 3,55 | 3,31 |
| `interp` mit 4096 Befehlen | 1,15 | 0,63 | 1,12 | 0,67 | 3,71 | 3,31 |
| `bubble` | 0,31 | 0,31 | 0,17 | 0,17 | 1,24 | 1,23 |
| `fib` | 0,62 | 0,62 | 0,17 | 0,17 | 0,03 | 0,03 |
| `real` | 1,01 | 1,01 | 0,24 | 0,24 | 0,70 | 0,71 |
| `sieb` | 0,80 | 0,80 | 0,29 | 0,30 | 4,00 | 4,06 |
| `strings` | 1,82 | 1,82 | 0,64 | 0,65 | 1,77 | 1,80 |

Das Ziel „mindestens doppelt so schnell“ ist mit 512 Befehlen erreicht
(3,7-mal unter `win32`, 3,8-mal unter `win64`), mit 4096 **nicht** (1,8-
und 1,7-mal): Eine zufällige Folge dieser Länge sagt die CPU kaum noch
voraus, und jeder falsch vorhergesagte indirekte Sprung kostet mehr als
die gesparten Vergleiche. Der Übergang liegt zwischen 512 und 1024
Befehlen. Echte Programme eines Interpreters bestehen meist aus kürzeren
Schleifen; `interp.pas` ist deshalb auf 512 gestellt. Unter `wasip1` ist
der Gewinn klein (7 bis 11 %). Die übrigen Benchmarks liegen innerhalb
von 2 %.

**Plan:**

**Ziel:** Eine `case`-Anweisung mit vielen dicht liegenden Marken springt
in konstanter Zeit zum passenden Zweig, statt die Marken nacheinander zu
vergleichen. Unter `wasip1` mit `br_table`, unter `win32`/`win64` über eine
Sprungtabelle in `.rdata`. Voraussetzung für einen schnellen
WASM-Interpreter in Pascal (spätere Etappen: Hauptschleife mit einem
`case` über rund 200 Befehle), nützt aber auch Lexern, Zustandsautomaten
und Menüs.

**Ausgangslage** (`a312fa5`): `fnState.caseStmt` in
`compiler/internal/ir/lower.go` legt den Selektor in einen `Temp` und
erzeugt je Zweig einen `Branch` mit `Eq`/`Ge`/`Le`, durch `Or`/`And`
verknüpft. Für die *n*-te Marke laufen *n* Vergleiche; bei 200 Marken im
Mittel 100 je Durchlauf.

**Entscheidungen (Vorschlag, Dec 11, 2026; vor Beginn bestätigen):**

- Neuer IR-Abschluss `Switch`; das Lowering entscheidet je `case`, ob es
  `Switch` oder die bisherige Kette erzeugt. Die Entscheidung hängt nicht
  von `{$O}`/`-noopt` ab: `br_table` ist unter WASM die direkte
  Übersetzung, und `{$O-}`/`-noopt` sollen langsamen Code nicht künstlich
  noch langsamer machen. `-noopt` übersetzt `Switch` in den Backends nur
  ohne Feinheiten (siehe unten). `TestSwitchSameAsOption` bleibt gültig.
- Ohne Sprungtabelle (zu wenige oder zu verstreute Marken) bleibt der Code
  byte-gleich wie an `a312fa5`.
- Kein Aufteilen in mehrere dichte Bereiche (Cluster) und keine binäre
  Suche über verstreute Marken in dieser Etappe.

### IR

```go
// Switch springt nach Targets[Sel - Lo], wenn Sel - Lo (vorzeichenlos, in
// der Breite von Sel) kleiner als len(Targets) ist, sonst nach Default.
type Switch struct {
	Sel     Expr     // I32 oder I64
	Lo      int64    // kleinste Marke (Bitmuster bei LongWord und QWord)
	Targets []*Block // ein Eintrag je Wert Lo .. Lo+len-1
	Default *Block
}
```

- `Succs` liefert die Ziele ohne Doppelte (Reihenfolge des ersten
  Auftretens, dann `Default`), `String` eine lesbare Form für Dumps.
- Der vorzeichenlose Vergleich von `Sel - Lo` ist für Selektoren mit und
  ohne Vorzeichen richtig, weil die Marken vorher auf die Breite des
  Selektors gekürzt werden (siehe Lowering) und zwischen `Lo` und der
  größten Marke in der Ordnung des Selektortyps kein Überlauf liegt.

### Lowering (`caseStmt`)

- **Marken vorbereiten:** `check` lässt Marken außerhalb des Selektortyps
  (`-1` oder `300` bei `Byte`), doppelte Marken und leere Bereiche
  (`9..5`) zu; die Bedeutung bleibt die der Kette. Jede Grenze wird wie in
  `caseConst` auf die Breite des Selektors gekürzt (32 oder 64 Bit; bei
  `LongInt` trifft `5000000000` also weiter 705032704) und in der Ordnung
  des Selektortyps verglichen (`LongWord`/`QWord` ohne Vorzeichen);
  danach leere Bereiche fallen weg. Bei doppelten Marken gewinnt der erste
  Zweig.
- `Marken` = Zahl der übrigen Marken, ein Bereich `a..b` zählt als eine
  (er kostet in der Kette nur zwei Vergleiche). `Anzahl` = Zahl der
  verschiedenen abgedeckten Werte. `Spanne` = größte − kleinste Marke + 1.
- **`Switch`, wenn** `Marken ≥ 4`, `Spanne ≤ 4096` und
  `Spanne ≤ 4 · Anzahl`; sonst die bisherige Kette. Geprüft wird in dieser
  Reihenfolge und zuerst als `größte − kleinste < 4096` (vorzeichenlos in
  64 Bit; das `+ 1` liefe bei `0..High(QWord)` über); erst danach werden
  Werte ausgeschrieben. Schwellen als Konstanten in `lower.go`, in
  docs/etappen.md mit Begründung; nach der Messung ggf. anpassen.
- Tabelle: Eintrag je Wert der Spanne = Block des ersten Zweigs mit dieser
  Marke, Lücken = `Default`. `Default` ist der `else`-Teil bzw. der Block
  nach dem `case`.
- Der Selektor wird wie bisher einmal in einen `Temp` ausgewertet (Typ
  `LongInt` bzw. `Int64`/`QWord`); `Switch.Sel` liest ihn (`Get`), damit
  „Werte im Block“ und Registervariablen greifen. Typen unter 32 Bit
  (`Byte`, `Char`, Aufzählungen, `ShortInt`, `WideChar` …) wie heute
  erweitert.

### Durchgänge in `ir` und `analysis`

- `Simplify`: Sprünge auf leere Blöcke auch in `Targets`/`Default`
  auflösen; ein `Switch`, dessen Ziele alle gleich sind (auch `Default`),
  wird `Jump`, wenn `Sel` nicht abbrechen kann. Für einen konstanten
  Selektor gibt es keine Regel: `Sel` ist immer ein `Get`.
- `PlacePos`: `Sel` wie die Bedingung eines `Branch` (eine Stelle nur,
  wenn der Ausdruck sie braucht); `Switch` selbst kann nicht abbrechen.
- `analysis/regvars.go` (`visitVars`), `native/temps.go` (`TempCounts.Term`)
  und `x86/regvar.go` (`usesI64`): `Sel` zählt wie `Branch.Cond`.
- `native/order.go` (`BlockOrder`): Nach einem `Switch` fällt nichts durch;
  es folgt der nächste freie Block in IR-Reihenfolge, die Zweige also in
  Quelltextreihenfolge. Seltene Ziele (`native.Rare`) ans Ende.

### WASM (`codegen/structure.go`, `codegen/dispatch.go`)

- **Strukturierung:** Alle Vorwärtsziele eines `Switch` brauchen einen
  umschließenden `block`, weil `br_table` nur Sprungtiefen kennt.
  `analyze` markiert sie deshalb wie Zusammenflüsse (`merge`), auch wenn
  sie nur einen Vorgänger haben; Rückwärtsziele (Zweig mit `Continue`
  nach dem Vereinfachen: Ziel ist der Schleifenkopf) bekommen die Tiefe
  der `loop`. `nodeWithin` schachtelt die Blöcke in umgekehrter
  Postordnung wie bisher, dann `Sel`, bei `Lo ≠ 0` `i32.sub` und
  `br_table` mit den Tiefen der Ziele und `Default`. Bei 64 Bit davor
  `Sel - Lo`, `i64.ge_u` gegen die Länge und `br_if` zum `Default` (kein
  `if`, damit die Sprungtiefen gleich bleiben); danach noch einmal
  `Sel - Lo` mit `i32.wrap_i64` (`Sel` ist ein `Get` ohne Nebenwirkung).
  Eine neue Hilfe `brDepth(from, to, ctx)` liefert die Tiefe, die
  `doBranch` heute nur ausgibt.
- **Dispatch-Schleife** (Routinen mit `goto`): `br_table` auf kleine
  Blöcke, die je `goSeg` aufrufen.
- `wasm.Code`: `BrTable(targets []uint32, def uint32)` (heute nur von Hand
  in `dispatch.go`).

### `win32` (`x86/gen.go`) und `win64` (`amd64/gen.go`)

- **Prüfen und springen:** `Sel` in ein Register (eine Registervariable
  direkt), bei `Lo ≠ 0` `sub`/`lea r, [r-Lo]` in ein freies Register,
  `cmp r, n-1` / `ja Default`, dann
  - `win32`: `jmp [r*4 + Tabelle]` (Einträge `obj.Abs32` auf Stellen in
    `.text`);
  - `win64`: `jmp [r*8 + Tabelle]` mit `Mem.Abs` (Einträge `obj.Abs64`),
    wenn die Daten mit Reserve unter 2 GB enden, sonst
    `lea t, [rip+Tabelle]` / `jmp [t + r*8]`. Die Bedingung aus Etappe 40
    (`gen.abs32`) sieht nur das Ende von `.data`; die Tabelle liegt
    dahinter in `.rdata`, deshalb 256 MB Abstand zur Grenze.
  - `win64`, Register: Hilfsregister (`t`, Ergebnis von `lea`/`sub`) kommen
    aus `alloc`, kein festes `r11` (gehört zum Wertestapel und kann `Sel`
    enthalten). Als Index zählt das ganze Register, ein I32-Wert gilt aber
    nur in den unteren 32 Bit: Ohne `sub`/`lea` in 32 Bit davor wird er wie
    bei `ExtU64` erweitert (`mov r32, r32`, entfällt bei `val.hi0`).
  - `win64`, 64-Bit-Selektor: Passt `Lo` nicht in 32 Bit mit Vorzeichen
    (`Int64` um 2⁴⁰, `QWord` nahe `High`), erst `mov t, imm64`, dann `sub`.
  - 64-Bit-Selektor unter `win32` (`Int64`/`QWord` in `edx:eax`): nach
    `sub`/`sbb` mit `Lo` zum `Default`, wenn die obere Hälfte ≠ 0 ist,
    dann wie oben mit der unteren Hälfte.
- **Tabelle:** je `Switch` ein Bereich in `.rdata` (auf 4 bzw. 8 Byte
  ausgerichtet). Die Einträge zeigen auf Marken im Code; sie werden erst
  nach `Finish` (Relaxation) als Relocations auf Versätze in `.text`
  geschrieben, wie die Tabelle der Code-Adressen aus Etappe 34. Doppelte
  Ziele zeigen auf dieselbe Marke.
- **Werte im Block:** Ein Ziel, dessen einziger Vorgänger der `Switch` ist,
  übernimmt den Stand am Ende des Blocks wie bei `Branch` (`startCache`,
  unverändert). Dafür müssen die Register, die die Sprungfolge verändert,
  über `alloc`/`toReg` geholt werden, damit ihre Einträge vergessen sind.
  Registervariablen bleiben gültig.
- **Stellen:** Die Tabelle der Code-Adressen ist nicht betroffen
  (Tabellen liegen in `.rdata`); jedes Ziel ist ein Blockanfang mit eigener
  Stelle.
- **`-noopt`:** Selektor über den Wertestapel ohne Registervariablen, sonst
  gleich (eine Sprungtabelle ist die direkte Übersetzung von `Switch`).
- **Encoder:** `jmp [r*4+disp32]`, `jmp [r*8+disp32]`, `jmp [t+r*8]`,
  `ja rel8/rel32`; Tests mit `objdump`-Gegenprobe.

### Nicht in dieser Etappe

Aufteilen in dichte Bereiche mit Vergleichen dazwischen, binäre Suche über
verstreute Marken, Tabellen für Ketten aus `if … else if` mit Vergleichen
desselben Werts, Zweige, die nur einen Wert berechnen (Werttabellen statt
Sprungtabellen).

### Tests

- Alle Tests auf allen Zielen grün, auch mit `-noopt`, `{$R+}` und
  `-nolines`; Fehlerstellen unverändert.
- `testdata/etappe45` (alle Ziele, gleiche Ausgabe):
  - `typen.pas`: `case` über `Byte`, `Char` (`'a'..'z'` als Bereich neben
    mindestens drei weiteren Marken), `WideChar`, Aufzählung, `ShortInt`
    mit negativen Marken, `LongInt` mit `Lo` < 0, `LongWord` mit Marken
    über 2³¹, `Int64` um 2⁴⁰, `QWord` nahe `High(QWord)`, `Integer`
    (64 Bit unter `win64`); jeweils mindestens vier Marken und Werte
    unter, in und über der Spanne sowie in Lücken.
  - `schwellen.pas`: drei Marken und drei Bereiche (Kette), vier dichte
    Marken und vier Bereiche (Tabelle), Spanne genau `4 · Anzahl` und knapp
    darüber, Spanne 4096 und 4097, `case` mit einem großen Bereich
    (`0..100000`) und mit `0..High(QWord)` (Kette).
  - `marken.pas`: Marken außerhalb des Typs (`-1` und `300` bei `Byte`,
    über 2³¹ bei `LongInt`), doppelte und überlappende Marken (erster Zweig
    gewinnt), leere Bereiche; jeweils als Tabelle und als Kette mit
    gleicher Ausgabe (an `a312fa5` erzeugt).
  - `ablauf.pas`: Selektor mit Nebenwirkung (Funktion zählt Aufrufe, genau
    einmal), verschachtelte `case`, `case` in Schleifen mit `Break`/
    `Continue` als ganzem Zweig (Rückwärtsziel), `Exit` in einem Zweig,
    `case` in einer Routine mit `goto` (Dispatch-Schleife unter WASM),
    leerer Zweig, Zweige mit mehreren Marken und Bereichen, ohne `else`.
  - `fehler.pas`: Laufzeitfehler im Selektor (Division durch 0) und in
    einem Zweig melden die richtige Zeile; mit `{$R+}` Bereichsfehler in
    einem Zweig.
  - `bytecode.pas`: kleine Stapelmaschine mit rund 40 Befehlen, die ein
    festes Programm ausführt (Ausgabe einer Prüfsumme). Das Programm nutzt
    alle Befehle etwa gleich oft, damit die Messung nicht von der Lage
    weniger Marken abhängt; auch als Benchmark `testdata/bench/interp.pas`.
- `ir`: Lowering-Test (Switch oder Kette je nach Schwelle, `Lo`, Lücken,
  `Default`, doppelte Marken), `Simplify` mit `Switch` (gleiche Ziele,
  Sprünge auf leere Blöcke), `PlacePos` mit `Switch`.
- `native`: `TestBlockOrderSwitch`; `analysis`: Lesezugriff von `Sel`.
- `codegen`: Module mit `Switch` werden von wazero validiert; Struktur mit
  Rückwärtszielen und gemischten Ziel-Arten.
- `x86`/`amd64`: Encoder-Tests; ein Test, der in einer übersetzten `.exe`
  jeden Tabelleneintrag auf einen Befehlsanfang prüft (wie
  `TestPCTable`), unter `win64` auch mit Daten knapp unter und über 2 GB
  (wie `TestWin64HugeData`, mit höherem `Limits.MaxStaticData`).
- `size.golden` aller Ziele neu.
- **Messung:** `testdata/bench/interp.pas` unter allen drei Zielen vor
  und nach der Etappe (Ryzen 7 3800X, Windows 11 nativ und `pascal run`,
  beste von 5 Läufen); übrige Benchmarks dürfen höchstens 3 % langsamer
  werden (Messrauschen).

### Doku

`docs/language.md` (`case`: Übersetzung mit Sprungtabelle, keine
Änderung der Bedeutung), PLAN.md „Architektur“ (IR-Abschluss `Switch`),
CLAUDE.md (Pipeline), CHANGELOG, `docs/etappen.md` mit Messwerten und den
gewählten Schwellen.

**Fertig, wenn:** alle Tests auf allen Zielen grün sind (auch `-noopt`),
`case` mit vier und mehr dichten Marken auf allen Zielen über eine
Sprungtabelle bzw. `br_table` läuft, `interp.pas` unter `win32` und
`win64` mindestens doppelt so schnell und unter `wasip1` schneller ist als
an `a312fa5` und kein anderer Benchmark mehr als 3 % langsamer.

## Etappe 46: `library`/`exports` entfernen, `absolute` auf Variablen, offene Array-Parameter ✅

**Ziel:** TPWA übersetzt Programme, wie Turbo Pascal, und keine
Bibliotheken: `library` und `exports` (Etappe 31) entfallen ersatzlos, samt
der Go-API dafür. Neu sind zwei Sprachmittel des Originals: `absolute` auf
eine andere Variable (TP 6.0) und offene Array-Parameter `array of T`
(TP 7.0). Alles gilt für `wasip1`, `win32` und `win64`.

Die zuvor geplante Etappe 46 (DLLs unter Windows, `{$E}`/`{$EXTENSION}`)
wird nicht umgesetzt; ihr Plan steht nur noch im Git-Verlauf
(Commit `5c97004`).

**Erledigt (Dez 12, 2026).** Umgesetzt wie geplant, mit diesen Einzelheiten:

- Offene Array-Typen vergleicht `types.Identical` (gleicher Elementtyp)
  statt einer Tabelle je Elementtyp im `checker`: Das gilt auch zwischen
  Units ohne gemeinsamen Zustand. `types.OpenArray.Size` ist −1, damit eine
  versehentliche Verwendung als Größe auffällt.
- `ir.StackCopy` braucht in `PlacePos` keinen eigenen Fall: Der einzige
  Abbruch (202) trägt die Stelle der Deklaration selbst (`Func.PosID`).
- Ein konstanter Index wird mit `{$R+}` ebenfalls gegen `High(A)` geprüft.
- Überlagerungen vergrößern ihr Ziel nicht, wo es der Aufrufer anlegt:
  per Adresse übergebene Parameter (auch strukturierte `const`-Parameter),
  `Self` und strukturiertes `Result`. Dort haftet wie in TP das Programm.
- Weitere Überlagerungen globaler Variablen zählen nur mit dem Platz, um den
  sie ihr Ziel vergrößern, gegen `Limits.MaxStaticData`.
- Programme ohne die neuen Sprachmittel sind auf allen Zielen byte-gleich zu
  Etappe 45 (alle `testdata` und `demos`, mit und ohne `-noopt`).

**Reihenfolge:** die drei Abschnitte nacheinander, je ein Commit mit grünen
Tests. Das Entfernen kommt zuerst, damit die neuen Teile nicht mehr auf
Bibliotheken Rücksicht nehmen müssen.

**Grundlage:** „Turbo Pascal 7.0 Language Guide“, S. 52/53 (Absolute
variables) und S. 112–114 (Open-array parameters).

**Entscheidungen:**

- `library` am Dateianfang ist wieder ein gewöhnlicher Bezeichner und damit
  Error 36 („BEGIN expected“) wie in TP 6.0, ohne eigenen Hinweis; ebenso
  `exports` vor `begin`. Error 916 entfällt, die Nummer wird nicht neu
  vergeben.
- `absolute` nimmt nur einen Variablenbezeichner, auch `Unit.Variable`.
  Feste Adressen (`absolute $0040:$0049`) bleiben Error 902, weil es den
  DOS-Speicher nicht gibt.
- Eine Überlagerung darf größer sein als ihr Ziel, wie in TP. TPWA
  vergrößert dann den Speicherplatz des Ziels, soweit es ihn selbst anlegt
  (Abschnitt 2). Grund: `Integer` hat hier 4 bzw. 8 statt 2 Byte, deshalb
  wird `array[1..2] of Integer absolute L` (`L: LongInt`) größer als `L`
  und überschriebe sonst still fremde Variablen.
- Schreibschutz geht auf die Überlagerung über: typisierte Konstanten und
  `const`-Parameter bleiben auch über `absolute` schreibgeschützt.
- Offene Arrays gelten immer, unabhängig von `{$P}`
  (`// TP-ANNAHME`: Das Handbuch nennt `{$P+}` im Abschnitt über offene
  Arrays, beschreibt `array of T` an anderer Stelle aber ohne diese
  Bedingung). `{$P}` bleibt ohne Wirkung.
- Wertparameter `array of T` kopiert der Aufgerufene auf den Stack, wie TP.
  Der Heap kommt dafür nicht in Frage: `MemAvail` änderte sich, `{$M …,0}`
  ließe keine Kopie zu, und ein `Release` im Rumpf gäbe sie frei.

### 1. `library` und `exports` entfernen

- **Frontend:** `parser.library`, `exportsSection`, `isExportsStart` und der
  Parameter `allowExports` von `block`/`decls`; `ast.Program.Library`,
  `ast.ExportDecl` samt Ausgabe in `print.go`; `check.Info.Exports`,
  `check.Export`, `exportDecl`, `exportBoundaryKind`, `exportNames`;
  `source.ErrInvalidExportName`. `boundaryKind`/`boundary` bleiben
  (`external`, `stdcall`/`cdecl`), ebenso die Auflösung von `System.Typ` in
  `namedType`, die nur nebenbei in Etappe 31 dazukam.
- **IR und Codegenerator:** `ir.Module.Library`/`Exports`/`Done`,
  `ir.Export`, der `_Done`-Zweig in `lowerer.body`, die zusätzlichen Wurzeln
  in `ir.Lower` und `analysis.Reachable`; `codegen.exportFunc`,
  `_initialize`. `_Done` in `rtl/system.pas` bleibt (`Terminate` ruft es),
  ebenso `boundaryVT`, `lowByteBool`, `emitCompBits` und `wasm.Export`.
- **Go-API (inkompatibel):** `compiler.Result.Library`, `runner.Load`,
  `runner.Library`, `runner.ExitError`, `Encode…`/`Decode…`, also ganz
  `runner/library.go`. `Run` meldet für ein Modul ohne `_start` nur noch
  „Modul exportiert kein _start“. Auch `compiler.Compile`/`Check` (Error 902
  unter Windows) und `pascal run` (Hinweis bei Bibliotheken) verlieren ihren
  Sonderfall.
- **Tests:** `testdata/etappe31/` bis auf `systemtyp`,
  `testdata/windows/fehler_library_*`, Parser-Golden `43_library`,
  `compiler/etappe31_test.go`, `runner/library_test.go`, die Beispiele dazu
  in `runner/example_test.go`, `TestCLILibrary`, der Bibliotheksteil von
  `TestWin64AppTypeAndLibrary`; im Harness `*.calls` mit `runLibraryCalls`
  und die Abfragen in `win32_test.go`/`win64_test.go`.
- **VS-Code-Extension:** `library`/`exports` in Grammatik, Formatierer und
  Faltung samt Tests und README; `absolute` als Schlüsselwort hinter dem Typ
  einer Variable.
- **Prüfung:** `.wasm` und `.exe` aller übrigen Testprogramme sind
  byte-gleich zu Etappe 45.

### 2. `absolute` auf eine Variable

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

**Syntax:** `Name: Typ absolute [Unit.]Variable;`, global (auch im
`interface`) und lokal. `absolute` bleibt ein normaler Bezeichner und wirkt
nur an dieser Stelle.

| Fall | Ergebnis |
| --- | --- |
| mehrere Namen (`A, B: Byte absolute X`) | Error 85 (`";" expected`) an `absolute`; das Handbuch erlaubt nur einen Namen (seit Etappe 52 erlaubt, wie gemessen) |
| zusätzlich ein Anfangswert (`absolute X = 5`) | Error 85 |
| Ziel ist keine Variable (Konstante, Typ, Funktion, Feld, Unit) | Error 20 (seit Etappe 52 die Nummern von TP) |
| Ziel unbekannt | Error 3 |
| Zahl oder `Segment:Offset` | Error 902 |

**Erlaubte Ziele:** globale und lokale Variablen (auch der umschließenden
Routine), Variablen anderer Units samt `Input`/`Output`, Parameter aller
Arten, auch untypisierte und offene Arrays, `Result`, `Self`, typisierte
Konstanten und andere Überlagerungen (Ketten). Das Ziel wird aufgelöst,
bevor der neue Name gilt: `X: Byte absolute X` in einer Prozedur meint das
äußere `X`. Bei `var`- und untypisierten Parametern liegt die Überlagerung
auf der übergebenen Variable, nicht auf der Adresse; damit geht das übliche
`procedure P(var X); var B: array[0..N] of Byte absolute X`.

**Umsetzung:**

- `ast.VarDecl.Absolute`; `types.Var.Absolute` zeigt auf die Wurzel einer
  Kette (Typ und Name bleiben die eigenen), `ReadOnly` kommt vom Ziel.
  `varDecl` legt für eine Überlagerung keinen statischen Speicher an.
- IR: Eine Überlagerung bekommt **keine** eigene `ir.Var`. Sonst hielten die
  nativen Backends zwei Variablen an derselben Adresse getrennt in Registern
  und im Wertespeicher (`cache.go`, `regvar.go`). Stattdessen ist jeder
  Zugriff ein `Load`/`Store` über `Addr{Wurzel}` mit dem Typ der
  Überlagerung, wie bei `T(v)` und `(@v)^`. `placeW` liefert diese Adresse,
  `directVar` meldet Überlagerungen nicht als direkte Variable.
- Die Wurzel gilt ab ihrer Deklaration als `Addressed`, nicht erst ab dem
  ersten Zugriff: So liegt sie im Frame und nie in einem Register. Die
  Prüfung ist beim Anlegen der Funktionen schon abgeschlossen.
- `forStmt` und `forIn` schreiben die Laufvariable heute mit `Set`; für
  Überlagerungen brauchen sie `Store`/`Load`. Alle Aufrufer von `variable`
  und `directVar` durchgehen.
- **Größe:** `check` merkt an der Wurzel die größte Größe und Ausrichtung
  aller Überlagerungen. `allocBSS`, `allocValue` und die drei
  `layout`-Funktionen reservieren so viel (neues Feld an `ir.Var`);
  `SizeOf` des Ziels ändert sich nicht. Ein einfacher Wertparameter, der zu
  klein ist, bekommt eine eigene Frame-Variable, in die der Prolog kopiert
  (wie `copyIns`). Bei `var`-Parametern und untypisierten Parametern haftet
  wie in TP das Programm.
- Doku-Hinweis: Was man über eine Überlagerung sieht, folgt dem Layout von
  TPWA (Größen, Ausrichtung, `string[n]` mit 256 Byte, Mengen mit 32 Byte),
  nicht dem von DOS. Nebeneinander deklarierte Variablen müssen nicht
  nebeneinander liegen.

### 3. Offene Array-Parameter

```pascal
procedure Clear(var A: array of Real);
var I: Integer;
begin
  for I := 0 to High(A) do A[I] := 0
end;
```

**Formaler Parameter:** `[var|const] Namen: array of T`, `T` ein
Typbezeichner oder `string`, sonst Error 12 (auch `array of array of …` und
`array of const`); hinter `array` ohne `of` Error 54. Erlaubt in Routinen,
Methoden (auch virtuell, Konstruktoren) und prozeduralen Typen, nicht als
Ergebnistyp oder Variablentyp. Ist oder enthält `T` eine Datei, nur mit
`var` (Error 126). Bei `external`, `stdcall` und `cdecl` Error 909.

**Aktueller Parameter** (Elementtyp muss derselbe Typ sein, sonst Error 26):

| Argument | Wirkung |
| --- | --- |
| Array-Variable mit Elementtyp `T`, beliebige Indexgrenzen | alle Elemente |
| Variable vom Typ `T` (geht vor: bei `T` = Array ist sie ein Element) | ein Element |
| offener Array-Parameter mit Elementtyp `T` | unverändert weitergereicht |
| Zeichenkettenkonstante oder Zeichen bei `T = Char`, nur Wert und `const` | je Byte ein Element, ohne Nullzeichen; `''` ist ein Element `#0` |
| dasselbe bei `T = WideChar` (eigene Erweiterung, TP kennt kein `WideChar`) | je UTF-16-Einheit ein Element (`'Größe'` = 5), ohne Nullzeichen; Zeichen ab U+10000 sind zwei Elemente (Surrogatpaar); `''` ist ein Element `#0` |
| Funktionsergebnis vom Typ Array, nur Wert und `const` | alle Elemente (wie bei gewöhnlichen Array-Parametern; in TP gibt es solche Funktionen nicht) |

Andere Ausdrücke vom Typ `T` (`Sum(5)`) sind Error 20, eine
`string`-Variable bei `array of Char` oder `array of WideChar` Error 26;
auch eine `Char`-Variable passt nicht zu `array of WideChar`. Für `var`
gelten die üblichen Regeln (Error 20 bzw. 122 bei Schreibschutz).

**Im Rumpf:** Index 0 bis `High(A)`. `Low(A)` ist die Konstante 0,
`High(A)` ein Laufzeitwert vom Typ `Integer`, `SizeOf(A)` ein Laufzeitwert
vom Typ `Cardinal` (Anzahl mal Elementgröße). Alle drei gelten für den
übergebenen Parameter; wo eine Konstante verlangt ist, sind `High(A)` und
`SizeOf(A)` Error 31. Erlaubt sind `A[I]`, `@A`, `for … in` (wie bei
Arrays), die Weitergabe als offenes Array oder untypisierter
`var`-Parameter (`FillChar(A, SizeOf(A), 0)`, `Move`, `BlockWrite`) und
`absolute A`. Zuweisung an oder von `A` als Ganzes und die Weitergabe als
gewöhnlicher Array-Parameter sind Error 26. Elemente eines
`const`-Parameters sind schreibgeschützt.

Ein konstanter Index unter 0 ist Error 76. Mit `{$R+}` prüft jeder Zugriff
gegen `High(A)` (Runtime error 201), ohne `{$R+}` wie in TP nichts.

**Umsetzung:**

- `ast.OpenArrayType` (nur aus `params`), `types.OpenArray` mit `Elem`.
  `check` legt je Elementtyp genau ein Objekt an (Tabelle im `checker`,
  kein globaler Zustand), damit `sameSig`, `types.SameProcSig` und
  überschriebene virtuelle Methoden weiter Typen über die Identität
  vergleichen. Alle Verzweigungen über `types.Type` durchgehen: `Size`
  eines offenen Arrays darf niemand als Größe benutzen.
- **Übergabe:** zwei IR-Parameter hintereinander, die Adresse des ersten
  Elements und `High` (`Layout.Integer`, also `i64` unter `win64`), bei
  allen drei Arten. Betroffen: `newFunc`, `funcSig`, `arg` (liefert dann
  zwei Werte), `emitCall`, `emitIndirect`, `methodInvoke` und der
  Konstruktoraufruf über `New`. `High` ist eine gewöhnliche
  Wertvariable, damit auch verschachtelte Routinen sie über den Static Link
  erreichen.
- **Zeichenkettenkonstanten:** `Char` benutzt die `PChar`-Literale
  (`pcharLit`), `WideChar` die `PWideChar`-Literale (`pwideLit`). Damit
  gelten dieselben Umwandlungsregeln wie dort, gleiche Literale teilen sich
  den Platz, und sie sind schreibgeschützt, auch über `@A`. `High` ist die
  Zahl der Bytes bzw. UTF-16-Einheiten minus 1, mindestens 0; bei `''` ist
  das vorhandene Nullzeichen das eine Element. Eine einzelne
  `Char`-Konstante wird bei `array of WideChar` wie sonst über ihren Code
  zum `WideChar` (`#228` = `'ä'`), nicht als UTF-8 gelesen.
- **Kopie bei Wertparametern:** neuer IR-Befehl `ir.StackCopy{Var, N}`, nur
  am Anfang des Rumpfs vor allen Anweisungen. Er belegt `N` Byte auf dem
  Stack, kopiert den Inhalt dorthin und trägt die neue Adresse als Adresse
  des Parameters (`Indirect`) ein. Reicht der Stack nicht: Runtime
  error 202 an der Deklaration, wie im Prolog. Der Vergleich darf bei
  großem `N` nicht überlaufen (`N` gegen den freien Rest).
  - `wasip1`: Schatten-Stack weiter senken, auf 16 Byte gerundet. `ret`
    stellt ihn schon heute aus `fp` wieder her; die Routine braucht dafür
    immer einen Frame. Liegt die Adresse zusätzlich im Frame
    (`generator.spill`), wird sie dort mitgeändert.
  - `win32`: `sub esp`, jede 4-KB-Seite der Reihe nach berühren wie im
    Prolog. Der Epilog rechnet `esp` schon aus `ebp`.
  - `win64`: ebenso; die Kopie liegt oberhalb des festen Ausgabebereichs
    (`[rsp+outBytes]`), `rsp` bleibt auf 16 Byte ausgerichtet. Eine solche
    Routine bekommt **keine Registervariablen**: Mit gesicherten Registern
    beschreiben die Unwind-Daten den Frame ab `rsp` (Etappe 40), und das
    stimmt nach dem Senken nicht mehr. Ohne Sicherungen steht `rbp` als
    Frame-Register in den Unwind-Daten. Gemerkte Parameterregister
    (`entryCache`) für die alte Adresse verwerfen.
  - Alle Stellen ergänzen, die über `ir.Instr` verzweigen: `ir/pos.go`,
    `analysis/regvars.go`, `native/temps.go`, `x86/regvar.go`,
    `amd64/gen.go` und die drei Codegeneratoren.
- **Bereichsprüfung:** `checkedIndex` mit Obergrenze als Ausdruck; ein
  Vergleich ohne Vorzeichen gegen `High` genügt.

### Nicht in dieser Etappe

`absolute` auf Felder, Elemente oder Zeigerinhalte (Erweiterung von
Free Pascal), feste Adressen, offene String-Parameter
(`OpenString`, `{$P+}`; jeder String hat ohnehin 256 Byte), Array-Werte in
Klammern (`[1, 2, 3]`, Delphi), `array of const`, `Slice`, dynamische
Arrays.

### Tests

- Alle bisherigen Tests auf allen Zielen grün, auch mit `-noopt` und
  `TestForceFrame`.
- **Entfernen:** `library X;` und `exports` in Programm und Unit sind
  Compilerfehler; `library` und `exports` als Variablennamen gehen weiter.
- **`testdata/etappe46/absolute`:** das Beispiel oben; `TextRec` über einer
  `Text`-Variable; Record über `LongInt` und `Double`; Kette; Ziel in
  anderer Unit und im `interface`; lokal auf lokal, global, Wertparameter,
  `var`-, `const`- und untypisierten Parameter, `Result`, `Self`, Variable
  der umschließenden Routine; Überlagerung als Laufvariable von `for` und
  `for … in`; größer als das Ziel, mit Nachbarvariablen, die ihren Wert
  behalten (global, lokal, Wertparameter).
- **Optimierung:** Schleifen, in denen abwechselnd über Ziel und
  Überlagerung geschrieben und gelesen wird (Registervariablen,
  Wertespeicher im Block), mit und ohne `-noopt` gleiche Ausgabe. Dazu ein
  Test, dass ein Programm ohne `absolute` denselben Code wie vorher erzeugt.
- **`testdata/etappe46/offen`:** `Clear` und `Sum` aus dem Handbuch,
  `PrintStr` mit `'Hello world'`, `'A'` und `''`; dasselbe mit
  `array of WideChar` (`'Größe'`, `'ä'`, `'€'`, `''`, `#228`, `#$20AC`, ein
  Emoji als Surrogatpaar, benannte Konstante, Konstante über 255 Byte), als
  Wert- und `const`-Parameter; alle Arten mit Elementen
  `Byte`, `Integer`, `Double`, `Single`, `Comp`, `string`, Record, Menge und
  Array; Grenzen wie `[-3..5]`, `[Char]` und Aufzählung; einzelne Variable;
  Weitergabe an `var`/`const`/Wert; Wertparameter, dessen Änderung den
  Aufrufer nicht trifft, auch rekursiv, mit zwei Kopien und mit frühem
  `Exit`; verschachtelte Routine; virtuelle Methode, Konstruktor über `New`,
  prozeduraler Typ; `for … in`, `SizeOf`, `FillChar`, `absolute`.
- **Laufzeitfehler:** 201 mit `{$R+}` bei Index −1 und `High + 1`; 202 bei
  zu großer Kopie mit Stelle der Deklaration; Division durch 0 in einer
  Routine mit Kopie nennt die richtige Zeile. Unter Windows Kopien von
  mehr als 4 KB und mehr als 64 KB (Schutzseite).
- **`win64`:** `TestUnwindWin64` um eine Routine mit Kopie erweitern, deren
  Aufrufer Registervariablen benutzt: Nach einem Fehler und nach der
  Rückkehr stimmen dessen Werte.
- **Fehlertests** (`.err`) für jede Zeile der Tabellen oben.
- `testdata/parser/absolute` (bisher Error 902) und der Fall in
  `parser_test.go` auf feste Adressen umstellen.

### Doku

- `docs/language.md`: Abschnitt „Bibliotheken“ samt Inhaltsverzeichnis,
  Verweisen (`ExitError` bei `ErrorAddr`, `{$O}`/`{$D}`/`{$R}` nach
  `library Name;`) und Error 916 streichen; neue Abschnitte „`absolute`“ und
  „Offene Array-Parameter“; `Low`, `High`, `SizeOf`; Text zu Error 902.
- `docs/abweichungen.md`: Zeile zu Etappe 31 streichen, `absolute` in der
  Zeile „Direktiven und `asm`“ auf feste Adressen beschränken, neue
  Annahmen (`{$P}`, Fehlernummern), Zeichenkettenkonstanten an
  `array of WideChar` und die Vergrößerung des Ziels eintragen.
- `README.md` (Bibliotheksabschnitt), `testdata/README.md` (`*.calls`),
  `CLAUDE.md`. In `docs/etappen.md` bei Etappe 31 den Hinweis „in Etappe 46
  wieder entfernt“ ergänzen; dort und im `CHANGELOG.md` führen Verweise auf
  den gestrichenen Abschnitt sonst ins Leere.
- `PLAN.md`: „Weggelassen“ (`absolute` nur noch mit festen Adressen),
  „Reservierte Wörter“, Tabelle der Erweiterungen (`library` streichen,
  offene Arrays mit Herkunft TP 7 und `Low`/`High` ergänzen), Go-API, Text
  zu `win64`.
- `CHANGELOG.md`: **inkompatibel**, Bibliotheken und ihre Go-API entfallen.

**Fertig, wenn:** im Repository außerhalb von Archiv und Changelog nichts
mehr an Bibliotheken erinnert, die Beispiele oben unter `wasip1`, `win32`
und `win64` die erwartete Ausgabe liefern, alle Fehlerfälle der Tabellen die
genannte Nummer ergeben und alle Tests auf allen Zielen grün sind, auch mit
`-noopt`.

## Etappe 47: Offene String-Parameter ✅

**Ziel:** `OpenString` und `var S: string` als offene Parameter wie in TP 7.0
(„Turbo Pascal 7.0 Language Guide“, S. 111/112), für `wasip1`, `win32` und
`win64`.

**Erledigt (Dez 12, 2026).**

**Entscheidungen:**

- **Immer an**, ohne `{$P+}` (Vorgabe in TP ist `{$P-}`). Programme mit
  `{$P-}` und `{$V+}` konnten nur Strings der Länge 255 übergeben, dafür
  ändert sich nichts. `High(S)` ist aber keine Konstante mehr.
- Offen ist jeder `var`-Parameter, dessen Typ `string` ist, auch über einen
  Typnamen: `type T = string` ist hier derselbe Typ. So bleibt die Weitergabe
  eines offenen Strings an `var N: T` möglich, die das Handbuch für
  gewöhnliche `var`-Parameter ausschließt.
- Wert- und `const`-Parameter mit `OpenString` sind gewöhnliche Strings.
  Außerhalb von Parameterlisten ist `OpenString` Error 21.
- `external`, `stdcall` und `cdecl`: `var S: string` bleibt eine Adresse und
  verlangt den Typ `string`, `OpenString` ist Error 909.
- `SizeOf(S)` bleibt 256, weil jeder String so viel belegt.
- `{$V-}` wirkt nur noch bei Parametern mit eigenem Stringtyp.

**Umsetzung:**

- `types.Param.Open` und `Var.Open`, gesetzt in `paramSig`, gelöscht in
  `boundary`. Der Typ bleibt `types.StringType`, damit Signaturen,
  Ausdrücke und Typvergleiche unverändert gelten.
- Übergabe wie bei offenen Arrays: Adresse und High (`Param.HasHigh`,
  `openParam`, `lowerer.highs`).
- Die Laufzeit bekam die Maximallänge schon vorher als Parameter
  (`_StrAssign`, `_StrInsert`, `_ReadStr`). Der Compiler bildet sie jetzt an
  einer Stelle (`strLimit`), bei offenen Strings aus High. Die System-Unit
  selbst hat keine offenen Parameter.
- Steht eine `external`-Routine ohne `stdcall`/`cdecl` in einer
  Prozedurvariable, lässt die Hüllfunktion (`tableFunc`) High weg.
- `types.StringType` trägt seinen Namen von Anfang an. Vorher benannte
  `type T = string` das gemeinsame Objekt um, für alle weiteren
  Übersetzungen im selben Prozess.

**Tests:** `testdata/etappe47` (Beispiele des Handbuchs, Weitergabe, alle
kürzenden Routinen, Methoden, Prozedurvariablen, Überlagerung, `{$R+}`,
Fehler), `testdata/windows/openstr_dll.pas`, Golden `offenstr.sym`. Programme
ohne solche Parameter sind auf allen Zielen byte-gleich zu vorher.

## Etappe 48: Typisierter `@`-Operator `{$T+}` ✅

**Ziel:** `{$T+}` wie in TP 7.0 („Language Guide“, S. 75, „Programmer's
Reference“, S. 222) und `@@P` („Language Guide“, S. 79), für alle Ziele. Die
Überlaufprüfung `{$Q+}` aus TP 7 bleibt weg.

**Erledigt (Dez 12, 2026).**

**Entscheidungen:**

- `@X` ist mit `{$T+}` ein `^T` mit dem Typ der Variable, sonst wie bisher
  `Pointer`. `@` auf Routinen und Prozedurvariablen sowie `Addr` liefern
  immer `Pointer`.
- `{$T}` ist in TP eine globale Direktive: Sie gilt je Programm oder Unit und
  muss vor dem Deklarationsteil stehen. Ein späterer Wechsel ist Error 917
  wie bei `O`, `D` und `R` (TP: Error 17), derselbe Stand bleibt erlaubt.
  Anders als bei diesen dreien hat jede Unit ihren eigenen Stand, weil der
  Schalter nur die Typprüfung betrifft.
- `// TP-ANNAHME`: Untypisierte und offene Array-Parameter sowie `@@P`
  bleiben ein `Pointer`. Das Handbuch sagt dazu nichts, und die lockere
  Fassung weist kein gültiges Programm ab.

**Umsetzung:**

- Lexer: `FreezeFileSwitches`, vom Parser nach `uses` im Programm und im
  Interface-Teil gerufen; danach steht der Schalter fest, und der Parser
  vermerkt ihn am Operator (`ast.UnaryExpr.TypedAt`, im AST-Ausdruck `@T`).
- Typprüfung: `addrType` bildet den Zeigertyp. Zuweisung, Vergleich,
  Objektzeiger und `PChar` laufen über die vorhandenen Regeln.
- `@@P`: `doubleAt` in der Typprüfung; in der IR die Adresse der Variable
  (`place`), die damit nicht ins Register kommt.

**Tests:** `testdata/etappe48` (Programme und Fehlerfälle),
`45_typisiertes_at` (Parser), Fälle für `T` in `TestSwitchConflict`. Ohne
`{$T+}` sind alle Programme auf allen Zielen byte-gleich zu vorher.

## Etappe 49: Zeiger, Objekte und Heap, Angleichung an TP 7.0 ✅

**Ziel:** Sieben Änderungen, für `wasip1`, `win32` und `win64`:

1. **Automatische Dereferenzierung:** `P.Feld` und `P.Methode` gehen ohne
   `^`, wenn `P` ein typisierter Zeiger auf einen Record oder ein Objekt ist
   (wie Go und Delphi). Die Erweiterung ist immer aktiv, ohne Schalter.
2. **Sichere Objektkopien:** Wertzuweisung und Wertübergabe von Objekten
   dürfen das VMT-Feld nicht mehr so setzen, dass es einen
   größeren Typ beschreibt als den Speicher, in dem es liegt. Heute kann das
   still fremden Speicher und den Heap beschädigen.
3. **Adressen von Routinen:** `@Typ.Methode` und `@` auf verschachtelte
   Routinen wie in TP 7.0.
4. **Virtuelle Methoden ohne Konstruktor** sind erlaubt (bisher Error 913).
5. **Heap:** Fehlerbehandlung über `HeapError`, `GetMem(P, 0)` liefert `nil`.
6. **`Val`** nimmt `.5`, `5.` und `.` an und meldet bei Überlauf dieselbe
   Stelle wie TP.
7. **Fehlercodes wie TP 7.0**, beim Übersetzen und zur Laufzeit.

**Erledigt (Dez 12, 2026).** Ergebnis und Umsetzung stehen am Ende; der Text
davor ist der Plan.

**Reihenfolge:** die Abschnitte nacheinander, je ein Commit mit grünen Tests.
Abschnitt 2 vor 4, weil erst das genullte VMT-Feld Runtime error 210
verlässlich macht. Abschnitt 7 zuletzt, weil er viele `*.err` ändert; neue
Fehlertests der Abschnitte 1 bis 6 tragen gleich die Nummer von TP.

**Grundlage:** „Turbo Pascal 7.0 Language Guide“, S. 39 (Zuweisung
initialisiert kein Objekt), S. 75 (`@` auf Methoden), S. 82 (Zuweisung eines
Nachfahren), S. 110 (Objekte als `var`-Parameter), S. 222–224 (Layout, VMT),
dazu die Messungen am echten TP 7.0 (Dez 12, 2026) in
[Messungen](#messungen-am-echten-tp-70-dez-12-2026).

**Abgrenzung zu den Arbeitsregeln:** Nur Abschnitt 1 ist eine bewusste
Erweiterung über TP 7.0 hinaus. Sie steht in der Tabelle der
Erweiterungen in PLAN.md, mit Herkunft Delphi bzw. Go.

### 1. Automatische Dereferenzierung

```pascal
type
  PKnoten = ^TKnoten;
  TKnoten = record
    Wert: Integer;
    Next: PKnoten;
  end;

  PFigur = ^TFigur;
  TFigur = object
    X, Y: Integer;
    constructor Init(AX, AY: Integer);
    procedure Zeige; virtual;
  end;

var
  K: PKnoten;
  F: PFigur;
begin
  ...
  K.Wert := 1;            { = K^.Wert := 1 }
  K.Next.Next.Wert := 3;  { = K^.Next^.Next^.Wert }
  F := New(PFigur, Init(1, 2));
  F.Zeige;                { = F^.Zeige, virtuell wie bisher }
  WriteLn(F.X);
  with F do               { = with F^ do }
    Zeige;
  Dispose(F, Done)
end.
```

**Entscheidungen:**

- **Immer aktiv**, kein Schalter. Kein gültiges TP-7.0-Programm enthält
  `P.Name` mit einem Zeiger `P`: Das ist dort Error 121 („Invalid
  qualifier“), `with P do` Error 75 (beides am Original geprüft); in TPWA ist
  beides bisher Error 75. Die Bedeutung bestehender Programme ändert sich nicht.
- **Eine Ebene**, wie in Go: Ist `X` ein typisierter Zeiger, dessen Basistyp
  ein Record oder ein Objekt ist, gilt `X.Name` als `X^.Name`. Bei einem
  Zeiger auf einen Zeiger (`PP.Wert` mit `PP: ^PKnoten`) bleibt es beim
  Fehler, ebenso bei `Pointer`, `PChar` und Zeigern auf andere Typen.
- **Nur, wo heute ein Fehler käme:** `Unit.Name` (`qualified`) und
  `Vorfahr.Methode` (`ancestorCall`) werden wie bisher zuerst geprüft. Die
  Umsetzung greift erst danach.
- **Gleiche Laufzeitprüfungen wie mit `^`:** `nil` ergibt Runtime error 216
  (lesend und schreibend), Schreiben unterhalb von `RoEnd` ebenso.
- **`with P do`** ist `with P^ do`. Delphi und Go haben dafür kein Vorbild in
  genau dieser Form; es folgt aber aus derselben Regel und ist deshalb dabei
  (eigene Erweiterung, in `docs/abweichungen.md` vermerken).
- **Ausdrücke statt Variablen:** Auch ein Funktionsergebnis vom Zeigertyp
  wird dereferenziert (`Erster.Wert` mit `function Erster: PKnoten`), wie
  `Erster^.Wert` mit erweiterter Syntax. Für Prozedurvariablen, die einen
  Zeiger liefern, gelten dieselben Regeln wie heute für `F^` (Aufruf oder
  Wert); ein Test hält das Verhalten fest.
- **`{$T+}`:** `@P.Feld` ist die Adresse des Felds; mit `{$T+}` ein Zeiger
  auf dessen Typ, wie bei `@P^.Feld`.
- **Fehlermeldungen:** Für Zeiger, die nicht passen, wie TP Error 121
  (`P.Name`) bzw. 75 (`with P do`). Bei einem Zeiger auf einen Zeiger darf die
  Meldung einen Hinweis tragen (`Invalid qualifier (use ^)`).

**Umsetzung:**

- Die Typprüfung setzt an drei Stellen in einen `ast.DerefExpr` um, über eine
  gemeinsame Hilfsroutine (etwa `checker.autoDeref(*ast.Expr)`):
  `selector` (`check/expr.go`, Felder und Methoden ohne Klammern),
  `methodCallee` (`check/object.go`, Methodenaufrufe mit Klammern) und die
  `with`-Anweisung (`check/stmt.go`, `s.Records[i]`). Der umgeschriebene
  Knoten bekommt seinen Typ in `Info` wie ein geschriebenes `X^`.
- Codeerzeugung und Laufzeit ändern sich nicht: `ir` sieht einen gewöhnlichen
  `DerefExpr`. Die Parser-Golden-Dateien (`*.ast`) bleiben gleich, weil die
  Umschreibung erst in der Typprüfung geschieht.
- VS-Code-Extension: nichts zu tun.

### 2. Sichere Kopien von Objekten

**Problem heute** (`docs/abweichungen.md`, Etappe 22, `// TP-ANNAHME`):
Eine Wertzuweisung und ein Wertparameter kopieren so viele Bytes, wie der
Zieltyp groß ist, samt VMT-Feld. Bei `A := B` mit `A: TFigur` und
`B: TKreis` behält `A` also die VMT von `TKreis`, belegt aber nur den Platz
eines `TFigur`. Folgen:

- `A.Zeige` ruft `TKreis.Zeige`. Liest die Methode `R`, liest sie Speicher
  hinter `A` (eine Nachbarvariable); schreibt sie, überschreibt sie ihn, ohne
  Fehlermeldung.
- `SizeOf(A)` liest die Größe aus der VMT und liefert die von `TKreis`;
  `Move(A, Puffer, SizeOf(A))` kopiert zu viel.
- Auf dem Heap am schlimmsten: `New(P, Init); P^ := B; Dispose(P, Done)`
  gibt so viel frei, wie die VMT von `TKreis` angibt, also mehr als
  angefordert. Das beschädigt die Free-List. Eine Prüfung in `Dispose` ist
  nicht möglich, weil Heap-Blöcke keinen Kopf haben.
- Dasselbe gilt für einen Wertparameter vom Typ `TFigur`, dem ein `TKreis`
  übergeben wird, und für strukturierte Funktionsergebnisse.

Das Handbuch (S. 82) sagt nur, dass beim Zuweisen eines Nachfahren die
Felder des Vorfahren kopiert werden und die Zuweisung das Objekt nicht
initialisiert (S. 39).

**Schritt 1 – Verhalten von TP 7.0 klären. Erledigt (Dez 12, 2026):**
TP 7.0 kopiert das VMT-Feld nicht mit. Dieses Programm wurde im echten
TP 7.0 (in DOSBox) übersetzt und ausgeführt, mit `{$R+}` und mit `{$R-}`:

```pascal
program VMTKopie;
{$R+}
type
  TFigur = object
    X: Integer;
    constructor Init;
    procedure Zeige; virtual;
  end;
  TKreis = object(TFigur)
    R: Integer;
    constructor Init;
    procedure Zeige; virtual;
  end;
constructor TFigur.Init; begin X := 1 end;
procedure TFigur.Zeige; begin WriteLn('TFigur ', X) end;
constructor TKreis.Init; begin X := 2; R := 3 end;
procedure TKreis.Zeige; begin WriteLn('TKreis ', X, ' ', R) end;

procedure Wert(F: TFigur);
begin
  WriteLn('Wertparameter: ', TypeOf(F) = TypeOf(TKreis), ' ', SizeOf(F));
  F.Zeige
end;

var
  A, U: TFigur;
  B: TKreis;
begin
  A.Init;
  B.Init;
  A := B;
  WriteLn('Initialisiert: ', TypeOf(A) = TypeOf(TKreis), ' ', SizeOf(A));
  A.Zeige;
  Wert(B);
  U := B;  { U nie konstruiert }
  WriteLn('Uninitialisiert: ', TypeOf(U) = TypeOf(TKreis));
  U.Zeige  { 210 mit $R+, wenn das VMT-Feld nicht kopiert wurde }
end.
```

Ausgabe von TP 7.0 (`Integer` hat dort 2 Byte):

```
Initialisiert: FALSE 4
TFigur 2
Wertparameter: FALSE 4
TFigur 2
Uninitialisiert: FALSE
```

Danach mit `{$R+}` Runtime error 210, mit `{$R-}` ein Sprung ins Leere.
Weitere Messungen:

- **Zuweisung, auch bei gleichem Typ:** Das VMT-Feld des Ziels bleibt, wie
  es ist. Ein nie konstruiertes Ziel wird durch `U := A` nicht konstruiert,
  und `A := P^` mit einem `TKreis` hinter `P` lässt `A` ein `TFigur`.
- **Größe der Kopie:** Sie stammt aus der VMT des **Ziels**, nicht aus dem
  statischen Typ. `P^ := B` kopiert, wenn hinter `P` ein `TKreis` liegt, auch
  `R`. Ist die Quelle kleiner (`P^ := A`), liest TP über sie hinaus. Bei einem
  nie konstruierten Ziel kam im Test kein Feld an (die Größe liest TP dann an
  einer Stelle, an der keine VMT liegt).
- **Wertparameter:** Das VMT-Feld ist immer das des Parametertyps, auch
  wenn die Quelle nie konstruiert wurde.
- **Records und Arrays mit Objekten** kopiert TP als Ganzes samt VMT-Feld.
- **Objekte ohne VMT-Feld:** gewöhnliche Kopie der Felder des Zieltyps.
- **Funktionsergebnisse** vom Objekttyp gibt es in TP nicht (Error 34).

**Schritt 2 – Regel festlegen.** Leitlinie ist diese Invariante:

> Das VMT-Feld eines Objekts beschreibt nie einen größeren Typ als den
> Speicher, in dem das Objekt liegt.

Varianten:

| Variante | Zuweisung an vorhandenes Ziel | Neue Instanz (Wertparameter, Ergebnis) | Bewertung |
| --- | --- | --- | --- |
| A | nur die Felder des Zieltyps; VMT-Feld des Ziels bleibt | VMT des statischen Zieltyps | hält die Invariante; entspricht dem Wortlaut des Handbuchs; `P^ := B` mit `P^` vom tatsächlichen Typ `TKreis` behält die richtige VMT |
| B | Felder kopieren, VMT-Feld = VMT des statischen Zieltyps | wie A | hält die Invariante; „initialisiert“ aber durch Zuweisung (gegen S. 39) und macht `P^` vom tatsächlichen Typ `TKreis` zum `TFigur` (Dispose gibt dann zu wenig frei, Speicherleck) |
| C | wie heute (alles samt VMT-Feld) | wie heute | verletzt die Invariante und weicht von TP 7.0 ab (Schritt 1); entfällt |

**Vorschlag: Variante A** (nach Schritt 1 angepasst), mit diesen
Einzelregeln:

1. **Zuweisung an ein vorhandenes Ziel** (Variable, Feld, Element, `P^`,
   `Self`, `var`-Parameter), gleicher Typ oder Nachfahr → Vorfahr: nur die
   Felder des statischen Zieltyps; das VMT-Feld des Ziels bleibt unverändert,
   wie in TP. Die Ausnahme für gleiche Typen aus der ersten Fassung entfällt:
   Bei `A := P^` mit einem `TKreis` hinter `P` hätte sie die Invariante
   verletzt. Ein nie konstruiertes Ziel bleibt nicht initialisiert, ein
   virtueller Aufruf darauf ergibt Runtime error 210 (erkannt statt still
   falsch).
2. **Wertparameter:** Felder kopieren, VMT-Feld = VMT des Parametertyps,
   immer, auch bei nie konstruierter Quelle, wie in TP. Virtuelle Aufrufe
   gehen an die Methoden des Parametertyps.
3. **Strukturierte Funktionsergebnisse** beim Füllen (Erweiterung,
   `Result :=` und Zuweisung an den Funktionsnamen): wie Wertparameter, mit
   der VMT des Ergebnistyps.
4. **Zuweisung eines Funktionsergebnisses** (`A := Erzeuge(…)`, in TP nicht
   möglich; entschieden Dez 12, 2026): wie Regel 1. Ist das VMT-Feld des
   Ziels aber 0, bekommt es die VMT des statischen Zieltyps, sofern das
   VMT-Feld des Ergebnisses ungleich 0 ist. So bleibt eine Funktion, die ein
   fertiges Objekt liefert, ohne vorheriges `A.Init` benutzbar; ein schon
   konstruiertes Ziel behält seine VMT.
5. Nicht betroffen: Kopien von Records und Arrays, die Objekte enthalten
   (als Ganzes samt VMT-Feld, wie in TP; der Typ der Objekte ist auf beiden
   Seiten derselbe), `Move`, `FillChar`, `BlockRead` und Typumwandlungen
   (Rohspeicher; das Programm haftet wie in TP), `var`- und `const`-Parameter
   (keine Kopie), Zuweisungen zwischen Typen ohne VMT-Feld im Zielteil.

**Abweichungen von TP 7.0** (nach `docs/abweichungen.md`): Die Größe der
Kopie kommt aus dem statischen Typ, nicht aus der VMT des Ziels. `P^ := B`
mit einem `TKreis` hinter `P` lässt also `R` stehen, dafür wird nie über die
Quelle hinaus gelesen, und ein nie konstruiertes Ziel bekommt seine Felder.

**Voraussetzung: VMT-Feld am Anfang 0.** Die Regeln 1 und 4 verlassen sich
darauf, dass ein nie konstruiertes Objekt am VMT-Feld 0 zu erkennen ist. Das
gilt heute nur für globale Variablen: In lokalen Variablen und in
wiederverwendetem Heap steht dort, was vorher im Speicher lag (Dez 12, 2026
mit TPWA nachgeprüft). Heute fällt das bei einer Zuweisung nicht auf, weil sie
das Feld mitkopiert; nach Regel 1 bliebe der alte Inhalt stehen, und ein
virtueller Aufruf liefe über eine falsche VMT. Deshalb setzt TPWA das VMT-Feld
auf 0, beim Eintritt in die Routine für lokale Variablen und das
Funktionsergebnis, bei `New` für den neuen Block, jeweils auch für Objekte in
Records und Arrays. `GetMem` bleibt Rohspeicher. Damit ist auch Runtime
error 210 überall verlässlich (TP setzt das Feld nicht; nach
`docs/abweichungen.md`).

**Umsetzung:**

- Die Stelle in `ir`, die Objekte für Zuweisung, Wertparameter und
  Ergebnisse kopiert, unterscheidet Objekte mit VMT-Feld im Zieltyp von
  allen übrigen Kopien (unverändert). Für Regel 1 entweder in zwei Stücken um
  das VMT-Feld herum kopieren oder ganz kopieren und das alte VMT-Feld
  zurückschreiben (was kürzeren Code ergibt, entscheidet die Umsetzung). Für
  die Regeln 2 und 3 nach der Kopie `vmtAddr` des Zieltyps einsetzen. Damit
  muss die VMT auch gefüllt sein, wenn kein Konstruktor dieses Typs erreichbar
  ist (`vmtAddr`, Erreichbarkeit).
- VMT-Feld auf 0 setzen: am Rumpfanfang der Routine und in `New`
  (`lower_object.go`), nicht, wenn unmittelbar danach der Konstruktor das
  Feld setzt (`New(P, Init)`).
- Programme ohne lokale Objekte, `New`, Zuweisung, Wertparameter und
  Ergebnisse von Objekten mit VMT-Feld bleiben byte-gleich.
- Den Eintrag in `docs/abweichungen.md` (Etappe 22, Zuweisung) ersetzen.

### 3. Adressen von Methoden und verschachtelten Routinen (TP 7.0)

**`@Typ.Methode`:**

- `@Typ.Methode` und `Addr(Typ.Methode)`, auch `@Unit.Typ.Methode`,
  liefern immer einen `Pointer`, unabhängig von `{$T}` (Handbuch S. 75).
  Verlangt ist ein qualifizierter Name mit dem **Typ**, nicht mit einer
  Instanz (`@Obj.Methode` und in einer Methode `@Methode` sind in TP 7.0
  Error 143, eine unbekannte Methode Error 150). Am Original geprüft: auch mit
  `Addr`, mit `{$T+}` (bleibt `Pointer`), bei Konstruktoren und in
  typisierten Konstanten.
- Der Wert ist die Implementierung genau dieses Typs, statisch gebunden,
  auch bei virtuellen Methoden: unter `wasip1` der Index in die
  Funktionstabelle, unter Windows die Code-Adresse, wie bei `@Routine`.
- Auch Konstruktoren und Destruktoren (Turbo Vision trägt so
  `@TCollection.Load` in `TStreamRec` ein).
- `private`-Methoden nur in ihrer Unit (sonst Error 150).

**`@` auf verschachtelte Routinen:**

- `@Innen` und `Addr(Innen)` liefern einen `Pointer` ungleich `nil` (bisher
  Error 143), auch mit `{$T+}` und in typisierten Konstanten der
  umschließenden Routine. Gleiche Routine ergibt gleiche Adresse,
  verschiedene Routinen verschiedene, unabhängig vom Aufruf der äußeren.
- Die Zuweisung an eine **Prozedurvariable** bleibt Error 143, wie in TP.
- `@WriteLn` und andere Standardroutinen bleiben ein Fehler (Error 20).

**Für beide gilt:**

- Erlaubt in Ausdrücken, typisierten Konstanten und initialisierten
  Variablen (Eintrag in `Module.CodeRefs`). Die Routine wird damit eine Wurzel
  der Erreichbarkeit (`analysis`).
- Aufrufen lässt sich ein solcher Zeiger nicht (in TP nur mit Assembler).
  Hinter dem Wert steht eine Routine mit verstecktem ersten Parameter (`Self`
  bzw. der Static Link). Wandelt ein Programm ihn mit `TProc(P)` in eine
  Prozedurvariable um und ruft sie, ist das Verhalten undefiniert (unter
  `wasip1` in der Regel Runtime error 216); in `docs/language.md` vermerken.

**Umsetzung:** In der Typprüfung trennt `checker.procRef` die beiden Fälle:
`@`/`Addr` nehmen auch Methoden und Routinen mit `Level > 1` an, die
Zuweisung an prozedurale Typen nicht. In `ir` genügt `lowerer.tableIndex`
(`ir.FuncRef`); der Tabelleneintrag hat die Signatur samt `Self` bzw. Static
Link.

### 4. Virtuelle Methoden ohne Konstruktor (TP 7.0)

- Ein Objekttyp mit virtuellen Methoden braucht keinen Konstruktor mehr;
  Error 913 entfällt. Typisch ist ein Vorfahr, dessen Konstruktor erst die
  Nachfahren einführen.
- Das VMT-Feld bekommt er trotzdem, hinter den Feldern des ersten Typs mit
  `virtual` oder Konstruktor, wie bisher (in TP gemessen: `SizeOf` zählt es
  mit).
- Ein virtueller Aufruf auf einem nie konstruierten Objekt ist Runtime error
  210, immer geprüft, über das genullte VMT-Feld aus Abschnitt 2. Statische
  Methoden und Felder gehen ohne Konstruktor, ebenso `New(P)` und
  `Dispose(P)`.
- Ein Konstruktor des Nachfahren setzt das VMT-Feld auch dann, wenn es im
  Vorfahren ohne Konstruktor liegt; ruft eine statische Methode des Vorfahren
  eine virtuelle, läuft die des Nachfahren.
- **Umsetzung:** die Prüfung `hasConstructor` in `check/object.go` und
  `ErrNeedConstructor` streichen; die Nummer 913 wird nicht neu vergeben. Die
  bisher davon verdeckten Fehler 131 und 149 erscheinen damit wie in TP.

### 5. Heap: `HeapError` und `GetMem(P, 0)` (TP 6.0)

**`HeapError`:** Die Variable der System-Unit (bisher Error 902) zeigt auf
eine Funktion, die TPWA aufruft, wenn der Heap eine Anforderung nicht erfüllt:

```pascal
{$M 65536,0,1000000}
var
  P: Pointer;

function HeapFunc(Size: Cardinal): Integer;
begin
  HeapFunc := 1   { GetMem und New liefern nil }
end;

begin
  HeapError := @HeapFunc;
  GetMem(P, 2000000);
  if P = nil then
    WriteLn('kein Speicher')
end.
```

Ergebnis der Funktion, am Original gemessen:

| Ergebnis | Wirkung |
| --- | --- |
| 0 | Runtime error 203 an der Stelle von `New` bzw. `GetMem` |
| 1 | `New` bzw. `GetMem` liefern `nil` |
| jedes andere (üblich 2, gemessen auch 7 und −1) | noch einmal versuchen; scheitert es wieder, folgt der nächste Aufruf |

**Entscheidungen:**

- `var HeapError: Pointer`, wie in TP; Zuweisung mit `@Funktion`. `{$F+}` und
  `far` sind nicht nötig.
- **Signatur:** `function(Size: Cardinal): Integer`. In TP ist der Parameter
  ein `Word`. Unter `wasip1` und `win32` passt eine alte Funktion mit `Word`
  zum Aufruf, sieht aber nur Größen bis 65535 richtig; in
  `docs/language.md` empfehlen, `Cardinal` zu schreiben. Eine ganz andere
  Signatur verhält sich wie bei einem falschen prozeduralen Wert
  (216 bzw. undefiniert).
- **`HeapError = nil`** ist der Anfangswert und heißt Verhalten wie bisher
  (203). Abweichung: In TP zeigt die Variable anfangs auf eine eigene Routine
  der Laufzeit, und `nil` führt zum Absturz.
- **Aufruf mit `Size = 0`:** Wie TP ruft die Laufzeit die Funktion auch
  auf, nachdem ein Block oben am Heap angefügt wurde (nicht, wenn er aus der
  Freiliste kommt); das Ergebnis zählt dann nicht. Deshalb beginnen
  Beispiele mit `if Size > 0`.
- **In der Funktion erlaubt:** `FreeMem`/`Dispose` (dafür ist Ergebnis 2
  gedacht), `Halt`, `RunError` und eigene Anforderungen; scheitern diese,
  ruft die Laufzeit die Funktion erneut auf. `_GetMem` darf dafür über dem
  Aufruf keinen Zustand halten.
- **`New(P, Init(…))`** und die Funktionsform: Die Argumente werden vorher
  ausgewertet, bei Ergebnis 1 läuft der Rumpf des Konstruktors nicht, und das
  Ergebnis ist `nil` (gemessen).
- **`StrNew`** und `WStrNew` liefern bei Ergebnis 1 `nil` und kopieren
  nichts. Die Puffer der Laufzeit für Argumente und Umgebung (`_GetMem` direkt)
  gehen nicht über `HeapError`.
- `heapmin` aus `{$M}`, das beim Start fehlt, bleibt Runtime error 203 vor der
  ersten Anweisung. `MemAvail` und `MaxAvail` rufen die Funktion nicht auf.

**Größe 0:**

- `GetMem(P, 0)` setzt `P` auf `nil`, ohne Fehler und ohne `HeapError`,
  ebenso `New` für einen Typ der Größe 0. Bisher kam ein Block der
  Mindestgröße zurück.
- `FreeMem(P, 0)` tut nichts, auch nicht bei `nil` oder einer Adresse
  außerhalb des Heaps. Bisher gab es einen Block der Mindestgröße frei bzw.
  Runtime error 204. `FreeMem(nil, N)` mit `N > 0` und `Dispose(nil)`
  bleiben 204; `Dispose` für einen Typ der Größe 0 tut nichts.

**Umsetzung:** Eine Routine in `rtl/system.pas` (etwa `_NewMem`) fasst
Größe 0, `_GetMem`, die Schleife über `HeapError` und Error 203 zusammen;
`New` und `GetMem` in `ir` rufen sie statt `_GetMem` mit eigener Prüfung. Die
Fehlerstelle bleibt die Anweisung des Programms. Der Aufruf geht über eine
Prozedurvariable in Pascal (`CallIndirect`), auf allen Zielen gleich.

### 6. `Val` und Zahlen lesen

- **Real:** Vor und nach dem Punkt dürfen die Ziffern fehlen, wie in TP:
  `.5`, `-.5`, `5.`, `5.e2` (500) sind gültig, ebenso `.` und `.e2` (je 0).
  Ohne Ziffer und ohne Punkt bleibt es ein Fehler (`e5`: 1, `-`: 2). Im
  Quelltext ändert sich nichts: `.5` ist dort weiter kein Literal.
- **`Code` bei ungültigen Zeichen** bleibt die Stelle des Zeichens, auch
  hinter dem Punkt (`.x`: 2, `5.x`: 3, `5.5.5`: 4).
- **`Code` bei Überlauf von Ganzzahlen** (bisher immer die Länge des
  Strings): Übersteigt schon das Zehnfache des bisherigen Werts den Bereich,
  die Stelle dieser Ziffer; passt erst das Ergebnis mit der letzten Ziffer
  nicht, die Stelle dahinter. Hexadezimal die Stelle der ersten Ziffer zu viel.

  | String | `Code` TP 7.0 | `Code` bisher |
  | --- | --- | --- |
  | `2147483648` | 11 | 10 |
  | `-2147483649` | 12 | 11 |
  | `4294967295`, `99999999999` | 10 | 10, 11 |
  | `21474836480000` | 11 | 14 |
  | `0002147483648` | 14 | 13 |
  | `$1000000000` | 10 | 11 |

- Dieselbe Regel gilt für `Int64`, `LongWord` und `QWord` mit deren Grenzen
  (kein Vorbild in TP).
- `Read` und `ReadLn` in Zahlen benutzen `Val` und nehmen die neuen
  Schreibweisen mit an (in TP ebenso, gemessen). Überlauf bleibt E/A-Fehler 106.

### 7. Fehlercodes wie TP 7.0

**Regel:** Lehnen TP 7.0 und TPWA ein Programm aus demselben Grund ab,
meldet TPWA die Nummer und den Text von TP. Genauere Angaben in Klammern
hinter dem Text bleiben, ebenso die Spalte. Referenz waren zuerst 298 Einzelfälle in
[testdata/etappe49/tp70_fehler.tsv](../testdata/etappe49/tp70_fehler.tsv)
(Nummer von TP, Nummer von TPWA in Etappe 48, Programm); 199 davon stimmten
schon. Bei der Umsetzung kamen 735 gemessene Fälle dazu.

**Compilerfehler, die sich ändern:**

| TP 7.0 | Bisher | Fall |
| --- | --- | --- |
| 2 Identifier expected | 12, 17 | `^5` als Typ; `{$IFDEF}`, `{$DEFINE}` ohne Symbol |
| 3 Unknown identifier | 86 | Zahl als Ziel (`5 := 1`) |
| 7 Error in integer constant | 76 | Ganzzahl über `High(QWord)` |
| 12 Type identifier expected | 21 | `OpenString` als Funktionsergebnis oder Elementtyp eines offenen Arrays |
| 17 Invalid compiler directive | 917 | `{$T}` nach dem Deklarationsteil |
| 19 Undefined type in pointer definition | 21 | `^OpenString` |
| 20 Variable identifier expected | 26, 83, 143, 21 | `P := 5` an eine Prozedurvariable, `Assigned(5)`; `@5`, `@Konstante`; `@WriteLn`, `P := WriteLn`; `SizeOf(OpenString)` |
| 21 Error in type | 148 | anonymer Objekttyp (148 bleibt für lokale Typdeklarationen) |
| 24 File components may not be files or objects | 63 | `file of Text`, `file of file` |
| 26 Type mismatch | 41 | Operanden passen nicht zueinander: `I = B`, `I + B`, `S + I`, `B and I`, `'a' in ZahlenMenge`, Zeiger verschiedener Typen. 41 bleibt, wenn es den Operator für den Typ nicht gibt: `S - S`, `B + B`, `not R` |
| 33 Pointer type identifier expected | | `New(Integer)` |
| 35 Label identifier expected | | `goto` mit einem Namen, der keine Marke ist |
| 37 END expected | 5 | Feld nach einer Methode desselben Abschnitts |
| 42 Error in expression | 87, 21 | `P()` bzw. `Integer()`, wo ein Argument fehlt; `OpenString(K)` |
| 43 Illegal assignment | 26, 65 | Zuweisung von Dateivariablen, an untypisierte Parameter, an `P^` mit `P: Pointer` |
| 44 Field identifier expected | 3 | unbekanntes oder fremdes privates Feld oder Methode hinter `.`, unbekanntes Feld einer Record-Konstante |
| 67 String expression expected | 26 | `Copy(5, 1, 1)`, `Length(5)` |
| 76 Constant out of range | 6 | Real-Konstante zu groß (`1e999`) |
| 78 Pointer expression expected | 65 | `Dispose(I)` |
| 85 ";" expected | 20 | `Q := 2` mit einer Prozedur `Q` |
| 87 "," / 88 "(" / 89 ")" expected | 26 | Array-Konstante mit zu wenigen Werten, ohne Klammern, mit zu vielen Werten |
| 88 "(" expected | 20, 42, 143 | `T := 2` mit einem Typ; `PTyp.Methode`; Standardfunktion als Wert einer prozeduralen Konstante |
| 89 ")" expected | 20, 135 | `P(I + 1)` an einen `var`-Parameter; zweite Breite bei Nicht-Real (`1:2:3`) |
| 91 ":=" expected | 85, 142 | `I = 1` als Anweisung; `I(1)`, `I()` mit einer Variable |
| 97 Invalid FOR control variable | 104 | Laufvariable vom Typ Real |
| 99 File types are not allowed here | 63 | typisierte Konstante vom Dateityp |
| 100 String length mismatch | 26 | `array[1..2] of Char = 'abc'` |
| 101 Invalid ordering of fields | 5 | Felder einer Record-Konstante in falscher Reihenfolge |
| 102 String constant expected | 26 | `const C: string[2] = 5` |
| 103 Integer or real variable expected | 79 | `Val(S, S, I)` |
| 106 Character expression expected | 26 | `UpCase('ab')` |
| 109 No enclosing FOR, WHILE, or REPEAT statement | 903, 89 | `Break` und `Continue` außerhalb einer Schleife |
| 113 Error in statement | 20 | `C := 1` mit einer Konstante |
| 119 No inherited methods are accessible here | 150 | `inherited` ohne Vorfahren |
| 121 Invalid qualifier | 26, 65, 75 | `R[1]`, `I[1]`, `P[1]`; `I^`; `A.X`, `P.X` (siehe Abschnitt 1) |
| 122 Invalid variable reference | 20, 26, 43, 83, 97 | Funktion oder Ausdruck als Variable (`F := 2` außerhalb, `P(F)`, `Byte(I + 1) := 1`), Ausdruck an ein offenes Array; Schreiben in einen `const`-Parameter, auch als Laufvariable; `@@Routine`, `@@I` |
| 128 Misplaced conditional directive | 17 | `{$ELSE}`, `{$ENDIF}` ohne `{$IFDEF}` |
| 129 ENDIF directive missing | 10 | fehlendes `{$ENDIF}` |
| 133 Cannot evaluate this expression | 31 | Variable in einem Konstantenausdruck, als `case`-Marke, `High(S)`/`SizeOf(A)` bei offenen Parametern |
| 143 Invalid procedure or function reference | 41, 42, 83 | `P = Q`, `P = nil` mit Prozedurvariablen; `@Obj.Methode`, `@Methode` |
| 150 Method identifier expected | 3 | Implementierung einer nicht deklarierten Methode, `@Typ.Unbekannt` |

Die Texte der Nummern 61 (`Invalid type cast`), 74 (`Constant and CASE types
do not match`), 75 (`Record or object variable expected`), 92 und 93
(`"[" or "(." expected`, `"]" or ".)" expected`) werden an TP angeglichen.

**Laufzeitfehler, die sich ändern** (auch in `IOResult`):

| Fall | TP 7.0 | Bisher |
| --- | --- | --- |
| Textdatei geschlossen oder ohne `Assign`: `Read`, `Eof`, `Eoln` | 104 | 103, 102 |
| ebenso `Write` | 105 | 103, 102 |
| ebenso `Close`, `Flush` | 103 | 103, 102 |
| `Read`, `Eof`, `Eoln` auf eine mit `Rewrite` geöffnete Textdatei | 104 | 104 |
| `Flush` auf eine mit `Reset` geöffnete Textdatei | kein Fehler | 105 |
| typisierte und untypisierte Datei ohne `Assign`, außer `Reset`/`Rewrite` | 103 | 102 |
| `Reset`, `Rewrite`, `Append` ohne `Assign` | 102 | 102 |
| `Erase`, `Rename` ohne `Assign` | 2 | 102 |

Die Meldung nennt die Nummer mit drei Stellen (`Runtime error 002 at …`),
in `runner.RuntimeError.Error` und in der Laufzeit (`rtl/system.pas`). Der
Exit-Code und `RuntimeError.Code` bleiben Zahlen.

**Was bleibt, wie es ist:**

- **Eigene Nummern** für Regeln, die TP nicht kennt: 900 bis 902, 904 bis
  912, 914, 915 und 917 (für `{$O}`, `{$D}`, `{$R}`). 903 und 913 entfallen
  und werden nicht neu vergeben.
- **Was TPWA annimmt, nimmt es weiter an**, auch wenn TP einen Fehler
  meldet: `case`-Marke außerhalb des Selektortyps (112), Record-Konstante ohne
  die ersten Felder (101), `High(5)` und `SizeOf(5)` (20), `Write(F, 5)` in
  eine typisierte Datei (20), strukturierte Funktionsergebnisse (34),
  `{$T+}` mit `@` auf untypisierte Parameter, unbekannte Schalter (17).
- **Was TPWA ablehnt und TP annimmt**, ebenso, soweit nicht in den
  Abschnitten 3 bis 6 genannt.
- **`absolute` auf ein ungültiges Ziel** bleibt Error 20 bzw. 3. Die Nummern
  von TP (42, 85, 86, 88, 94, 133) entstehen dort, weil TP eine Adresse
  `Segment:Offset` erwartet, die es hier nicht gibt.
- **Leere und überzählige Klammern** bei Routinen ohne Parameter: `P(1)` bleibt
  Error 89, weil `P()` hier gültig ist.
- **Typisierte Konstanten** sind hier schreibgeschützt (in TP nicht); die
  Zuweisung bleibt Error 43.

**Umsetzung:** neue Nummern in `compiler/internal/source/error.go`; die
Annahme am Kopf der Liste (`// TP-ANNAHME`) durch den Hinweis auf die Messung
ersetzen. Ein tabellengetriebener Test liest `tp70_fehler.tsv` und vergleicht
jede Nummer; Ausnahmen stehen mit Grund in einer Liste im Test. Die vorhandenen
`*.err` mit `-update` neu schreiben und jede Änderung gegen die Tabelle prüfen.
Die geänderten Nummern sehen auch Benutzer von `pascal serve` und der Go-API
(`Code`); in `CHANGELOG.md` als **inkompatibel** nennen.

### Nicht in dieser Etappe

Mehrstufige Dereferenzierung, Indizierung über Zeiger auf Arrays (`P[I]`
wie in Go), Klassen und Eigenschaften im Stil von Delphi, Aufruf über
`@Typ.Methode`, dynamische Methoden (`virtual N`), Überlaufprüfung `{$Q+}`,
die übrigen gemessenen Unterschiede (etwa `Chr`/`Succ` und `for`-Grenzen mit
`{$R+}`, `Swap` mit `LongInt`, mehrere Namen vor `absolute`).

**Nicht geplant, auch später nicht:** prozedurale Typen für Methoden wie in
Delphi.

### Tests

- Alle bisherigen Tests auf allen Zielen grün, auch mit `-noopt` und
  `TestForceFrame`.
- **Byte-Gleichheit je Abschnitt** (alle `testdata` und `demos` gegen den
  Stand davor): Abschnitte 1, 3 und 4 ändern kein bestehendes Programm,
  Abschnitt 2 nur Programme mit Objekten, die ein VMT-Feld haben. Die Abschnitte
  5 bis 7 ändern die Laufzeit und damit Programme, die den Heap, `Val`,
  Dateien oder Meldungen benutzen; `size.golden` danach neu schreiben und
  den Zuwachs prüfen.
- **`testdata/etappe49/deref`:** Felder lesen und schreiben, Ketten
  (`K.Next.Next.Wert`), Methoden statisch und virtuell mit und ohne Klammern,
  Konstruktor über `P.Init`, `with P do`, `@P.Feld` mit `{$T-}` und `{$T+}`,
  `P.Feld` als `var`-Argument und als Laufvariable, Funktionsergebnis vom
  Zeigertyp, Zeiger in Records und Arrays (`A[I].Next.Wert`), Units
  (`Unit.Var.Feld`), Gleichheit der Ausgabe mit der `^`-Fassung.
- **Laufzeitfehler:** `nil.Feld` lesend und schreibend (216) mit richtiger
  Zeile; virtueller Aufruf über `P.Zeige` ohne Konstruktor (210).
- **Fehlertests (`.err`):** Zeiger auf Zeiger, `Pointer`, `PChar`, Zeiger auf
  `Integer` (`P.Name`: je Error 121, `with P do`: 75); private Felder über
  `P.Feld` in fremder Unit (Error 44).
- **`testdata/etappe49/kopie`:** alle Fälle aus Abschnitt 2 – Zuweisung
  gleicher Typ (auch `A := P^` mit einem `TKreis` hinter `P`),
  Nachfahr → Vorfahr in konstruiertes und nie konstruiertes
  Ziel (210), `P^ := B` mit `P^` vom Typ `TKreis` und `TFigur`, danach
  `Dispose` und `MemAvail` unverändert gegenüber vorher; Wertparameter
  (`TypeOf`, `SizeOf`, virtueller Aufruf an die Methode des Parametertyps,
  auch mit nie konstruierter Quelle); Records und Arrays mit Objekten;
  `A := Erzeuge(…)` in ein nie konstruiertes Ziel (global, lokal, `P^` nach
  `New(P)`: virtueller Aufruf geht), in einen `TKreis` hinter `P` (bleibt
  `TKreis`) und mit einem nie konstruierten Ergebnis (210); 210 auch für
  lokale Objekte und Heap-Blöcke, deren Speicher vorher benutzt war;
  Nachbarvariablen behalten ihren Wert (global, lokal,
  Heap); Arrays von Objekten. Ausgabe von `VMTKopie` aus Schritt 1 als
  Vergleich in der Etappenbeschreibung.
- **`testdata/etappe49/adressen`:** `@Typ.Methode` (gleich für zwei
  Aufrufe, verschieden für Vorfahr und Nachfahr, in typisierter Konstante,
  Konstruktor, aus einer Unit, mit `{$T+}`); `@` auf verschachtelte Routinen
  (gleich bei Rekursion der äußeren, verschieden für zwei Routinen, mit
  Zugriff auf Variablen der äußeren, in typisierter Konstante, `Addr`).
  Fehler: `@Obj.Methode`, `@Methode` in einer Methode und verschachtelte
  Routine an eine Prozedurvariable (je 143), `@Typ.Unbekannt` und fremde
  private Methode (150).
- **`testdata/etappe49/ohnekonstruktor`:** Vorfahr mit virtuellen Methoden
  ohne Konstruktor, Nachfahr mit Konstruktor, statische Methode ruft virtuelle,
  `New`/`Dispose` ohne Konstruktor, `SizeOf`; virtueller Aufruf ohne
  Konstruktor global, lokal und auf dem Heap (210). Der bisherige Fehlertest
  `etappe22/fehler/ohnekonstruktor` entfällt.
- **`testdata/etappe49/heaperror`:** mit kleinem Heap (`{$M}`) Ergebnis 0 (203
  mit der Zeile des Programms), 1, 2 (Funktion gibt Speicher frei), anderes
  Ergebnis; Aufruf mit `Size = 0`; `New(P, Init(…))` als Anweisung und
  Funktion (Argument ausgewertet, Rumpf nicht); `StrNew`; `Halt` und `GetMem`
  in der Funktion; `HeapError` wieder auf `nil`; Funktion aus einer Unit;
  fester Heap und wachsender Heap.
- **`testdata/etappe49/groesse0`:** `GetMem(P, 0)` mit Konstante und
  Variable, `New` für einen leeren Record, `FreeMem(P, 0)` mit gültigem
  Block, `nil` und fremder Adresse, `MemAvail` danach unverändert.
- **`testdata/etappe49/val`:** die Fälle aus Abschnitt 6 für `Real`,
  `LongInt`, `LongWord`, `Int64` und `QWord`, dazu `Read` aus einer Textdatei.
- **Fehlercodes:** der Test über `tp70_fehler.tsv`;
  `testdata/etappe49/iofehler` für die Tabelle der Laufzeitfehler;
  `runner`-Test und ein Programm je Ziel für die dreistellige Meldung.
- **`win32`/`win64`:** dieselben Programme über `TestProgramsWin32`/
  `TestProgramsWin64`; `TestUnwindWin64` um einen Laufzeitfehler in einer
  `HeapError`-Funktion erweitern.

**Fertig, wenn:** die Beispiele dieser Etappe unter `wasip1`, `win32` und
`win64` die erwartete Ausgabe liefern, kein Testprogramm aus Abschnitt 2
fremden Speicher oder den Heap beschädigt, alle Fälle aus `tp70_fehler.tsv`
die Nummer von TP ergeben oder als Ausnahme begründet sind, die
Byte-Gleichheit je Abschnitt gilt und alle Tests auf allen Zielen grün sind,
auch mit `-noopt`.

### Ergebnis und Umsetzung

Alle sieben Abschnitte sind umgesetzt, je ein Commit. Was dabei anders oder
zusätzlich entschieden wurde:

- **Abschnitt 1:** `checker.autoDeref` (`check/expr.go`), gerufen für Felder,
  Methoden und `with`.
- **Abschnitt 2:** `ir/lower_objcopy.go`. Die VMT-Felder werden einzeln auf
  0 gesetzt, bei mehr als vier (`maxVMTStores`) der ganze Bereich mit `Fill`.
- **Abschnitt 3:** Der Tabelleneintrag bekommt die Signatur samt `Self` bzw.
  Static Link; gewöhnliche prozedurale Werte ändern sich nicht.
- **Abschnitt 5:** `_NewMem` in `rtl/heap.inc`. Weil die Funktion in
  `HeapError` selbst Quelltextstellen vormerkt, setzt `_NewMem` danach die des
  Aufrufers wieder ein; dafür gibt es die Intrinsics `_GetPos` und `_SetPos`.
- **Abschnitt 7, Compilerfehler:** Die Regeln von TP, welche Nummer an einer
  Stelle erscheint, sind gemessen und stehen in `check/errcode.go`. Wo eine
  Variable stehen muss: Konstante oder Standardprozedur 20, Typname 88,
  Funktion, Umwandlung oder Wert 122, `I + 1` das fehlende Folgezeichen (87
  oder 89). Bei Operatoren: Prozedurvariable 143, unverträgliche Typen 26,
  verträgliche ohne diesen Operator 41. Am Anfang einer Anweisung: Konstante
  113, Typ 88, Variable ohne `:=` 91. `TestErrorCodesTP70` prüft alle 1033
  Fälle und führt die Ausnahmen nach Gründen geordnet.
- **Abschnitt 7, Laufzeit:** `testdata/etappe49/iofehler` liefert unter TP 7.0
  dieselbe Ausgabe. Neu gegenüber dem ersten Entwurf: `Erase` und `Rename` ohne
  `Assign` sind 2.

**Kosten:** `.text` wächst in den gemessenen Programmen (`size.golden`) um
höchstens 1,9 %; `demos/notepad.pas` wird kleiner.

**Dabei gefunden:** TP nimmt `P^` mit `P: Pointer` und `P := New(PTyp)` ohne
Konstruktor an (seit Etappe 50 auch TPWA).
Ungepackte `Char`-Arrays behandelt TPWA in Ausdrücken nicht als Strings.

## Etappe 50: `P^` mit `Pointer` und `New(PTyp)` wie TP 7.0 ✅

**Ziel:** Zwei Lücken aus Etappe 49 schließen, für alle Ziele. Grundlage sind
Messungen am echten TP 7.0 (Dez 12, 2026, 163 Einzelfälle und ein
Laufzeitprogramm).

**Erledigt (Dez 12, 2026).**

**1. `P^` mit `P: Pointer`** (bisher Error 65) ist in TP eine Variable ohne
Typ, genau wie ein untypisierter Parameter:

- Erlaubt in `FillChar`, `Move`, `BlockRead`, `BlockWrite`, `SetTextBuf`, an
  untypisierte `var`- und `const`-Parameter, hinter `@`, in `Addr`, `Ofs` und
  `Seg` und in Umwandlungen (`Byte(P^) := 1`, `TRec(P^).Feld`, `string(P^)`).
  `P` darf jeder Ausdruck vom Typ `Pointer` sein (`F^`, `A[1]^`, `Ptr(0, N)^`).
- `SizeOf(P^)` ist 0, ebenso `SizeOf` eines untypisierten Parameters (bisher
  Error 20).
- `New(P)` und `Dispose(P)` mit `P: Pointer` arbeiten mit Größe 0: `New`
  setzt `P` auf `nil`, `Dispose` tut nichts.
- Alles andere ist ein Fehler mit der Nummer von TP: Zuweisung 43, als Wert
  26, 38 bis 41, 64, 66, 67 je nach Stelle, `P^.X` und `P^[1]` 121, `with` 75.
- **Zeigerprüfung:** `P^` selbst greift auf nichts zu. `FillChar`, `Move`,
  `BlockRead` und `BlockWrite` prüfen deshalb erst bei einer Länge über 0
  (216); so bleiben sie mit dem `nil` aus `GetMem(P, 0)` erlaubt, wie in TP.
  `@P^`, `Addr(P^)` und `Ofs(P^)` sind der Wert von `P`, ohne Prüfung. Eine
  Umwandlung und die Übergabe an einen Parameter prüfen wie bei `P^` mit
  typisiertem Zeiger.

**2. `New(PTyp)`** als Funktion ohne Konstruktor (bisher Error 20): für
jeden Zeigertyp, Ergebnis vom Typ `PTyp`, über `HeapError` wie `New(P)`; bei
Objekten steht das VMT-Feld auf 0. `New(Pointer)` ist `nil`. Als Anweisung
bleibt es ein Fehler, mit der Nummer von TP: 88 für einen Typ; im Ausdruck
12 für alles, was kein Typ ist.

**Nicht dabei:** Selektoren hinter einer Klammer (`(@I)^`), die TP annimmt.

**Tests:** `testdata/etappe50` (Programme für alle Ziele, 216 mit `nil`,
Größe 0), die Ausnahmen in `fehlercodes_test.go` entfallen, die neuen
Messungen kommen in `tp70_fehler.tsv`. Bestehende Programme bleiben
byte-gleich.

**Zusätzlich:** `string` ist jetzt auch in Ausdrücken ein Typname
(`string(X)`, `SizeOf(string)`, `High(string)`; bisher Error 42), weil
`string(P^)` sonst nicht ginge. Umwandlungen in andere als Ordinal- und
Zeigertypen verlangen wie in TP eine Variable und melden sonst 20, 89 oder
122 statt 61.

**Umsetzung:** In der Typprüfung hat `P^` den Typ `untyped`, den es für
untypisierte Parameter schon gab; die Fehlernummern ergeben sich daraus von
selbst. In `ir` trennt `untypedDeref` die Zeigerprüfung vom Ausdruck
(`refAddr`, `checkSource`). `New` unterscheidet Anweisung und Ausdruck über
`checker.isStmtCall`.

**Tests:** `testdata/etappe50`; die Ausgaben von `zeiger`, `newtyp`,
`stringtyp` und `block` (bis auf den Laufzeitfehler am Ende) stimmen mit TP 7.0
überein. `tp70_fehler.tsv` hat 233 Fälle mehr (1266). Alle 999 Übersetzungen
bestehender Programme sind byte-gleich.

**Dabei gefunden:** TP ruft eine Umwandlung in einen prozeduralen Typ ohne
Parameter direkt auf (`TProc(P);`, `B := TFunc(P)`), und es nimmt `(@I)^` an
(seit Etappe 51 auch TPWA).

## Etappe 51: Klammern und Aufruf über Umwandlungen wie TP 7.0 ✅

**Ziel:** Die beiden Lücken aus Etappe 50 schließen, für alle Ziele. Grundlage
sind Messungen am echten TP 7.0 (Dez 12, 2026, rund 350 Einzelfälle und drei
Laufzeitprogramme).

**Erledigt (Dez 12, 2026).**

**1. Klammern** sind in TP durchsichtig: `(X)` ist dieselbe Variable wie `X`,
und dahinter gehen die Selektoren `^`, `[…]` und `.Name`, auch am Anfang einer
Anweisung, in `with` und als Laufvariable. Ein Aufruf `(F)(1)` geht nicht. Eine
Anweisung, die nur aus einer Klammer besteht, ist immer ein Fehler: 91 bei
einer Variable, sonst 122 oder 143.

**2. Aufruf über Umwandlungen:** `TProc(X)` ist wie eine Prozedurvariable. Sie
wird als Anweisung und im Ausdruck aufgerufen, außer wo der prozedurale Wert
gemeint ist (Ziel mit prozeduralem Typ, `@`, `Assigned`, `SizeOf`). `X` muss
dabei eine Variable sein (20/122). `LongInt(TFunc(X))` ruft auf; bisher lieferte
TPWA die Adresse.

**Zusätzlich:** Prozeduren in einem Ausdruck sind 143, Funktionsvariablen mit
Parametern 88 (bisher je nach Stelle 26, 39, 40 oder 64). Selektoren hinter
Literalen sind 121.

**Behoben:** `G := TFunc(F)` mit einer Funktionsvariable `F` rief `F` auf und
nahm das Ergebnis als Adresse.

**Umsetzung:** Der Parser liest Klammern und Selektoren in `operand`; im AST
kommen Klammern weiterhin nicht vor, nur Anweisungen merken sich `Paren`. Der
Knoten `TProc(P)` ist zugleich Umwandlung und Aufruf: `Call.Cast` hält Typ und
Art der Umwandlung, `Info.Types` den Typ des Ergebnisses.

**Tests:** `testdata/etappe51`; die Ausgaben von `klammern`, `umwandlung` und
`formen` stimmen mit TP 7.0 überein. `tp70_fehler.tsv` hat 346 Fälle mehr
(1612). Alle übersetzbaren Programme bis Etappe 50 sind byte-gleich.

**Dabei gefunden:** `array[1..SizeOf(Pointer)]` ist unter `win64` Error 29,
weil `SizeOf` dort `QWord` liefert (behoben in Etappe 52).

## Etappe 52: `SizeOf` als Arraygrenze unter `win64`, mehrere Namen vor `absolute` ✅

**Ziel:** Die Lücke aus Etappe 51 schließen und `absolute` an TP 7.0 angleichen
(68 gemessene Einzelfälle, Dez 12, 2026).

**Erledigt (Dez 12, 2026).**

**1. Teilbereiche:** `array[1..SizeOf(Pointer)]` war unter `win64` Error 29,
weil `SizeOf` dort `QWord` liefert (`Length` `Int64`) und Teilbereiche einen
32-Bit-Basistyp haben. Jetzt zählt bei den Grenzen der Wert: `QWord`-Konstanten
bis `High(LongWord)` gelten als `LongWord`, `Int64`-Konstanten im Bereich von
`LongInt` als `LongInt`. Ein Teilbereich hat damit auf allen Zielen denselben
Basistyp und dieselbe Größe. Die Regel gilt überall, also ist auch
`Int64(1)..5` erlaubt. Größere Grenzen bleiben Error 29 bzw. 76, `Int64` und
`QWord` selbst sind weiterhin keine Indextypen.

**2. `absolute` mit mehreren Namen:** `A, B: Word absolute X` legt alle Namen
auf `X`. Die Annahme aus Etappe 46 (Error 85) war falsch.

**3. Fehlernummern hinter `absolute`** wie TP statt einheitlich 20: ganzzahlige
Konstante 86, andere 30, Typ 88, Prozedur 143, Funktion 133 oder 88, Feld 85,
fehlender Name 42. Feste Adressen bleiben 902.

**Umsetzung:** `check.subrangeBound` vor der Bildung des Teilbereichs; für
`absolute` nur eine Schleife in `varDecl`, `ir` kannte schon mehrere
Überlagerungen derselben Variable.

**Tests:** `testdata/etappe52`; die Ausgabe von `namen` stimmt mit TP 7.0
überein (ohne die Überlagerung, die größer ist als ihr Ziel und in TP fremde
Variablen überschreibt). `tp70_fehler.tsv` hat 68 Fälle mehr (1680).
Alle übersetzbaren Programme bis Etappe 51 sind byte-gleich.

**Dabei gefunden, nicht entschieden:** TP erlaubt in Methoden auch Felder als
Ziel (`var A: Byte absolute Feld`).

### Nachtrag: Maßstab Turbo Pascal 7.0 (Version 0.14.0)

Mit den Etappen 46 bis 52 ist der Maßstab Turbo Pascal 7.0 statt 6.0. Die Doku
ist umgestellt, das vordefinierte Symbol heißt `VER70` statt `VER60`
(gemessen: TP 7.0 setzt `VER70`, `MSDOS`, `CPU86` und `CPU87`, kein `VER60`).
Vorgaben der Schalter in TPC 7.0: `A+ B- D+ E+ F- G- I+ L+ N- O- P- Q- R- S+
T- V+ X+ Y+`. Von TP 7.0 fehlen weiter, jetzt als Abweichung genannt:
dynamische Methoden (`virtual N`), `{$Q+}`, `ByteBool`/`WordBool`, die Unit
`WinDos`, ein `Char`-Array als Operand von `+`/`-` (`Buf + 7`), und
`{$IFOPT}` auf `G`, `Q` und `Y` ohne vorheriges Setzen (Error 17).

Die beiden letzten Punkte sind mit Etappe 53 erledigt.

## Etappe 53: `Char`-Arrays in der Zeigerarithmetik, `{$IFOPT}` mit `Q`, `G` und `Y` ✅

**Ziel:** Zwei Lücken schließen, die bei der Prüfung der Doku für 0.14.0
aufgefallen sind (73 Einzelfälle am TP 7.0 gemessen, Dez 13, 2026).

**Erledigt (Dez 13, 2026).**

**1. `Buf + 7`:** Ein null-basiertes `Char`-Array mit ganzzahligem Index gilt
in `Buf + N`, `N + Buf` und `Buf - N` als `PChar` auf sein erstes Element, auch
als Feld, `Q^`, `M[1]`, Parameter oder typisierte Konstante; das Ergebnis ist
ein Wert vom Typ `PChar` (`(Buf + 1)^ := 'x'`, `WriteLn(Buf + 2)`). `WideChar`-
Arrays ergeben ebenso `PWideChar` (eigene Erweiterung). Arrays ab 1, mit
Aufzählungs- oder `Boolean`-Index und offene Arrays bleiben Error 26,
`Buf + P` ist 41 (bisher 26).

**2. `{$IFOPT}`:** `Q-`, `G-` und `Y+` sind Vorgaben wie in TP 7.0. Die
Schalter selbst wirken weiter nicht.

**Umsetzung:** `checker.charPtrType` in `check/expr.go`; in `ir` wählt
`binary` den Weg für `PChar` jetzt auch nach dem Ergebnistyp. `lexer.defaultSwitches`.

**Tests:** `testdata/etappe53`; die Ausgabe von `puffer` stimmt mit TP 7.0
überein, außer bei einem negativen Abstand (`Integer` statt `Word`).
`tp70_fehler.tsv` hat 57 Fälle mehr (1737).

**Dabei gefunden, nicht entschieden:** TP nimmt `Char`-Arrays auch in
Verkettungen (`S := Buf + 'x'`) und als Wert typisierter `PChar`-Konstanten
(`const P: PChar = Buf`, `= Buf + 1`). `{$IFOPT}` kennt dort auch `K` und `W`;
`{$H+}`, `{$J+}`, `{$U+}` und `{$Z+}` sind in TP Error 17, hier ohne Wirkung.
Die beiden ersten Punkte sind mit Etappe 54 erledigt.

## Etappe 54: `Char`-Arrays als String-Wert und als Wert von `PChar`-Konstanten ✅

**Ziel:** `S := Buf + 'x'` und `const P: PChar = Buf` wie in TP 7.0, ebenso mit
`WideChar`-Arrays und `PWideChar` und bei initialisierten Variablen (rund 190
Einzelfälle am TP 7.0 gemessen, Dez 13, 2026).

**Erledigt (Dez 13, 2026).**

**1. String-Werte:** In TP gilt die Regel nicht nur für Verkettungen: Ein
`Char`-Array bis 255 Elemente (beliebiger Index, auch ohne `packed`) ist überall
als String-Wert erlaubt. Es zählen alle Elemente samt `#0`
(`Length` von `array[0..5]` ist immer 6). Bis `#0` lesen nur `Write` und `Val`
bei null-basierten Arrays. Datei- und Verzeichnisnamen enden ebenfalls bei `#0`.
`WideChar`-Arrays gelten ebenso, als UTF-8 (eigene Erweiterung).

**2. Adressen als Konstantenwert:** `Buf`, `Buf ± N` mit konstanten Selektoren
auf globale Variablen und typisierte Konstanten, auch in Array- und
Record-Konstanten und als Anfangswert. Lokale Variablen, Parameter und
variable Summanden bleiben Error 133, `Pointer = Buf` 26.

**Umsetzung:** `types.IsCharArray` zählt in `isStringish` mit; `fnState.strAddr`
kopiert in einen Hilfsstring. `types.VAddr` (Variable und Versatz) entsteht in
`checker.staticAddr`; `ir.Lower` trägt die Adressen am Ende ein, weil die des BSS
erst dann feststehen. Neue Laufzeitroutinen in `rtl/charbuf.inc`.

**Tests:** `testdata/etappe54`; die Ausgabe von `werte` stimmt mit TP 7.0
überein. `tp70_fehler.tsv` hat 170 Fälle mehr (1907). Alle Programme bis
Etappe 53 sind mit `-nolines` byte-gleich; sonst steht nur `charbuf.inc`
zusätzlich in der Dateitabelle.

**Dabei gefunden, nicht entschieden:** TP nimmt `@X`, `Addr(X)` und `Ptr(…)` als
Wert typisierter Konstanten, `B := 'abcde'` auch bei ungepackten Arrays,
`Read` und `Str` in null-basierte `Char`-Arrays sowie `PChar` in `Val`, `Assign`
und `Rename`.

## Etappe 55: `linux64` – ELF, Syscalls, Laufzeit über eine WASI-Schicht ✅

**Ziel:** Alle `testdata`-Programme mit `*.out` laufen als statisches
64-Bit-ELF unter Linux mit derselben Ausgabe wie unter `wasip1`, außer
Laufzeitfehlern aus der Hardware (Etappe 56). Die gemeinsamen Entscheidungen
für die Etappen 55–57 (nur Syscalls, keine libc, kein `external`, Symbole,
Layout, feste Basis, Laufzeit über eine WASI-Schicht) stehen in PLAN.md.

**Erledigt (Dez 18, 2026).**

**Ziel und Werkzeuge:** `compiler.TargetLinux64` (Wert 3) mit `Layout64` und
den Symbolen `GNULINUX`, `LINUX64`, `CPU64`, `CPUX64`, `CPUX86_64`.
`external` ist Error 902 („external under linux64“, `check.Config.NoExternal`),
die Unit `Windows` fehlt (15), `{$R}`, `{$ICON}`, `{$MANIFEST}` und
`{$APPTYPE}` werden übergangen. `pascal build -target linux64` schreibt die
Datei ohne Endung mit Modus 0755, `pascal run` lehnt das Ziel ab;
`pascal serve`/`compilereq` nehmen `"target": "linux64"` an, das ELF steht
in `exe`. `compiler.Result.Exe` enthält das ELF.

**`_Syscall` und `ir.Syscall`:** Das Builtin `_Syscall(Nr, A1, …, A6):
Integer` ist nur in Units der Laufzeit sichtbar (`types.Builtin.RTLOnly`,
`checker.inRTL`), sonst Error 3 wie ein unbekannter Bezeichner, auch
qualifiziert; eine eigene Routine dieses Namens bleibt erlaubt. Außerhalb von
Linux ist es Error 902. `ir.Syscall{Nr, Args, Dst}`; `amd64` lädt die
Argumente nach `rdi`, `rsi`, `rdx`, `r10`, `r8`, `r9`, die Nummer nach `rax`
und gibt `rcx`/`r11` frei. Weil `rsi`/`rdi` in der internen Konvention
(Microsoft x64) gesichert sind, bekommen Routinen mit `Syscall` keine
Registervariablen und sichern beide im Prolog.

**`amd64` mit Zielsystem:** `amd64.Options.OS` (`Windows`/`Linux`). Unter
Linux keine `.pdata`/`.xdata` und keine Importe; Traps und Stellen wie unter
`win64` über `_ErrorTrap`, `_RtPos` und die Tabelle der Code-Adressen. Für
jede Routine entsteht ein Eintrag in `obj.File.Symbols`.

**Start** (`_start`, `amd64/start.go`): `rsp` beim Eintritt nach `_StartSP`
(daraus liest die Laufzeit `argc`, `argv` und `envp`), dann ein eigener
Stapel mit `mmap`: Größe aus `{$M}` (auf Seiten gerundet) plus 64 KB
Reserve unterhalb der Grenze (Exit-Prozeduren und Meldung nach Runtime error
202 laufen dort ohne Prüfung, wie unter Windows) plus Guard-Page
(`mprotect` ohne Rechte). Scheitert `mmap`, endet das Programm mit Exit-Code
203. `Halt` endet über `proc_exit` mit `exit_group`.

**ELF-Schreiber** (`compiler/internal/elf`, ELF32 und ELF64): `ET_EXEC` ab
`elf.Base = 0x400000`; ein erstes `PT_LOAD` (R) bildet die Köpfe ab, jeder
Abschnitt beginnt auf einer eigenen Seite mit eigenem `PT_LOAD`: `.data`
samt BSS (R+W, an `elf.FirstSectionVA`, daher `ir.Options.DataBase`), Code
(R+X), Konstanten `.rodata` (R); `PT_GNU_STACK` ohne X. Relocations werden
direkt eingesetzt (`Abs32` über 2 GB ist ein Fehler, Importe auch).
Abschnittsköpfe `.data`, `.bss`, `.text`, `.rodata`, `.symtab` (Routinen
als `STT_FUNC`), `.strtab`, `.shstrtab`: `readelf`, `objdump`, `nm` und `gdb`
zeigen die Namen.

**WASI-Schicht** (`rtl/linux/wasi.inc`): Unter `GNULINUX` gilt der Zweig
für `wasip1` in `system.pas`; die 21 WASI-Funktionen sind dort
Pascal-Routinen über Syscalls mit derselben Bedeutung (WASI-Fehlercodes über
eine Tabelle, Strukturen von WASI): `fd_write` (Schleife über `write`),
`fd_read` (`readv`), `fd_seek`, `fd_close`, `fd_filestat_get`/
`path_filestat_get` (`statx`), `fd_filestat_set_size`, `path_open`
(`openat`, immer `O_CLOEXEC`, `O_NOFOLLOW` ohne `symlink_follow`),
`path_unlink_file`, `path_rename`, `path_create_directory`,
`path_remove_directory`, `fd_readdir` (`getdents64`, Cookie = `d_off`),
`args_*`/`environ_*` (vom Anfangsstapel), `clock_time_get`,
`poll_oneoff` (Uhr über `clock_nanosleep`, Lesen über `ppoll`),
`proc_exit`, `fd_fdstat_set_flags` (`fcntl`, für `Crt`). Die
Syscall-Nummern stehen unter `{$IFDEF CPU64}`, damit `linux32` nur eine
zweite Tabelle braucht. Das lokale Symbol `NATIVE` (`MSWINDOWS` oder
`GNULINUX`) fasst zusammen, was Linux mit Windows teilt: die Heap-Verwaltung
über `VirtualAlloc` (unter Linux nachgebildet: `MEM_RESERVE` = `mmap` mit
`PROT_NONE`/`MAP_NORESERVE`, auf 64 KB ausgerichtet, weil der Heap in
Einheiten von 64 KB rechnet; `MEM_COMMIT` = `mprotect`), die Meldung von
Laufzeitfehlern durch das Programm selbst und das Programmende.
`system.pas` behält alle Zeilennummern (`{$I}` auf vorhandenen Zeilen).

**Start der Laufzeit** (`rtl/linux/init.inc`, `LinuxInit`): `SIGPIPE` auf
`SIG_IGN` (Schreiben in eine geschlossene Pipe ist Runtime error 101 statt
eines stillen Endes); `/` als Verzeichnis-Deskriptor auf Nummer 3
(`RootFd` des WASI-Zweigs, `dup3`); `CurDir` aus `getcwd` ohne führendes `/`;
`ChDir` ruft zusätzlich `chdir`; `ParamStr(0)` aus
`readlink("/proc/self/exe")`.

**Dateiversätze in 64 Bit (alle Ziele):** `SysSeek`, `SysSize`,
`SysSetSize` und `SeekTo` rechnen mit `Int64`, `Seek` mit
`Int64(N) * RecSize`; `Seek`, `FilePos` und `FileSize` zählen weiter
Datensätze als `LongInt` wie in TP. Damit gehen unter `wasip1` und `linux64`
Dateien über 4 GB; die Windows-Zweige rufen `SetFilePointer`/`GetFileSize`
weiter mit 32 Bit auf. Der Cookie von `FindFirst`/`FindNext` (`SearchRec`,
`_DirNext`) ist ebenfalls `Int64` (`d_off` hat unter Linux 64 Bit).
`.text` wächst dadurch unter `win32`/`win64` in den Programmen mit `Seek`
um wenige Byte (`size.golden` neu geschrieben).

**Tests:** `TestProgramsLinux64` und `TestProgramsLinux64NoOpt`
(`linux64_test.go`, nur auf linux/amd64; `name.linux64.out` vor
`name.win64.out` vor `name.out`; Umgebung genau aus `name.env`) – alle
Programme laufen bis auf `linux64Skip`: Laufzeitfehler aus der Hardware
(7 Programme, Etappe 56), Test-Importe des Hosts (4, Error 902, das prüft
`TestCompileLinux64`), absolute Pfade (3, `/` ist die echte Wurzel),
`ParamStr(0)` und das Zielsymbol `WASIP1`. `TestLinux64ClosedPipe`
(endlose Ausgabe in eine geschlossene Pipe → Exit-Code 101).
`compiler/etappe55_test.go` (Symbole, ELF-Kopf, `.data` an
`FirstSectionVA`, `_start` als Einsprung, keine `.pdata`; Error 902, 3 und
15), `compiler/internal/elf` (Köpfe, Ausrichtung, Rechte, `PT_GNU_STACK`,
ELF32, Gegenprobe mit `readelf`/`objdump`, Start eines Minimalprogramms),
Encoder-Test für `syscall`, `TestPCTableLinux64`, `TestJumpTables` auch für
ELF, `ExampleCompile_linux64`, `compilereq.TestLinux64`. `testdata/linux/`
(nur unter `linux64`): `umgebung` (Argumente mit UTF-8, Umgebung,
`ParamStr(0)`), `verzeichnis` (500 Einträge mit `FindFirst`/`FindNext`,
Muster, `ChDir` und relative Pfade, Prüfung über `/proc/self/cwd`),
`gross` (dünn besetzte Datei mit 5 GB: `Seek`, `FilePos`, `FileSize`,
`Truncate`), `stapel` (24 MB Rekursion mit `{$M 33554432}`, mehr als
`ulimit -s`), `stapel202` (ohne `{$M}` Runtime error 202).

**Offen für Etappe 56:** Laufzeitfehler aus der Hardware (heute endet das
Programm mit `SIGSEGV`/`SIGFPE` ohne Meldung), `Crt` am Terminal (heute wie
`wasip1` nur mit `KEYBOARD_IN`), `Exec`, `DiskFree`/`DiskSize`,
`DosVersion`, Ortszeit aus `/etc/localtime`. Benchmarks gegen `win64`
stehen noch aus.

## Etappe 56: `linux64` – Laufzeitfehler, `Crt`, `Dos`, Ortszeit ✅

**Ziel:** Alles, was unter `win64` geht, geht auch unter `linux64`; die
Ortszeit stimmt je Zeitpunkt.

**Erledigt (Dez 18, 2026).**

**Laufzeitfehler über Signale** (`rtl/linux/signal.inc`, per `{$I}` hinter
`_ErrorTrap` in `system.pas`): `SigInit` (aus `LinuxInit`) meldet
`SigHandler` für SIGSEGV, SIGBUS, SIGFPE und SIGILL mit `SA_SIGINFO |
SA_ONSTACK | SA_RESTORER | SA_NODEFER` an. Der Handler läuft auf einem
Signal-Stapel von 64 KB, den `_start` im selben `mmap` oberhalb des Stapels
anlegt (`sigaltstack`): Dort liegt `rsp` über der Stapelgrenze, die Prüfung
im Prolog schlägt also nicht an. SIGFPE ist 200, ein Zugriff auf die
Schutzseite (`_start` schreibt ihre Adresse nach `_StackGuard`,
`ir.Module.StackGuard`) 202 (nur die Meldung, wie der Ausnahmefilter unter
Windows), alles andere 216. Die Stelle kommt aus `RIP`, `RSP` und `RBP` des
`ucontext` über `PCPos` (`windows/pcpos.inc`, jetzt für beide nativen Ziele;
`FaultPos` bleibt Windows); gerät die Suche selbst an einen Fehler, gilt die
vorgemerkte. Dann `_ErrorTrap`; der Handler kehrt nie zurück (der Restorer
endet sicherheitshalber mit 216). Mit `SA_NODEFER` kommt ein Fehler in einer
Exit-Prozedur wieder im Handler an und ersetzt den ersten wie unter Windows.
`Low(Int64) div -1` bleibt 207 (die Prüfung im Code kommt vor `idiv`).

**`cdecl` = System V:** Der Kern ruft den Handler mit System V auf.
`amd64.funcLabel` liefert für eine `cdecl`-Routine unter Linux einen
Einsprung (`sysvEntry`/`emitSysV`): 56 Byte Platz (Heimplätze und Argumente
5 und 6, `rsp` danach ausgerichtet), Register umlegen, Routine rufen.
Abweichend vom Plan gehen auch Aufrufe über eine `cdecl`-Prozedurvariable
mit System V (`toSysV`, `FuncSig.Cdecl` setzt `ir.funcSig` dafür auch unter
Linux), sonst passten Aufrufer und Einsprung nicht zusammen
(`etappe29/rueckruf_bool`); höchstens sechs bzw. vier Argumente, kein
Gleitkomma (Error 902). Routinen mit solchen Aufrufen sichern `rsi`/`rdi`
wie bei `Syscall`. `gen.boundary` (Single und Comp im Format der Grenze)
gilt nur noch unter Windows.

**`Crt` am Terminal:** Ohne `KEYBOARD_IN` prüft `OpenKbd` mit
`_LxTermRaw`, ob stdin ein Terminal ist (`TCGETS`); dann `KbdTerm`. Der
Raw-Mode (`TCSETS` wie `cfmakeraw`, aber mit `ISIG` und `OPOST`, `VMIN = 1`)
wird vor jedem Lesen einer Taste gesetzt; `_FdRead` auf fd 0 (also
`Read`/`ReadLn`), `Exec`, `_ProcExit` (Programmende, `Halt`,
Laufzeitfehler) und SIGINT stellen den alten Zustand wieder her. Den
Handler für SIGINT meldet `_LxTermRaw` beim ersten Mal an (nicht, wenn
SIGINT ignoriert wird); er stellt das Terminal zurück und löst SIGINT mit
der Vorgabe erneut aus. Escape-Folgen (CSI mit Modifikatoren, SS3,
Linux-Konsole `ESC [ [ A`) werden über `SpecialScan` zu den Scancodes der
Konsole unter Windows; ESC mit einem Zeichen ist Alt+Zeichen, ESC allein
Esc. `KeyPressed` über `ppoll` mit 0 ms.

**`Dos`** (`rtl/linux/dos.inc`): `Exec` über `fork`, im Kind SIGPIPE
zurück auf die Vorgabe und `execve`, Fehler von `execve` über eine Pipe mit
`O_CLOEXEC` an den Elternprozess, dann `wait4`. Die Kommandozeile wird nach
den Regeln von `CommandLineToArgvW` zerlegt. `DosError`: 2, 3, 5, 8, 11
(`// TP-ANNAHME`: alles Übrige 5); `DosExitCode`: Exit-Code, SIGINT `$100`,
anderes Signal 128 + Nummer (`// TP-ANNAHME`). `DiskFree`/`DiskSize` über
`statfs(".")` für Laufwerk 0 (`f_bavail` bzw. `f_blocks` mal `f_frsize`),
andere −1. `DosVersion` aus `uname`.

**Ortszeit** (`rtl/linux/tz.inc`, `_TzOffsetAt`): Reihenfolge
`UTC_OFFSET_MIN`, `TZ` (leer = UTC; `:Pfad`, `/Pfad`; POSIX-Regel; sonst Name
unter `/usr/share/zoneinfo`; Ungültiges = UTC), `/etc/localtime`, UTC.
TZif-Leser für Version 1 bis 4 (Teil mit 64-Bit-Zeiten ab Version 2,
Übergänge binär gesucht, Zeitart 0 vor dem ersten Übergang, Fußzeile
danach). POSIX-Regeln mit `<…>`-Namen, `Jn`, `n`, `Mm.w.d` und Zeiten von
−167 bis 167 Stunden; ohne Regel die der USA (`M3.2.0,M11.1.0`, wie Go und
glibc). `Dos.Local` rechnet unter `GNULINUX` jede Zeit mit dem Versatz zu
ihrem Zeitpunkt. Die Syscall-Nummern stehen einmal in `rtl/linux/sysnr.inc`
(System, `Dos`, `Crt`).

**Werkzeuge:** `pascal run -target linux64` schreibt das Programm unter dem
Namen der Quelle in ein temporäres Verzeichnis und startet es direkt
(`runNative`; Strg+C geht an das Programm, Exit-Code wie in der Shell); auf
anderen Systemen bleibt es beim Hinweis auf `build`. Die VS-Code-Erweiterung
hatte noch keine Aufgaben: neu sind der Typ `tpwa` (`command`, `target`,
`file`, `args`), die Einstellungen `tpwa.compiler.target` und
`tpwa.compiler.path` und der Problem-Matcher `$tpwa` (`vscode/src/tasks.js`).

**Dabei behoben:** Unter `wasip1` erbte ein WASM-Trap in einer
Exit-Prozedur die Nummer des vorigen Fehlers (`__rt_code` blieb stehen;
`runner` setzt es jetzt vor jedem `_exit` zurück). Die Formatierung von
`rtl/*.pas` nach Etappe 55 (Leerzeichen um Direktiven) war nicht die des
Formatters der Erweiterung; `npm test` in `vscode/` ist wieder grün.

**Tests:** `linux64Skip` enthält keine Laufzeitfehler der Hardware mehr; es
bleiben Programme, die gerade das Verhalten unter `wasip1` prüfen (absolute
Pfade, `external`, `ParamStr(0)`, `WASIP1`, `DosVersion`/`DiskFree`/`Exec`),
alle mit Grund. `testdata/etappe56` (alle Ziele): Division durch 0 mit
`Integer` und `LongInt`, `Low(LongInt) div -1` und `Low(Int64) div -1` mit
Variablen, Fehler der Hardware in einer Exit-Prozedur.
`testdata/linux/schutzseite` (Rekursion in einer Exit-Prozedur nach 202
trifft die Schutzseite), `testdata/linux/exec` (eigenes Programm als Kind,
Argumente, Exit-Code, SIGINT, SIGKILL, Fehler, Laufwerk, Version).
`linux64_pty_test.go`: `ReadKey`/`KeyPressed`/`ReadLn` über `/dev/ptmx`,
Zustand des Terminals während und nach dem Lauf, Strg+C.
`linux64_tz_test.go`: 21 Zeitpunkte in 19 Einstellungen (vier Zonen aus
tzdata, eine Datei der Version 1, sieben POSIX-Regeln, ungültige Werte,
`UTC_OFFSET_MIN`, `/etc/localtime`, Name unter `/usr/share/zoneinfo`),
erwartet wird, was das Paket `time` von Go aus denselben Daten rechnet.
`cmd/pascal` `TestRunLinux64`, `vscode/test/tasks.test.js`.

**Offen:** Benchmarks unter `linux64` gegen `win64` stehen weiter aus.

## Etappe 57: `linux32` – i386 ✅

**Ziel:** Etappen 55 und 56 für 32 Bit mit dem Codegenerator `x86`.

**Erledigt (Dez 18, 2026).**

**Ziel:** `compiler.TargetLinux32` (Wert 4), Symbole `GNULINUX`, `LINUX32`,
`CPU32`, `CPUX86`, `Layout32`; `external` ist Error 902 („external under
linux32“, `check.Config.NoExternal` mit dem Namen des Ziels). `ir.Options`
wie unter `linux64` (`Linux`, `DataBase = elf.FirstSectionVA`), ohne
`InlineDiv64`. `elf.Write` konnte ELF32 schon seit Etappe 55.

**`x86` mit Zielsystem** (`x86.Options.OS`, `x86/linux.go`): keine
Importe; ohne Laufzeit endet ein Abbruch mit `exit_group`. `_start` wie
unter `linux64`: `esp` nach `_StartSP`, ein `mmap2` für Schutzseite,
`errorReserve`, Stapel aus `{$M}` und Signal-Stapel (`sigaltstack`
oberhalb der Stapelgrenze), Adresse der Schutzseite nach `_StackGuard`.
`ir.Syscall` legt Nummer und Argumente zuerst auf den Stapel (darunter
können Registervariablen in `ebx`/`esi`/`edi` sein), sichert von `ebx`,
`esi`, `edi`, `ebp` die gebrauchten, lädt alle Register über `esp` (`ebp`
zuletzt), ruft `int 0x80` und stellt wieder her; `ecx`/`edx` gehören dem
Wertestapel und sind dort frei. Registervariablen bleiben darum auch in
Routinen mit Systemaufrufen erlaubt. `gen.boundary` (Single und Comp im
Format der Grenze) gilt wie unter `amd64` nur unter Windows: `cdecl`
heißt unter `linux32` nur, dass der Aufrufer abräumt, so ruft der Kern
auch Signal-Handler auf; die Typen gehen wie intern. Für die
Symboltabelle sammelt `x86` jetzt Anfang und Ende jeder Routine
(`syms`).

**Laufzeit:** Die Tabelle in `rtl/linux/sysnr.inc` bekam einen Teil unter
`{$IFDEF CPUX86}`; unter den alten Namen stehen dort die Varianten mit
64-Bit-Versatz (`NrFtruncate` = ftruncate64 mit niedrigem und hohem Teil,
`NrStatfs` = statfs64 mit Größe 84, `NrMmap` = mmap2) und `O_LARGEFILE`.
Neu für beide Breiten: `NrLlseek` (unter x86-64 = lseek) über `LxSeek` für
`fd_seek` und `fd_readdir` (Cookies von getdents64 sind 64 Bit),
`NrClockGettime64` (unter i386 clock_gettime64 mit Rückfall auf
clock_gettime bei `ENOSYS`, vor Kernel 5.1). `clock_nanosleep` und `ppoll`
bleiben bei 32-Bit-`timespec`: Ihre Fristen sind relativ. Weil unter i386
Adressen ab 2 GB als `Integer` negativ sind, gelten nur −4095..−1 als
Fehler (`LxErr`, `VirtualAlloc`). `struct sigaction` ist unter i386 20 Byte
(`LxSigAction` mit fünf `Cardinal`), `siginfo_t.si_addr` liegt an 12,
`ucontext` hat `eip`/`esp`/`ebp` an 20 + 56/28/24.

**Dabei gefunden:** `Dos.Local` rechnete die Sekunden für `_TzOffsetAt` mit
`Trunc`, das unter 32 Bit nur `Integer` liefert: Dateizeiten nach 2038
endeten mit Runtime error 207. Jetzt in zwei Teilen. Zwei Tests waren an
`linux64` gebunden: `cardinal/cardinal` erwartete `CPUX86` nur unter
`WIN32` (jetzt auch unter `LINUX32`), `linux/schutzseite` hing davon ab, ob
zuerst das Schreiben in den Frame oder der Aufruf die Schutzseite trifft
(beides jetzt auf einer Zeile).

**Werkzeuge:** `pascal build/run/check -target linux32`, `"target":
"linux32"` bei `pascal serve`; `pascal run` startet das Programm unter
linux/amd64 und linux/386 direkt, ohne IA32-Emulation mit einem Hinweis
auf `ia32_emulation`. VS-Code-Aufgaben mit `linux32`.

**Tests:** `linux64_test.go`, `linux64_pty_test.go` und
`linux64_tz_test.go` heißen jetzt `linux_test.go`, `linux_pty_test.go` und
`linux_tz_test.go`; `linuxSkip` gilt für beide Ziele, `forLinux` führt
Terminal, Strg+C, geschlossene Pipe und Ortszeit (mit Dateizeiten bis
2107) für beide aus. `TestProgramsLinux32`/`NoOpt` und
`TestCompileLinux32` mit `name.linux32.out` vor `name.out`; `needLinux`
überspringt sie, wenn ein Probelauf (`ia32Probe`) scheitert.
`testdata/linux/gross` prüft unter `linux32` `_llseek` und `ftruncate64`
über 4 GB. `compiler/etappe57_test.go` (ELF32-Kopf, Symbole, Layout32,
Fehler), `x86/linux_test.go` (Code des Systemaufrufs mit null, zwei und
sechs Argumenten, `int 0x80`), `TestPCTableLinux32`, `TestJumpTables`
für `linux32`, `ExampleCompile_linux32`, `compilereq.TestLinux`,
`cmd/pascal` `TestRunLinux`.

**Offen:** `clock_gettime` vor Kernel 5.1 ließ sich hier nicht prüfen.
Benchmarks unter Linux stehen weiter aus.

## Etappe 58: Unit `WinDos` ✅

**Ziel:** Die Unit `WinDos` aus TP 7.0, das Gegenstück zur Unit `Dos` mit
`PChar` statt `string`, auf allen fünf Zielen.

**Erledigt (Dez 18, 2026).**

**Messung am echten TP 7.0** (DOSBox wie in Etappe 49, Tabelle
`testdata/etappe58/tp70_windos.tsv` mit TP 7.0 und TPWA nebeneinander; der
Plan nannte noch `testdata/etappe53`, das es für Etappe 53 schon gibt).
`WINDOS.TPU` enthält genau die Namen der Tabelle im Plan, dazu die
Flag-Konstanten `fCarry` (1), `fParity` (4), `fAuxiliary` (16), `fZero`
(64), `fSign` (128) und `fOverflow` (2048) für `TRegisters`; eine
`WINDOS.INT` liegt nicht bei. Alle Signaturen bestätigt (Probe: jede
Routine an eine passende Prozedurvariable), Werte der Konstanten wie in
`Dos`, `TSearchRec` 43 Byte (`Name` an 30, 13 Zeichen), `TDateTime`
12 Byte. Verhalten: `FileSplit` nimmt die Endung ab dem **ersten** Punkt
(`a.b.c` → `a`, `.b.c`; `..` → Endung `..`), kürzt auf 67/8/4 Zeichen und
kennt `/` nicht als Trenner; `fcWildcards` nur für Name und Endung.
`FileExpand` schreibt groß, `FileSearch` sucht zuerst im aktuellen
Verzeichnis. `GetArgStr` kürzt auf `MaxLen`, außerhalb der Argumente
leer; `GetCurDir` mit einem fehlenden Laufwerk liefert `I:\` und
`DosError` 15; `CreateDir`/`RemoveDir` melden ein fehlendes Verzeichnis
mit 3, ein vorhandenes bzw. nicht leeres mit 5; `FindFirst` auf eine
fehlende Datei unter DOSBox 18.

**Entscheidungen (nach Rückfrage):** Längen 255, Umsetzung über `Dos`,
gleicher Umfang wie `Dos`, ohne `fCarry` … `fOverflow` (wie
`TRegisters`). `FileSplit` und `Dos.FSplit` behalten den letzten Punkt;
das ist jetzt bei beiden als Abweichung dokumentiert.

**Umsetzung:** `rtl/windos.pas` (eingebettet über `*.pas`), Implementation
mit `uses Dos, Strings`; jede Routine ruft die von `Dos` (qualifiziert mit
`Dos.`) bzw. `ChDir`/`MkDir`/`RmDir` mit `{$I-}` und setzt
`WinDos.DosError`. `TSearchRec.Fill` trägt wie in `Dos` den Zeiger auf den
Suchzustand; `FindNext` kopiert ihn in ein `Dos.SearchRec` und zurück.
`GetEnvVar` legt beim ersten Aufruf eine Kopie der Umgebung
(`NAME=WERT#0 … #0`) auf dem Heap an und sucht darin wie `_GetEnv`.

**Dabei behoben (Compiler):** Eine Unit konnte eine Routine ihres
Interface nicht implementieren, wenn eine Unit aus der uses-Liste der
Implementation denselben Namen exportiert (Error 59 „Undefined forward“),
und Aufrufe im Implementation-Teil gingen an die fremde Routine. TP 7.0
sucht zuerst in der eigenen Unit (gemessen). `types.Scope.Impl` markiert
den Implementation-Teil; `Scope.Lookup` sucht dort nach den eigenen
Bezeichnern die des Interface (`Parent`) vor den Importen. Genau das
braucht `WinDos.GetDate` neben `Dos.GetDate`.

**Tests:** `testdata/etappe58` auf allen Zielen mit derselben Ausgabe
(Pfade relativ zum aktuellen Verzeichnis und mit `/` ausgegeben):
`pfade` (`FileSplit` mit 18 Fällen und `nil`-Zielen, `FileExpand`,
`FileSearch`), `suche` (`FindFirst`/`FindNext`, 18 und 3, `GetFAttr`,
`GetFTime`, `PackTime`/`UnpackTime`), `verz` (Verzeichnisse mit
Fehlern in `DosError`), `umgebung` (mit `.args` und `.env`), `beide`
(`uses Dos, WinDos`), `groesse` (Konstanten, `SizeOf(TSearchRec)` = 288
auf allen Zielen), `eigene` mit `eigeneu` (Reihenfolge der Bezeichner),
Fehler `ohne_intr` (902), `ohne_setftime`, `ohne_tregisters` (3).
VS-Code-Erweiterung: Namen der Unit in `builtins.js`, `windos.pas` im
Formatierungstest.

**Offen:** `MkDir`/`RmDir` (und damit `CreateDir`/`RemoveDir`) melden ein
fehlendes Verzeichnis unter `wasip1` und Linux mit 2, DOS mit 3.

## Etappe 59: Lange Pfade und Dateinamen ✅

**Ziel:** Programme können mit den Pfaden und Dateinamen moderner Systeme
umgehen: unter Linux Namen bis 255 Byte und Pfade bis 4095 Byte, unter
Windows Namen bis 255 UTF-16-Einheiten (in UTF-8 bis 765 Byte) und Pfade
über `MAX_PATH` (260) hinaus. Der Weg dahin ist, wie in TP, die Unit
`WinDos` mit nullterminierten Strings; `System`, `Dos` und alles mit
`string` bleibt bei 255 Byte je Name bzw. Parameter, schneidet aber nie
mehr still ab. Dateien in tiefen Verzeichnissen öffnet man nach
`SetCurDir` mit einem relativen Namen.

**Erledigt (Dez 20, 2026).**

**Ausgangslage** (`749d9fe`): Alle Pfade der Laufzeit waren `string`
(`HostPath`, `CurDir`, `_DirNext`, unter Windows `TDirEntry.Name`), das
aktuelle Verzeichnis unter Windows das des Betriebssystems (ohne Opt-in auf
`MAX_PATH` begrenzt), `WinDos` rief `Dos` auf, `fsPathName` usw. waren 255.
Lange Verzeichniseinträge und Ergebnisse von `FExpand` wurden gekürzt.

**Entscheidungen (nach Rückfrage, 19. und 20.12.2026):**

- `WinDos` wird die Unit für lange Namen: `fsPathName = fsDirectory = 4095`,
  `fsFileName = fsExtension = 765`, `TSearchRec.Name` ist
  `array[0..fsFileName] of Char` (800 statt 288 Byte). `Dos` bleibt bei
  255 Byte (`PathStr` usw. sind `string`).
- Keine Änderungen an `Assign` und `Rename`: der Name bleibt ein `string`,
  `TFileRec`/`TTextRec` bleiben, `Assign(F, P)` mit `PChar` ist weiter
  Error 67.
- Langes aktuelles Verzeichnis statt langer Dateinamen: Mit
  `WinDos.SetCurDir` kommt man in Verzeichnisse bis 4095 Byte; relative
  Namen in `Assign`, `Rename`, `Erase`, `ChDir`, `MkDir`, `RmDir` und in
  `Dos` gelten dort. Dateinamen über 255 Byte UTF-8 (nur unter Windows)
  lassen sich nur finden, nicht öffnen.
- Kein stilles Abschneiden: Was nicht passt, ist leer mit Fehler 3.
- Windows ohne Registry-Schalter: lange Pfade bekommen in der Laufzeit das
  Präfix `\\?\` bzw. `\\?\UNC\`.

**Umsetzung (Laufzeit):** Der Pfadkern arbeitet mit Zeiger und Länge und
Puffern `_TPathBuf` (4096 Byte); die Zeilen von `rtl/system.pas` bleiben
gleich (jede geänderte Stelle hat dieselbe Zahl Zeilen, der Rest steht in
Include-Dateien).

- `rtl/pathintf.inc` (Interface): `_PathMax`, `_NameMax`, `_TPathBuf`,
  `_TFound` und `_FExpandP`, `_FSearchP`, `_FSplitP`, `_FileAttrP`,
  `_FindFirstP`/`_FindNextP` (Suche mit Höchstlänge je Name, Zustand im
  Heap), `_GetDirP`, `_ChDirP`, `_MkDirP`, `_RmDirP` (Ergebnis statt
  `InOutRes`). Weggefallen: `_FileStat`, `_DirOpen`, `_DirNext`,
  `_DirClose` (nur Dos nutzte sie).
- `rtl/pathcore.inc` (vor den Sys-Routinen): `ZLen`, `IsSep`, `_FSplitP`,
  die Musterprüfung aus Dos (`Matches`, `DosMatches`) und `AttrOf`.
- `rtl/system.pas`: `NormPathP`/`HostPathP` (wasip1, Linux; `CurDir` ist ein
  Puffer mit `CurLen`, der Pfad mit `/` davor höchstens 4095 Byte, auch
  unterwegs beim Auflösen), `OpenPath`, `IoPath`, `_Erase`, `_Rename`,
  `_ChDir`/`_MkDir`/`_RmDir`/`_GetDir` als Hüllen, `SysOpenP`, `SysStatP`,
  `SysUnlinkP`, `SysRenameP`, `SysMkDirP`, `SysRmDirP` mit `PChar`,
  `SysReadDir` mit Namen bis 765 Byte, `FileStatCore`, `DirOpenP`/
  `DirNextP`/`DirClose`; `IoError` kennt `ENAMETOOLONG` (37 → 3) und 0,
  `WinErrno` `ERROR_FILENAME_EXCED_RANGE` (206 → 3). Die Parameter von
  `_ChDir`, `_MkDir`, `_RmDir`, `_Rename` und `_FullPath` sind
  Wertparameter statt `const` (`@S[1]` auf einen `const`-Parameter ist wie
  in TP Error 83); der Compiler übergibt beide gleich.
- `rtl/curdir.inc` (wasip1, Linux): `ChDirCore`, `GetDirCore`; unter
  Linux zusätzlich `chdir` (`LxChDir` mit `PChar`). `rtl/pathdir.inc`:
  `FullPathLen`, `_FullPath` (nur noch für `Exec` unter Linux), `_FExpandP`,
  `_FSearchP`, `_FileAttrP`, die Suche.
- `rtl/windows/path.inc`: `TWPath` (UTF-16, 4608 Einheiten), `ToW`/`FromW`,
  `FullW` (vollständiger Pfad über `GetFullPathNameW`, vorher bei einem
  langen aktuellen Verzeichnis mit diesem verbunden: relativ, `\x` ab
  seiner Wurzel, `C:x` auf seinem Laufwerk; über 4095 Byte UTF-8 → Fehler
  3), `HostPathP` (kurze Namen ohne langes Verzeichnis unverändert wie
  bisher, sonst vollständig), `WPath` (ab 248 Zeichen `\\?\` bzw.
  `\\?\UNC\` vor dem vollständigen Pfad), `ChDirCore` (bis 258 Zeichen
  `SetCurrentDirectoryW`, sonst eigenes `CurDir` nach Prüfung mit
  `GetFileAttributesExW`), `GetDirCore`. `TDirEntry` ist nur so groß wie
  sein Name.
- `rtl/linux`: `LxPath` 4097 Byte, `LinuxInit` übernimmt ein aktuelles
  Verzeichnis bis 4095 Byte.
- `rtl/dos.pas`: `FExpand`, `FSearch` (`''` und `DosError` 3, wenn das
  Ergebnis nicht in 255 Byte passt; sonst bleibt `DosError` wie in TP),
  `FSplit`, `GetFAttr`, `FindFirst`/`FindNext` (Höchstlänge 255) über die
  Laufzeit; `_PackNs` steht für WinDos im Interface (intern).
- `rtl/windos.pas`: alles über die Laufzeit statt über `Dos`;
  `WinDos.DosError` ist damit wirklich unabhängig von `Dos.DosError`.
  `FileSplit`: Ist ein Teil länger als seine Konstante, sind alle Teile
  leer, das Ergebnis 0 und `DosError` 3.

**Annahmen:** Unter Windows liefert `GetDir`/`GetCurDir` für das Laufwerk
des langen aktuellen Verzeichnisses dieses (sonst das des Betriebssystems
für das Laufwerk). `FindFirst` nimmt bei `C:\*.*` und `\*.*` den Trenner
in den Ordner (bisher wurde aus `C:\*.*` das aktuelle Verzeichnis von C:).

**Kosten:** Unter Windows wird jedes Programm, das Dateien öffnet, rund
2,5 KB größer (`size.golden` beider Ziele neu geschrieben); die übrigen
Programme der Größentests werden 10 Byte kleiner.

**Tests:** `testdata/etappe59` auf allen fünf Zielen mit derselben Ausgabe
(Längen statt Pfaden): `tief` (12 Verzeichnisse mit 100 Zeichen, darin
`Rewrite`, `Append`, `Reset`, `Rename`, `GetFAttr`, `GetFTime`,
`FindFirst` beider Units, `FileExpand`, `FSearch`, `MkDir`/`ChDir`/
`RmDir` relativ, `GetDir` → `''`/3, `Erase`, zurück auf das kurze
Verzeichnis; unter Windows über den Pfad `\\wsl.localhost\…` mit
`\\?\UNC\` geprüft), `grenzen` (`FileExpand` mit 4095 und 4096 Byte,
`SetCurDir`/`CreateDir`/`FindFirst` mit 4096, `FileSplit` mit langen
Teilen und zu langem Namen, `FSearch` über 255 Byte, 39 Verzeichnisse
mit 3939 Byte und Namen, die zusammen über 4095 kommen), `namen` (Name mit
255 Byte), Fehler `assign_pchar` (67). `testdata/windows/langnamen`
(beide Windows-Ziele): Name mit 200 × `ä` (400 Byte) unter `TEMP`,
angelegt mit `CreateFileW` und `FILE_FLAG_DELETE_ON_CLOSE`; `WinDos`
zeigt ihn, `Dos` überspringt ihn. `etappe58/groesse` und `beide` neu
(Größen, unabhängiges `DosError`).

**Nicht in dieser Etappe:** `Assign`/`Rename` mit `PChar`/`PWideChar` oder
Namen über 255 Byte, lange Namen in `string`-Parametern von `ChDir`/
`MkDir`/`RmDir`/`Erase`, `ParamStr` über 255 Byte (gibt es über
`GetArgStr`), lange Programmpfade und ein langes Arbeitsverzeichnis für
`Exec`, ein eigener Fehlercode für „Name zu lang“, `{$MANIFEST}` mit
`longPathAware` als Vorgabe.

## Etappe 60: Ausrichtung von Records – `packed record` und `{$A n}` ✅

**Ziel:** Records mit dem Layout der Windows-Header (`#pragma pack`), als
Voraussetzung für die Unit `CommDlg` (Etappe 61): `commdlg.h` packt unter
32 Bit auf 1 Byte, andere Header auf 2 oder 4 Byte.

**Erledigt (Dez 20, 2026).**

**Ausgangslage** (`c6e2e0d`): Records und Objekte waren immer natürlich
ausgerichtet; `packed` wurde gelesen und nicht beachtet, `{$A-}` nur für
`{$IFOPT}` mitgeführt.

**Umsetzung:**

- Lexer: `Lexer.align` (Vorgabe 8) wird von `{$A+}`/`{$A-}` (8/1), `{$A1}`,
  `{$A2}`, `{$A4}`, `{$A8}` und `{$ALIGN n}` gesetzt, andere Werte sind
  Error 17; `{$A n}` setzt zugleich den Schalter `A` (`n > 1`) für
  `{$IFOPT}`. Jedes Token trägt den Stand (`Token.Align`), der Parser
  übernimmt ihn beim Wort `record` bzw. `object` in
  `ast.RecordType.Align`/`ast.ObjectType.Align`; `packed object` geht jetzt
  auch (`ObjectType.Packed`). Der AST-Druck zeigt `record-a2` usw.
- Typprüfung: `check.packAlign` (1 bei `packed`, sonst `n`); `fieldList`
  und `objectDecl` legen jedes Feld an `min(Ausrichtung, pack)` und richten
  den Record an `min(größtes Feld, pack)` aus; das VMT-Feld eines Objekts
  folgt derselben Regel wie ein Zeigerfeld. Verschachtelte Records behalten
  ihre eigene Ausrichtung, Variantenzweige erben `pack`.
- Codegeneratoren: nichts zu ändern. WASM-`load`/`store` geben die
  Ausrichtung nur als Hinweis an (unausgerichtete Zugriffe sind erlaubt),
  x86 und x86-64 lesen Ganzzahlen und `movsd`/`movss` unausgerichtet;
  Mengen gehen über `movdqu` bzw. `v128.load` mit Hinweis 0. Gleitkomma mit
  Speicheroperand (`addsd xmm, m64`) braucht keine Ausrichtung, nur die
  gepackten SSE-Befehle mit `m128` täten es, und die zeigen nur auf
  Konstanten in `.rdata`.

**Tests:** `testdata/etappe60` auf allen fünf Zielen, mit und ohne
`-noopt` gleich: `layout` (Versätze und `SizeOf` für `packed` und `{$A1}`
… `{$A8}` mit Byte/Word/LongInt/Int64/Double/Pointer, `{$A-}`/`{$A+}`,
verschachtelt, Arrays aus gepackten Records, Varianten, Strings/Mengen/
Comp/Single, Objekte mit VMT und Vererbung, `{$IFOPT A+}` bei `{$A1}` und
`{$A4}`; 64-Bit-Ziele mit `layout.win64.out`), `zugriff` (jedes Feld eines
`packed record` hinter einem Byte: alle Ganzzahl-, Gleitkomma- und
Zeigertypen, `string[12]`, Menge, `WideChar`, Aufzählung, `Boolean`,
`LongBool`, Prozedurvariable, inneres Record; `var`-Parameter, `Inc`/`Dec`,
Rechnen im Speicher, `Include`, Kopie und Vergleich, Array mit `with`,
typisierte Datei mit `Seek` und Größe 13 je Satz), `konst` (typisierte
Konstanten, initialisierte und lokale Variablen), Fehler `falsch_a`
(`{$A3}`) und `falsch_align` (`{$ALIGN 16}`), beide 17. Golden-Tests
`check/testdata/ausrichtung.sym` und `parser/testdata/46_ausrichtung.ast`.

**Verhalten geändert:** `{$A-}` gibt jetzt gepackte Records (CHANGELOG,
`docs/abweichungen.md`).

**Entschieden (20.12.2026):** `{$A16}` und `{$ALIGN ON|OFF}` aus Delphi
kommen nicht dazu, sie bleiben Error 17.

**Nicht in dieser Etappe:**
Ausrichtung von Variablen durch `{$A}` (Variablen liegen immer natürlich),
`packed array` mit Bits wie in Standard-Pascal.

## Etappe 61: Unit `CommDlg`, Notepad ohne eigene `external` ✅

**Ziel:** Alle Standarddialoge aus `comdlg32.dll` als Unit `CommDlg` für
`win32`/`win64` (wie TPW/Delphi); `demos/notepad.pas` deklariert keine
`external`-Routinen und keine Records der Dialoge mehr selbst.

**Erledigt (Dez 20, 2026).**

**Ausgangslage** (`c4e42f7`): Notepad deklarierte `TOpenFileName`,
`TChooseFont` und drei Routinen aus `comdlg32` selbst; die Unit `Windows`
hatte keine Standarddialoge.

**Entscheidungen** (Vorschlag vom 19.12.2026, mit der Freigabe der Etappe
bestätigt):

- Namen wie die Unit `Windows`: nur die Unicode-Varianten mit `W`
  (`GetOpenFileNameW`, `TOpenFileNameW`), Texte als `PWideChar`; keine
  ANSI-Varianten und keine Namen ohne Suffix.
- Nur klassische Win32-API (`comdlg32`, dazu `user32`): keine
  COM-Schnittstellen, deshalb ohne `PrintDlgExW`.
- Unter `wasip1`, `linux32` und `linux64` gibt es die Unit nicht (Error 15
  wie jede fehlende Unit).

**Umsetzung:**

- `rtl/windows/commdlg.pas` (eingebettet wie `windows.pas`, nur für die
  Windows-Ziele gefunden): `GetOpenFileNameW`, `GetSaveFileNameW`,
  `GetFileTitleW`, `ChooseColorW`, `ChooseFontW`, `PrintDlgW`,
  `PageSetupDlgW`, `FindTextW`, `ReplaceTextW` (liefern `HWND`),
  `CommDlgExtendedError`; Records `TOpenFileNameW` (Fassung ab Windows 2000
  mit `pvReserved`, `dwReserved`, `FlagsEx`), `TChooseColorW`,
  `TChooseFontW` (mit `wReserved` für `___MISSING_ALIGNMENT__`),
  `TPrintDlgW`, `TPageSetupDlgW`, `TFindReplaceW`, `TDevNames` mit
  `P…`-Zeigern; Hook-Typen `TOFNHookProc`, `TCCHookProc`, `TCFHookProc`,
  `TPrintHookProc`, `TSetupHookProc`, `TFRHookProc`, `TPagePaintHook`,
  `TPageSetupHook` (`stdcall`). Die Records stehen unter
  `{$IFDEF WIN32} {$A1} {$ENDIF}` wie `pshpack1.h` in `commdlg.h`.
  Konstanten `OFN_*`, `CC_*`, `CF_*`, `…_FONTTYPE`, `WM_CHOOSEFONT_*`,
  `PD_*`, `DN_DEFAULTPRN`, `PSD_*`, `FR_*`, Fehler aus `cderr.h`, Namen
  der Nachrichten (`FINDMSGSTRINGW` usw.) als String-Konstanten, die als
  `PWideChar` übergeben werden.
- Unit `Windows`: `COLORREF`, `WM_INITDIALOG`, `GetParent`,
  `IsDialogMessageW`, `RegisterWindowMessageW`.
- Notepad: `uses Windows, CommDlg`, eigene Records und Importe entfallen;
  neu im Menü Bearbeiten Suchen (Strg+F), Weitersuchen (F3) und Ersetzen
  (Strg+H) mit dem nicht-modalen Dialog, `IsDialogMessageW` in der
  Meldeschleife und der Nachricht `FINDMSGSTRINGW`; Vergleich ohne
  Groß-/Kleinschreibung für ASCII und Latin-1, „Ganzes Wort“ ausgeblendet
  (`FR_HIDEWHOLEWORD`). Der Info-Dialog nennt das Ziel. `demos/fenster.pas`
  braucht keine Dialoge und bleibt unverändert.

**Kosten:** Notepad wird durch Suchen/Ersetzen rund 3 KB größer
(`size.golden` beider Ziele neu geschrieben).

**Tests:** `testdata/windows/commdlg_groessen` (beide Windows-Ziele,
`.win64.out`): Größen und Versätze aller Records gegen die Werte des SDK,
vorab aus `commdlg.h` nachgerechnet (`OPENFILENAMEW` 88/152,
`CHOOSECOLORW` 36/72, `CHOOSEFONTW` 60/104, `PRINTDLGW` 66/120,
`PAGESETUPDLGW` 84/128, `FINDREPLACEW` 40/80). `commdlg_dialoge`: jeder
Dialog mit einer Hook-Prozedur, die bei `WM_INITDIALOG` `IDCANCEL`
schickt; erwartet `False` bzw. Fenster, Fehler 0 und genau einen
Hook-Aufruf, beim nicht-modalen Dialog `FR_DIALOGTERM` an ein unsichtbares
Besitzerfenster; mit `lStructSize - 2` jeweils `CDERR_STRUCTSIZE` ohne
Hook; ohne Drucker gelten `PDERR_NODEVICES`/`PDERR_NODEFAULTPRN` als
Abbruch (auf dem Testrechner mit Drucker liefen beide Druckdialoge bis zum
Hook). `GetFileTitleW`. `compiler/etappe61_test.go`: Notepad ohne
`external` (Suche im Quelltext) mit den Importen beider Ziele, `uses
CommDlg` unter `wasip1`, `linux64`, `linux32` ist Error 15. Die
VS-Code-Erweiterung prüft auch die Formatierung von `commdlg.pas`.

**Nicht in dieser Etappe:** `PrintDlgExW`, ANSI-Varianten, die
Benachrichtigungen `CDN_*`/`CDM_*` des Datei-Dialogs und `WM_PSD_*` des
Seitendialogs, `GlobalLock`/`GlobalFree` für `hDevMode`/`hDevNames` (fehlen
in der Unit `Windows`).

## Messungen am echten TP 7.0 (Dez 12, 2026)

Vorarbeit für Etappe 49 (Schritt 1 von Abschnitt 2) und Prüfung der
`// TP-ANNAHME`-Stellen, soweit sie sich messen ließen. Am Compiler und an
der Laufzeit ist dabei nichts geändert; die Kommentare im Code nennen die
Stellen weiter `TP-ANNAHME`.

**Aufbau:** TPC aus dem deutschen TP 7.0 in DOSBox 0.74-3, ohne Fenster
(`SDL_VIDEODRIVER=dummy`), je Programm eine eigene DOSBox. Grenzen: Quellzeilen
höchstens 127 Zeichen (sonst Error 11), Dateinamen 8.3, `Integer` mit 16 Bit,
Prozedurvariablen und Exit-Prozeduren brauchen `far` oder `{$F+}`. Dateisystem
und `DosError` stammen von DOSBox und belegen nichts über MS-DOS (etwa
`DosError` 22272 bei `GetFTime` auf eine geschlossene Datei).

**Objekte:** Ergebnisse und Folgen für die Regel stehen in PLAN.md,
Etappe 49, Abschnitt 2. Kurz: Das VMT-Feld des Ziels bleibt bei jeder
Objektzuweisung stehen, auch bei gleichem Typ; die Größe der Kopie kommt aus
der VMT des Ziels; ein Wertparameter bekommt immer die VMT seines Typs.

**Bestätigte Annahmen:**

- `Copy`, `Delete` und `Insert` mit Index außerhalb des Strings; `Val` mit
  Leerzeichen, Vorzeichen, `$hex` und der Stelle in `Code`; Zahlen lesen am
  Dateiende (0); `^a` = `^A`.
- `ExitCode` im Hauptprogramm zählt nicht; `RunError` ohne Parameter ist 0.
- `Comp` rundet zur geraden Zahl, Überlauf ergibt `$8000000000000000`.
- `PChar` gleich `nil` schreibt nichts, `StrPos` mit leerem `Str2` ist `nil`.
- `$80000000` und `$FFFFFFFF` sind negative `LongInt`-Werte.
- Doppelte `case`-Marken sind erlaubt; offene Arrays gehen ohne `{$P+}`.
- `FileMode` 0 und 1: Zugriff in der falschen Richtung ist E/A-Fehler 5.
- `PackTime` mit Jahren vor 1980 und nach 2107; `TextMode` mit unbekanntem
  Modus wie `CO80`; `GotoXY` außerhalb des Fensters tut nichts (TPWA kennt
  dessen Größe nicht).
- `{$R+}`: Zuweisung, Index, Wertparameter, `Read`, `Inc` und `Dec`.

**Anderes Verhalten als TPWA:**

| Thema | TP 7.0 | TPWA |
| --- | --- | --- |
| `Chr`, `Succ`, `Pred` im Ausdruck mit `{$R+}` | keine Prüfung | 201 |
| Konstanten `Chr(256)`, `Succ(letzter Wert)` | 0 bzw. nächste Ordnungszahl | Error 76 |
| `for B := 1 to 300` (Grenzen als Variable, `B: Byte`) mit `{$R+}` | 201 | keine Prüfung |
| `I in S`, `[I]` mit `I` = 300 und `{$R+}` | 201 (nur gegen 0..255) | keine Prüfung |
| `300 in [44]` mit `{$R-}` (Wert in einer Variable) | `True` (auf 8 Bit gekürzt) | `False` |
| `Succ(B)`, `Pred(B)` mit `B: Byte` = 255 bzw. 0 | 0 bzw. 255 | 256 bzw. −1 |
| `Val` für Real mit `.5`, `5.`, `.` | 0,5, 5 und 0, `Code` = 0 | `Code` = 1, 3, 1 |
| `Val` mit `2147483648` für `LongInt` | `Code` = 11 | `Code` = 10 |
| Lesen/Schreiben auf geschlossener Textdatei | 104/105 | 103 |
| `Close` ohne `Assign` | 103 | 102 |
| `SetTextBuf` mit noch nicht geschriebener Ausgabe | geht verloren | wird vorher geschrieben (Absicht) |
| `Swap($12345678)` | `$7856` | `$12347856` |
| `GetMem(P, 0)` | `P = nil` | `P` ungleich `nil` |
| `Random` mit `{$N+}` | um 0,5 versetzt gegenüber `{$N-}` | wie `{$N-}` |
| Real-Ausgabe mit `{$N+}` | `1.00000000000000E+0000` | wie `{$N-}`: `1.0000000000E+00` |
| Meldung | `Runtime error 002` | `Runtime error 2` |
| `A, B: Byte absolute X` | erlaubt | Error 85 |
| `@X` (untypisiert, offenes Array), `@@P` mit `{$T+}` an `^Integer` | Error 26 | erlaubt (`Pointer`) |
| `@` auf eine verschachtelte Routine | erlaubt | Error 143 |
| virtuelle Methoden ohne Konstruktor | erlaubt | Error 913 |
| virtuelle Methode wird `private` | erlaubt | Error 912 (Absicht) |
| Record-Konstante ohne erste Felder `(Y: 1)` | Error 101 | erlaubt |
| `case`-Marke außerhalb des Selektortyps | Error 112 | erlaubt |
| `Low(5)` | Error 20 | erlaubt |

**Andere Fehlernummern:**

| Fall | TP 7.0 | TPWA |
| --- | --- | --- |
| Operanden passen nicht zueinander (`I = B`, `I + B`) | 26 | 41 |
| Operator passt nicht zum Typ (`S * S`) | 41 | 41 |
| unbekanntes Feld `R.Z` | 44 | 3 |
| `P.Name` mit einem Zeiger `P` | 121 | 75 (Etappe 49: erlaubt) |
| `with P do` mit einem Zeiger `P` | 75 | 75 (Etappe 49: erlaubt) |
| Zuweisung an einen `const`-Parameter | 122 | 43 |
| `Break` außerhalb einer Schleife | 109 | 903 |
| Felder einer Record-Konstante in falscher Reihenfolge | 101 | 5 |
| fehlplatziertes `{$ELSE}`/`{$ENDIF}` | 128 | 17 |
| fehlendes `{$ENDIF}` | 129 | 10 |
| Feld nach einer Methode | 37 | 5 |
| anonymer Objekttyp | 21 | 148 |
| `P = nil`, `P = Q` mit Prozedurvariablen | 143 | 41 |
| `@WriteLn` | 20 | 143 |
| `High(S)` als Konstante bei offenem Parameter | 133 | 31 |

Die vollständige Liste (298 Einzelfälle mit der Nummer von TP und der von
TPWA in Etappe 48) steht in
[testdata/etappe49/tp70_fehler.tsv](../testdata/etappe49/tp70_fehler.tsv):
199 Nummern stimmen überein.

**Heap:**

- `HeapError` zeigt anfangs auf eine Routine der Laufzeit (nicht `nil`);
  `HeapError := nil` führt beim nächsten Fehlschlag zum Absturz.
- Ergebnis 0: Runtime error 203; 1: `nil`; alles andere (gemessen 2, 7, −1):
  neuer Versuch, bei Misserfolg neuer Aufruf.
- Aufruf mit `Size = 0` nach jedem Block, der oben am Heap angefügt wird,
  nicht bei einem aus der Freiliste.
- `New(P, Init(Arg))` mit Ergebnis 1: `Arg` wird ausgewertet, der Rumpf des
  Konstruktors läuft nicht, `P` ist `nil`. `StrNew` liefert `nil`. `Halt` in
  der Funktion geht.
- `GetMem(P, 0)` und `New` für einen leeren Record setzen `P` auf `nil`;
  `FreeMem(P, 0)` tut nichts, auch bei einer ungültigen Adresse.
  `FreeMem(nil, 10)` und `Dispose(nil)` sind Runtime error 204.

**`Val`:** Bei Real dürfen die Ziffern vor und nach dem Punkt fehlen (`.5`,
`5.`, `5.e2` = 500, `.` und `.e2` = 0), auch bei `Read`. `Code` bei Überlauf
eines `LongInt`: `2147483648` 11, `-2147483649` 12, `4294967295` und
`99999999999` 10, `21474836480000` 11, `0002147483648` 14, `$1000000000` 10.

**Objekte und Adressen:** Typen mit virtuellen Methoden ohne Konstruktor
sind erlaubt, `SizeOf` zählt das VMT-Feld mit, ein Nachfahr darf den
Konstruktor nachreichen; ein virtueller Aufruf ohne Konstruktor ist mit `{$R+}`
Runtime error 210. `@` auf eine verschachtelte Routine liefert auch mit
`{$T+}` und in typisierten Konstanten einen `Pointer`, gleich bei jedem
Aufruf der äußeren Routine. Unbekannte und fremde private Methoden sind bei
`@Typ.Methode` Error 150, hinter `Obj.` Error 44.

**E/A-Fehler** (`IOResult`):

| Fall | TP 7.0 | TPWA |
| --- | --- | --- |
| Textdatei ohne `Assign`: `Reset`, `Rewrite` | 102 | 102 |
| Textdatei ohne `Assign`: `Read` / `Write` / `Close` | 104 / 105 / 103 | 102 |
| Textdatei geschlossen: `Read`, `Eof`, `Eoln` / `Write` | 104 / 105 | 103 |
| Textdatei geschlossen: `Close`, `Flush` | 103 | 103 |
| `Flush` auf eine mit `Reset` geöffnete Textdatei | 0 | 105 |
| typisierte Datei ohne `Assign`: `Read`, `Close`, `Seek`, `FilePos` | 103 | 102 |
| typisierte Datei geschlossen: alle Zugriffe | 103 | 103 |

**Vergleich mit `testdata/`:** 467 Programme (ohne `windows/` und `win64/`)
liefen durch TPC. Von den 258 Programmen mit `.out` übersetzt TP 129, die
übrigen benutzen Erweiterungen; 65 davon liefern dieselbe Ausgabe. Die
durchgesehenen Unterschiede stammen neben den Fällen oben von 16 Bit,
DOS-Pfaden, schreibbaren Literalen, der fehlenden `nil`-Prüfung und
Exit-Prozeduren ohne `far`. Nicht einzeln durchgesehen sind die Programme zu
`Crt`, Tastatur, `Exec` und Verzeichnissen.

**Folgen:** Etappe 49 hat an TP angeglichen: Objektkopien, `@` auf Methoden und
verschachtelte Routinen, virtuelle Methoden ohne Konstruktor, `HeapError`,
`GetMem(P, 0)`, `Val` und die Fehlercodes. Für die übrigen
Unterschiede (Bereichsprüfung von `Chr`, `Succ`, `for` und Mengen, `Swap` mit
`LongInt`, `{$N+}`) ist nichts entschieden; mehrere Namen vor `absolute`
gehen seit Etappe 52.
