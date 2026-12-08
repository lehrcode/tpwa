# Projektplan Turbo Pascal WebAssembly (TPWA): Turbo-Pascal-6.0-Compiler nach WASM und Win32 in Go

Nov 24, 2026 · @Christian Winkler

## Ziel und Rahmenbedingungen

Wir bauen in Go **Turbo Pascal WebAssembly** (kurz **TPWA**), einen Compiler, der Turbo-Pascal-6.0-Quelltext (mit Erweiterungen aus TP 7 und Delphi) nach WebAssembly (`wasip1`) und Windows (`win32`) übersetzt. Modulpfad: `github.com/lehrcode/tpwa`; die CLI heißt `pascal`. Der Compiler läuft nativ; das Paket `compiler` lässt sich auch selbst nach WASM kompilieren (`GOOS=js`/`GOOS=wasip1`). Einen eigenen Interpreter gibt es nicht: `pascal run` kompiliert und führt das Modul sofort in wazero aus.

**Sprachumfang:** Turbo Pascal 6.0 (seit Etappe 22a; vorher 5.0, Objekte seit Etappe 22, [docs/objekte.md](docs/objekte.md)), plus die unten genannten Erweiterungen aus TP 7 und Delphi. Das umfasst Units, Records (auch variante), Aufzählungen, Teilbereiche, Mengen, Zeiger, ShortStrings, typisierte und untypisierte Dateien, verschachtelte Prozeduren, `var`-Parameter, prozedurale Typen und Exit-Prozeduren (seit Etappe 16). Ziel ist weitgehende Quelltext-Kompatibilität, aber keine Binär- und keine Layout-Kompatibilität.

**Bewusste Vereinfachungen:**

- `goto` und `label` werden ab Etappe 8 unterstützt, über eine Dispatch-Schleife (siehe dort). Nicht-lokale Sprünge aus einer Prozedur heraus erlaubt TP ohnehin nicht.
- Das Speicherlayout ist an WASM angepasst, nicht byte-genau wie unter DOS. `SizeOf` liefert die neuen Größen.
- Die Datentypen sind auf WASM abgebildet (siehe Abschnitt Typabbildung). Es gibt keine 16-Bit-Überlaufsemantik.
- Der Compiler bricht beim ersten Fehler ab, wie das Original. Es gibt keine Fehlerkorrektur im Parser.
- Das ganze Programm wird auf einmal kompiliert. Units werden immer aus dem Quelltext übersetzt, ohne `.TPU`-Dateien.
- Es gibt keine Optimierungen. Konstante Ausdrücke werden nur dort ausgewertet, wo die Sprache es verlangt. *Ausnahme ab Etappe 18:* Routinen, die das Programm nicht erreichen kann, kommen nicht ins Modul.
- Laufzeitfehler beenden das Programm mit `Runtime error NNN at datei.pas(zeile) in Prozedur`, also mit Quelltextposition statt Adresse (siehe Abschnitt Laufzeitfehler mit Zeilennummern).

**Weggelassen:** `Graph` (BGI), `Printer`, `Overlay`, `Turbo3`, `Graph3`, `inline(...)`, `external` ohne Modulname und `.OBJ`-Linking (`external 'modul'` gibt es seit Etappe 17), `interrupt`-Prozeduren, `absolute`, `Mem[]`, `Port[]`, `Intr`/`MsDos` und aus `Dos` alles außer Datum, Uhrzeit, `ParamStr`/`ParamCount` und (seit Etappe 15) den Routinen für Attribute, Dateizeit, Suche, Pfade und Umgebung; die in TP 5.0 neuen `GetCBreak`, `SetCBreak`, `GetVerify`, `SetVerify` und `SwapVectors` fehlen ebenfalls. `Sound`/`NoSound` werden zu Nicht-Operationen. Aus Crt entfallen WhereX, WhereY, Window und KeyPressed (GotoXY nach Rückfrage nachgereicht, über ANSI); ReadKey arbeitet nur im Zeilenmodus. Es gibt keinen Schatten-Bildschirm, kein Cursor-Tracking und kein Raw-Mode-Terminal. Die alte Windows-Konsole ohne ANSI-Unterstützung wird nicht unterstützt. Aus TP 6.0 fehlen (seit Etappe 22a als bewusste Abweichung) die Direktiven `far`, `near` und `assembler`, die `asm`-Anweisung (alle Error 902) und Turbo Vision.

**Direktiven:** Unterstützt werden `{$I datei}` (auch `{$INCLUDE datei}` wie Delphi, seit Etappe 30), `{$I-}`/`{$I+}` mit `IOResult`, `{$V-}`/`{$V+}` (seit Etappe 22a), `{$APPTYPE CONSOLE|GUI}` (wie Delphi, seit Etappe 23), die Ressourcen-Direktiven `{$R datei}`/`{$RESOURCE datei}`, `{$ICON datei}` und `{$MANIFEST datei}` (nur `win32`, unter `wasip1` übergangen; seit Etappe 30) sowie `{$DEFINE}`, `{$UNDEF}`, `{$IFDEF}`, `{$IFNDEF}`, `{$IFOPT}`, `{$ELSE}` und `{$ENDIF}` (`{$UNDEF}` und `{$IFOPT}` seit Etappe 1, weil TP 4.0 sie kennt). `{$M stack}`, `{$M stack,heapmax}` (wie Free Pascal) und `{$M stack,heapmin,heapmax}` (wie TP) werden ganz ausgewertet (seit Etappe 32, siehe Größengrenzen). Alle anderen werden ignoriert, auch `{$A-}` (TP 5.0; Records und Arrays sind immer natürlich ausgerichtet), aber für `{$IFOPT}` mitgeführt. Boolesche Ausdrücke werden immer mit Kurzschlussauswertung berechnet (entspricht `{$B-}`).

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
| `library`, `exports` | BP 7, Delphi | Bibliotheken als WASI-Reactor (`_initialize`, nur `wasip1`), `[UnitName.]Routine [name 'x']`, einfache Typen an der Grenze ([docs/bibliotheken.md](docs/bibliotheken.md), Etappe 31). |
| `USize` | TPWA | Plattformabhängiger, vorzeichenloser Größentyp (`LongWord` auf 32-Bit-Zielen, 64-Bit vorzeichenlos im vorbereiteten `Layout64`); einheitlich in der RTL für Speichergrößen, Längen und Adressen (`SizeOf`, `Ofs`, `MemAvail`, `MaxAvail`, `Strings`, `WideStrUtils`). |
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

Gemeinsames Frontend mit zwei Backends: Quelltext → Lexer → Parser → AST → Typprüfung → IR als Kontrollflussgraph → Erreichbarkeitsanalyse → WASM-Codegenerator + Binär-Encoder (`.wasm`, `wasip1`) oder x86-Codegenerator + `obj` + PE-Writer (`.exe`, `win32`). Die Laufzeitbibliothek ist zum größten Teil in Pascal geschrieben und wird wie eine normale Unit mitübersetzt.

**Ziel-ABI `wasip1` (seit Etappe 20):**

- WASI Preview 1 (`fd_write`, `fd_read`, `poll_oneoff`, `clock_time_get`, `random_get`, `path_open` usw.), wie `GOOS=wasip1`. Läuft in wazero, wasmtime und Node. Der alte Name `wasi` wird als Alias weiter angenommen (CLI `-target wasi`, `"target": "wasi"` bei `serve`, `compiler.TargetWASI` in der Go-API).

Die gesamte Laufzeit (I/O, Zeit, Zufall, Warten, Dateien) läuft über WASI-Aufrufe.

**Abhängigkeiten:** Das Paket `compiler` nutzt nur die Go-Standardbibliothek, damit es mit `GOOS=js` und `GOOS=wasip1` baut und sich ohne Ballast einbetten lässt. `runner` und `cmd/pascal` hängen zusätzlich nur von wazero ab. Ein Raw-Mode-Terminal und `golang.org/x/term` werden nicht gebraucht.

**Go-API:** Compiler und Runner sind Bibliotheken, die sich in andere Go-Programme einbetten lassen. `cmd/pascal` ist nur eine dünne Hülle und nutzt ausschließlich diese öffentliche API. Alles andere liegt unter `compiler/internal/`.

```go
package compiler // import "github.com/lehrcode/tpwa/compiler"

type Target int

const (
    TargetWASIP1 Target = iota // WASI Preview 1

    // Deprecated: TargetWASI ist der alte Name von TargetWASIP1.
    TargetWASI = TargetWASIP1

    TargetWin32 Target = 1 // Windows PE32-.exe (x86, SSE2)
)

type Options struct {
    Target       Target
    FS           fs.FS    // Quelltexte; z. B. ein fstest.MapFS
    IncludePaths []string // Suchpfade für Units und {$I}
    Defines      []string // wie {$DEFINE}
    StackSize    int      // 0 = {$M} oder 1 MB
    NoLines      bool     // ohne Zeilentabelle und Name Section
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
    Stdin          io.Reader                 // zeilenweise; das Terminal bleibt im Zeilenmodus
    Stdout, Stderr io.Writer
    Dirs           map[string]string         // Gastpfad → Hostverzeichnis für Dateizugriffe
    Env            []string                  // Umgebungsvariablen ("NAME=WERT")
    Imports        map[string]map[string]any // Host-Funktionen für external
}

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
cmd/pascal/         CLI: pascal build | run | check | serve; nur über die öffentliche API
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
    obj/            Neutrales Objektmodell (Abschnitte, Symbole, Relocations, Importe)
    pe/             PE32-Writer samt Ressourcen (.res/.ico/Manifest → .rsrc)
internal/           Hilfspakete für CLI/Server (`compilereq`) und Tests (`wasmtest`)
rtl/                Laufzeit in Pascal: system.pas, crt.pas, dos.pas, strings.pas, widestrutils.pas, win32/windows.pas; rtl.go exportiert rtl.FS (go:embed)
runner/             Öffentliche API: Run, Load, Library, Options; wazero-Host, Dateisystem
demos/              Beispielprogramme für win32 (fenster.pas, notepad.pas, tpwa.ico, tpwa.manifest)
docs/               Referenz und Archiv (units.md, objekte.md, bibliotheken.md, abweichungen.md, etappen.md)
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
| Integer, LongInt | `i32` | 4 Byte, −2³¹..2³¹−1 (`MaxInt` = 2147483647); seit Etappe 27 derselbe Typ |
| LongWord, Cardinal | `i32` | 4 Byte, 0..2³²−1, vorzeichenlos (seit Etappe 27) |
| USize | `i32` (`i64` in `Layout64`) | plattformabhängiger, vorzeichenloser Größentyp (`LongWord` auf 32 Bit) |
| Aufzählungen, Teilbereiche | `i32` | 1 Byte, wenn alle Werte in 0..255 bzw. −128..127 passen, 2 Byte in 0..65535 bzw. −32768..32767, sonst 4 Byte (wie TP) |
| Real, Double, Extended | `f64` | 8 Byte |
| Int64 | `i64` | 8 Byte (seit Etappe 17) |
| Comp | `f64` in Ausdrücken | 8 Byte als `i64`, beim Speichern gerundet (seit Etappe 17; vorher `f64`) |
| Single | `f32` | 4 Byte |
| Zeiger, `nil` | `i32` | 4 Byte |
| `string[n]` / `string` | Adresse (`i32`) | immer 256 Byte: Längenbyte + 255 Bytes UTF-8; beim Zuweisen auf `n` gekürzt |
| `set of T` | Adresse (`i32`) | immer 32 Byte (256 Bit); Operationen mit `v128` |
| Records, Arrays | Adresse (`i32`) | natürliche Ausrichtung; variante Teile überlagern sich wie eine Union |
| Objekte | Adresse (`i32`) | wie Records, Vorfahren als Präfix; VMT-Feld (4 Byte) hinter den Feldern des ersten Typs mit virtuellen Methoden oder Konstruktor; VMT schreibgeschützt im Datensegment (seit Etappe 22) |
| Prozedurale Typen | `i32` | 4 Byte: Index in die WASM-Funktionstabelle, 0 = `nil` (seit Etappe 16) |
| Dateivariablen | Adresse (`i32`) | Laufzeit-Record (Handle, Modus, Puffer) |

**Festlegungen zu Wertebereichen (nach Etappe 1):**

- `Integer` hat den Bereich von `LongInt`; `MaxInt` = `High(Integer)` = 2147483647. `Word` bleibt 0..65535; Konstanten außerhalb davon sind Compilerfehler. *Geändert in Etappe 14:* `Word` belegt wie in TP 2 Byte und wird bei jeder Zuweisung auf 16 Bit gekürzt (`65535 + 1` ergibt 0); vorher 4 Byte ohne Kürzung.
- `Byte`, `ShortInt` und `Char` werden bei jeder Zuweisung auf 8 Bit gekürzt (`SmallInt`, `Word` und `WideChar` seit Etappe 14 entsprechend auf 16 Bit) (`ShortInt` mit Vorzeichenerweiterung), egal ob die Variable in einem WASM-Local oder im Speicher liegt. `b := b + 1` ergibt bei `b = 255` also immer 0, wie in TP mit `{$R-}`. Teilbereiche mit 1 Byte Speicher werden ebenso gekürzt.
- Die Speichergröße eines Teilbereichs richtet sich nach dem Wertebereich, nicht nach der Anzahl der Werte: `1000..1100` belegt 2 Byte (bis Etappe 13: 4 Byte), `-1..40000` belegt 4 Byte.

**Speicheraufteilung (linearer Speicher):**

1. Ab Adresse 0 eine freie Seite, die nie belegt wird. WASM kennt keinen Speicherschutz; deshalb prüft jede Dereferenzierung `p^` den Zeiger und bricht bei `nil` mit `Runtime error 216` ab.
2. Typisierte Konstanten, Konstanten des Compilers (Strings, Mengen) und initialisierte globale Variablen im Datensegment, das im Modul steht; an seinem Anfang (`DataBase` bis `RoEnd`) die `PChar`-Literale und VMTs, schreibgeschützt: Jeder Schreibzugriff über einen Zeiger prüft vorzeichenlos `Adresse < RoEnd` statt `= 0` (Runtime error 216, seit Etappe 19); dahinter, auf 16 Byte ausgerichtet, die nicht initialisierten globalen Variablen (BSS). Das BSS steht nicht im Modul, weil frischer WASM-Speicher ohnehin 0 ist (seit Etappe 12).
3. Schatten-Stack, wächst nach unten. Er nimmt Records, Arrays, Strings und Mengen als lokale Variablen auf, außerdem alle Locals, deren Adresse gebraucht wird (`var`-Argumente, `@x`) oder auf die innere Prozeduren zugreifen.
4. Heap für `New`/`Dispose`/`GetMem`/`FreeMem`/`Mark`/`Release`: ein einfacher Free-List-Allocator, wächst bei Bedarf mit `memory.grow`. `MemAvail`/`MaxAvail` liefern `USize`-Werte.

**Größengrenzen:** Die 64-KB-Grenze von TP 4.0 entfällt. Was dort mit „Structure too large“ abgelehnt wurde, ist hier erlaubt.

- Eine einzelne Struktur (Array, Record) darf höchstens 2 GB groß sein, damit Größen und Offsets als vorzeichenbehaftete `i32` sicher bleiben. Größer → Compilerfehler.
- Globale Variablen sind nur durch den linearen Speicher begrenzt (wasm32: höchstens 4 GB; Browser und Laufzeitumgebungen setzen oft niedrigere Grenzen).
- Der Schatten-Stack hat standardmäßig 1 MB. Einstellbar über die Option `-stack` oder den ersten Wert von `{$M}` im Hauptprogramm. Ein Überlauf bricht mit `Runtime error 202` ab, wie in TP.
- Der Heap wächst bei Bedarf mit `memory.grow`; eine einzelne Anforderung per `New`/`GetMem` darf ebenfalls größer als 64 KB sein. Ist kein Speicher mehr zu bekommen: `Runtime error 203`. `MemAvail` und `MaxAvail` liefern vorzeichenlose `USize`-Werte (auf 32 Bit bis knapp 4 GB bei `HeapTop = $FFFF0000`, unter `win32` bis zur Reserve von 256 MB). `{$M}` gibt es mit einer, zwei oder drei Zahlen (seit Etappe 32): `{$M stack}` setzt nur die Stackgröße, `{$M stack,heapmax}` zusätzlich die Obergrenze des Heaps (wie Free Pascal; in Delphi wären es kleinste und größte Stackgröße), `{$M stack,heapmin,heapmax}` wie TP. `heapmax` begrenzt den Heap unter beiden Zielen wörtlich (in Byte; `{$M 16384,0,655360}` ergibt also 640 KB Heap wie unter DOS, `heapmax` 0 keinen Heap). Eine feste Obergrenze gibt es nicht, nur `High(USize)` des Ziels (auf 32 Bit 4294967295, größer: Error 17); `heapmax` ist eine Obergrenze, keine Zusage: Ist weniger Speicher da, endet der Heap früher. `heapmin` ist wie in TP der Heap, den das Programm beim Start mindestens braucht; ist er nicht zu bekommen, endet das Programm vor der ersten Anweisung mit `Runtime error 203` (ohne Stelle, Exit-Code 203). Der Compiler trägt die Werte in `_HeapMax`, `_HeapMin` (und `_HasHeapMax`) der Laufzeit ein. Unter `win32` legt die Laufzeit beim Start eine Reserve (`VirtualAlloc`, `MEM_RESERVE`) von `heapmax` (auf 64 KB aufgerundet, sonst 256 MB) an; scheitert sie, halbiert sie die Größe bis höchstens auf `heapmin` und stellt `heapmin` gleich bereit (`MEM_COMMIT`).

**Adressfunktionen:** Das Segment-Modell von DOS gibt es nicht; die zugehörigen Funktionen werden so abgebildet:

| Funktion | Verhalten |
| --- | --- |
| `Addr(x)`, `@x` | lineare Adresse als Zeiger, wie gewohnt |
| `Ofs(x)` | lineare Adresse als `USize` (vorzeichenlos, nicht `Word`) |
| `Seg(x)` | immer 0 |
| `Ptr(seg, ofs)` | Zeiger auf `ofs`; `seg` wird ignoriert |
| `CSeg`, `DSeg`, `SSeg`, `SPtr`, `PrefixSeg`, `FreePtr`, `FreeMin` | Compilerfehler „nicht unterstützt“ |

**Laufzeitfehler mit Zeilennummern:** Jeder Laufzeitfehler nennt Fehlernummer, Datei, Zeile und Prozedur, zum Beispiel `Runtime error 200 at zahlen.pas(42) in Auswerten`.

- **Geprüfte Fehler** (Division durch 0, I/O-Fehler bei `{$I+}`, Heap voll, Stack-Überlauf, `nil`-Dereferenzierung als Runtime error 216): Der Compiler übergibt Datei-Index, Zeile und Prozedur-Index als Konstanten an die Fehlerroutine der Laufzeit.
- **WASM-Traps** (Speicherzugriff außerhalb des gültigen Bereichs, `unreachable`): Der Compiler schreibt die standardisierte Name Section (Funktionsnamen) und eine eigene Custom Section `tpwa.lines`, die Byte-Offsets im Code auf Datei und Zeile abbildet. Der Go-Runner übersetzt einen Trap damit in dieselbe Meldung.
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

**Eingabe, `Delay` und Programmende** sind gewöhnliche Aufrufe: `Read`/`ReadLn` lesen blockierend über `fd_read` (vorher wird `Output` geleert), `Delay` wartet über `poll_oneoff`, `Halt` endet über `proc_exit`. Das Terminal bleibt im normalen Zeilenmodus. Ein Host, der das Programm beim Warten anhalten will (etwa im Browser), macht das selbst, zum Beispiel mit JSPI um `fd_read` und `poll_oneoff`.

*Bis Etappe 20* gab es einen Scheduler: Routinen, die einen Anhaltepunkt erreichten, wurden als Dispatch-Schleife mit allen Variablen im Frame übersetzt, wickelten sich beim Anhalten ab und wurden beim Fortsetzen neu durchlaufen. Er war für das Ziel `gojs` nötig und ist mit Etappe 21 entfallen (Einzelheiten in [docs/etappen.md](docs/etappen.md), Etappen 8 und 21).

## Etappen mit Akzeptanzkriterien

Vierunddreißig Etappen (0 bis 33). Jede endet mit grünen Tests und einem Commit; die nächste beginnt erst danach. Nach jeder Etappe kurz berichten und auf Freigabe warten.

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
| 32 | `{$M}` mit einer bis drei Zahlen, `heapmax` ohne feste Grenze | Unreleased |
| 33 | Erste Optimierungen: Fehlerstellen, Sprünge, Befehlsauswahl `win32` | geplant |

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

### Etappe 33: Erste Optimierungen – Fehlerstellen, Sprünge, Befehlsauswahl `win32`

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

#### 1. Fehlerstellen als eine Nummer, nur wo nötig (beide Ziele)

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

#### 2. Kontrollfluss aufräumen (IR, beide Ziele)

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

#### 3. Sprünge und Prolog (`win32`, Assembler)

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

#### 4. Befehlsauswahl (`win32`)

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

#### Nicht in dieser Etappe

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

#### Tests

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

#### Doku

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

## Arbeitsregeln für Claude Code

- **Eine Etappe nach der anderen.** Am Ende jeder Etappe: Tests grün, `go vet` sauber, `gofmt` angewendet, Commit mit aussagekräftiger Nachricht, kurzer Bericht (was geht, was fehlt, offene Fragen). Dann auf Freigabe warten.
- **Tests zuerst denken.** Jede neue Sprachfunktion bekommt mindestens ein Pascal-Testprogramm in `testdata/` mit erwarteter Ausgabe. Golden-Files nur mit `-update` neu schreiben und die Diffs prüfen.
- **Abhängigkeiten:** nur Go-Standardbibliothek im Paket `compiler`; wazero nur in `runner` und `cmd`. Nichts weiteres ohne Rückfrage.
- **WASM-Tauglichkeit des Compilers:** kein `os/exec`, keine cgo-Abhängigkeiten, Dateizugriff im Compiler nur über ein `fs.FS`-artiges Interface, damit Quelltexte aus dem Speicher kommen können. Beide `GOOS=js`- und `GOOS=wasip1`-Builds in jedem Test-Lauf prüfen.
- **Fehlermeldungen:** Format `datei.pas(zeile,spalte): Error NN: Text`, angelehnt an TP. Abbruch beim ersten Fehler.
- **Codegenerator mit CFG und auslagerbaren Variablen:** IR immer als CFG (Dispatch-Schleife für `goto`); jede Variable muss sich wahlweise in den Frame auslagern lassen (Static Links, `@x`, `var`-Parameter; geprüft mit `TestForceFrame`). Bis Etappe 20 verlangte das auch der Scheduler.
- **Keine eigenmächtigen Erweiterungen** des Sprachumfangs. Im Zweifel das Verhalten von TP 6.0 nachbilden und Abweichungen in `docs/abweichungen.md` festhalten.
- **Keine Raterei bei TP-Verhalten:** Wenn das genaue Verhalten unklar ist (Ausgabeformat, Randfälle), eine plausible Annahme treffen, im Code mit `// TP-ANNAHME:` markieren und im Bericht nennen.
- **Laufzeit in Pascal bevorzugen.** Neue Laufzeitfunktionen zuerst in `rtl/*.pas` schreiben; nur wenn das nicht geht, als Intrinsic in Go/WASM.
- **Sprache im Code** (seit Nov 28, 2026): Bezeichner englisch, im Go-Code wie in `rtl/*.pas`; Kommentare und Doku bleiben deutsch. Ausgenommen sind die Pascal-Testprogramme in `testdata/`; öffentliche Namen der Units sind ohnehin die englischen TP-Namen.
- **RTL ohne Dopplungen:** Was mehrere Units brauchen, steht einmal in `rtl/system.pas` im Interface (Name mit `_`, für Programme nicht gedacht). Kein `{$I}` für gemeinsamen Code: Eingebundener Code wird je Unit erneut übersetzt; werden mehrere Kopien benutzt, stehen sie alle im Modul.
- **`PLAN.md`, `docs/etappen.md` und `docs/abweichungen.md` pflegen:** Entscheidungen kurz festhalten; eine erledigte Etappe mit ✅ und Erledigt-Notiz nach `docs/etappen.md` verschieben und in `PLAN.md` nur eine Zeile in die Übersichtstabelle setzen. Verweise im Code lauten dann `docs/etappen.md, Etappe N`.
