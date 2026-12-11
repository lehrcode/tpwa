# Projektplan Turbo Pascal WebAssembly (TPWA): Turbo-Pascal-6.0-Compiler nach WASM und Win32 in Go

Nov 24, 2026 · @Christian Winkler

## Ziel und Rahmenbedingungen

Wir bauen in Go **Turbo Pascal WebAssembly** (kurz **TPWA**), einen Compiler, der Turbo-Pascal-6.0-Quelltext (mit Erweiterungen aus TP 7 und Delphi) nach WebAssembly (`wasip1`) und Windows (`win32`, `win64`) übersetzt. Modulpfad: `github.com/lehrcode/tpwa`; die CLI heißt `pascal`. Der Compiler läuft nativ; das Paket `compiler` lässt sich auch selbst nach WASM kompilieren (`GOOS=js`/`GOOS=wasip1`). Einen eigenen Interpreter gibt es nicht: `pascal run` kompiliert und führt das Modul sofort in wazero aus.

**Sprachumfang:** Turbo Pascal 6.0 (seit Etappe 22a; vorher 5.0, Objekte seit Etappe 22, [docs/language.md](docs/language.md#objekte)), plus die unten genannten Erweiterungen aus TP 7 und Delphi. Das umfasst Units, Records (auch variante), Aufzählungen, Teilbereiche, Mengen, Zeiger, ShortStrings, typisierte und untypisierte Dateien, verschachtelte Prozeduren, `var`-Parameter, prozedurale Typen und Exit-Prozeduren (seit Etappe 16). Ziel ist weitgehende Quelltext-Kompatibilität, aber keine Binär- und keine Layout-Kompatibilität.

**Bewusste Vereinfachungen:**

- `goto` und `label` werden ab Etappe 8 unterstützt, über eine Dispatch-Schleife (siehe dort). Nicht-lokale Sprünge aus einer Prozedur heraus erlaubt TP ohnehin nicht.
- Das Speicherlayout ist an WASM angepasst, nicht byte-genau wie unter DOS. `SizeOf` liefert die neuen Größen.
- Die Datentypen sind auf WASM abgebildet (siehe Abschnitt Typabbildung). Es gibt keine 16-Bit-Überlaufsemantik.
- Der Compiler bricht beim ersten Fehler ab, wie das Original. Es gibt keine Fehlerkorrektur im Parser.
- Das ganze Programm wird auf einmal kompiliert. Units werden immer aus dem Quelltext übersetzt, ohne `.TPU`-Dateien.
- Optimiert wird nur maßvoll: Routinen, die das Programm nicht erreicht, kommen nicht ins Modul (Etappe 18); `ir.Simplify` und die nativen Backends optimieren seit den Etappen 33, 34 und 40 (abschaltbar mit `-noopt` bzw. `{$O-}`, Etappe 41). Konstante Ausdrücke werden nur dort ausgewertet, wo die Sprache es verlangt.
- Laufzeitfehler beenden das Programm mit `Runtime error NNN at datei.pas(zeile) in Prozedur`, also mit Quelltextposition statt Adresse (siehe Abschnitt Laufzeitfehler mit Zeilennummern).

**Weggelassen:** `Graph` (BGI), `Printer`, `Overlay`, `Turbo3`, `Graph3`, `inline(...)`, `external` ohne Modulname und `.OBJ`-Linking (`external 'modul'` gibt es seit Etappe 17), `interrupt`-Prozeduren, `absolute`, `Mem[]`, `Port[]`, `Intr`/`MsDos` und aus `Dos` alles außer Datum, Uhrzeit, `ParamStr`/`ParamCount` und (seit Etappe 15) den Routinen für Attribute, Dateizeit, Suche, Pfade und Umgebung sowie (seit Etappe 42) `DiskFree`, `DiskSize`, `Exec` und `DosExitCode` unter Windows und `SwapVectors` ohne Wirkung; die in TP 5.0 neuen `GetCBreak`, `SetCBreak`, `GetVerify` und `SetVerify` fehlen ebenfalls. `Sound`/`NoSound` werden zu Nicht-Operationen. Aus Crt entfallen WhereX, WhereY und Window (GotoXY nach Rückfrage nachgereicht, über ANSI; `TextMode` setzt seit Etappe 43 nur die Größe des Terminals über ANSI); ReadKey und KeyPressed lesen seit Etappe 44 einzelne Tasten aus einer Tastatur-Datei (`KEYBOARD_IN`) bzw. unter Windows aus der Konsole, Sondertasten nur dort. Es gibt keinen Schatten-Bildschirm und kein Cursor-Tracking. Die alte Windows-Konsole ohne ANSI-Unterstützung wird nicht unterstützt. Aus TP 6.0 fehlen (seit Etappe 22a als bewusste Abweichung) die Direktiven `far`, `near` und `assembler`, die `asm`-Anweisung (alle Error 902) und Turbo Vision.

**Direktiven:** Unterstützt werden `{$I datei}` (auch `{$INCLUDE datei}` wie Delphi, seit Etappe 30), `{$I-}`/`{$I+}` mit `IOResult`, `{$V-}`/`{$V+}` (seit Etappe 22a), `{$APPTYPE CONSOLE|GUI}` (wie Delphi, seit Etappe 23), die Ressourcen-Direktiven `{$R datei}`/`{$RESOURCE datei}`, `{$ICON datei}` und `{$MANIFEST datei}` (nur unter Windows, unter `wasip1` übergangen; seit Etappe 30) sowie `{$DEFINE}`, `{$UNDEF}`, `{$IFDEF}`, `{$IFNDEF}`, `{$IFOPT}`, `{$ELSE}` und `{$ENDIF}` (`{$UNDEF}` und `{$IFOPT}` seit Etappe 1, weil TP 4.0 sie kennt). `{$M stack}`, `{$M stack,heapmax}` (wie Free Pascal) und `{$M stack,heapmin,heapmax}` (wie TP) werden ganz ausgewertet (seit Etappe 32, siehe Größengrenzen). Die Schalter `{$O}` (Optimierung), `{$D}` (Zeilennummern) und `{$R}` (Bereichsprüfung) wirken seit Etappe 41 für das ganze Programm. Alle anderen werden ignoriert, auch `{$A-}` (TP 5.0; Records und Arrays sind immer natürlich ausgerichtet), aber für `{$IFOPT}` mitgeführt. Boolesche Ausdrücke werden immer mit Kurzschlussauswertung berechnet (entspricht `{$B-}`). Die vollständige Liste der Direktiven, Schalter und vordefinierten Symbole steht in [docs/language.md](docs/language.md#direktiven).

**Reservierte Wörter:** die von TP 4.0, zusätzlich immer `object`, `constructor`, `destructor` und `inherited` für Objekte im Stil von TP 5.5/6.0 (seit Etappe 22); ihre Verwendung als Bezeichner ist ein Compilerfehler. `virtual`, `private` und `public` sind Standarddirektiven, `Self`, `Fail` und `TypeOf` vordefinierte Bezeichner. Alle anderen später eingeführten Schlüsselwörter (`asm`, `library`, `exports`) bleiben normale Bezeichner.

**Zeichensatz: durchgehend UTF-8, wie in Go.** Strings sind Byte-Folgen, die normalerweise UTF-8 enthalten. Konsole, Textdateien und Quelltext reichen die Bytes unverändert durch; es gibt keine Codepage-Umwandlung.

- Quelltext muss gültiges UTF-8 sein, sonst Compilerfehler mit Hinweis auf `iconv -f CP437 -t UTF-8`. Ein BOM am Anfang wird übersprungen.
- Bezeichner und Schlüsselwörter bestehen nur aus ASCII; in String-Literalen und Kommentaren ist beliebiges UTF-8 erlaubt.
- `string` bleibt der ShortString von TP: Längenbyte plus höchstens 255 **Bytes**. `Length` zählt Bytes (`Length('Größe')` = 7), `s[0]` bleibt das Längenbyte. Es gibt keine dynamischen Strings; längere Texte gehen seit Etappe 19 über `PChar` (nullterminiert, Unit `Strings`), ohne automatische Umwandlung zwischen `string` und `PChar`.
- `Char` ist ein Byte. Ein Literal in Hochkommas, das mehr als ein Byte lang ist (`'ä'`), ist ein String und kein `Char`; wo ein `WideChar` erwartet wird, gilt ein Literal mit genau einem Zeichen bis U+FFFF als `WideChar` (seit Etappe 14).
- `WideChar` (seit Etappe 14) ist ein einzelnes Zeichen bis U+FFFF; als String eingesetzt wird es zu UTF-8. Die Hilfsfunktionen `UTF8Length`, `UTF8Next`, `UTF8Index` und `UTF8Copy` arbeiten zeichenweise, `for … in` mit `WideChar`-Laufvariable ebenso.
- In Literalen sind Steuerzeichen außer Tabulator und Noncharacters verboten (Error 907; Steuerzeichen über `#n`), Bidi-Steuerzeichen im ganzen Quelltext (Error 908).
- `Copy`, `Delete`, `Insert` und Indizierung arbeiten auf Bytes und können ein Mehrbyte-Zeichen zerschneiden.
- `UpCase` und die Groß-/Kleinschreibung von Bezeichnern betreffen nur a–z.
- `#nnn` bis 255 und `Chr(n)` über 127 erzeugen das rohe Byte; `#n` von 256 bis 65535 ist ein `WideChar` (ohne Surrogate und Noncharacters). Alte Programme, die Rahmen mit CP437-Nummern zeichnen (`#196`, `Chr(219)`), geben deshalb ungültiges UTF-8 aus; das ist eine bewusste Abweichung.
- Textdateien (`Text`) werden als UTF-8 gelesen und geschrieben, ohne Umwandlung; typisierte und untypisierte Dateien sind ohnehin Rohbytes.

**Erweiterungen aus späteren Versionen:** Diese Sprachmittel kommen über TP 6.0 hinaus dazu (bis Etappe 15 war TP 4.0 der Maßstab, bis Etappe 22 TP 5.0; `inherited`, `private` und `Fail` aus TP 6.0 gehören seit Etappe 22a zum Sprachumfang). Keines braucht ein neues reserviertes Wort; `Result`, `Break`, `Continue`, `Low` und `High` sind vordefinierte Bezeichner.

| Erweiterung | Herkunft | Regeln |
| --- | --- | --- |
| `Result` | Delphi | In jeder Funktion implizit deklarierte Variable vom Ergebnistyp. Gleichwertig zur Zuweisung an den Funktionsnamen; beides darf gemischt werden. Eine eigene Deklaration namens `Result` in einer Funktion ist ein Fehler. |
| Schreibgeschützte Konstanten | Delphi, `{$J-}` | Typisierte Konstanten sind immer schreibgeschützt: keine Zuweisung, keine Übergabe als `var`-Parameter, kein `@`. Einen Schalter `{$J+}` gibt es nicht. |
| `Break`, `Continue` | TP 7 | Nur innerhalb von `for`, `while`, `repeat` und `for … in`; sonst Compilerfehler. |
| `Low`, `High` | TP 7 | Für Ordinaltypen und deren Variablen, Arrays (Indexgrenzen) und Strings (`Low` = 0, `High` = deklarierte Maximallänge in Bytes). Immer zur Übersetzungszeit bekannt. |
| `const`-Parameter | TP 7 | Im Rumpf schreibgeschützt. Records, Arrays, Strings und Mengen werden per Adresse übergeben, ohne Kopie; Skalare per Wert. |
| Funktionsaufruf als Anweisung | TP 6 (`{$X+}`), Delphi | Immer erlaubt, ohne Schalter: Das Ergebnis eigener Funktionen wird verworfen. Wie bei `{$X+}` gilt das nicht für Standardfunktionen der System-Unit. |
| Strukturierte Funktionsergebnisse | Delphi 1.0 | Funktionen dürfen alle Typen außer Dateien zurückgeben, also auch Records, Arrays und Mengen. Der Ergebnistyp ist ein Typbezeichner. Felder und Elemente des Ergebnisses setzt man über `Result`; `F.x` im Rumpf ist ein rekursiver Aufruf. |
| `WideChar` | Delphi 2.0 | Ein Unicode-Zeichen bis U+FFFF, 2 Byte; Ordinal- und Zeichentyp ohne Arithmetik; als String eingesetzt UTF-8 (Etappe 14). |
| `SmallInt` | Delphi | 16 Bit mit Vorzeichen, 2 Byte; jede Zuweisung kürzt auf 16 Bit (Etappe 14). |
| `Int64` | Delphi 4 | 64 Bit mit Vorzeichen, 8 Byte; 64-Bit-Arithmetik, sobald ein Operand `Int64` ist (Etappe 17). |
| `external 'modul' [name 'x']` | BP 7, Delphi | Import einer Host-Funktion (unter `win32` aus einer DLL), nur einfache Typen an der Grenze (Etappen 17, 25). |
| `stdcall`, `cdecl` | Delphi | Aufrufkonvention hinter `external`, eigenen Routinen der obersten Ebene und prozeduralen Typen; Rückrufe an die Windows-API; unter `wasip1` ohne Wirkung (Etappe 25). |
| `PWideChar`, `StringToWideChar`, `WideCharToString` | Delphi | Nullterminierte UTF-16-Strings für die Windows-API, erweiterte Syntax wie `PChar` in Elementen (Etappe 25); Literale, `Write`, `WideChar`-Arrays aus Strings und Unit `WideStrUtils` (Etappe 27). |
| `LongWord`, `Cardinal` | Delphi 4 | 32 Bit ohne Vorzeichen, Mischregeln wie Delphi (Etappe 27). |
| `Integer` = `LongInt` | Delphi | Derselbe Typ, auch für `var`-Parameter (Etappe 27). |
| Leere Klammern `()` | Delphi | Bei Deklaration und Aufruf parameterloser Routinen und in prozeduralen Typen; mit `()` wird immer aufgerufen (Etappe 28). |
| Unit `Windows` | Delphi | Nur `win32`: Windows-API für Fenster, Nachrichten, Menüs, Schriften, Dateien; nur `…W`-Namen (Etappe 28); `BOOL = LongBool` (Etappe 29). |
| `LongBool` | Delphi | Wahrheitswert mit 4 Byte, ungleich 0 = `True`, beim Lesen normalisiert (Etappe 29). |
| `Exit(Wert)` | Delphi 2009 | Ergebnis setzen und Funktion verlassen (Etappe 29). |
| `Assigned` | BP 7, Delphi | Zeiger oder Prozedurvariable ungleich `nil` (Etappe 29). |
| `Include`, `Exclude` | TP 7 | Ein Element in eine Mengenvariable aufnehmen bzw. herausnehmen (Etappe 29). |
| Aufzählungen mit festen Werten | Delphi 6 | `(Rot = 1, Gruen, Blau = 4)` (Etappe 29). |
| `{$R datei}`, `{$INCLUDE datei}`, `HInstance` | Delphi | 32-Bit-`.res`-Dateien in die `.exe` (nur `win32`, `{$R *.res}`); lange Form von `{$I}`; Handle des Programms (nur `win32`) (Etappe 30). |
| `{$ICON datei}`, `{$MANIFEST datei}` | eigene Erweiterung | Programmsymbol (`MAINICON`) aus einer `.ico`-Datei und Anwendungsmanifest, nur `win32` (Etappe 30). |
| `library`, `exports` | BP 7, Delphi | Bibliotheken als WASI-Reactor (`_initialize`, nur `wasip1`), `[UnitName.]Routine [name 'x']`, einfache Typen an der Grenze ([docs/language.md](docs/language.md#bibliotheken-library-und-exports), Etappe 31). |
| `QWord` | Free Pascal, Delphi | 64 Bit ohne Vorzeichen; Hexkonstanten ab `$8000000000000000` gelten daneben ohne Vorzeichen; `case` auch mit `Int64` (Etappe 35). |
| `Integer`, `Cardinal` plattformabhängig | TPWA | Auf 32-Bit-Zielen `LongInt`/`LongWord`, unter `win64` `Int64`/`QWord` (anders als Delphi); `Cardinal` für Größen und Längen (`SizeOf`, `Ofs`, `MemAvail`, `MaxAvail`, `Strings`, `WideStrUtils`), ersetzt `USize` (Etappe 35). |
| `MSWINDOWS`, zeigergroße Typen der Unit `Windows` | Delphi, Free Pascal | `UINT_PTR`, `ULONG_PTR`, `SIZE_T`, `INT_PTR`, `LONG_PTR`, `GetWindowLongPtrW`/`SetWindowLongPtrW` (Etappe 35). |
| `PChar`, erweiterte Syntax, Unit `Strings` | TP 7 | Nullterminierte Strings: Literale und null-basierte `Char`-Arrays an `PChar`, `P[I]`, `P ± N`, `P - Q`, `Write`; Literale sind schreibgeschützt (Etappe 19). |
| Initialisierte globale Variablen | Delphi | `var A: Integer = 5;` im Datensegment, beschreibbar (Etappe 19). |
| Initialisierte lokale Variablen | eigene Erweiterung | wie global, aber bei jedem Aufruf neu gesetzt (Etappe 19). |
| `public` | TP 7 | Abschnitte `private` und `public` beliebig oft im Objekttyp (Etappe 22). |
| `for … in` | Delphi 2005 | Über Arrays (alle Elemente in Indexreihenfolge), Strings (Bytes als `Char`, mit `WideChar`-Laufvariable die UTF-8-Zeichen – eigene Erweiterung, Etappe 14) und Mengen (enthaltene Elemente aufsteigend). Die Schleifenvariable ist im Rumpf schreibgeschützt. Keine Enumeratoren, da es keine Klassen gibt. |

Bewusst nicht aufgenommen: offene Array-Parameter (`array of T`) und Standardwerte für Parameter.

**Abweichungen dadurch:**

- TP-4.0-Programme, die typisierte Konstanten verändern (oft als „statische lokale Variable“ benutzt), kompilieren nicht mehr und müssen auf globale Variablen umgestellt werden.
- Ein eigener Bezeichner `Result` innerhalb einer Funktion kollidiert mit dem impliziten; außerhalb von Funktionen bleibt er nutzbar. Eigene Deklarationen namens `Break`, `Continue`, `Low` oder `High` überdecken die eingebauten, wie in TP 7.

## Architektur und Repo-Struktur

Gemeinsames Frontend mit drei Backends: Quelltext → Lexer → Parser → AST → Typprüfung → IR als Kontrollflussgraph → Erreichbarkeitsanalyse → WASM-Codegenerator + Binär-Encoder (`.wasm`, `wasip1`), x86-Codegenerator (`win32`) oder AMD64-Codegenerator (`win64`) jeweils mit `obj` + PE-Writer (PE32 bzw. PE32+ mit `.pdata`, `.exe`). Die Laufzeitbibliothek ist zum größten Teil in Pascal geschrieben und wird wie eine normale Unit mitübersetzt.

Blöcke der IR enden mit `Jump`, `Branch`, `Switch` (seit Etappe 45: `case` mit Sprungtabelle, unter `wasip1` als `br_table`, unter Windows als Tabelle von Code-Adressen in `.rdata`), `Return`, `Trap` oder `Unreachable`.

**Ziel-ABI `wasip1` (seit Etappe 20):**

- WASI Preview 1 (`fd_write`, `fd_read`, `poll_oneoff`, `clock_time_get`, `path_open` usw.), wie `GOOS=wasip1`. Läuft in wazero, wasmtime und Node. Der alte Name `wasi` wird als Alias weiter angenommen (CLI `-target wasi`, `"target": "wasi"` bei `serve`, `compiler.TargetWASI` in der Go-API).

Die gesamte Laufzeit (I/O, Zeit, Warten, Dateien) läuft über WASI-Aufrufe; `Random` ist ein eigener Generator in Pascal, `Randomize` nimmt die Uhr.

**Abhängigkeiten:** Das Paket `compiler` nutzt nur die Go-Standardbibliothek, damit es mit `GOOS=js` und `GOOS=wasip1` baut und sich ohne Ballast einbetten lässt. `runner` und `cmd/pascal` hängen zusätzlich nur von wazero ab, `cmd/pascal` seit Etappe 44 auch von `golang.org/x/sys` (Raw-Mode des Terminals bzw. Konsolenereignisse für die Tastatur; ohnehin eine Abhängigkeit von wazero). `golang.org/x/term` wird nicht gebraucht.

**Go-API:** Compiler und Runner sind Bibliotheken, die sich in andere Go-Programme einbetten lassen. `cmd/pascal` ist nur eine dünne Hülle und nutzt ausschließlich diese öffentliche API. Alles andere liegt unter `compiler/internal/`.

```go
package compiler // import "github.com/lehrcode/tpwa/compiler"

type Target int

const (
    TargetWASIP1 Target = iota // WASI Preview 1

    // Deprecated: TargetWASI ist der alte Name von TargetWASIP1.
    TargetWASI = TargetWASIP1

    TargetWin32 Target = 1 // Windows PE32-.exe (x86, SSE2)
    TargetWin64 Target = 2 // Windows PE32+-.exe (x86-64), seit Etappe 36
)

type Options struct {
    Target       Target
    FS           fs.FS    // Quelltexte; z. B. ein fstest.MapFS
    IncludePaths []string // Suchpfade für Units und {$I}
    Defines      []string // wie {$DEFINE}
    StackSize    int      // 0 = {$M} oder 1 MB
    NoLines      bool     // ohne Zeilentabelle und Name Section
    NoOptimize   bool     // ohne Optimierungen (seit Etappe 33)
    RangeChecks  bool     // Bereichsprüfung wie {$R+} (seit Etappe 41)
    Limits       Limits   // Schutzgrenzen (0 = sichere Voreinstellungen)
}

type Result struct {
    Wasm    []byte
    Exe     []byte
    Library bool
}

// Diagnostic ist der Fehlertyp für Compilerfehler (errors.As).
type Diagnostic struct {
    File      string
    Line, Col int
    Code      int    // TP-Fehlernummer
    Msg       string
}

func (d *Diagnostic) Error() string

func Compile(ctx context.Context, mainFile string, opts Options) (*Result, error)
func Check(ctx context.Context, mainFile string, opts Options) error
```

```go
package runner // import "github.com/lehrcode/tpwa/runner"

type Options struct {
    Args           []string
    Stdin          io.Reader                 // für Read/ReadLn
    Stdout, Stderr io.Writer
    Dirs           map[string]string         // Gastpfad → Hostverzeichnis für Dateizugriffe
    Env            []string                  // Umgebungsvariablen ("NAME=WERT")
    Imports        map[string]map[string]any // Host-Funktionen für external
    Keyboard       Keyboard                  // Tastendrücke für ReadKey/KeyPressed (seit Etappe 44)
}

// Keyboard liefert Tastendrücke; das Programm liest sie aus KeyboardPath.
type Keyboard interface {
    Read(p []byte) (int, error)
    Ready() bool
}

const KeyboardPath = "/.keyboard"

// RuntimeError ist der Fehlertyp für Pascal-Laufzeitfehler (errors.As).
type RuntimeError struct {
    Code int    // TP-Fehlernummer, z. B. 200
    File string
    Line int
    Proc string
}

func (e *RuntimeError) Error() string

// Run führt ein mit TargetWASIP1 erzeugtes Modul aus und liefert den Exit-Code (Halt).
func Run(ctx context.Context, wasm []byte, opts Options) (exitCode int, err error)

// Load lädt eine Bibliothek (WASI-Reactor, _initialize) für einzelne Export-Aufrufe.
func Load(ctx context.Context, wasm []byte, opts Options) (*Library, error)
```

**Regeln für die Bibliothek:**

- Kein globaler, veränderlicher Zustand: Mehrere `Compile`- und `Run`-Aufrufe dürfen gleichzeitig laufen.
- Kein `os.Exit`, kein `log.Fatal`, kein Zugriff auf `os.Stdin`/`os.Stdout` außerhalb von `cmd/pascal`. Interne Panics werden abgefangen und als Fehler zurückgegeben.
- `ctx` wird respektiert: Abbruch beendet Kompilierung und laufendes Programm.
- Die Laufzeit-Units kommen per `go:embed` aus dem Root-Paket `rtl` (`rtl.FS`); wer `compiler` importiert, braucht keine weiteren Dateien.
- Jede exportierte Funktion und jeder Typ hat Doku-Kommentare und mindestens ein `Example`-Test.
- Bis Etappe 10 gilt die API als v0 und darf sich ändern; Änderungen werden im Etappen-Bericht genannt.

**Repo-Struktur:**

```
cmd/pascal/         CLI: pascal build | run | check | serve; nur über die öffentliche API (für serve dazu internal/compilereq); Terminal und Tasten (hostio.go, term_*.go)
compiler/           Öffentliche API: Compile, Check, Options, Result, Diagnostic, Limits
  internal/
    source/         Dateien, Positionen, {$I}-Includes, bedingte Kompilierung
    lexer/          Tokens (case-insensitive, Kommentare { } (* *), #13, ^M, $hex)
    ast/            AST-Knoten
    parser/         Recursive Descent, Abbruch beim ersten Fehler
    types/          Typsystem, Scopes, Symboltabellen, Units
    check/          Typprüfung, Auflösung der Standardprozeduren
    ir/             IR als CFG, Lowering vom getypten AST
    analysis/       Erreichbarkeit der Funktionen
    codegen/        IR → WASM-Funktionen (strukturiert oder Zustandsmaschine)
    wasm/           Binär-Encoder (Module, Sections, LEB128, Instruktionen)
    x86/            x86-32-Encoder und -Codegenerator (win32)
    amd64/          x86-64-Encoder und -Codegenerator samt Unwind-Daten (win64)
    native/         Gemeinsames von x86 und amd64 (Puffer, Blockreihenfolge, Relaxation)
    obj/            Neutrales Objektmodell (Abschnitte, Symbole, Relocations, Importe)
    pe/             PE32/PE32+-Writer samt Ressourcen (.res/.ico/Manifest → .rsrc) und .pdata
internal/           Hilfspakete für CLI/Server (`compilereq`) und Tests (`wasmtest`)
rtl/                Laufzeit in Pascal: system.pas, crt.pas, dos.pas, strings.pas, widestrutils.pas, *.inc, windows/ (windows.pas, *.inc für Windows); rtl.go exportiert rtl.FS (go:embed)
runner/             Öffentliche API: Run, Load, Library, Options, Keyboard; wazero-Host, Dateisystem, Tastatur
demos/              Beispielprogramme für win32 und win64 (fenster.pas, notepad.pas, tpwa.ico, tpwa.manifest)
docs/               Referenz und Archiv (language.md, abweichungen.md, etappen.md)
testdata/           Pascal-Testprogramme mit erwarteter Ausgabe (*.pas + *.out/*.err)
vscode/             VS-Code-Extension für TPWA-Pascal
```

&#91;embedded content: Compiler-Pipeline · 8 Stufen, Ziel wasip1\]

Die Laufzeit-Units aus `rtl/` laufen durch dieselbe Pipeline wie das Anwenderprogramm und erreichen den Host ausschließlich über WASI-Aufrufe.

## Typabbildung und Speichermodell

Alle skalaren Typen werden auf WASM-Werttypen abgebildet. Aggregate liegen im linearen Speicher mit natürlicher Ausrichtung.

| Turbo Pascal | In WASM-Werten | Im Speicher |
| --- | --- | --- |
| Byte, ShortInt, Char, Boolean | `i32` | 1 Byte; jede Zuweisung kürzt auf 8 Bit |
| LongBool | `i32` | 4 Byte; ungleich 0 = `True`, beim Lesen auf 0/1 normalisiert (seit Etappe 29) |
| SmallInt, Word, WideChar | `i32` | 2 Byte; jede Zuweisung kürzt auf 16 Bit (seit Etappe 14; `Word` vorher 4 Byte ohne Kürzung) |
| LongInt | `i32` | 4 Byte, −2³¹..2³¹−1 |
| LongWord | `i32` | 4 Byte, 0..2³²−1, vorzeichenlos (seit Etappe 27) |
| Integer, Cardinal | wie `LongInt`/`LongWord` (`win64`: wie `Int64`/`QWord`) | plattformabhängig seit Etappe 35 (`MaxInt` = `High(Integer)`); `Cardinal` für Größen, `Integer` für `P - Q`, `Length`, `Pos`, `Trunc`, `Round` |
| QWord | `i64` | 8 Byte, 0..2⁶⁴−1, vorzeichenlos (seit Etappe 35) |
| Aufzählungen, Teilbereiche | `i32` | 1 Byte, wenn alle Werte in 0..255 bzw. −128..127 passen, 2 Byte in 0..65535 bzw. −32768..32767, sonst 4 Byte (wie TP) |
| Real, Double, Extended | `f64` | 8 Byte |
| Int64 | `i64` | 8 Byte (seit Etappe 17) |
| Comp | `f64` in Ausdrücken | 8 Byte als `i64`, beim Speichern gerundet (seit Etappe 17; vorher `f64`) |
| Single | `f32` | 4 Byte |
| Zeiger, `nil` | `i32` (`win64`: 64 Bit) | 4 Byte (`win64`: 8) |
| `string[n]` / `string` | Adresse (`i32`) | immer 256 Byte: Längenbyte + 255 Bytes UTF-8; beim Zuweisen auf `n` gekürzt |
| `set of T` | Adresse (`i32`) | immer 32 Byte (256 Bit); Operationen mit `v128` |
| Records, Arrays | Adresse (`i32`) | natürliche Ausrichtung; variante Teile überlagern sich wie eine Union |
| Objekte | Adresse (`i32`) | wie Records, Vorfahren als Präfix; VMT-Feld (zeigergroß) hinter den Feldern des ersten Typs mit virtuellen Methoden oder Konstruktor; VMT schreibgeschützt im Datensegment (seit Etappe 22) |
| Prozedurale Typen | `i32` | zeigergroß: Index in die WASM-Funktionstabelle (Windows: Code-Adresse), 0 = `nil` (seit Etappe 16) |
| Dateivariablen | Adresse (`i32`) | Laufzeit-Record (Handle, Modus, Puffer) |

**Festlegungen zu Wertebereichen (nach Etappe 1):**

- `Integer` hat den Bereich von `LongInt`; `MaxInt` = `High(Integer)` = 2147483647. `Word` bleibt 0..65535; Konstanten außerhalb davon sind Compilerfehler. *Geändert in Etappe 14:* `Word` belegt wie in TP 2 Byte und wird bei jeder Zuweisung auf 16 Bit gekürzt (`65535 + 1` ergibt 0); vorher 4 Byte ohne Kürzung.
- `Byte`, `ShortInt` und `Char` werden bei jeder Zuweisung auf 8 Bit gekürzt (`SmallInt`, `Word` und `WideChar` seit Etappe 14 entsprechend auf 16 Bit) (`ShortInt` mit Vorzeichenerweiterung), egal ob die Variable in einem WASM-Local oder im Speicher liegt. `b := b + 1` ergibt bei `b = 255` also immer 0, wie in TP mit `{$R-}`. Teilbereiche mit 1 Byte Speicher werden ebenso gekürzt.
- Die Speichergröße eines Teilbereichs richtet sich nach dem Wertebereich, nicht nach der Anzahl der Werte: `1000..1100` belegt 2 Byte (bis Etappe 13: 4 Byte), `-1..40000` belegt 4 Byte.

**Speicheraufteilung (linearer Speicher):**

1. Ab Adresse 0 eine freie Seite, die nie belegt wird. WASM kennt keinen Speicherschutz; deshalb prüft jede Dereferenzierung `p^` den Zeiger und bricht bei `nil` mit `Runtime error 216` ab.
2. Typisierte Konstanten, Konstanten des Compilers (Strings, Mengen) und initialisierte globale Variablen im Datensegment, das im Modul steht; an seinem Anfang (`DataBase` bis `RoEnd`) die `PChar`-Literale und VMTs, schreibgeschützt: Jeder Schreibzugriff über einen Zeiger prüft vorzeichenlos `Adresse < RoEnd` statt `= 0` (Runtime error 216, seit Etappe 19); dahinter, auf 16 Byte ausgerichtet, die nicht initialisierten globalen Variablen (BSS). Das BSS steht nicht im Modul, weil frischer WASM-Speicher ohnehin 0 ist (seit Etappe 12).
3. Schatten-Stack, wächst nach unten. Er nimmt Records, Arrays, Strings und Mengen als lokale Variablen auf, außerdem alle Locals, deren Adresse gebraucht wird (`var`-Argumente, `@x`) oder auf die innere Prozeduren zugreifen.
4. Heap für `New`/`Dispose`/`GetMem`/`FreeMem`/`Mark`/`Release`: ein einfacher Free-List-Allocator, wächst bei Bedarf mit `memory.grow`. `MemAvail`/`MaxAvail` liefern `Cardinal`-Werte.

**Größengrenzen:** Die 64-KB-Grenze von TP 4.0 entfällt. Was dort mit „Structure too large“ abgelehnt wurde, ist hier erlaubt.

- Eine einzelne Struktur (Array, Record) darf höchstens 2 GB groß sein, damit Größen und Offsets als vorzeichenbehaftete `i32` sicher bleiben. Größer → Compilerfehler.
- Globale Variablen sind nur durch den linearen Speicher begrenzt (wasm32: höchstens 4 GB; Browser und Laufzeitumgebungen setzen oft niedrigere Grenzen).
- Der Schatten-Stack hat standardmäßig 1 MB. Einstellbar über die Option `-stack` oder den ersten Wert von `{$M}` im Hauptprogramm. Ein Überlauf bricht mit `Runtime error 202` ab, wie in TP.
- Der Heap wächst bei Bedarf mit `memory.grow`; eine einzelne Anforderung per `New`/`GetMem` darf ebenfalls größer als 64 KB sein. Ist kein Speicher mehr zu bekommen: `Runtime error 203`. `MemAvail` und `MaxAvail` liefern vorzeichenlose `Cardinal`-Werte (auf 32 Bit bis knapp 4 GB bei `HeapTop = $FFFF0000`, unter `win32` bis zur Reserve von 256 MB). `{$M}` gibt es mit einer, zwei oder drei Zahlen (seit Etappe 32): `{$M stack}` setzt nur die Stackgröße, `{$M stack,heapmax}` zusätzlich die Obergrenze des Heaps (wie Free Pascal; in Delphi wären es kleinste und größte Stackgröße), `{$M stack,heapmin,heapmax}` wie TP. `heapmax` begrenzt den Heap unter beiden Zielen wörtlich (in Byte; `{$M 16384,0,655360}` ergibt also 640 KB Heap wie unter DOS, `heapmax` 0 keinen Heap). Eine feste Obergrenze gibt es nicht, nur `High(Cardinal)` des Ziels (auf 32 Bit 4294967295, größer: Error 17); `heapmax` ist eine Obergrenze, keine Zusage: Ist weniger Speicher da, endet der Heap früher. `heapmin` ist wie in TP der Heap, den das Programm beim Start mindestens braucht; ist er nicht zu bekommen, endet das Programm vor der ersten Anweisung mit `Runtime error 203` (ohne Stelle, Exit-Code 203). Der Compiler trägt die Werte in `_HeapMax`, `_HeapMin` (und `_HasHeapMax`) der Laufzeit ein. Unter `win32` legt die Laufzeit beim Start eine Reserve (`VirtualAlloc`, `MEM_RESERVE`) von `heapmax` (auf 64 KB aufgerundet, sonst 256 MB) an; scheitert sie, halbiert sie die Größe bis höchstens auf `heapmin` und stellt `heapmin` gleich bereit (`MEM_COMMIT`).

**Adressfunktionen:** Das Segment-Modell von DOS gibt es nicht; die zugehörigen Funktionen werden so abgebildet:

| Funktion | Verhalten |
| --- | --- |
| `Addr(x)`, `@x` | lineare Adresse als Zeiger, wie gewohnt |
| `Ofs(x)` | lineare Adresse als `Cardinal` (vorzeichenlos, nicht `Word`) |
| `Seg(x)` | immer 0 |
| `Ptr(seg, ofs)` | Zeiger auf `ofs`; `seg` wird ignoriert |
| `CSeg`, `DSeg`, `SSeg`, `SPtr`, `PrefixSeg`, `FreePtr`, `FreeMin` | Compilerfehler „nicht unterstützt“ |

**Laufzeitfehler mit Zeilennummern:** Jeder Laufzeitfehler nennt Fehlernummer, Datei, Zeile und Prozedur, zum Beispiel `Runtime error 200 at zahlen.pas(42) in Auswerten`.

- **Geprüfte Fehler** (Division durch 0, I/O-Fehler bei `{$I+}`, Heap voll, Stack-Überlauf, `nil`-Dereferenzierung als Runtime error 216): Der Compiler übergibt Datei-Index, Zeile und Prozedur-Index als Konstanten an die Fehlerroutine der Laufzeit.
- **WASM-Traps** (Speicherzugriff außerhalb des gültigen Bereichs, `unreachable`): Der Compiler schreibt die standardisierte Name Section (Funktionsnamen) und eine eigene Custom Section `tpwa.lines` (Dateien, Routinen und seit Etappe 33 die Tabelle der Stellen). Vor jedem Befehl, der abbrechen kann, merkt der Code eine Stellennummer vor, aber nur, wo sie nicht schon gilt (`ir.PlacePos`; Global `__rt_pos`, unter `win32` `_RtPos`). Der Go-Runner übersetzt einen Trap damit in dieselbe Meldung.
- Die Option `-nolines` (API: `Options.NoLines`) lässt Zeilentabelle und Name Section weg; geprüfte Fehler nennen dann nur die Fehlernummer.
- In der Go-API kommt ein Laufzeitfehler als `*runner.RuntimeError` mit `Code`, `File`, `Line` und `Proc` zurück (per `errors.As`).

**Prozeduren:**

- Skalare Parameter und Locals, deren Adresse nie gebraucht wird, sind WASM-Locals.
- `var`-Parameter werden als Adresse (`i32`) übergeben.
- Wertparameter vom Typ Record, Array, String oder Menge kopiert der Aufgerufene in seinen eigenen Frame.
- Verschachtelte Prozeduren bekommen einen Static Link als versteckten ersten Parameter: die Frame-Adresse der umschließenden Prozedur. Locals einer Prozedur, auf die eine innere Prozedur zugreift, liegen deshalb immer im Frame auf dem Schatten-Stack.
- Funktionsergebnisse vom Typ String, Record, Array oder Menge werden über eine vom Aufrufer bereitgestellte Adresse zurückgegeben.

## `goto` und `label`

Eine Prozedur mit `goto` wird als Dispatch-Schleife übersetzt (`loop` + `br_table` über eine Zustandsvariable, `codegen/dispatch.go`). Jeder Basisblock ist ein Segment, jedes Label beginnt einen eigenen Basisblock; `goto` setzt die Zustandsvariable und springt an den Schleifenkopf. Damit funktionieren auch Sprünge aus verschachtelten Schleifen und nicht reduzierbarer Kontrollfluss. Alle anderen Prozeduren werden strukturiert übersetzt.

- Die Locals bleiben, wo die Ablage sie hinlegt (meist WASM-Locals); nur der Kontrollfluss läuft über die Schleife.
- TP erlaubt `goto` nur innerhalb desselben Blocks, nicht-lokale Sprünge entfallen also.
- Sprünge in eine `for`-Schleife hinein werden wie im Original nicht geprüft; das Verhalten ist dann undefiniert.

**Eingabe, `Delay` und Programmende** sind gewöhnliche Aufrufe: `Read`/`ReadLn` lesen blockierend über `fd_read` (vorher wird `Output` geleert), `Delay` wartet über `poll_oneoff`, `Halt` endet über `proc_exit`. `ReadKey` und `KeyPressed` lesen die Datei aus `KEYBOARD_IN` mit `fd_read` (seit Etappe 44); `pascal run` schaltet ein Unix-Terminal dafür beim ersten Tastaturzugriff in den Raw-Mode und für `Read`/`ReadLn` wieder in den Zeilenmodus. Ein Host, der das Programm beim Warten anhalten will (etwa im Browser), macht das selbst, zum Beispiel mit JSPI um `fd_read` und `poll_oneoff`.

*Bis Etappe 20* gab es einen Scheduler: Routinen, die einen Anhaltepunkt erreichten, wurden als Dispatch-Schleife mit allen Variablen im Frame übersetzt, wickelten sich beim Anhalten ab und wurden beim Fortsetzen neu durchlaufen. Er war für das Ziel `gojs` nötig und ist mit Etappe 21 entfallen (Einzelheiten in [docs/etappen.md](docs/etappen.md), Etappen 8 und 21).

## Etappen mit Akzeptanzkriterien

Siebenundvierzig Etappen (0 bis 46). Jede endet mit grünen Tests und einem Commit; die nächste beginnt erst danach. Nach jeder Etappe kurz berichten und auf Freigabe warten.

Erledigte Etappen stehen mit allen Entscheidungen, Umsetzungsnotizen und Tests in
[docs/etappen.md](docs/etappen.md); hier bleibt nur die Übersicht. Was dort
festgelegt wurde, gilt weiter, soweit die Abschnitte oben oder
[docs/abweichungen.md](docs/abweichungen.md) nichts anderes sagen.

| Etappe | Thema | Version |
| --- | --- | --- |
| 0 | Gerüst | 0.1.0 |
| 1 | Lexer und Quelltext | 0.1.0 |
| 2 | Parser und AST | 0.1.0 |
| 3 | Typprüfung | 0.1.0 |
| 4 | IR, Codegenerator, Encoder, erstes Programm | 0.1.0 |
| 5 | Speicher und zusammengesetzte Typen | 0.1.0 |
| 6 | Laufzeitbibliothek in Pascal | 0.1.0 |
| 7 | Units | 0.1.0 |
| 8 | Scheduler und `Crt` | 0.1.0 |
| 9 | Ziel `gojs` | 0.1.0 |
| 10 | Compiler als WASM und Browser-Demo | 0.1.0 |
| 11 | Dateien unter `gojs` | 0.1.0 |
| 12 | Härtung für fremde Quelltexte | 0.1.0 |
| 13 | Compiler-Server | 0.1.0 |
| 14 | `WideChar`, 16-Bit-Ganzzahlen und UTF-8-Hilfsfunktionen | 0.2.0 |
| 15 | Unit `Dos` erweitern und Ortszeit | 0.3.0 |
| 16 | Turbo Pascal 5.0 – prozedurale Typen, `ExitProc` | 0.3.0 |
| 17 | `Int64`, `external` und Laufzeit ohne Intrinsics | 0.4.0 |
| 18 | Ungenutzten Code entfernen | 0.4.0 |
| 19 | `PChar`, Unit `Strings` und initialisierte Variablen | 0.4.0 |
| 20 | Nur noch das Ziel `wasip1` | 0.5.0 |
| 21 | Scheduler entfernen | 0.5.0 |
| 22 | Objekte im Stil von Turbo Pascal 5.5/6.0 | 0.6.0 |
| 22a | Kompatibilität mit Turbo Pascal 6.0 | 0.6.0 |
| 23 | Ziel `win32`: Backend-Gerüst, Encoder, PE – erstes `.exe` | 0.7.0 |
| 24 | Ziel `win32`: vollständiger Codegenerator | 0.7.0 |
| 25 | Ziel `win32`: Windows-Schicht der Laufzeit, DLLs, Rückrufe | 0.7.0 |
| 26 | Ziel `win32`: Laufzeitfehler, Exit-Prozeduren, Feinschliff | 0.7.0 |
| 27 | `PWideChar` wie `PChar`, `LongWord`/`Cardinal`, `Integer` = `LongInt` | 0.7.0 |
| 28 | Leere Klammern `()` und Unit `Windows` | 0.8.0 |
| 29 | `LongBool` und kleine Sprachmittel aus TP 7 und Delphi | 0.9.0 |
| 30 | Ressourcen in der `.exe`: `{$R}`, `{$ICON}`, `{$MANIFEST}`, `{$INCLUDE}` | 0.9.0 |
| 31 | Bibliotheken mit `library` und `exports` | 0.10.0 |
| 32 | `{$M}` mit einer bis drei Zahlen, `heapmax` ohne feste Grenze | 0.11.0 |
| 33 | Erste Optimierungen: Fehlerstellen, Sprünge, Befehlsauswahl `win32` | 0.11.0 |
| 34 | Optimierungen II: Stellen über Code-Adressen, Registervariablen, Schleifen `win32` | 0.11.0 |
| 35 | `QWord`, `Integer`/`Cardinal` plattformabhängig statt `USize`, `MSWINDOWS` | 0.11.0 |
| 36 | Ziel `win64`: Gerüst, Laufzeit für 64 Bit, Encoder, PE32+ – erstes `.exe` | 0.12.0 |
| 37 | Ziel `win64`: vollständiger Codegenerator mit Optimierungen | 0.12.0 |
| 38 | Ziel `win64`: Windows-Schicht der Laufzeit, DLLs, Rückrufe, Unit `Windows` | 0.12.0 |
| 39 | Ziel `win64`: Laufzeitfehler, Exit-Prozeduren, Werkzeuge | 0.12.0 |
| 40 | Ziel `win64`: Registervariablen und weitere Geschwindigkeitsoptimierungen | 0.12.0 |
| 41 | Schalter `{$O}` (Optimierung), `{$D}` (Zeilennummern) und `{$R}` (Bereichsprüfung) | 0.12.0 |
| 42 | Unit `Dos`: `Exec`, `DosExitCode`, `SwapVectors`, `DiskFree`, `DiskSize`, `DosVersion` unter Windows | 0.12.0 |
| 43 | Unit `Crt`: `TextMode`, `LastMode`, Schwarzweiß-Modi und `NO_COLOR` | 0.13.0 |
| 44 | Unit `Crt`: `ReadKey` und `KeyPressed` über eine Tastatur-Datei (`KEYBOARD_IN`), Raw-Mode in `pascal run`, Konsolen-API unter Windows | 0.13.0 |
| 45 | `case` mit Sprungtabellen (`br_table`, Sprungtabelle in `.rdata`) | unveröffentlicht |
| 46 | DLLs mit `library` unter `win32`/`win64`, `{$E}`/`{$EXTENSION}` | geplant |

### Etappen 23–26: Natives Ziel `win32` (x86-32, PE) ✅

Alle vier Etappen sind erledigt (docs/etappen.md). Hier bleiben die
gemeinsamen Entscheidungen und die Architektur mit beiden Backends:

```
            ┌─► codegen (WASM) ──► wasm ──────────────────► .wasm (wasip1)
ir.Module ──┤
            └─► x86 (Wertestapel, Register) ──► obj.File ──► pe ──► .exe (win32)
```

**Gemeinsame Entscheidungen (nach Rückfrage, Nov 30, 2026):**

- Neues Ziel `win32` neben `wasip1`: 32-Bit-x86-Maschinencode, direkt als
  `.exe` (PE32, Subsystem Konsole oder GUI, siehe `{$APPTYPE}`), ohne
  externen Assembler oder Linker,
  nach dem Vorbild von TinyCC (einfacher, direkter Code ohne
  Optimierungen).
- CPU: SSE2 ist Pflicht (`f64`, `f32` und die 128-Bit-Mengen); x87 nur, wo
  es auf x86-32 nicht anders geht (Gleitkomma-Ergebnisse externer
  Funktionen in `ST0`, Umwandlung `Int64` ↔ `f64`).
- Betriebssystem: nur Windows-API-Funktionen, die es ab Windows 2000 gibt
  (nach Rückfrage; SSE2 bleibt Pflicht, Windows 2000 sichert die
  SSE-Register bereits); getestet unter Windows 10/11 (und, falls
  vorhanden, Wine).
- `Crt` gibt wie bisher nur ANSI-Sequenzen aus, keine Konsolen-API. Die
  Laufzeit schaltet beim Start (in der System-Unit, nicht in `Crt`) auf
  einer Konsole `ENABLE_VIRTUAL_TERMINAL_PROCESSING` und die Ausgabe-Codepage
  UTF-8 (65001) ein, soweit Windows das kann; auf Systemen ohne
  VT-Unterstützung (2000 bis Windows 8.1, ältere Konsolen) erscheinen die
  Sequenzen roh (Abweichung, dokumentieren).
- Keine `.dll` mit Exporten. `external` importiert unter `win32` Funktionen
  aus beliebigen DLLs (Windows-API und andere), über die Importtabelle der
  `.exe`.
- Der Codegenerator ist vom Dateiformat und vom Betriebssystem getrennt,
  damit später ein Ziel Linux/ELF (i386) dazukommen kann: Er erzeugt
  Abschnitte, Symbole und Relocations; PE ist nur eine Ausgabe dafür.
- Etappe 22 (Objekte) kommt vorher; Bibliotheken (`library`/`exports`)
  rücken ans Ende (heute Etappe 31, weiterhin nur `wasip1`).

**Ergänzt (nach Rückfrage, Nov 30, 2026):**

- **`{$APPTYPE CONSOLE}` / `{$APPTYPE GUI}`** wie in Delphi, im
  Hauptprogramm (in Units ohne Wirkung): setzt im PE-Optional-Header das
  Feld `Subsystem` auf 3 (`IMAGE_SUBSYSTEM_WINDOWS_CUI`, Voreinstellung)
  bzw. 2 (`IMAGE_SUBSYSTEM_WINDOWS_GUI`). Ein anderer Wert ist Error 17.
  Unter `wasip1` wird die Direktive angenommen und hat keine Wirkung, damit
  sich Quelltexte für beide Ziele bauen lassen.
- **GUI-Programme verhalten sich wie in Delphi:** Beim Start wird keine
  Konsole eingerichtet (kein VT, keine Codepage). `Input` und `Output`
  sind nicht geöffnet: `Read` ergibt E/A-Fehler 104, `Write` 105 (also
  auch `Crt`); Dateien gehen normal. Laufzeitfehler erscheinen in einer
  `MessageBoxW` (Titel „Error“, Text wie die Konsolenmeldung), nur dann
  wird `user32.dll` importiert. Exit-Prozeduren und Exit-Code wie bei
  Konsolenprogrammen.
- **Strings an die Windows-API:** Intern bleibt alles UTF-8; die Laufzeit
  wandelt an ihrer untersten Schicht selbst (siehe Etappe 25). Für eigene
  Aufrufe der API gibt es `PWideChar` (`^WideChar`) mit erweiterter
  Syntax wie `PChar` (`P[I]`, `P ± N`, `P - Q` in Elementen, null-basierte
  `WideChar`-Arrays zuweisbar, `nil`) und in der System-Unit wie in Delphi
  `StringToWideChar(const Source: string; Dest: PWideChar; DestSize:
  Integer): PWideChar` (UTF-8 → UTF-16 mit #0, höchstens `DestSize`
  Elemente samt #0, Zeichen ab U+10000 als Surrogatpaar) und
  `WideCharToString(Source: PWideChar): string` (UTF-16 bis #0 → UTF-8,
  Surrogatpaare werden zusammengesetzt, einzelne zu U+FFFD, nach 255 Bytes
  abgeschnitten). Programme rufen die `…W`-Funktionen; das geht ab
  Windows 2000 mit allen Zeichen. `PWideChar` und die beiden Routinen gibt
  es unter beiden Zielen (reines Pascal).
- **Rückrufe (Callbacks):** `stdcall` und `cdecl` stehen auch hinter
  eigenen Routinen der obersten Ebene und in prozeduralen Typen
  (`type TWndProc = function(Wnd, Msg, WParam, LParam: LongInt): LongInt;
  stdcall;`). Eine solche Routine lässt sich als Prozedurvariable an die
  API übergeben (Fensterprozedur, `EnumWindows` …) und weiter aus Pascal
  aufrufen. An der Grenze nur einfache Typen wie bei `external` (909);
  zuweisbar nur bei gleicher Aufrufkonvention (26). Unter `wasip1` werden
  die Direktiven angenommen und haben keine Wirkung.

**Architektur:**

```
ir.Module ──► x86 (Befehlsauswahl, Register, Frames)  ──► obj.File
                                                          (Abschnitte .text/.rdata/.data/.bss,
                                                           Symbole, Relocations, Importe)
obj.File  ──► pe   (PE32-.exe, Importtabelle, .rsrc)   [später: elf]
```

- `compiler/internal/x86`: Encoder (Befehle → Bytes) und Codegenerator aus
  der IR. Kennt keine Windows-Details außer der Aufrufkonvention externer
  Funktionen, die als Parameter hereinkommt.
- `compiler/internal/obj`: neutrales Objektmodell (Abschnitte, Symbole,
  Relocations absolut/relativ, Importe als Modul + Name).
- `compiler/internal/pe`: schreibt aus `obj.File` eine PE32-Datei (feste
  Basisadresse 0x400000, keine `.reloc` nötig, `IMAGE_FILE_LARGE_ADDRESS_AWARE`
  gesetzt, da Adressen vorzeichenlos sind). Seit
  Etappe 30 auch Ressourcen: `.res`/`.ico`/Manifest lesen (`pe/res.go`) und
  als letzten Abschnitt `.rsrc` schreiben (`pe/rsrc.go`); gesammelt und
  geprüft werden sie in `compiler/resources.go`.
- Die Laufzeit bleibt eine Pascal-Unit; nur ihre unterste Schicht hat je
  Ziel eine eigene Fassung (`{$IFDEF WASIP1}` / `{$IFDEF WIN32}`), siehe
  Etappe 25. Vordefinierte Symbole: `CPU32` unter beiden 32-Bit-Zielen,
  `WIN32` und `CPUX86` unter `win32`; `TPWA`, `VER60` usw. bleiben.

**Speichermodell:** echte 32-Bit-Zeiger statt eines nachgebildeten
linearen Speichers. Der Heap-Allocator der Laufzeit bleibt unverändert:
`_HeapBase`, `_MemSize` und `_MemGrow` bilden unter `win32` einen mit
`VirtualAlloc` reservierten Adressbereich nach (beim Start angelegt, Größe
aus `heapmax` von `{$M}`, auf 64 KB aufgerundet, Vorgabe 256 MB; scheitert
die Reserve, halbiert bis höchstens auf `heapmin`, seit Etappe 32; Commit bei
Bedarf), Seitengröße wie bisher 64 KB. Datensegment und BSS sind Abschnitte der `.exe`; der Stack
ist der Prozess-Stack (Größe aus `{$M}` als `SizeOfStackReserve`).
Prüfungen: `nil` und Schreiben in die ersten 64 KB wie bisher (Windows
hält sie ohnehin frei); `PChar`-Literale und VMTs liegen im Datenabschnitt,
Schreibversuche fängt die Prüfung im Code ab (216, `fnState.readOnly`).
Laufzeitfehler meldet die `.exe` selbst (Etappe 26, siehe
docs/etappen.md).

**Spätere Option (nicht geplant):** Ziel `linux386` mit ELF-Ausgabe
(`compiler/internal/elf`) und einer Laufzeitschicht über Linux-Systemaufrufe
(`int 0x80`); der Codegenerator bleibt derselbe.

### Etappen 35–40: Ziel `win64` (AMD64, PE32+) und `QWord`

Ein drittes Ziel `win64`: 64-Bit-Maschinencode für x86-64, direkt als
`.exe` im Format PE32+, ab Windows 7. Vorbereitet ist schon viel:
`types.Layout64` (Zeiger 8 Byte, `Integer` = `Int64`, `Cardinal` = `QWord` seit Etappe 35,
`TFileRec`/`TTextRec` mit 288/560 Byte), `ir.Module.AddrVT`/`AddrMem`,
`Addr{Wide}`/`FuncRef{Wide}`, die vorzeichenlosen 64-Bit-Operatoren
(`LtUL` … `GeUL`, `DivUL`, `RemUL`), `CPU64` in `rtl/system.pas` und
`TestLayout64CheckAndIR`. Die Etappen 33 und 34 (Optimierungen `win32`)
kommen vorher; ihre IR-Durchgänge (`ir.Simplify`, `ir.PlacePos` mit
`HardwarePC`, `analysis.KeepsPos`, `analysis.RegCandidates`), die
Stellentabelle über Code-Adressen und die Muster der Befehlsauswahl gelten
für `win64` von Anfang an.

```
            ┌─► codegen (WASM) ──► wasm ──────────────────────► .wasm (wasip1)
ir.Module ──┼─► x86   (32 Bit) ──► obj.File ──► pe (PE32)  ───► .exe (win32)
            └─► amd64 (64 Bit) ──► obj.File ──► pe (PE32+, .pdata) ─► .exe (win64)
                   │
                   └── native: Marken, Relaxation, Blockreihenfolge, Temp-Zählung
                       (gemeinsam mit x86)
```

| Etappe | Inhalt |
| --- | --- |
| 35 | `QWord`, `Integer`/`Cardinal` plattformabhängig statt `USize`, Symbol `MSWINDOWS` – auf den bestehenden Zielen `wasip1` und `win32` (erledigt, [docs/etappen.md](docs/etappen.md)) |
| 36 | `win64`: Gerüst – Ziel, Symbole, Laufzeit für 64 Bit, Encoder, PE32+ mit `.pdata`, erstes `.exe` (erledigt, [docs/etappen.md](docs/etappen.md)) |
| 37 | `win64`: vollständiger Codegenerator mit den Optimierungen aus den Etappen 33 und 34 (erledigt, [docs/etappen.md](docs/etappen.md)) |
| 38 | `win64`: Windows-Schicht der Laufzeit, DLLs, Rückrufe, Unit `Windows`, Ressourcen, Demos (erledigt, [docs/etappen.md](docs/etappen.md)) |
| 39 | `win64`: Laufzeitfehler (Vectored Exception Handler, Unwind-Daten), Exit-Prozeduren, Werkzeuge (erledigt, [docs/etappen.md](docs/etappen.md)) |
| 40 | `win64`: Registervariablen und weitere Geschwindigkeitsoptimierungen (erledigt, [docs/etappen.md](docs/etappen.md)) |

**Gemeinsame Entscheidungen (Vorschlag, Dec 8, 2026; vor Etappe 35 bestätigen):**

- **Betriebssystem:** nur API-Funktionen, die es ab Windows 7 gibt
  (`kernel32`, `user32`, `gdi32` …), z. B. `SetThreadStackGuarantee`,
  `AddVectoredExceptionHandler`, `GetTickCount64`. PE-Kopf:
  Betriebssystem- und Subsystem-Version 6.1, Manifest `supportedOS` ab
  Windows 7. Getestet unter Windows 10/11 und, falls vorhanden, Wine
  (64 Bit); Windows 7 einmal von Hand in einer VM.
- **CPU:** Grundbefehlssatz x86-64 (SSE2 ist darin enthalten, `cmov`
  auch). Kein SSE3/SSE4, kein `popcnt`, kein BMI/AVX: Rechner mit
  Windows 7 sollen laufen.
- **Typen (Entscheidung Dec 9, 2026, ab Etappe 35):** `Integer` und
  `Cardinal` sind plattformabhängig und so breit wie ein Zeiger: unter
  `win64` ist `Integer` = `Int64` und `Cardinal` = `QWord`. Fest bleiben
  `ShortInt`/`SmallInt`/`LongInt` (8/16/32 Bit mit Vorzeichen),
  `Byte`/`Word`/`LongWord` (ohne) und `Int64`/`QWord`. `USize` gibt es
  nicht mehr, `NativeInt`/`NativeUInt` gibt es nicht. **Anders als
  Delphi**, wo `Integer` und `Cardinal` unter Win64 32 Bit bleiben (LLP64);
  Folgen siehe Etappe 35. `Extended` bleibt `Double` (wie überall in TPWA
  und wie Delphi Win64), `Comp` ist `Int64` im Speicher.
  `SizeOf(Pointer)` = 8; `MaxStructSize` bleibt 2 GB.
- **Aufrufkonvention:** überall die von Windows x64 (Microsoft x64), auch
  intern: Argumente in `rcx`, `rdx`, `r8`, `r9` bzw. `xmm0`–`xmm3` nach
  Position, weitere auf dem Stack, 32 Byte Schattenbereich, `rsp` beim
  Aufruf auf 16 Byte ausgerichtet, Ergebnis in `rax`/`xmm0`; `rbx`, `rbp`,
  `rsi`, `rdi`, `r12`–`r15`, `xmm6`–`xmm15` bleiben erhalten. `stdcall`
  und `cdecl` werden angenommen und haben keine Wirkung (wie Delphi und
  Free Pascal unter Win64). Versteckte Parameter (Static Link, `Self`,
  Ergebnisadresse) sind normale erste Argumente. So taugt jede eigene
  Routine der obersten Ebene als Rückruf.
- **Speicher und Adressen:** feste Basisadresse `0x400000` wie `win32`
  (bis Etappe 39 `0x140000000`; seit Etappe 40 tiefer, damit globale
  Arrays mit Index ohne `lea` gehen), keine `.reloc`, kein ASLR
  (`DYNAMICBASE` aus), `LARGE_ADDRESS_AWARE` an. Code und Daten werden
  RIP-relativ angesprochen (`[rip+disp32]`), Elemente globaler Arrays mit
  Optimierung als `[idx*s+disp32]` mit absoluter 32-Bit-Adresse
  (`obj.Abs32`), solange die Daten unter 2 GB enden; absolute
  64-Bit-Adressen stehen nur in Daten (VMTs, Funktionstabelle, Zeiger in
  typisierten Konstanten, `CodeRefs`) und werden beim Schreiben der `.exe`
  eingesetzt (`obj.Abs64`). Heap wie unter `win32` über `VirtualAlloc`
  (Etappe 32), aber Vorgabe ohne `heapmax` 4 GB Reserve (nur Adressraum,
  Commit bei Bedarf); `heapmax` bis `High(Cardinal)`. ASLR mit `.reloc` ist
  eine spätere Option.
- **Laufzeitfehler:** über `AddVectoredExceptionHandler` für Ausnahmen im
  eigenen Code (Adresse in `.text`) und `SetUnhandledExceptionFilter` für
  alles andere; jede Routine bekommt Unwind-Daten (`.pdata`/`.xdata`),
  damit Windows über die eigenen Frames hinweg abwickeln kann (Fehler in
  einer DLL, Debugger, Ausnahmen in Fensterprozeduren unter 64-Bit-
  Windows 7). Einzelheiten in Etappe 39.
- **Pakete:** neues Paket `compiler/internal/amd64` (Encoder und
  Codegenerator), getrennt von `x86`: REX-Präfixe, RIP-relative
  Adressierung, 16 Register und eine andere Aufrufkonvention ändern fast
  jede Zeile. Was nicht vom Befehlssatz abhängt (Marken, Fixups, kurze
  Sprünge mit Relaxation, löschbare Reserve aus Etappe 33,
  Blockreihenfolge, Zählung der Lesezugriffe je `Temp`), wandert in ein
  gemeinsames Paket `compiler/internal/native`; `x86` benutzt es danach
  ebenfalls (byte-gleiche `.exe` für `win32`, Vergleichstest).
- **Optimierungen von Anfang an** (Etappe 37): alles aus den Etappen 33
  und 34 (Stellen über Code-Adressen, Werte im Block, Schleifen rotieren,
  Division durch Konstanten) und zusätzlich ein Wertestapel mit 7
  flüchtigen Ganzzahl-Registern und `xmm0`–`xmm5`; seit Etappe 40
  Registervariablen nach dem Verfahren aus Etappe 34 mit allen
  gesicherten Registern (`rbx`, `rsi`, `rdi`, `r12`–`r15`,
  `xmm6`–`xmm15`). `-noopt` schaltet wie unter `win32` alles ab.
- **Bibliotheken** (`library`) bleiben nur `wasip1` (Error 902 unter
  `win64` wie unter `win32`). Ziel `linux-amd64` (ELF) wäre später mit
  demselben `amd64`-Codegenerator möglich, ist aber nicht geplant.

### Etappe 46: DLLs mit `library` unter `win32`/`win64`, `{$E}`/`{$EXTENSION}`

**Ziel:** `library` und `exports` erzeugen unter `win32` und `win64` eine
`.dll`, die jedes Windows-Programm laden kann (statisch über die
Importtabelle oder mit `LoadLibraryW`/`GetProcAddress`), auch eine
TPWA-`.exe` über `external`. Dazu die Direktive `{$E}`/`{$EXTENSION}` wie
in Delphi für die Endung der Ausgabedatei. Baut auf Etappe 45 auf.

**Ausgangslage** (`300a2c8`, Etappe 45): `library` ist unter `win32`/`win64`
Error 902 (`compiler.go`), `index` und `resident` in `exports` überall 902.
`pe` schreibt keine Relocations (feste Basis `0x400000`). Relocations
(`obj.Abs32`/`Abs64`) gibt es nur für Ziele in `.text` und `.rdata`, für
Importe, Sprungtabellen und `CodeRefs`. **Datenadressen sind schon im IR
Zahlen:** `lowerer.alloc` liefert `DataBase + off`, `addrConst` macht
daraus `IntConst`/`Int64Const` (auch für Größen), `putAddr` schreibt
Adressen und Größen gleichartig ins Datensegment; `x86` adressiert globale
Variablen, `_RtPos` und die Stapelgrenze mit `Abs(int32(v.Offset))` ohne
Symbol, `amd64` erkennt Datenadressen nur am Wertebereich (`dataAddr`).
Die Laufzeit richtet sich beim Start für den ganzen Prozess ein
(`SetUnhandledExceptionFilter`, Codepage und VT-Modus der Konsole,
`HInstance := GetModuleHandleW(nil)`, unter `win64`
`SetThreadStackGuarantee`), die Stapelgrenze ist eine globale Variable, die
der Prolog des Hauptprogramms aus seinem eigenen Frame setzt, und `_Halt`
endet über `Terminate` immer in `ExitProcess`. Der Vectored Exception
Handler bestimmt den eigenen `.text`-Bereich schon über `HInstance`
(`rtl/windows/veh.inc`); `IsGui` liest das Subsystem der `.exe` des
Prozesses; Konsolenausgaben werden nach jedem `Write` geleert
(`_WriteEnd`); die Exit-Kette verbraucht `ExitProc`, läuft also nie
doppelt.

**Entscheidungen (nach Rückfrage, Dec 11, 2026):**

- **Laufzeitfehler** in der DLL beenden den Host wie bei einer `.exe`
  (Meldung, Exit-Prozeduren, `ExitProcess`). TPWA hat keine Ausnahmen,
  die man an den Aufrufer zurückgeben könnte. `Halt` in einer exportierten
  Routine ebenso.
- **Threads:** Die Laufzeit bleibt nicht threadsicher; das wird nur
  dokumentiert (Aufrufe in die DLL nicht gleichzeitig aus mehreren
  Threads). Keine Sperre in den Hüllen.
- **Jede Routine ist exportierbar.** An der Grenze gilt `stdcall` als
  Vorgabe (wie bei `external`), `cdecl`, wenn die Routine so deklariert
  ist. Die Hülle (unten) übersetzt in die interne Konvention.
- **`index`** für Ordinal-Exporte kommt dazu (unter `wasip1` ohne Wirkung).
- **`{$E}`/`{$EXTENSION}`** wie in Delphi.

**Ergänzt nach Prüfung des Plans gegen den Code (Dec 11, 2026):**
Datenadressen werden im IR symbolisch (Abschnitt 2, Voraussetzung für
`.reloc`); `Halt` beim Laden kehrt über einen gesicherten Kontext nach
`DllMain` zurück (Abschnitt 4); doppelte Ordinalzahlen bekommen einen
eigenen Fehler 918; Rückrufe aus der DLL laufen ohne Hülle (Doku).

#### 1. Sprache

- `library` unter `win32`/`win64` erlaubt; Ausgabe `.dll`
  (`compiler.Result.Exe` enthält die PE-Datei, `Result.Library` ist
  `true`; neu `Result.Extension`, siehe 6).
- **`exports`-Einträge:** `[UnitName.]Routine [index N] [name 'x']` (beide
  Reihenfolgen wie in BP 7/Delphi). `N` ist eine Konstante 1..65535
  (sonst Error 76 „Constant out of range“); doppelte Ordinalzahlen: neuer
  Error 918 „Duplicate export index“ (916 bleibt bei den Namen). Einträge ohne `index` bekommen in der
  Reihenfolge ihres Auftretens die kleinsten freien Nummern ab 1. Jeder
  Export ist über Namen und Ordinalzahl erreichbar. `resident` wird
  ignoriert (wie Delphi). Unter `wasip1` ist `index` erlaubt und ohne
  Wirkung.
- Die Regel „Exportnamen mit `_` am Anfang sind reserviert“ (916) gilt nur
  unter `wasip1`; unter Windows ist ein Exportname nur eindeutig und nicht
  leer.
- **Typen an der Grenze** wie bei `external` unter dem Ziel (909). Anders
  als unter WASM teilen DLL und Host den Adressraum: Zeiger, `PChar`,
  `var`-Parameter und strukturierte `const`-Parameter gehen als Adresse.
  Speicher aus dem Heap der DLL gibt nur die DLL frei (Doku).
- **Hauptblock:** läuft beim Laden (`DLL_PROCESS_ATTACH`) nach den
  Initialisierungsteilen der Units. Steht danach `ExitCode ≠ 0` (auch über
  `Halt(n)` im Hauptblock oder in einer Initialisierung), liefert `DllMain`
  `False`, und das Laden scheitert (wie in Delphi); Exit-Prozeduren laufen
  vorher. Ein Laufzeitfehler beim Laden beendet den Host wie sonst.
- `{$APPTYPE}` und `{$ICON}` sind in einer Bibliothek ohne Wirkung;
  `{$MANIFEST}` legt das Manifest unter `RT_MANIFEST` mit ID 2
  (`ISOLATIONAWARE_MANIFEST_RESOURCE_ID`) statt 1 ab. `{$R}` wie bisher.
- `{$M}`: In einer Bibliothek wirken nur `heapmin`/`heapmax`; die
  Stapelgröße bestimmt die `.exe` des Hosts (Windows liest
  `SizeOfStackReserve` nur dort). Ohne Fehler, nur Doku.

#### 2. Datenadressen im IR (Voraussetzung für `.reloc`)

Eine verschiebbare DLL braucht zu jeder absoluten Adresse eine Relocation.
Heute sind Datenadressen ab `ir.Lower` gewöhnliche Zahlen (Ausgangslage);
das wird zuerst umgebaut, getrennt committet und mit allen Tests auf allen
Zielen geprüft, bevor die DLL dazukommt.

- **Neuer IR-Ausdruck** `ir.DataAddr{Off, Wide}`: Adresse im Datensegment
  bzw. BSS als Versatz ab `DataBase`. Ihn liefern alle Stellen, die heute
  eine absolute Adresse als Konstante erzeugen (`alloc`, `stringAddr`,
  `PChar`-/`PWideChar`-Literale, `vmtAddr`, `roEnd` in der Schreibprüfung,
  globale Variablen in `Addr`, `RtPos`, `RtNames`, `_HeapBase` falls
  konstant). `addrConst` bleibt nur für Größen und Versätze.
- **Faltung:** `Simplify`, `indexOffset` und die Konstantenfaltung machen
  aus `DataAddr ± c` wieder `DataAddr{Off ± c}`, aber nie eine Zahl;
  `DataAddr − DataAddr` darf zur Zahl werden.
- **Daten:** `Module.DataPtrs` listet die Stellen im Datensegment, an denen
  eine Datenadresse steht (`putAddr` mit Adresse: Literal-Zeiger,
  VMT-Zeiger in typisierten Konstanten, Zeiger in typisierten Konstanten),
  getrennt von Größen (Kopf der VMT) und wie bisher neben `CodeRefs`.
- **Backends:** `codegen` (WASM) setzt `DataAddr` als Konstante ein wie
  bisher. `x86` adressiert Daten als `[dataSym+off]` mit `Abs32`-Relocation
  auf `.data` (statt `Abs(…)` ohne Symbol), auch `_RtPos` und die
  Stapelgrenze. `amd64` nimmt RIP-relative Operanden bzw. `lea` nur noch für
  `DataAddr`; die Erkennung am Wertebereich (`dataAddr`) entfällt, damit
  eine `Int64`-Konstante nie als Adresse verschoben wird. `DataPtrs` werden
  `Abs32`/`Abs64` in `.data`.
- **Prüfung, dass nichts fehlt:** ein Go-Test linkt Programme und die
  Test-DLL an zwei verschiedenen Basen und verlangt, dass sich die Abbilder
  genau an den Stellen der `.reloc` unterscheiden, und zwar um die
  Differenz der Basen.

#### 3. PE-Datei (`pe`, `obj`)

- **Relocations:** `pe.Write` erzeugt `.reloc` aus allen `obj.Abs32`
  (`IMAGE_REL_BASED_HIGHLOW`) und `obj.Abs64` (`DIR64`), nach Abschnitt 2
  auch für alle Datenadressen, seitenweise gruppiert, und trägt das
  Verzeichnis `IMAGE_DIRECTORY_ENTRY_BASERELOC` ein. Für `.exe` bleibt es
  vorerst bei fester Basis ohne `.reloc` (ASLR wäre damit später nur noch
  ein Schalter).
- **DLL-Kopf:** `IMAGE_FILE_DLL`, Wunschbasis `0x10000000` (`win32`) bzw.
  `0x180000000` (`win64`), `DllCharacteristics` ohne `DYNAMICBASE`
  (die Wunschbasis gilt, wenn frei, sonst verschiebt Windows), Einsprung
  `DllMain`.
- **Export-Verzeichnis** (`IMAGE_DIRECTORY_ENTRY_EXPORT`, in `.rdata`):
  DLL-Name, Ordinalbasis = kleinste Nummer, Adresstabelle (Lücken 0),
  Namenstabelle byteweise aufsteigend sortiert (der Loader sucht binär),
  Ordinaltabelle. Ein weitergereichtes `external` wird ein **Forwarder**
  (Eintrag zeigt auf den String `"KERNEL32.GetTickCount"` im
  Export-Verzeichnis), ohne eigenen Code und ohne Import.
- **`win64` ohne absolute 32-Bit-Adressen im Code:** Eine DLL liegt unter
  64-Bit-Windows meist über 4 GB. Für Bibliotheken ist `Mem.Abs`
  (`[idx*s+A]`, Etappe 40) aus, und Sprungtabellen nehmen die Form mit
  `lea` (Etappe 45); `pe.Write` lehnt `Abs32` in einer PE32+-DLL ab.
  Unter `win32` bleiben absolute Adressen (mit `HIGHLOW`-Relocations).

#### 4. `DllMain` und die Laufzeit als Gast

- Der Compiler erzeugt `DllMain(hinstDLL, fdwReason, lpvReserved):
  LongBool` mit `stdcall` als Einsprung:
  - `DLL_PROCESS_ATTACH`: `HInstance := hinstDLL`, `IsLibrary := True`,
    `DisableThreadLibraryCalls`, Stapelgrenze aus dem TEB (unten),
    Initialisierung der System-Unit im Bibliotheksmodus, der Units und
    des Hauptblocks; Ergebnis `ExitCode = 0`.
  - `DLL_PROCESS_DETACH`: Exit-Prozeduren, Dateien leeren. Bei
    `lpvReserved <> nil` (Prozess endet) dasselbe, aber ohne Freigaben.
  - andere Gründe: `True`.
- **Rücksprung bei `Halt` während des Ladens** (wie `InitContext` in
  Delphi): `DllMain` sichert vor der Initialisierung `esp`/`ebp` bzw.
  `rsp`/`rbp` und die gesicherten Register (`ebx`/`esi`/`edi`; unter
  `win64` `rbx`/`rsi`/`rdi`/`r12`–`r15` und `xmm6`–`xmm15`) in einem
  Bereich der Laufzeit (`_InitContext`). Ist der gesetzt, endet
  `Terminate` nach Exit-Kette und `_Done` nicht mit `ExitProcess`, sondern
  über eine Hilfsroutine des Codegenerators (`runtime.go` in `x86`/`amd64`),
  die den Kontext lädt und in `DllMain` hinter den Aufruf der
  Initialisierung springt; `DllMain` liefert dann `ExitCode = 0`. Nach dem
  Laden wird `_InitContext` gelöscht; `Halt` in einem Export beendet den
  Host. Unter `win64` braucht der Sprung kein Abwickeln (keine Ausnahmen
  in TPWA). Laufzeitfehler beim Laden gehen nicht diesen Weg, sie beenden
  den Host. Unter `wasip1` bleibt `Halt` in `_initialize` bei `proc_exit`
  (Unterschied dokumentieren).
- **System-Unit im Bibliotheksmodus** (`IsLibrary`, neue Variable wie in
  Delphi, unter `wasip1` in Bibliotheken ebenfalls `True`):
  - kein `SetUnhandledExceptionFilter` (gehört dem Host). Der Vectored
    Exception Handler bleibt; er nimmt wie heute nur Ausnahmen mit
    `ExceptionAddress` im eigenen `.text` (unter Windows 2000 gibt es ihn
    nicht; Hardware-Fehler in der DLL sind dort Sache des Hosts, Doku).
  - Codepage und VT-Modus der Konsole nicht umstellen;
    `SetThreadStackGuarantee` nicht aufrufen (fremder Thread).
  - Meldung eines Laufzeitfehlers wie heute über `IsGui` (Subsystem der
    `.exe` des Hosts): Konsole bei Konsolen-Hosts, sonst `MessageBoxW` über
    das dynamisch geladene `user32` (`ShowError`). Ebenso entscheidet
    `IsGui` wie heute, ob `Input`/`Output` offen sind.
  - Heap: ohne `{$M}` 16 MB Reserve statt 256 MB (`win32`) bzw. 4 GB
    (`win64`), damit mehrere Bibliotheken im Adressraum eines
    32-Bit-Hosts Platz haben; `{$M}` wirkt wie bei Programmen.
- **`HInstance`** ist die DLL, `ParamStr(0)` weiter das Programm des Hosts
  (wie Delphi).

#### 5. Hülle je Export

Für jede exportierte Routine erzeugt der Codegenerator eine Hülle; die
Exporttabelle zeigt auf sie:

- **Stapelgrenze aus dem TEB** des aufrufenden Threads:
  `DeallocationStack` (`fs:[0xE0C]` bzw. `gs:[0x1478]`) plus Reserve wie
  `stackMargin`; der alte Wert der globalen Grenze wird gesichert und beim
  Rücksprung wiederhergestellt (Rückrufe in die DLL aus derselben DLL
  heraus bleiben richtig). `GetCurrentThreadStackLimits` gibt es erst ab
  Windows 8.
- **Gleitkomma-Steuerung:** `MXCSR` sichern und auf die TPWA-Vorgabe
  (`$1F80`) setzen, unter `win32` zusätzlich das Steuerwort der x87-Einheit
  (für `Int64`/`Comp` ↔ `Double`); beim Rücksprung wiederherstellen.
  Manche Hosts schalten Gleitkomma-Ausnahmen scharf.
- **Konvention:** Die interne Konvention unter `win32` ist schon wie
  `stdcall`, und Routinen mit `stdcall`/`cdecl` nehmen `Single` bereits mit
  4 Byte (`x86/gen.go`). Die Hülle legt die Argumente für den Aufruf der
  Routine neu ab; umzuwandeln sind nur `Single`/`Comp` bei Routinen ohne
  Direktive und `Boolean` (normalisieren wie in Etappe 29). Ergebnis
  zurück, `ret n` bzw. bei `cdecl` `ret`. Unter `win64` gibt es nur die
  Windows-Konvention; die Hülle macht dort nur Stapelgrenze, `MXCSR` und
  `Boolean`.
- Die Hüllen sind Routinen der Laufzeit für die Stellen (`PosID` 0), mit
  Unwind-Daten unter `win64`; ein Fehler in der Hülle selbst ist nicht
  möglich.
- **Rückrufe aus der DLL** (prozedurale Werte, die Windows oder der Host
  später aufruft, etwa Fensterprozeduren) laufen ohne Hülle, mit der
  Stapelgrenze und dem `MXCSR` des letzten Exports bzw. von `DllMain`.
  Das ist richtig, solange sie im selben Thread innerhalb eines Exports
  oder des Ladens laufen; sonst nur Doku (wie die fehlende Threadsicherheit).

#### 6. `{$E}` / `{$EXTENSION}`

- `{$E ext}` bzw. `{$EXTENSION ext}` legt die Endung der Ausgabedatei fest
  (z. B. `{$E cpl}` für ein Systemsteuerungsmodul, `{$E ocx}`). Mit oder
  ohne Punkt; Anführungszeichen wie bei `{$R}`. Nur im Hauptprogramm bzw.
  in der Hauptdatei der Bibliothek wirksam, in Units ohne Wirkung; die
  letzte Angabe gilt.
- `{$E+}`/`{$E-}` bleiben der Schalter aus TP (8087-Emulation, ohne
  Wirkung), wie `{$R+}`/`{$R-}` neben `{$R datei}`.
- Ungültig (leer, Pfadtrenner, `..`, Zeichen, die Windows in Dateinamen
  nicht erlaubt): Error 14 („Invalid file name“).
- Wirkung: `compiler.Result.Extension` (`.wasm`, `.exe`, `.dll` oder der
  Wert aus `{$E}`); `pascal build` nimmt sie für den Namen ohne `-o`, `-o`
  hat Vorrang. `pascal serve` liefert sie im neuen Feld `"extension"`.
  Unter allen Zielen erlaubt (auch `wasip1`).
- CLI: `-o name.dll` ohne `-target` ergibt `win32` (wie `.exe`). Die
  Endung von `-o` bestimmt nur das Ziel, nicht die Art der Datei: `-o x.dll`
  bei einem `program` schreibt eine `.exe` unter diesem Namen (wie Delphi
  mit `{$E dll}`); andere Endungen (`.cpl`, `.ocx`) ohne `-target` lassen
  das Ziel wie heute bei `wasip1`.

#### Nicht in dieser Etappe

Sperre für Aufrufe aus mehreren Threads, Rückgabe von Laufzeitfehlern an
den Aufrufer, exportierte Variablen, Export nur über Ordinalzahl
(`name ''`), ASLR für `.exe`, `DllProc` aus Delphi
(`DLL_THREAD_ATTACH` an das Programm weiterreichen), Hüllen für Rückrufe
aus der DLL.

#### Tests

- Alle bisherigen Tests auf allen Zielen grün, auch mit `-noopt`, nach
  Abschnitt 2 und am Ende der Etappe. `.wasm` und `win32`-`.exe`
  byte-gleich zu Etappe 45 (keine `.reloc`); `win64`-`.exe` dürfen dort
  abweichen, wo `dataAddr` bisher eine Zahl als Adresse genommen hat
  (Unterschiede ansehen, `testdata/win64/size.golden`).
- Abbilder an zwei Basen unterscheiden sich genau an den Stellen der
  `.reloc` (Abschnitt 2), für Programme und die Test-DLL, `-noopt` und
  ohne.
- `pe`: `.reloc` (Seitengruppen, Füllung auf 4 Byte, `HIGHLOW`/`DIR64`),
  Export-Verzeichnis (Sortierung, Lücken, Forwarder), DLL-Kopf; `Abs32` in
  PE32+-DLL wird abgelehnt.
- `check`: `index` (Bereich → 76, doppelt → 918, ohne `index` aufgefüllt),
  `name` und `index` in beiden Reihenfolgen, Exportnamen mit `_` unter
  Windows erlaubt, unter `wasip1` 916; `{$E}`-Formen und Error 14.
- `testdata/windows/dll` (je `win32` und `win64`; Ausführung wie die
  übrigen Windows-Tests):
  - `mathe.pas` (Bibliothek mit `Integer`, `Int64`, `Double`, `Single`,
    `Boolean`, `PChar`, `var`-Parameter, `cdecl`-Routine, Export über
    `index`, Forwarder auf `kernel32.GetTickCount`, Hauptblock mit
    Ausgabe, Exit-Prozedur mit Ausgabe beim Entladen).
  - `host_statisch.pas` (`external 'mathe.dll'`), `host_dynamisch.pas`
    (`LoadLibraryW`, `GetProcAddress` über Namen und Ordinalzahl,
    prozedurale Typen mit `stdcall`/`cdecl`, `FreeLibrary`).
  - **Verschieben:** Ein Host reserviert vor `LoadLibraryW` die
    Wunschbasis der DLL mit `VirtualAlloc`; Ergebnisse gleich.
  - **Laden scheitert:** Bibliothek mit `Halt(3)` im Hauptblock und eine
    mit `Halt(3)` tief in einem Aufruf aus der Initialisierung einer Unit
    (Registervariablen im Host belegt) → `LoadLibraryW` liefert 0,
    Exit-Prozeduren liefen, der Host läuft mit seinen Werten weiter.
  - **Laufzeitfehler:** Division durch 0 und Zugriffsverletzung in einer
    exportierten Routine → Meldung mit Datei/Zeile der Bibliothek,
    Exit-Code des Hosts 200 bzw. 216.
  - **Fremder Thread:** Host übergibt eine rekursive Export-Routine der DLL
    (über `GetProcAddress`) direkt an `CreateThread` mit kleinem Stack,
    damit im neuen Thread kein Code des Hosts mit dessen Stapelgrenze
    läuft → 202 an der Deklaration, nicht vorher und nicht gar nicht.
  - **Gleitkomma:** Host schaltet über `MXCSR`/`fldcw` Ausnahmen scharf,
    Routine der DLL rechnet mit Überlauf und Ungenauigkeit → kein Abbruch,
    danach hat der Host seine Einstellung zurück.
  - `win64` zusätzlich aus einem Go-Test über `syscall.NewLazyDLL`
    (Aufrufe, `Double`, Ordinalzahl), nur unter Windows.
  - Eine `.cpl`-Datei über `{$E cpl}` (nur Dateiname prüfen).
- `pascal serve`: Feld `"extension"`; CLI: `-o x.dll`.

#### Doku

`docs/language.md` (Abschnitt Bibliotheken: Windows-DLLs, Typen an der
Grenze je Ziel, `index`, `DllMain`, Hauptblock und `ExitCode`,
Laufzeitfehler beenden den Host, nicht threadsicher, Rückrufe ohne Hülle,
Heap, `{$M}` ohne Stapelgröße, `Halt` beim Laden unter Windows und
`wasip1`; `{$E}`; Fehler 918), `docs/abweichungen.md`, README (CLI),
PLAN.md „Architektur“ (`ir.DataAddr`, `.reloc`, Exporte), CLAUDE.md
(Typabbildung/Pipeline: Datenadressen symbolisch), CHANGELOG.

**Fertig, wenn:** dieselbe Bibliothek unter `win32` und `win64` als DLL
übersetzt, aus TPWA-Programmen statisch und dynamisch geladen werden kann
(auch verschoben), alle oben genannten Fälle das beschriebene Verhalten
zeigen, `{$E}` wirkt und alle Tests auf allen Zielen grün sind.

## Arbeitsregeln für Claude Code

- **Eine Etappe nach der anderen.** Am Ende jeder Etappe: Tests grün, `go vet` sauber, `gofmt` angewendet, Commit mit aussagekräftiger Nachricht, kurzer Bericht (was geht, was fehlt, offene Fragen). Dann auf Freigabe warten.
- **Tests zuerst denken.** Jede neue Sprachfunktion bekommt mindestens ein Pascal-Testprogramm in `testdata/` mit erwarteter Ausgabe. Golden-Files nur mit `-update` neu schreiben und die Diffs prüfen.
- **Abhängigkeiten:** nur Go-Standardbibliothek im Paket `compiler`; wazero nur in `runner` und `cmd`, `golang.org/x/sys` nur in `cmd/pascal` (seit Etappe 44). Nichts weiteres ohne Rückfrage.
- **WASM-Tauglichkeit des Compilers:** kein `os/exec`, keine cgo-Abhängigkeiten, Dateizugriff im Compiler nur über ein `fs.FS`-artiges Interface, damit Quelltexte aus dem Speicher kommen können. Beide `GOOS=js`- und `GOOS=wasip1`-Builds in jedem Test-Lauf prüfen.
- **Fehlermeldungen:** Format `datei.pas(zeile,spalte): Error NN: Text`, angelehnt an TP. Abbruch beim ersten Fehler.
- **Codegenerator mit CFG und auslagerbaren Variablen:** IR immer als CFG (Dispatch-Schleife für `goto`); jede Variable muss sich wahlweise in den Frame auslagern lassen (Static Links, `@x`, `var`-Parameter; geprüft mit `TestForceFrame`). Bis Etappe 20 verlangte das auch der Scheduler.
- **Keine eigenmächtigen Erweiterungen** des Sprachumfangs. Im Zweifel das Verhalten von TP 6.0 nachbilden und Abweichungen in `docs/abweichungen.md` festhalten.
- **Keine Raterei bei TP-Verhalten:** Wenn das genaue Verhalten unklar ist (Ausgabeformat, Randfälle), eine plausible Annahme treffen, im Code mit `// TP-ANNAHME:` markieren und im Bericht nennen.
- **Laufzeit in Pascal bevorzugen.** Neue Laufzeitfunktionen zuerst in `rtl/*.pas` schreiben; nur wenn das nicht geht, als Intrinsic in Go/WASM.
- **Sprache im Code** (seit Nov 28, 2026): Bezeichner englisch, im Go-Code wie in `rtl/*.pas`; Kommentare und Doku bleiben deutsch. Ausgenommen sind die Pascal-Testprogramme in `testdata/`; öffentliche Namen der Units sind ohnehin die englischen TP-Namen.
- **RTL ohne Dopplungen:** Was mehrere Units brauchen, steht einmal in `rtl/system.pas` im Interface (Name mit `_`, für Programme nicht gedacht). Kein `{$I}` für gemeinsamen Code: Eingebundener Code wird je Unit erneut übersetzt; werden mehrere Kopien benutzt, stehen sie alle im Modul.
- **`PLAN.md`, `docs/etappen.md` und `docs/abweichungen.md` pflegen:** Entscheidungen kurz festhalten; eine erledigte Etappe mit ✅ und Erledigt-Notiz nach `docs/etappen.md` verschieben und in `PLAN.md` nur eine Zeile in die Übersichtstabelle setzen. Verweise im Code lauten dann `docs/etappen.md, Etappe N`.
