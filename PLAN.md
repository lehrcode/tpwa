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

**Eingabe, `Delay` und Programmende** sind gewöhnliche Aufrufe: `Read`/`ReadLn` lesen blockierend über `fd_read` (vorher wird `Output` geleert), `Delay` wartet über `poll_oneoff`, `Halt` endet über `proc_exit`. Das Terminal bleibt im normalen Zeilenmodus. Ein Host, der das Programm beim Warten anhalten will (etwa im Browser), macht das selbst, zum Beispiel mit JSPI um `fd_read` und `poll_oneoff`.

*Bis Etappe 20* gab es einen Scheduler: Routinen, die einen Anhaltepunkt erreichten, wurden als Dispatch-Schleife mit allen Variablen im Frame übersetzt, wickelten sich beim Anhalten ab und wurden beim Fortsetzen neu durchlaufen. Er war für das Ziel `gojs` nötig und ist mit Etappe 21 entfallen (Einzelheiten in [docs/etappen.md](docs/etappen.md), Etappen 8 und 21).

## Etappen mit Akzeptanzkriterien

Einundvierzig Etappen (0 bis 40). Jede endet mit grünen Tests und einem Commit; die nächste beginnt erst danach. Nach jeder Etappe kurz berichten und auf Freigabe warten.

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
| 33 | Erste Optimierungen: Fehlerstellen, Sprünge, Befehlsauswahl `win32` | Unreleased |
| 34 | Optimierungen II: Stellen über Code-Adressen, Registervariablen, Schleifen `win32` | Unreleased |
| 35 | `QWord`/`UInt64`, `Integer`/`Cardinal` plattformabhängig statt `USize`, `MSWINDOWS` | geplant |
| 36 | Ziel `win64`: Gerüst, Laufzeit für 64 Bit, Encoder, PE32+ – erstes `.exe` | geplant |
| 37 | Ziel `win64`: vollständiger Codegenerator mit Optimierungen | geplant |
| 38 | Ziel `win64`: Windows-Schicht der Laufzeit, DLLs, Rückrufe, Unit `Windows` | geplant |
| 39 | Ziel `win64`: Laufzeitfehler, Exit-Prozeduren, Werkzeuge | geplant |
| 40 | Ziel `win64`: Registervariablen und weitere Geschwindigkeitsoptimierungen | geplant |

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
`types.Layout64` (Zeiger 8 Byte, bisher `USize` 64 Bit, `PtrDiff` = `Int64`,
`TFileRec`/`TTextRec` mit 280/552 Byte), `ir.Module.AddrVT`/`AddrMem`,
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
| 35 | `QWord`/`UInt64`, `Integer`/`Cardinal` plattformabhängig statt `USize`, Symbol `MSWINDOWS` – auf den bestehenden Zielen `wasip1` und `win32` |
| 36 | `win64`: Gerüst – Ziel, Symbole, Laufzeit für 64 Bit, Encoder, PE32+ mit `.pdata`, erstes `.exe` |
| 37 | `win64`: vollständiger Codegenerator mit den Optimierungen aus den Etappen 33 und 34 |
| 38 | `win64`: Windows-Schicht der Laufzeit, DLLs, Rückrufe, Unit `Windows`, Ressourcen, Demos |
| 39 | `win64`: Laufzeitfehler (Vectored Exception Handler, Unwind-Daten), Exit-Prozeduren, Werkzeuge |
| 40 | `win64`: Registervariablen und weitere Geschwindigkeitsoptimierungen |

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
- **Speicher und Adressen:** feste Basisadresse `0x140000000`, keine
  `.reloc`, kein ASLR (`DYNAMICBASE` aus), `LARGE_ADDRESS_AWARE` an. Code
  und Daten werden RIP-relativ angesprochen (`[rip+disp32]`); absolute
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
  flüchtigen Ganzzahl-Registern und `xmm0`–`xmm5`; in Etappe 40
  Registervariablen nach dem Verfahren aus Etappe 34 mit allen
  gesicherten Registern. `-noopt` schaltet wie unter `win32` alles ab.
- **Bibliotheken** (`library`) bleiben nur `wasip1` (Error 902 unter
  `win64` wie unter `win32`). Ziel `linux-amd64` (ELF) wäre später mit
  demselben `amd64`-Codegenerator möglich, ist aber nicht geplant.

#### Etappe 35: `QWord`, `Integer`/`Cardinal` plattformabhängig, `MSWINDOWS` (alle bestehenden Ziele)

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

**Fertig, wenn:** `QWord` und `UInt64` unter `wasip1` und `win32` mit
gleichen Ergebnissen laufen, `USize` nirgends mehr vorkommt, `Integer`/
`Cardinal` unter `Layout64` 64 Bit breit sind, die Unit `Windows`
mit den zeigergroßen Typen übersetzt, die Demos unverändert laufen und
alle Tests grün sind.

#### Etappe 36: `win64` – Gerüst, Laufzeit für 64 Bit, Encoder, PE32+, erstes `.exe`

**Ziel:** wie Etappe 23 für `win32`: Ziel und Werkzeugkette stehen, ein
einfaches Programm läuft als 64-Bit-`.exe`.

- **Ziel und Symbole:** `compiler.TargetWin64` (Wert 2), Layout
  `types.Layout64`; Symbole `WIN64`, `MSWINDOWS`, `CPU64`, `CPUX64`
  (Delphi) und `CPUX86_64` (Free Pascal); **nicht** `WIN32` und `CPUX86`
  (wie Delphi; Programme mit `{$IFDEF WIN32}` für „Windows“ stellen auf
  `MSWINDOWS` um, in docs/abweichungen.md nennen). CLI
  `pascal build -target win64`; `-o name.exe` ohne `-target` bleibt
  `win32`. `pascal run` lehnt `win64` ab wie `win32`; `pascal serve` und
  `compilereq` nehmen `"target": "win64"`.
- **Laufzeit 64-Bit-fest machen:** `rtl/system.pas` unter `Layout64` mit
  `MSWINDOWS` übersetzen: `{$IFDEF WIN32}`-Teile in Windows-allgemein
  (`MSWINDOWS`) und 32-Bit-spezifisch trennen; alle Zeiger, Handles und
  Größen als `Cardinal`/`Pointer` (aus Etappe 35), keine
  `LongInt`-Annahmen über Adressen (die `Hex32`-Konstanten,
  `_RtNames`-Tabelle mit 8-Byte-Zeigern, Zugriffe über Zeiger auf
  `Cardinal`). `rtl/win32/windows.pas` zieht nach `rtl/windows/`
  (gilt für beide Windows-Ziele). Prüfstein: Alle `testdata`-Programme
  übersetzen für `win64` bis zur IR (`TestLowerWin64`, ohne
  Codegenerator), und `TestLayout64CheckAndIR`/`frame_test` decken
  `WIN64` ab.
- **`external` unter `win64`:** Typen an der Grenze wie unter `win32`
  plus 64-Bit-Ganzzahlen; Boolesche Parameter normalisiert wie in Etappe
  29. Ganzzahlen unter 64 Bit: Die oberen Bits eines Argumentregisters
  sind nach der Windows-Konvention undefiniert; beim Empfang (Rückrufe)
  wird daher immer auf 64 Bit erweitert, beim Aufruf schreibt der Code
  volle Register. `Integer`/`Cardinal` sind hier 64 Bit; ein Ergebnis
  einer C-Funktion mit `int` muss `LongInt` sein (Etappe 35).
- **`compiler/internal/native`:** Code-Puffer mit Marken, Fixups,
  Relaxation und Reserve aus Etappe 33 (`x86.Asm` stützt sich darauf;
  `win32`-Ausgabe byte-gleich, Vergleich über alle `testdata`).
- **`compiler/internal/amd64`, Encoder:** Register `rax`–`r15`,
  `xmm0`–`xmm15`, REX (W/R/X/B), ModRM/SIB, `[rip+disp32]`, Operanden
  8/16/32/64 Bit, `movzx`/`movsx`/`movsxd`, Ganzzahlbefehle, `imul`,
  `div`/`idiv`, `cqo`/`cdq`, Schiebebefehle, `setcc`, `cmovcc`, `jmp`/
  `jcc` kurz und lang, `call` direkt/indirekt/über IAT (`call [rip+x]`),
  `push`/`pop`, SSE2 (`movsd`, `movss`, `movq`, `movdqu`, `addsd` …,
  `cvtsi2sd`/`cvttsd2si`/`cvtsd2si` mit 32 und 64 Bit, `ucomisd`,
  `pand`/`por`/`pxor`/`pandn` für Mengen). Tabellengetriebene Tests
  (Befehl → Bytes nach Intel-Handbuch); zusätzlich, wenn `objdump`
  vorhanden ist, ein Gegenlesen aller Testbefehle.
- **`obj` und `pe`:** Relocations `Abs64` und `Rel32` (RIP-relativ, auch
  auf Daten); PE32+ (Magic `0x20B`, Maschine `0x8664`, 64-Bit-Basis und
  Stack-/Heap-Felder, IAT/ILT mit 8-Byte-Einträgen, Ordinal-Bit 63),
  Abschnitte `.text`, `.rdata`, `.data`, `.idata`, `.pdata` (Verzeichnis
  `IMAGE_DIRECTORY_ENTRY_EXCEPTION`) und Unwind-Daten in `.rdata`, `.rsrc`
  unverändert aus Etappe 30. `{$APPTYPE}`, `{$M}` (Stack-Reserve) wie
  unter `win32`. Tests: Kopf-Felder, Importe, `.pdata` sortiert und
  lückenlos.
- **Codegenerator (Teilmenge):** `i32`/`i64`-Arithmetik und Vergleiche,
  Kontrollfluss aus dem CFG, Frames über `rbp` mit Unwind-Daten (Prolog
  `push rbp` / gesicherte Register / `sub rsp,N` / `lea rbp,[rsp+X]`,
  Epilog in der Form, die der Unwinder von Windows erkennt: `lea rsp`/
  `add rsp`, `pop`s, `ret`), Static Links, Stackprüfung und Proben ab 4 KB,
  direkte, indirekte und Import-Aufrufe mit Schattenbereich und
  ausgerichtetem `rsp` (fester Ausgabebereich im Frame, kein `push` für
  Argumente), `Copy`/`Fill`, `Halt` über `ExitProcess`, Ausgabe über
  `WriteFile`. Alles andere: Error 902 „win64: … ab Etappe 37“.
- **Vorläufig bis Etappe 39:** `ir.Trap` endet mit
  `ExitProcess(Fehlernummer)`; Ausnahmen enden mit dem Code von Windows.

**Tests:** Encoder- und PE-Tests; `TestLowerWin64`; `TestCompileWin64`
(übersetzt, was die Teilmenge kann); `testdata/win64/erstes.pas`
(Schleife, `if`, `Halt(3)`) unter Windows/Wine64.

**Fertig, wenn:** das Programm mit Schleife, `if` und `Halt(3)` als
64-Bit-`.exe` unter Windows (bzw. Wine64) Exit-Code 3 liefert, die
`win32`-Ausgabe nach dem Umzug nach `native` byte-gleich ist und alle
`testdata` für `win64` bis zur IR übersetzen.

#### Etappe 37: `win64` – vollständiger Codegenerator mit Optimierungen

**Ziel:** alle IR-Befehle, damit alle `testdata`-Programme unter `win64`
dieselbe Ausgabe liefern wie unter `wasip1` (außer Fehlerstellen,
Etappe 39); der Code ist von Anfang an so gut wie der von `win32` nach
Etappe 34 (Registervariablen erst in Etappe 40).

- **Vollständig:** Gleitkomma mit SSE2 (`Double` in `xmm`, `Single` nur
  im Speicher und an der Grenze, `Int64`/`QWord`/`Comp` ↔ `f64` direkt mit
  `cvtsi2sd`/`cvttsd2si` 64 Bit, `QWord` → `f64` mit Korrektur, kein
  x87), `Int64`/`QWord` als ein Register (die Hilfsroutinen von `win32`
  entfallen; `idiv` mit Prüfung auf `Low(Int64) div -1` → Fehler 200 wie
  heute), Mengen mit 128-Bit-SSE, Strings, Records, Arrays, Objekte mit
  VMT (8-Byte-Einträge), prozedurale Werte (Code-Adressen, 8 Byte),
  verschachtelte Routinen, `goto`, `with`, `Exit`, `Break`/`Continue`,
  `ExitProc`, initialisierte Variablen. Stellen wie unter `win32` nach
  Etappe 34: `PlacePos` mit `HardwarePC`, Tabelle über Code-Adressen in
  `.rdata`, `SetPos` nur noch vor Aufrufen der Laufzeit, indirekten
  Aufrufen und `external` (`mov dword [rip+_RtPos], imm32`).
- **Wertestapel** wie `x86/vstack.go`, aber mit den flüchtigen Registern
  `rax`, `rcx`, `rdx`, `r8`–`r11` und `xmm0`–`xmm5`: deutlich weniger
  Auslagerungen. Über eine Anweisung hinweg bleibt nichts in Registern
  (bis Etappe 40).
- **Aus Etappe 33 übernommen** (über `native` und eigene Muster):
  kurze Sprünge mit Relaxation, Prolog ohne Füllung und mit kurzen
  Konstanten, Blockreihenfolge mit Schleifentiefe, gemeinsame Abbrüche,
  Array-Elemente wie unter `win32` (Index mit `shl` im Register, Basis und
  Untergrenze im Versatz; SIB nur, wenn Messungen auf x86-64 dafür
  sprechen), `shl`/`lea` statt `imul` mit Zweierpotenz/3/5/9, `test r,r`
  statt `cmp r,0`, Rechnen im Speicher nur über Adressen,
  Weiterreichen von Aufrufergebnissen in `rax`/`xmm0`, `xor r32,r32` für 0
  (32-Bit-Form, setzt die oberen Bits mit 0); aus Etappe 34 Werte im Block
  merken, Schleifen rotieren, `cmp [m],imm`, Division durch Konstanten
  (auch für `Int64`/`QWord` mit `imul`/`mul` 64 Bit und `rdx`).
- **Zusätzlich für x86-64:**
  - Argumente, deren Ausdruck keinen Aufruf enthält, werden direkt in
    `rcx`/`rdx`/`r8`/`r9`/`xmm0`–`xmm3` berechnet statt über den
    Wertestapel und den Ausgabebereich.
  - Konstanten bis 32 Bit mit `mov r32, imm32` (5 Byte), 64-Bit-
    Konstanten nur, wo nötig, mit `mov r64, imm64`.
  - Vergleiche mit anschließendem `Branch` direkt als `cmp` + `jcc`
    (ohne `setcc`), `Boolean`-Ergebnisse aus Vergleichen mit `setcc`.
  - Kleine `Copy`/`Fill` mit fester Länge bis 64 Byte als Folge von
    `mov`/`movdqu` statt `rep movsb`.
- `-noopt`: nur die direkte Übersetzung (Wertestapel bleibt).

**Tests:** `TestProgramsWin64` wie `TestProgramsWin32` (Windows, WSL oder
Wine64; sonst übersprungen), gleiche `*.out`, eigene `win64Skip`-Liste mit
Grund (leer am Ende von Etappe 39). Weil `Integer`/`Cardinal` unter `win64`
64 Bit breit sind, weichen Ausgaben ab, die von deren Breite abhängen
(Überlauf, `SizeOf`, `High(Integer)`, `MaxInt`, Speicherangaben): Solche
Programme bekommen eine `name.win64.out`, die der Test bevorzugt; soll ein
Test gerade den 32-Bit-Überlauf prüfen, wird er auf `LongInt`
umgestellt (Durchsicht aller `testdata`, jede Datei im Bericht nennen); `TestCompileWin64` übersetzt alle
Programme auch ohne Windows; zusätzlich mit `NoOptimize`. Encoder-Tests
für jeden neuen Befehl. `testdata/win64`: `Int64`/`QWord` an Grenzen
(`Low(Int64) div -1`, Schieben um 63/64), Gleitkomma-Umwandlungen,
Rekursion mit vielen Argumenten (mehr als 4, gemischt Ganzzahl/
Gleitkomma), verschachtelte Routinen mit Static Link, Adressen über 4 GB
(großer Heap, `Int64(Pointer)`, `P - Q`; Hinweis auf
`AllocationPreference` aus testdata/README.md). Größentest wie Etappe 33
mit `size.golden` für `win64`.

**Fertig, wenn:** alle Programme mit `*.out` unter `win64` dieselbe
Ausgabe liefern (bis auf die Liste mit Fehlerstellen), auch mit `-noopt`.

#### Etappe 38: `win64` – Windows-Schicht der Laufzeit, DLLs, Rückrufe, Unit `Windows`

**Ziel:** alles, was Etappe 25 für `win32` gebracht hat, unter `win64`.

- Dateien, Verzeichnisse, Uhr, Argumente, Umgebung, Konsole (VT und UTF-8
  wie `win32`; unter Windows 7 gibt es kein VT, die Sequenzen erscheinen
  roh wie bei `win32` auf alten Systemen). **Prüfen:** Die Konsole von
  Windows 7 meldet bei Codepage 65001 nach `WriteFile` die Zahl der
  Zeichen statt der Bytes; die Ausgabe darf daraus keine Wiederholung
  machen (Ausgabe in Konsolen besser über `WriteConsoleW` nach
  UTF-16-Umwandlung, falls `GetConsoleMode` gelingt; Entscheidung in der
  Etappe, gilt dann auch für `win32`).
- Heap über `VirtualAlloc` mit der Vorgabe aus den Entscheidungen.
- `external` aus beliebigen DLLs, Rückrufe (Fensterprozedur,
  `EnumWindows`, `SetTimer`), `{$APPTYPE GUI}` mit `MessageBoxW`,
  Ressourcen (`{$R}`, `{$ICON}`, `{$MANIFEST}`) in PE32+, `HInstance`.
- Unit `Windows` für beide Ziele aus Etappe 35; was es nur unter 64 Bit
  gibt oder anders heißt, über `{$IFDEF WIN64}`. Strukturen mit Zeigern
  und Handles (`TMsg`, `TWndClassExW` …) richten sich über die Typen
  selbst richtig aus; Test der Größen gegen die SDK-Werte (`TMsg` 48 Byte,
  `TWndClassExW` 80 Byte unter `win64`).
- Demos (`notepad`, `fenster`) laufen unter beiden Windows-Zielen aus
  demselben Quelltext; nötige Anpassungen (z. B. `GetWindowLongPtrW`)
  gehen auch unter `win32`.

**Tests:** `testdata/win32` läuft auch als `win64` (Verzeichnis in
`testdata/windows` umbenennen; Programme, die nur ein Ziel betreffen,
mit Zielsymbol im Namen oder einer Liste); Rückrufe mit fünf und mehr
Argumenten; GUI-Fehlermeldung; Ressourcen im PE32+.

**Fertig, wenn:** alle Windows-Tests unter `win64` dieselbe Ausgabe wie
unter `win32` liefern und beide Demos als 64-Bit-Programme unter Windows
10/11 und (von Hand) Windows 7 laufen.

#### Etappe 39: `win64` – Laufzeitfehler, Exit-Prozeduren, Werkzeuge

**Ziel:** Laufzeitfehler mit Datei, Zeile und Routine wie unter `win32`,
auch bei Ausnahmen der CPU, ohne dass ein Fehler in fremdem Code
falsch gedeutet wird.

- **Stellen:** `_RtPos`, Stellentabelle (Etappe 33) und Tabelle über
  Code-Adressen (Etappe 34), 8-Byte-Zeiger in `_RtNames`; geprüfte Fehler
  (`ir.Trap`) wie unter `win32` über `_ErrorTrap`.
- **Ausnahmen:**
  - `AddVectoredExceptionHandler(1, …)`: Liegt `ExceptionAddress` im
    eigenen `.text`, wird daraus sofort ein Laufzeitfehler an der Stelle
    aus der Tabelle über Code-Adressen, sonst an `_RtPos` (200 für
    Division durch 0 und Überlauf bei `idiv`, 202 Stapelüberlauf, 216
    Zugriffsverletzung) – Windows muss dafür nicht abwickeln. Ausnahmen in
    fremdem Code gibt der Handler weiter (`EXCEPTION_CONTINUE_SEARCH`):
    DLLs fangen manche ihrer Ausnahmen selbst.
  - `SetUnhandledExceptionFilter` wie unter `win32` für Ausnahmen, die
    niemand fängt (z. B. `nil` an eine API-Funktion übergeben): Fehler 216
    an der zuletzt gemerkten Stelle.
  - `.pdata`/`.xdata` für **jede** Routine samt Hilfsroutinen, damit
    Windows bis zum Filter abwickeln kann; ohne sie ist der Weg zum Filter
    nicht verlässlich. Test: Die Unwind-Daten jeder Routine passen zu
    ihrem Prolog (Codegenerator-Test, der Prolog und Unwind-Codes
    gegeneinander prüft).
  - Stapelüberlauf: `SetThreadStackGuarantee` beim Start (z. B. 32 KB),
    damit Handler und Meldung noch Stack haben; die Stackprüfung im
    Prolog (202 an der Deklaration) bleibt der Normalfall.
  - Ausnahmen in Fensterprozeduren: Unter 64-Bit-Windows 7 verschluckt
    Windows Ausnahmen in Rückrufen aus dem Kernel (z. B. `WM_PAINT`)
    ohne Weiteres; der Vectored Handler kommt vorher zum Zug, deshalb
    meldet TPWA sie trotzdem. Test mit einem Fehler in `WM_PAINT`.
- Exit-Prozeduren, `ExitCode`, `ErrorAddr` (`Ptr(0, Zeile)` wie bisher),
  Fehler in Exit-Prozeduren, `Halt` in Rückrufen wie unter `win32`.
- `-nolines` ohne Tabelle; `-noopt`.
- **Werkzeuge und Doku:** VS-Code-Erweiterung (Ziel `win64` in den
  Aufgaben), README, docs/abweichungen.md (Spalte bzw. Zeilen „Ziel
  `win64`“), PLAN.md „Architektur“, CHANGELOG, Version.

**Tests:** alle erwarteten Laufzeitfehler aus `testdata` unter `win64`
(`win64Skip` leer); eigene Fälle für Zugriffsverletzung, Stapelüberlauf
durch Rekursion, Division durch 0 in `Int64`/`QWord`, Fehler in einer
DLL-Funktion (unbehandelt) und in einer Fensterprozedur.

**Fertig, wenn:** alle Tests unter `win64` grün sind wie unter `win32`,
einschließlich der Fehlermeldungen, und eine 64-Bit-`.exe` unter
Windows 7 (VM, von Hand) Laufzeitfehler richtig meldet.

#### Etappe 40: `win64` – Registervariablen und weitere Geschwindigkeitsoptimierungen

**Ziel:** Schleifen und kleine Routinen spürbar schneller, ohne
aufwendige Registerzuteilung (keine Lebensdaueranalyse, keine Intervalle).

- **Registervariablen** nach dem Verfahren aus Etappe 34
  (`analysis.RegCandidates`, dieselben Kandidaten und Ausschlüsse, auch
  globale Variablen, die nur im Hauptprogramm vorkommen), aber mit bis zu
  7 Ganzzahl- oder Adressvariablen in `rbx`, `rsi`, `rdi`, `r12`–`r15`
  (auch `Byte`/`Word`/`Boolean` erweitert im Register, `Int64`/`QWord`) und
  bis zu 10 `Double`-Variablen in `xmm6`–`xmm15`. Gesichert werden nur die
  benutzten Register (`push`/`movdqu` im Prolog, Unwind-Codes
  `UWOP_PUSH_NONVOL`/`UWOP_SAVE_XMM128`). Werteparameter in Registern
  werden im Prolog aus `rcx`/… übernommen.
- **Muster mit Registervariablen:** `inc`/`add` direkt im Register,
  Vergleich `cmp reg, imm` für Schleifenenden, Array-Zugriff
  `[base+reg*s]` mit Index im Register.
- **Routinen ohne Aufrufe** (Blätter) brauchen keinen Schattenbereich und
  keinen Ausgabebereich; Frame und Stackprüfung bleiben (einfacher für
  Unwind-Daten und Fehlerstellen).

**Tests:** alle Tests unter `win64`, auch mit `-noopt`, gleiche Ausgabe;
neue Fälle: Variable in Register und gleichzeitig Laufzeitfehler (Wert
nach Exit-Prozedur), Rekursion mit Registervariablen (Sichern und
Wiederherstellen), verschachtelte Routinen (Variable des Äußeren darf
nicht ins Register), `var`-Parameter, `with`, `goto` aus Schleifen,
`Double`-Akkumulator in `xmm6`, `Byte`-Zähler im Register. Codegenerator-
Test: Unwind-Daten passen auch mit gesicherten `xmm`. Benchmarks aus
`testdata/bench` (Etappe 33)
unter `win32` und `win64` vor und nach der Etappe, Tabelle in
docs/etappen.md.

**Fertig, wenn:** alle Tests grün sind, die Schleifen-Benchmarks unter
`win64` messbar schneller sind als nach Etappe 37 und als unter `win32`,
und `size.golden` für `win64` nicht wächst.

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
