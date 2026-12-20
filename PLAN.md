# Projektplan Turbo Pascal WebAssembly (TPWA): Turbo-Pascal-7.0-Compiler nach WASM und Windows in Go

Nov 24, 2026 · @Christian Winkler

## Ziel und Rahmenbedingungen

Wir bauen in Go **Turbo Pascal WebAssembly** (kurz **TPWA**), einen Compiler, der Turbo-Pascal-7.0-Quelltext (mit Erweiterungen aus Delphi) nach WebAssembly (`wasip1`) und Windows (`win32`, `win64`) übersetzt. Modulpfad: `github.com/lehrcode/tpwa`; die CLI heißt `pascal`. Der Compiler läuft nativ; das Paket `compiler` lässt sich auch selbst nach WASM kompilieren (`GOOS=js`/`GOOS=wasip1`). Einen eigenen Interpreter gibt es nicht: `pascal run` kompiliert und führt das Modul sofort in wazero aus.

**Sprachumfang:** Turbo Pascal 7.0 (seit Version 0.14.0; vorher 6.0, bis Etappe 22 5.0, bis Etappe 15 4.0), plus die unten genannten Erweiterungen aus Delphi. Das umfasst Units, Records (auch variante), Aufzählungen, Teilbereiche, Mengen, Zeiger, ShortStrings, typisierte und untypisierte Dateien, verschachtelte Prozeduren, `var`-Parameter, prozedurale Typen und Exit-Prozeduren (seit Etappe 16), Objekte (seit Etappe 22, [docs/language.md](docs/language.md#objekte)) und die Neuerungen von TP 7 (Tabelle unten). Ziel ist weitgehende Quelltext-Kompatibilität, aber keine Binär- und keine Layout-Kompatibilität.

**Bewusste Vereinfachungen:**

- `goto` und `label` werden ab Etappe 8 unterstützt, über eine Dispatch-Schleife (siehe dort). Nicht-lokale Sprünge aus einer Prozedur heraus erlaubt TP ohnehin nicht.
- Das Speicherlayout ist an WASM angepasst, nicht byte-genau wie unter DOS. `SizeOf` liefert die neuen Größen.
- Die Datentypen sind auf WASM abgebildet (siehe Abschnitt Typabbildung). Es gibt keine 16-Bit-Überlaufsemantik.
- Der Compiler bricht beim ersten Fehler ab, wie das Original. Es gibt keine Fehlerkorrektur im Parser.
- Das ganze Programm wird auf einmal kompiliert. Units werden immer aus dem Quelltext übersetzt, ohne `.TPU`-Dateien.
- Optimiert wird nur maßvoll: Routinen, die das Programm nicht erreicht, kommen nicht ins Modul (Etappe 18); `ir.Simplify` und die nativen Backends optimieren seit den Etappen 33, 34 und 40 (abschaltbar mit `-noopt` bzw. `{$O-}`, Etappe 41). Konstante Ausdrücke werden nur dort ausgewertet, wo die Sprache es verlangt.
- Laufzeitfehler beenden das Programm mit `Runtime error NNN at datei.pas(zeile) in Prozedur`, also mit Quelltextposition statt Adresse (siehe Abschnitt Laufzeitfehler mit Zeilennummern).

**Weggelassen:** `Graph` (BGI), `Printer`, `Overlay`, `Turbo3`, `Graph3`, `inline(...)`, `external` ohne Modulname und `.OBJ`-Linking (`external 'modul'` gibt es seit Etappe 17), `interrupt`-Prozeduren, `absolute` mit festen Adressen (auf Variablen gibt es seit Etappe 46), `Mem[]`, `Port[]`, `Intr`/`MsDos` und aus `Dos` alles außer Datum, Uhrzeit, `ParamStr`/`ParamCount` und (seit Etappe 15) den Routinen für Attribute, Dateizeit, Suche, Pfade und Umgebung sowie (seit Etappe 42) `DiskFree`, `DiskSize`, `Exec` und `DosExitCode` unter Windows und `SwapVectors` ohne Wirkung; die in TP 5.0 neuen `GetCBreak`, `SetCBreak`, `GetVerify` und `SetVerify` fehlen ebenfalls. `Sound`/`NoSound` werden zu Nicht-Operationen. Aus Crt entfallen WhereX, WhereY und Window (GotoXY nach Rückfrage nachgereicht, über ANSI; `TextMode` setzt seit Etappe 43 nur die Größe des Terminals über ANSI); ReadKey und KeyPressed lesen seit Etappe 44 einzelne Tasten aus einer Tastatur-Datei (`KEYBOARD_IN`) bzw. unter Windows aus der Konsole, Sondertasten nur dort. Es gibt keinen Schatten-Bildschirm und kein Cursor-Tracking. Die alte Windows-Konsole ohne ANSI-Unterstützung wird nicht unterstützt. Ebenfalls bewusst nicht enthalten sind die Direktiven `far`, `near` und `assembler`, die `asm`-Anweisung (alle Error 902), Turbo Vision und aus TP 7 dynamische Methoden (`virtual N`), die Überlaufprüfung `{$Q+}` und `ByteBool`/`WordBool`.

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

**Neuerungen von TP 7:** Sie gehören seit Version 0.14.0 zum Sprachumfang und kamen einzeln dazu, als noch frühere Versionen der Maßstab waren. `Break`, `Continue`, `Low`, `High` und `Assigned` sind wie im Original vordefinierte Bezeichner.

| Sprachmittel | Regeln |
| --- | --- |
| `Break`, `Continue` | Nur innerhalb von `for`, `while`, `repeat` und `for … in`; sonst Compilerfehler. |
| `Low`, `High` | Für Ordinaltypen und deren Variablen, Arrays (Indexgrenzen) und Strings (`Low` = 0, `High` = deklarierte Maximallänge in Bytes). Zur Übersetzungszeit bekannt, außer `High` offener Array- und String-Parameter. |
| `const`-Parameter | Im Rumpf schreibgeschützt. Records, Arrays, Strings und Mengen werden per Adresse übergeben, ohne Kopie; Skalare per Wert. |
| Offene Array-Parameter | `array of T` als Wert-, `var`- und `const`-Parameter; `High(A)` und `SizeOf(A)` zur Laufzeit; Zeichenkettenkonstanten an `array of Char` und (eigene Erweiterung) `array of WideChar` (Etappe 46). |
| Offene String-Parameter, `OpenString` | `var S: string` nimmt jede String-Variable mit ihrer Maximallänge (`High(S)`), immer an, ohne `{$P+}` (Etappe 47). |
| Typisierter `@`-Operator `{$T+}`, `@@P` | `@X` ist mit `{$T+}` ein `^T` statt ein `Pointer`, je Programm oder Unit; `@@P` ist die Adresse einer Prozedurvariable (Etappe 48). |
| `Assigned` | Zeiger oder Prozedurvariable ungleich `nil` (Etappe 29). |
| `LongBool` | Wahrheitswert mit 4 Byte, ungleich 0 = `True`, beim Lesen normalisiert; `ByteBool` und `WordBool` fehlen (Etappe 29). |
| `Include`, `Exclude` | Ein Element in eine Mengenvariable aufnehmen bzw. herausnehmen (Etappe 29). |
| `PChar`, erweiterte Syntax, Unit `Strings` | Nullterminierte Strings: Literale und null-basierte `Char`-Arrays an `PChar`, `P[I]`, `P ± N`, `P - Q`, `Write`; Literale sind schreibgeschützt (Etappe 19); `Buf ± N` mit `Char`-Arrays (Etappe 53), `Char`-Arrays als String-Wert und als Wert von `PChar`-Konstanten (Etappe 54). |
| `public` | Abschnitte `private` und `public` beliebig oft im Objekttyp (Etappe 22). |
| Unit `WinDos` | Das Gegenstück zu `Dos` mit `PChar` (TP 7.0), ohne die DOS-Teile, die auch `Dos` weglässt (Etappe 58); seit Etappe 59 die Unit für lange Pfade (`fsPathName` 4095, `fsFileName` 765). |

**Erweiterungen:** Diese Sprachmittel kommen über TP 7.0 hinaus dazu. Keines braucht ein neues reserviertes Wort; `Result` ist ein vordefinierter Bezeichner.

| Erweiterung | Herkunft | Regeln |
| --- | --- | --- |
| `Result` | Delphi | In jeder Funktion implizit deklarierte Variable vom Ergebnistyp. Gleichwertig zur Zuweisung an den Funktionsnamen; beides darf gemischt werden. Eine eigene Deklaration namens `Result` in einer Funktion ist ein Fehler. |
| Schreibgeschützte Konstanten | Delphi, `{$J-}` | Typisierte Konstanten sind immer schreibgeschützt: keine Zuweisung, keine Übergabe als `var`-Parameter, kein `@`. Einen Schalter `{$J+}` gibt es nicht. |
| Automatische Dereferenzierung | Delphi, Go | `P.Feld` und `P.Methode` ohne `^` bei Zeigern auf Records und Objekte, eine Ebene; `with P do` (eigene Erweiterung) (Etappe 49). |
| Funktionsaufruf als Anweisung | TP 7 (`{$X+}`), Delphi | Immer erlaubt, ohne Schalter: Das Ergebnis eigener Funktionen wird verworfen. Wie bei `{$X+}` gilt das nicht für Standardfunktionen der System-Unit. |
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
| `Exit(Wert)` | Delphi 2009 | Ergebnis setzen und Funktion verlassen (Etappe 29). |
| Aufzählungen mit festen Werten | Delphi 6 | `(Rot = 1, Gruen, Blau = 4)` (Etappe 29). |
| `{$R datei}`, `{$INCLUDE datei}`, `HInstance` | Delphi | 32-Bit-`.res`-Dateien in die `.exe` (nur `win32`, `{$R *.res}`); lange Form von `{$I}`; Handle des Programms (nur `win32`) (Etappe 30). |
| `{$ICON datei}`, `{$MANIFEST datei}` | eigene Erweiterung | Programmsymbol (`MAINICON`) aus einer `.ico`-Datei und Anwendungsmanifest, nur `win32` (Etappe 30). |
| `QWord` | Free Pascal, Delphi | 64 Bit ohne Vorzeichen; Hexkonstanten ab `$8000000000000000` gelten daneben ohne Vorzeichen; `case` auch mit `Int64` (Etappe 35). |
| `Integer`, `Cardinal` plattformabhängig | TPWA | Auf 32-Bit-Zielen `LongInt`/`LongWord`, unter `win64` `Int64`/`QWord` (anders als Delphi); `Cardinal` für Größen und Längen (`SizeOf`, `Ofs`, `MemAvail`, `MaxAvail`, `Strings`, `WideStrUtils`), ersetzt `USize` (Etappe 35). |
| `MSWINDOWS`, zeigergroße Typen der Unit `Windows` | Delphi, Free Pascal | `UINT_PTR`, `ULONG_PTR`, `SIZE_T`, `INT_PTR`, `LONG_PTR`, `GetWindowLongPtrW`/`SetWindowLongPtrW` (Etappe 35). |
| Initialisierte globale Variablen | Delphi | `var A: Integer = 5;` im Datensegment, beschreibbar (Etappe 19). |
| Initialisierte lokale Variablen | eigene Erweiterung | wie global, aber bei jedem Aufruf neu gesetzt (Etappe 19). |
| `for … in` | Delphi 2005 | Über Arrays (alle Elemente in Indexreihenfolge), Strings (Bytes als `Char`, mit `WideChar`-Laufvariable die UTF-8-Zeichen – eigene Erweiterung, Etappe 14) und Mengen (enthaltene Elemente aufsteigend). Die Schleifenvariable ist im Rumpf schreibgeschützt. Keine Enumeratoren, da es keine Klassen gibt. |

Bewusst nicht aufgenommen: Standardwerte für Parameter, `array of const`, `Slice` und dynamische Arrays.

**Abweichungen dadurch:**

- TP-4.0-Programme, die typisierte Konstanten verändern (oft als „statische lokale Variable“ benutzt), kompilieren nicht mehr und müssen auf globale Variablen umgestellt werden.
- Ein eigener Bezeichner `Result` innerhalb einer Funktion kollidiert mit dem impliziten; außerhalb von Funktionen bleibt er nutzbar. Eigene Deklarationen namens `Break`, `Continue`, `Low` oder `High` überdecken die eingebauten, wie in TP 7.

## Architektur und Repo-Struktur

Gemeinsames Frontend mit drei Backends: Quelltext → Lexer → Parser → AST → Typprüfung → IR als Kontrollflussgraph → Erreichbarkeitsanalyse → WASM-Codegenerator + Binär-Encoder (`.wasm`, `wasip1`), x86-Codegenerator (`win32`) oder AMD64-Codegenerator (`win64`) jeweils mit `obj` + PE-Writer (PE32 bzw. PE32+ mit `.pdata`, `.exe`). Die Laufzeitbibliothek ist zum größten Teil in Pascal geschrieben und wird wie eine normale Unit mitübersetzt.

Blöcke der IR enden mit `Jump`, `Branch`, `Switch` (seit Etappe 45: `case` mit Sprungtabelle, unter `wasip1` als `br_table`, unter Windows als Tabelle von Code-Adressen in `.rdata`), `Return`, `Trap` oder `Unreachable`.

**Ziel-ABI `wasip1` (seit Etappe 20; natives Ziel `linux64` seit Etappe 55 mit derselben Laufzeit, docs/etappen.md):**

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
- Pfade haben höchstens 4095 Bytes UTF-8 (seit Etappe 59; auch nach dem Auflösen gegen das aktuelle Verzeichnis, sonst Fehler 3), Namen von Verzeichniseinträgen bis 765 Bytes (Windows) bzw. 255 Bytes (Linux). Was ein `string` ist (`Assign`, `ChDir`, `PathStr` in `Dos`), bleibt bei 255 Bytes; lange Pfade gehen über das aktuelle Verzeichnis (`WinDos.SetCurDir`) und relative Namen, `WinDos` liefert Pfade und Namen ganz. Zu lange Ergebnisse werden nie gekürzt, sondern sind Fehler 3.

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

Zweiundsechzig Etappen (0 bis 61). Jede endet mit grünen Tests und einem Commit; die nächste beginnt erst danach. Nach jeder Etappe kurz berichten und auf Freigabe warten.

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
| 45 | `case` mit Sprungtabellen (`br_table`, Sprungtabelle in `.rdata`) | 0.14.0 |
| 46 | `library`/`exports` entfernt, `absolute` auf Variablen, offene Array-Parameter | 0.14.0 |
| 47 | Offene String-Parameter (`OpenString`, `var S: string`) | 0.14.0 |
| 48 | Typisierter `@`-Operator `{$T+}`, `@@P` | 0.14.0 |
| 49 | Automatische Dereferenzierung; Objektkopien, `@` auf Methoden, `HeapError`, `Val` und Fehlercodes wie TP 7.0 | 0.14.0 |
| 50 | `P^` mit `Pointer`, `New(PTyp)` und `string` in Ausdrücken wie TP 7.0 | 0.14.0 |
| 51 | Selektoren hinter Klammern, Aufruf über Umwandlungen (`TProc(P);`) wie TP 7.0 | 0.14.0 |
| 52 | Teilbereiche mit 64-Bit-Konstanten (`array[1..SizeOf(Pointer)]` unter `win64`), mehrere Namen vor `absolute` | 0.14.0 |
| 53 | `Char`-Arrays in der Zeigerarithmetik (`Buf + 7`), `{$IFOPT}` mit `Q`, `G` und `Y` | 0.14.1 |
| 54 | `Char`-Arrays als String-Wert (`S := Buf + 'x'`) und als Wert von `PChar`-Konstanten | 0.14.1 |
| 55 | Ziel `linux64`: ELF, Syscalls, Laufzeit über eine WASI-Schicht | unveröffentlicht |
| 56 | Ziel `linux64`: Laufzeitfehler über Signale, `Crt`, `Dos`, Ortszeit aus `/etc/localtime` | unveröffentlicht |
| 57 | Ziel `linux32` (i386) | unveröffentlicht |
| 58 | Unit `WinDos` | unveröffentlicht |
| 59 | Lange Pfade und Dateinamen: `WinDos` ohne 255-Byte-Grenze, langes aktuelles Verzeichnis | unveröffentlicht |
| 60 | Ausrichtung von Records: `packed record`, `{$A1}`…`{$A8}` | geplant |
| 61 | Unit `CommDlg`, Notepad-Demo ohne eigene `external` | geplant |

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
  `WIN32` und `CPUX86` unter `win32`; `TPWA`, `VER70` usw. bleiben.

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

**Linux:** Ziel `linux32` (i386) mit ELF-Ausgabe
(`compiler/internal/elf`) und einer Laufzeitschicht über Linux-Systemaufrufe
(`int 0x80`) ist als Etappe 57 geplant; der Codegenerator bleibt derselbe.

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
- Ziel `linux64` (ELF) mit demselben `amd64`-Codegenerator ist als
  Etappen 55 und 56 geplant.

### Etappen 55–57: Ziele `linux64` und `linux32` (ELF, Syscalls)

Zwei weitere native Ziele: statische ELF-Programme für GNU/Linux auf
x86-64 (`linux64`, aus dem Codegenerator `amd64`) und i386 (`linux32`, aus
`x86`). Wie bei Windows entstehen fertige Programme direkt aus dem
Compiler, ohne Linker und ohne libc.

| Etappe | Inhalt |
| --- | --- |
| 55 | `linux64`: Ziel, ELF-Schreiber, Syscalls, Laufzeit über eine WASI-Schicht – alle Programme laufen (erledigt, [docs/etappen.md](docs/etappen.md)) |
| 56 | `linux64`: Laufzeitfehler über Signale, `Crt` am Terminal, `Dos` (`Exec`, Laufwerke), Ortszeit aus `/etc/localtime`, Werkzeuge (erledigt, [docs/etappen.md](docs/etappen.md)) |
| 57 | `linux32`: dasselbe für i386 mit dem Codegenerator `x86` (erledigt, [docs/etappen.md](docs/etappen.md)) |

**Gemeinsame Entscheidungen (nach Rückfrage, Dec 13, 2026):**

- **Nur Syscalls, keine libc, kein `external`.** `external` ist unter
  `linux32`/`linux64` Error 902 („nicht unterstützt unter linux64“);
  Programme sind statisch (`ET_EXEC`), ohne `PT_INTERP` und ohne
  dynamische Bibliotheken.
- **Symbole:** `GNULINUX` und `LINUX64` bzw. `LINUX32`; dazu wie bei Windows
  `CPU64`, `CPUX64`, `CPUX86_64` bzw. `CPU32`, `CPUX86`. **Kein** `UNIX`,
  kein `MSWINDOWS`, kein `WASIP1`.
- **Layout wie das Windows-Ziel derselben Breite:** `linux64` mit
  `Layout64` (`Integer`/`Cardinal` 64 Bit), `linux32` mit `Layout32`.
- **Interne Aufrufkonvention unverändert:** `amd64` behält die von
  Windows x64, `x86` seine eigene. Ohne fremde Aufrufe ist das frei; nur
  der Kernel ruft zurück (Signal-Handler, Etappe 56). Registervariablen,
  Optimierungen, Sprungtabellen und die Adressierung `[idx*s+A]` aus
  Etappe 40 bleiben.
- **Feste Basis `0x400000`** auf beiden Breiten, keine Relocations, kein
  PIE.
- **Laufzeit über eine WASI-Schicht:** Der Zweig für `wasip1` in
  `system.pas`, `dos.pas` und `crt.pas` stützt sich auf 21 Grundfunktionen
  (`_FdRead` … `_ProcExit`, heute `external 'wasi_snapshot_preview1'`).
  Unter `GNULINUX` sind es Pascal-Routinen über Syscalls mit derselben
  Bedeutung (WASI-Fehlercodes, Strukturen von WASI). Der übrige Code des
  Zweigs bleibt; die Bedingungen werden `{$IFDEF MSWINDOWS}` /
  `{$ELSE}` (WASI-artig: `wasip1` und Linux) und, wo nötig,
  `{$IFDEF GNULINUX}`. Die Schicht ist mit Tabellen je ABI gebaut
  (Syscall-Nummern, Versätze in Kernel-Strukturen), damit `linux32` nur
  die Tabellen ergänzt.
- **Ortszeit richtig:** aus `/etc/localtime` (TZif) bzw. `TZ`, je
  Zeitpunkt mit Sommerzeit (Etappe 56).
- `WinDos` folgt danach als Etappe 58 (erledigt, [docs/etappen.md](docs/etappen.md)).

### Etappe 59: Lange Pfade und Dateinamen ✅

Erledigt, Entscheidungen und Umsetzung in [docs/etappen.md](docs/etappen.md).

### Etappen 60–61: Ausrichtung von Records und `CommDlg` (Windows)

Die Unit `CommDlg` (Standarddialoge aus `comdlg32.dll`, wie TPW/Delphi)
nur für `win32`/`win64` und als Voraussetzung dafür gepackte Records.
Unter `wasip1`, `linux32` und `linux64` gibt es die Unit nicht (Error 15
„File not found“ wie bei jeder fehlenden Unit; Doku).

| Etappe | Inhalt |
| --- | --- |
| 60 | Ausrichtung von Records: `packed record`, `{$A1}`/`{$A2}`/`{$A4}`/`{$A8}` (Voraussetzung für `CommDlg`) |
| 61 | Unit `CommDlg`; Notepad-Demo ohne eigene `external` |

**Gemeinsame Entscheidungen (Vorschlag vom 19.12.2026; vor Etappe 61
bestätigen):**

- **Namen wie die Unit `Windows`:** nur die Unicode-Varianten mit `W`
  (`GetOpenFileNameW`, `TOpenFileNameW`), Texte als `PWideChar`; keine
  ANSI-Varianten. TPW-Programme mit `GetOpenFileName` brauchen also
  Anpassungen, wie bei der Unit `Windows`.
- **Nur klassische Win32-API** (`comdlg32`, dazu `user32`): keine
  COM-Schnittstellen (deshalb ohne `PrintDlgExW`).

#### Etappe 60: Ausrichtung von Records – `packed record` und `{$A n}`

**Ziel:** Records mit dem Layout der Windows-Header. `commdlg.h` packt
seine Strukturen unter 32 Bit auf 1 Byte (`pshpack1.h`, nicht unter
`_WIN64`; z. B. `PRINTDLGW` 66 statt 68 Byte); andere Header packen auf
2 oder 4 Byte. Heute sind Records immer natürlich ausgerichtet, `{$A-}`
hat keine Wirkung.

- **`packed record`** (auch `packed object`): Felder ohne Füllbytes,
  Ausrichtung des Records 1 (Delphi). `packed array` bleibt ohne Wirkung.
- **`{$A1}`, `{$A2}`, `{$A4}`, `{$A8}`** und lang `{$ALIGN 1|2|4|8}`
  (Delphi): größte Ausrichtung eines Felds in danach deklarierten Records
  und Objekten (Feld an `min(natürlich, n)`, Record an
  `min(größtes Feld, n)`). `{$A+}` = `{$A8}` (Vorgabe, wie heute),
  `{$A-}` = `{$A1}`. Lokal änderbar wie andere Schalter; `{$IFOPT A+}`
  meldet weiter, ob `n > 1`.
- Wirkung nur auf das Layout (Versätze, `SizeOf`, Kopien, typisierte
  Dateien); unausgerichtete Zugriffe sind auf x86, x86-64 und unter WASM
  erlaubt (`align`-Hinweis 0 in `load`/`store`).
- **Abweichung bisher:** Programme mit `{$A-}` bekommen dadurch gepackte
  Records, wie in TP (dort sind Records immer gepackt). CHANGELOG
  (**Verhalten geändert**), `docs/abweichungen.md` Zeile `{$A}`.

**Tests:** `testdata/etappe60` (alle Ziele): Versätze und `SizeOf` für
`packed record`, `{$A1}`…`{$A8}` mit Byte/Word/LongInt/Int64/Double/
Pointer-Feldern, verschachtelte Records, Arrays aus gepackten Records,
Varianten, Objekte mit VMT (Zeiger auf die VMT folgt der Ausrichtung),
Lesen/Schreiben unausgerichteter Felder in allen Typen, `var`-Parameter
auf unausgerichtete Felder, Kopie und Vergleich, typisierte Datei;
`check`/`types`-Tests für die Layout-Regeln.

**Fertig, wenn:** die Layouts für alle Ziele den Regeln entsprechen (wie
MSVC/Delphi bei gleicher Packung) und alle Tests grün sind.

#### Etappe 61: Unit `CommDlg`, Notepad ohne eigene `external`

**Ziel:** Alle Standarddialoge aus `comdlg32.dll` als Unit `CommDlg` für
`win32`/`win64`; `demos/notepad.pas` deklariert danach keine
`external`-Routinen und keine Records der Dialoge mehr selbst.

- **Routinen** (alle `stdcall`, `external 'comdlg32.dll'`):
  `GetOpenFileNameW`, `GetSaveFileNameW`, `GetFileTitleW`,
  `ChooseColorW`, `ChooseFontW`, `PrintDlgW`, `PageSetupDlgW`,
  `FindTextW`, `ReplaceTextW`, `CommDlgExtendedError`. Nicht:
  `PrintDlgExW` (braucht das COM-Interface `IPrintDialogCallback`).
- **Records** mit `P…`-Typen: `TOpenFileNameW` (Größe von Windows 2000 an,
  mit `pvReserved`, `dwReserved`, `FlagsEx`), `TChooseColorW`,
  `TChooseFontW`, `TPrintDlgW`, `TPageSetupDlgW`, `TFindReplaceW`;
  unter `win32` mit `{$A1}` wie `commdlg.h`, unter `win64` natürlich
  ausgerichtet (über `{$IFDEF WIN32}`). Hook-Typen `TOFNHookProc`,
  `TCCHookProc`, `TCFHookProc`, `TPrintHookProc`, `TSetupHookProc`,
  `TFRHookProc`, `TPagePaintHook`, `TPageSetupHook` (`stdcall`).
- **Konstanten:** `OFN_*` (auch `OFN_EX_NOPLACESBAR`), `CC_*`, `CF_*`,
  `PD_*`, `PSD_*`, `FR_*`, Fehlercodes `CDERR_*`, `PDERR_*`, `CFERR_*`,
  `FNERR_*`, `FRERR_*`, Nachrichtennamen `FINDMSGSTRINGW`,
  `HELPMSGSTRINGW` usw. als `PWideChar`-Konstanten für
  `RegisterWindowMessageW` (falls nötig in der Unit `Windows` ergänzt).
  Werte aus `commdlg.h`/`cderr.h`.
- **Notepad:** `uses Windows, CommDlg`; eigene Records und
  `external`-Deklarationen entfallen; Suchen/Ersetzen mit
  `FindTextW`/`ReplaceTextW` als neuer Menüpunkt (zeigt den nicht-modalen
  Dialog samt `IsDialogMessageW` in der Nachrichtenschleife).
- `demos/fenster.pas` prüfen, ob es Dialoge braucht; sonst unverändert.

**Tests:**
- Größen aller Records unter `win32` und `win64` gegen `sizeof` aus dem
  SDK (MSVC, z. B. `OPENFILENAMEW` 88/152, `PRINTDLGW` 66/120 Byte; alle
  Werte vor Beginn mit einem kleinen C-Programm bzw. der Doku festhalten)
  und Versätze ausgewählter Felder.
- `testdata/windows/commdlg_*.pas` (beide Windows-Ziele, auch Wine): jeder
  Dialog mit einer Hook-Prozedur, die bei `WM_INITDIALOG` sofort
  `IDCANCEL` schickt; erwartet: Rückgabe `False` und
  `CommDlgExtendedError = 0` (eine falsche Größe in `StructSize` ergäbe
  `CDERR_STRUCTSIZE`), ein absichtlich falscher `StructSize` liefert genau
  diesen Fehler.
- Notepad übersetzt auf beiden Zielen ohne `external` im Quelltext
  (Test durchsucht die Datei).

**Fertig, wenn:** `CommDlg` auf beiden Windows-Zielen alle Dialoge mit
richtigen Strukturen aufruft, Notepad ohne eigene `external` läuft (von
Hand: Öffnen, Speichern, Schrift, Suchen/Ersetzen) und alle Tests grün
sind.

## Arbeitsregeln für Claude Code

- **Eine Etappe nach der anderen.** Am Ende jeder Etappe: Tests grün, `go vet` sauber, `gofmt` angewendet, Commit mit aussagekräftiger Nachricht, kurzer Bericht (was geht, was fehlt, offene Fragen). Dann auf Freigabe warten.
- **Tests zuerst denken.** Jede neue Sprachfunktion bekommt mindestens ein Pascal-Testprogramm in `testdata/` mit erwarteter Ausgabe. Golden-Files nur mit `-update` neu schreiben und die Diffs prüfen.
- **Abhängigkeiten:** nur Go-Standardbibliothek im Paket `compiler`; wazero nur in `runner` und `cmd`, `golang.org/x/sys` nur in `cmd/pascal` (seit Etappe 44). Nichts weiteres ohne Rückfrage.
- **WASM-Tauglichkeit des Compilers:** kein `os/exec`, keine cgo-Abhängigkeiten, Dateizugriff im Compiler nur über ein `fs.FS`-artiges Interface, damit Quelltexte aus dem Speicher kommen können. Beide `GOOS=js`- und `GOOS=wasip1`-Builds in jedem Test-Lauf prüfen.
- **Fehlermeldungen:** Format `datei.pas(zeile,spalte): Error NN: Text`, angelehnt an TP. Abbruch beim ersten Fehler.
- **Codegenerator mit CFG und auslagerbaren Variablen:** IR immer als CFG (Dispatch-Schleife für `goto`); jede Variable muss sich wahlweise in den Frame auslagern lassen (Static Links, `@x`, `var`-Parameter; geprüft mit `TestForceFrame`). Bis Etappe 20 verlangte das auch der Scheduler.
- **Keine eigenmächtigen Erweiterungen** des Sprachumfangs. Im Zweifel das Verhalten von TP 7.0 nachbilden und Abweichungen in `docs/abweichungen.md` festhalten.
- **Keine Raterei bei TP-Verhalten:** Wenn das genaue Verhalten unklar ist (Ausgabeformat, Randfälle), eine plausible Annahme treffen, im Code mit `// TP-ANNAHME:` markieren und im Bericht nennen.
- **Laufzeit in Pascal bevorzugen.** Neue Laufzeitfunktionen zuerst in `rtl/*.pas` schreiben; nur wenn das nicht geht, als Intrinsic in Go/WASM.
- **Sprache im Code** (seit Nov 28, 2026): Bezeichner englisch, im Go-Code wie in `rtl/*.pas`; Kommentare und Doku bleiben deutsch. Ausgenommen sind die Pascal-Testprogramme in `testdata/`; öffentliche Namen der Units sind ohnehin die englischen TP-Namen.
- **RTL ohne Dopplungen:** Was mehrere Units brauchen, steht einmal in `rtl/system.pas` im Interface (Name mit `_`, für Programme nicht gedacht). Kein `{$I}` für gemeinsamen Code: Eingebundener Code wird je Unit erneut übersetzt; werden mehrere Kopien benutzt, stehen sie alle im Modul.
- **`PLAN.md`, `docs/etappen.md` und `docs/abweichungen.md` pflegen:** Entscheidungen kurz festhalten; eine erledigte Etappe mit ✅ und Erledigt-Notiz nach `docs/etappen.md` verschieben und in `PLAN.md` nur eine Zeile in die Übersichtstabelle setzen. Verweise im Code lauten dann `docs/etappen.md, Etappe N`.
