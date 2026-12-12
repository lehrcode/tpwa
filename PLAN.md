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

**Weggelassen:** `Graph` (BGI), `Printer`, `Overlay`, `Turbo3`, `Graph3`, `inline(...)`, `external` ohne Modulname und `.OBJ`-Linking (`external 'modul'` gibt es seit Etappe 17), `interrupt`-Prozeduren, `absolute` mit festen Adressen (auf Variablen gibt es seit Etappe 46), `Mem[]`, `Port[]`, `Intr`/`MsDos` und aus `Dos` alles außer Datum, Uhrzeit, `ParamStr`/`ParamCount` und (seit Etappe 15) den Routinen für Attribute, Dateizeit, Suche, Pfade und Umgebung sowie (seit Etappe 42) `DiskFree`, `DiskSize`, `Exec` und `DosExitCode` unter Windows und `SwapVectors` ohne Wirkung; die in TP 5.0 neuen `GetCBreak`, `SetCBreak`, `GetVerify` und `SetVerify` fehlen ebenfalls. `Sound`/`NoSound` werden zu Nicht-Operationen. Aus Crt entfallen WhereX, WhereY und Window (GotoXY nach Rückfrage nachgereicht, über ANSI; `TextMode` setzt seit Etappe 43 nur die Größe des Terminals über ANSI); ReadKey und KeyPressed lesen seit Etappe 44 einzelne Tasten aus einer Tastatur-Datei (`KEYBOARD_IN`) bzw. unter Windows aus der Konsole, Sondertasten nur dort. Es gibt keinen Schatten-Bildschirm und kein Cursor-Tracking. Die alte Windows-Konsole ohne ANSI-Unterstützung wird nicht unterstützt. Aus TP 6.0 fehlen (seit Etappe 22a als bewusste Abweichung) die Direktiven `far`, `near` und `assembler`, die `asm`-Anweisung (alle Error 902) und Turbo Vision.

**Direktiven:** Unterstützt werden `{$I datei}` (auch `{$INCLUDE datei}` wie Delphi, seit Etappe 30), `{$I-}`/`{$I+}` mit `IOResult`, `{$V-}`/`{$V+}` (seit Etappe 22a), `{$APPTYPE CONSOLE|GUI}` (wie Delphi, seit Etappe 23), die Ressourcen-Direktiven `{$R datei}`/`{$RESOURCE datei}`, `{$ICON datei}` und `{$MANIFEST datei}` (nur unter Windows, unter `wasip1` übergangen; seit Etappe 30) sowie `{$DEFINE}`, `{$UNDEF}`, `{$IFDEF}`, `{$IFNDEF}`, `{$IFOPT}`, `{$ELSE}` und `{$ENDIF}` (`{$UNDEF}` und `{$IFOPT}` seit Etappe 1, weil TP 4.0 sie kennt). `{$M stack}`, `{$M stack,heapmax}` (wie Free Pascal) und `{$M stack,heapmin,heapmax}` (wie TP) werden ganz ausgewertet (seit Etappe 32, siehe Größengrenzen). Die Schalter `{$O}` (Optimierung), `{$D}` (Zeilennummern) und `{$R}` (Bereichsprüfung) wirken seit Etappe 41 für das ganze Programm, `{$T}` (typisierter `@`-Operator) seit Etappe 48 je Programm oder Unit. Alle anderen werden ignoriert, auch `{$A-}` (TP 5.0; Records und Arrays sind immer natürlich ausgerichtet), aber für `{$IFOPT}` mitgeführt. Boolesche Ausdrücke werden immer mit Kurzschlussauswertung berechnet (entspricht `{$B-}`). Die vollständige Liste der Direktiven, Schalter und vordefinierten Symbole steht in [docs/language.md](docs/language.md#direktiven).

**Reservierte Wörter:** die von TP 4.0, zusätzlich immer `object`, `constructor`, `destructor` und `inherited` für Objekte im Stil von TP 5.5/6.0 (seit Etappe 22); ihre Verwendung als Bezeichner ist ein Compilerfehler. `virtual`, `private` und `public` sind Standarddirektiven, `Self`, `Fail` und `TypeOf` vordefinierte Bezeichner. Alle anderen später eingeführten Schlüsselwörter (etwa `asm` oder `library`) bleiben normale Bezeichner.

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
| `Low`, `High` | TP 7 | Für Ordinaltypen und deren Variablen, Arrays (Indexgrenzen) und Strings (`Low` = 0, `High` = deklarierte Maximallänge in Bytes). Zur Übersetzungszeit bekannt, außer `High` offener Array- und String-Parameter. |
| `const`-Parameter | TP 7 | Im Rumpf schreibgeschützt. Records, Arrays, Strings und Mengen werden per Adresse übergeben, ohne Kopie; Skalare per Wert. |
| Offene Array-Parameter | TP 7 | `array of T` als Wert-, `var`- und `const`-Parameter; `High(A)` und `SizeOf(A)` zur Laufzeit; Zeichenkettenkonstanten an `array of Char` und (eigene Erweiterung) `array of WideChar` (Etappe 46). |
| Offene String-Parameter, `OpenString` | TP 7 | `var S: string` nimmt jede String-Variable mit ihrer Maximallänge (`High(S)`), immer an, ohne `{$P+}` (Etappe 47). |
| Typisierter `@`-Operator `{$T+}`, `@@P` | TP 7 | `@X` ist mit `{$T+}` ein `^T` statt ein `Pointer`, je Programm oder Unit; `@@P` ist die Adresse einer Prozedurvariable (Etappe 48). |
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
| `QWord` | Free Pascal, Delphi | 64 Bit ohne Vorzeichen; Hexkonstanten ab `$8000000000000000` gelten daneben ohne Vorzeichen; `case` auch mit `Int64` (Etappe 35). |
| `Integer`, `Cardinal` plattformabhängig | TPWA | Auf 32-Bit-Zielen `LongInt`/`LongWord`, unter `win64` `Int64`/`QWord` (anders als Delphi); `Cardinal` für Größen und Längen (`SizeOf`, `Ofs`, `MemAvail`, `MaxAvail`, `Strings`, `WideStrUtils`), ersetzt `USize` (Etappe 35). |
| `MSWINDOWS`, zeigergroße Typen der Unit `Windows` | Delphi, Free Pascal | `UINT_PTR`, `ULONG_PTR`, `SIZE_T`, `INT_PTR`, `LONG_PTR`, `GetWindowLongPtrW`/`SetWindowLongPtrW` (Etappe 35). |
| `PChar`, erweiterte Syntax, Unit `Strings` | TP 7 | Nullterminierte Strings: Literale und null-basierte `Char`-Arrays an `PChar`, `P[I]`, `P ± N`, `P - Q`, `Write`; Literale sind schreibgeschützt (Etappe 19). |
| Initialisierte globale Variablen | Delphi | `var A: Integer = 5;` im Datensegment, beschreibbar (Etappe 19). |
| Initialisierte lokale Variablen | eigene Erweiterung | wie global, aber bei jedem Aufruf neu gesetzt (Etappe 19). |
| `public` | TP 7 | Abschnitte `private` und `public` beliebig oft im Objekttyp (Etappe 22). |
| `for … in` | Delphi 2005 | Über Arrays (alle Elemente in Indexreihenfolge), Strings (Bytes als `Char`, mit `WideChar`-Laufvariable die UTF-8-Zeichen – eigene Erweiterung, Etappe 14) und Mengen (enthaltene Elemente aufsteigend). Die Schleifenvariable ist im Rumpf schreibgeschützt. Keine Enumeratoren, da es keine Klassen gibt. |

Bewusst nicht aufgenommen: Standardwerte für Parameter, `array of const`, `Slice` und dynamische Arrays.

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
    Wasm []byte // wasip1
    Exe  []byte // win32, win64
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
runner/             Öffentliche API: Run, Options, Keyboard; wazero-Host, Dateisystem, Tastatur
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

Neunundvierzig Etappen (0 bis 48). Jede endet mit grünen Tests und einem Commit; die nächste beginnt erst danach. Nach jeder Etappe kurz berichten und auf Freigabe warten.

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
| 31 | Bibliotheken mit `library` und `exports` (in Etappe 46 entfernt) | 0.10.0 |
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
| 46 | `library`/`exports` entfernt, `absolute` auf Variablen, offene Array-Parameter | unveröffentlicht |
| 47 | Offene String-Parameter (`OpenString`, `var S: string`) | unveröffentlicht |
| 48 | Typisierter `@`-Operator `{$T+}`, `@@P` | unveröffentlicht |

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
  rücken ans Ende (Etappe 31, in Etappe 46 wieder entfernt).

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
- Ziel `linux-amd64` (ELF) wäre später mit demselben
  `amd64`-Codegenerator möglich, ist aber nicht geplant.

## Etappe 49: Zeiger, Objekte und Heap, Angleichung an TP 7.0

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

**Reihenfolge:** die Abschnitte nacheinander, je ein Commit mit grünen Tests.
Abschnitt 2 vor 4, weil erst das genullte VMT-Feld Runtime error 210
verlässlich macht. Abschnitt 7 zuletzt, weil er viele `*.err` ändert; neue
Fehlertests der Abschnitte 1 bis 6 tragen gleich die Nummer von TP.

**Grundlage:** „Turbo Pascal 7.0 Language Guide“, S. 39 (Zuweisung
initialisiert kein Objekt), S. 75 (`@` auf Methoden), S. 82 (Zuweisung eines
Nachfahren), S. 110 (Objekte als `var`-Parameter), S. 222–224 (Layout, VMT),
dazu die Messungen am echten TP 7.0 (Dez 12, 2026) in
[docs/etappen.md](docs/etappen.md#messungen-am-echten-tp-70-dez-12-2026).

**Abgrenzung zu den Arbeitsregeln:** Nur Abschnitt 1 ist eine bewusste
Erweiterung über TP 7.0 hinaus. Sie kommt in die Tabelle der Erweiterungen
in PLAN.md, mit Herkunft Delphi bzw. Go.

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
hinter dem Text bleiben, ebenso die Spalte. Referenz sind 298 Einzelfälle in
[testdata/etappe49/tp70_fehler.tsv](testdata/etappe49/tp70_fehler.tsv)
(Nummer von TP, Nummer von TPWA heute, Programm); 199 stimmen schon.

**Compilerfehler, die sich ändern:**

| TP 7.0 | Bisher | Fall |
| --- | --- | --- |
| 2 Identifier expected | 12, 17 | `^5` als Typ; `{$IFDEF}` ohne Symbol |
| 3 Unknown identifier | 86 | Zahl als Ziel (`5 := 1`) |
| 7 Error in integer constant | 76 | Ganzzahl über `High(QWord)` |
| 12 Type identifier expected | 21 | `OpenString` als Funktionsergebnis oder Elementtyp eines offenen Arrays |
| 17 Invalid compiler directive | 917 | `{$T}` nach dem Deklarationsteil |
| 19 Undefined type in pointer definition | 21 | `^OpenString` |
| 20 Variable identifier expected | 26, 83, 143, 21 | `P := 5` an eine Prozedurvariable, `Assigned(5)`; `@5`, `@Konstante`; `@WriteLn`, `P := WriteLn`; `SizeOf(OpenString)` |
| 21 Error in type | 148 | anonymer Objekttyp (148 bleibt für lokale Typdeklarationen) |
| 24 File components may not be files or objects | 63 | `file of Text`, `file of file` |
| 26 Type mismatch | 41 | Operanden passen nicht zueinander: `I = B`, `I + B`, `S + I`, `B and I`, `'a' in ZahlenMenge`, Zeiger verschiedener Typen. 41 bleibt, wenn es den Operator für den Typ nicht gibt: `S - S`, `B + B`, `not R` |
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

### Doku

- `docs/language.md`: „Automatische Dereferenzierung“ (bei Zeigern und bei
  Objekten), Zuweisung und Parameter bei Objekten (Regeln aus Abschnitt 2),
  `@Typ.Methode` und verschachtelte Routinen (mit dem Hinweis zum Aufruf),
  Objekte ohne Konstruktor (Error 913 streichen), `HeapError` mit Beispiel
  (aus der Liste „Nicht vorhanden“ streichen), `GetMem`/`FreeMem` mit Größe 0,
  `Val`; die Tabellen der Compiler- und Laufzeitfehler nach Abschnitt 7.
- `docs/abweichungen.md`: Einträge zu Zuweisung, Konstruktor, `@`,
  `GetMem(P, 0)`, Zahlen lesen, Textdateien, Fehlernummern und Meldung
  ersetzen bzw. streichen; automatische Dereferenzierung und `with P do` als
  Erweiterung; `HeapError = nil` und der Typ von `Size` als Abweichung. Die
  erledigten `// TP-ANNAHME` im Code entfernen.
- `PLAN.md`: Übersichtstabelle (Etappe 49), Tabelle der Erweiterungen
  (automatische Dereferenzierung: Go/Delphi).
- `CLAUDE.md`: Erweiterungen, Objekte und Laufzeitfehler (Kurzfassung),
  Pipeline-Notiz.
- `README.md` (Umfang, Beispiele mit Fehlernummern), `CHANGELOG.md` (neue
  Nummern als inkompatibel); VS-Code-Extension: prüfen, ob sie Nummern
  auswertet.

**Fertig, wenn:** die Beispiele dieser Etappe unter `wasip1`, `win32` und
`win64` die erwartete Ausgabe liefern, kein Testprogramm aus Abschnitt 2
fremden Speicher oder den Heap beschädigt, alle Fälle aus `tp70_fehler.tsv`
die Nummer von TP ergeben oder als Ausnahme begründet sind, die
Byte-Gleichheit je Abschnitt gilt und alle Tests auf allen Zielen grün sind,
auch mit `-noopt`.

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
