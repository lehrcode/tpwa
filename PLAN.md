# Projektplan Turbo Pascal WebAssembly (TPWA): Turbo-Pascal-5.0-Compiler nach WASM in Go

Nov 24, 2026 · @Christian Winkler

## Ziel und Rahmenbedingungen

Wir bauen in Go **Turbo Pascal WebAssembly** (kurz **TPWA**; bis Version 0.3 hieß das Projekt WasmPascal, Modul `github.com/lehrcode/wasmpascal`), einen Compiler, der Turbo-Pascal-5.0-Quelltext in WebAssembly übersetzt (bis Etappe 15: Turbo Pascal 4.0). Modulpfad: `github.com/lehrcode/tpwa`; die CLI heißt `pascal`. Der Compiler läuft nativ; das Paket `compiler` lässt sich auch selbst nach WASM kompilieren (`GOOS=js`/`GOOS=wasip1`). Einen eigenen Interpreter gibt es nicht: `pascal run` kompiliert und führt das Modul sofort in wazero aus.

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

**Direktiven:** Unterstützt werden `{$I datei}` (auch `{$INCLUDE datei}` wie Delphi, seit Etappe 30), `{$I-}`/`{$I+}` mit `IOResult`, `{$V-}`/`{$V+}` (seit Etappe 22a), `{$APPTYPE CONSOLE|GUI}` (wie Delphi, seit Etappe 23), die Ressourcen-Direktiven `{$R datei}`/`{$RESOURCE datei}`, `{$ICON datei}` und `{$MANIFEST datei}` (nur `win32`, unter `wasip1` übergangen; seit Etappe 30) sowie `{$DEFINE}`, `{$UNDEF}`, `{$IFDEF}`, `{$IFNDEF}`, `{$IFOPT}`, `{$ELSE}` und `{$ENDIF}` (`{$UNDEF}` und `{$IFOPT}` seit Etappe 1, weil TP 4.0 sie kennt). Von `{$M stack,heapmin,heapmax}` werden Stackgröße und `heapmax` ausgewertet, `heapmin` nur geprüft (siehe Größengrenzen). Alle anderen werden ignoriert, auch `{$A-}` (TP 5.0; Records und Arrays sind immer natürlich ausgerichtet), aber für `{$IFOPT}` mitgeführt. Boolesche Ausdrücke werden immer mit Kurzschlussauswertung berechnet (entspricht `{$B-}`).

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

Eine Pipeline mit einem einzigen Backend: Quelltext → Lexer → Parser → AST → Typprüfung → IR als Kontrollflussgraph → WASM-Codegenerator → eigener Binär-Encoder → `.wasm`. Die Laufzeitbibliothek ist zum größten Teil in Pascal geschrieben und wird wie eine normale Unit mitübersetzt.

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
)

type Options struct {
    Target       Target
    FS           fs.FS    // Quelltexte; z. B. ein fstest.MapFS
    IncludePaths []string // Suchpfade für Units und {$I}
    Defines      []string // wie {$DEFINE}
    StackSize    int      // 0 = {$M} oder 1 MB
    NoLines      bool     // ohne Zeilentabelle und Name Section
}

type Result struct {
    Wasm []byte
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
    Stdin          io.Reader         // zeilenweise; das Terminal bleibt im Zeilenmodus
    Stdout, Stderr io.Writer
    Dirs           map[string]string // Gastpfad → Hostverzeichnis für Dateizugriffe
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
compiler/           Öffentliche API: Compile, Check, Options, Result, Diagnostic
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
rtl/                Laufzeit in Pascal: system.pas, crt.pas, dos.pas, strings.pas; rtl.go exportiert rtl.FS (go:embed)
runner/             Öffentliche API: Run, Options; wazero-Host, Dateisystem
testdata/           Pascal-Testprogramme mit erwarteter Ausgabe (*.pas + *.out)
```

&#91;embedded content: Compiler-Pipeline · 8 Stufen, Ziel wasip1\]

Die Laufzeit-Units aus `rtl/` laufen durch dieselbe Pipeline wie das Anwenderprogramm und erreichen den Host ausschließlich über WASI-Aufrufe.

## Typabbildung und Speichermodell

Alle skalaren Typen werden auf WASM-Werttypen abgebildet. Aggregate liegen im linearen Speicher mit natürlicher Ausrichtung.

| Turbo Pascal | In WASM-Werten | Im Speicher |
| --- | --- | --- |
| Byte, ShortInt, Char, Boolean | `i32` | 1 Byte; jede Zuweisung kürzt auf 8 Bit |
| SmallInt, Word, WideChar | `i32` | 2 Byte; jede Zuweisung kürzt auf 16 Bit (seit Etappe 14; `Word` vorher 4 Byte ohne Kürzung) |
| Integer | `i32` | 4 Byte, Bereich wie LongInt (`MaxInt` = 2147483647) |
| LongInt | `i32` | 4 Byte |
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
2. Typisierte Konstanten, Konstanten des Compilers (Strings, Mengen) und initialisierte globale Variablen im Datensegment, das im Modul steht; an seinem Anfang (`DataBase` bis `RoEnd`) die `PChar`-Literale, schreibgeschützt: Jeder Schreibzugriff über einen Zeiger prüft `Adresse < RoEnd` statt `= 0` (Runtime error 216, seit Etappe 19); dahinter, auf 16 Byte ausgerichtet, die nicht initialisierten globalen Variablen (BSS). Das BSS steht nicht im Modul, weil frischer WASM-Speicher ohnehin 0 ist (seit Etappe 12).
3. Schatten-Stack, wächst nach unten. Er nimmt Records, Arrays, Strings und Mengen als lokale Variablen auf, außerdem alle Locals, deren Adresse gebraucht wird (`var`-Argumente, `@x`) oder auf die innere Prozeduren zugreifen.
4. Heap für `New`/`Dispose`/`GetMem`/`FreeMem`/`Mark`/`Release`: ein einfacher Free-List-Allocator, wächst bei Bedarf mit `memory.grow`. `MemAvail`/`MaxAvail` liefern plausible Werte.

**Größengrenzen:** Die 64-KB-Grenze von TP 4.0 entfällt. Was dort mit „Structure too large“ abgelehnt wurde, ist hier erlaubt.

- Eine einzelne Struktur (Array, Record) darf höchstens 2 GB groß sein, damit Größen und Offsets als vorzeichenbehaftete `i32` sicher bleiben. Größer → Compilerfehler.
- Globale Variablen sind nur durch den linearen Speicher begrenzt (wasm32: höchstens 4 GB; Browser und Laufzeitumgebungen setzen oft niedrigere Grenzen).
- Der Schatten-Stack hat standardmäßig 1 MB. Einstellbar über die Option `-stack` oder den ersten Wert von `{$M stack,heapmin,heapmax}` im Hauptprogramm. Ein Überlauf bricht mit `Runtime error 202` ab, wie in TP.
- Der Heap wächst bei Bedarf mit `memory.grow`; eine einzelne Anforderung per `New`/`GetMem` darf ebenfalls größer als 64 KB sein. Ist kein Speicher mehr zu bekommen: `Runtime error 203`. `MemAvail` und `MaxAvail` liefern `LongInt`-Werte auch jenseits von 640 KB. `heapmax` aus `{$M}` begrenzt den Heap unter beiden Zielen wörtlich (in Byte, höchstens 1,5 GB, sonst Error 17; `{$M 16384,0,655360}` ergibt also 640 KB Heap wie unter DOS, `heapmax` 0 keinen Heap); `heapmin` wird nur geprüft (nicht größer als `heapmax`). Der Compiler trägt den Wert in die Variable `_HeapMax` der Laufzeit ein.

**Adressfunktionen:** Das Segment-Modell von DOS gibt es nicht; die zugehörigen Funktionen werden so abgebildet:

| Funktion | Verhalten |
| --- | --- |
| `Addr(x)`, `@x` | lineare Adresse als Zeiger, wie gewohnt |
| `Ofs(x)` | lineare Adresse als `LongInt` (nicht `Word`) |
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

Zweiunddreißig Etappen (0 bis 31). Jede endet mit grünen Tests und einem Commit; die nächste beginnt erst danach. Nach jeder Etappe kurz berichten und auf Freigabe warten.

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
| 31 | Bibliotheken mit `library` und `exports` | geplant |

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
  **nicht** gesetzt, damit Adressen als `LongInt` positiv bleiben). Seit
  Etappe 30 auch Ressourcen: `.res`/`.ico`/Manifest lesen (`pe/res.go`) und
  als letzten Abschnitt `.rsrc` schreiben (`pe/rsrc.go`); gesammelt und
  geprüft werden sie in `compiler/resources.go`.
- Die Laufzeit bleibt eine Pascal-Unit; nur ihre unterste Schicht hat je
  Ziel eine eigene Fassung (`{$IFDEF WASIP1}` / `{$IFDEF WIN32}`), siehe
  Etappe 25. Vordefiniertes Symbol `WIN32`; `TPWA`, `VER60` usw. bleiben.

**Speichermodell:** echte 32-Bit-Zeiger statt eines nachgebildeten
linearen Speichers. Der Heap-Allocator der Laufzeit bleibt unverändert:
`_HeapBase`, `_MemSize` und `_MemGrow` bilden unter `win32` einen mit
`VirtualAlloc` reservierten Adressbereich nach (Größe aus `heapmax` von
`{$M}`, auf 64 KB aufgerundet, Vorgabe 256 MB, Commit bei Bedarf), Seitengröße wie
bisher 64 KB. Datensegment und BSS sind Abschnitte der `.exe`; der Stack
ist der Prozess-Stack (Größe aus `{$M}` als `SizeOfStackReserve`).
Prüfungen: `nil` und Schreiben in die ersten 64 KB wie bisher (Windows
hält sie ohnehin frei); `PChar`-Literale und VMTs liegen im Datenabschnitt,
Schreibversuche fängt die Prüfung im Code ab (216, `fnState.readOnly`).
Laufzeitfehler meldet die `.exe` selbst (Etappe 26, siehe
docs/etappen.md).

**Spätere Option (nicht geplant):** Ziel `linux386` mit ELF-Ausgabe
(`compiler/internal/elf`) und einer Laufzeitschicht über Linux-Systemaufrufe
(`int 0x80`); der Codegenerator bleibt derselbe.

### Etappe 31: Bibliotheken mit `library` und `exports`

**Ziel:** Aus Pascal-Quelltext entsteht ein WASM-Modul, dessen Routinen ein
Host (Go, `node:wasi`, wasmtime …) aufrufen kann. Baut auf `Int64` und den
Typregeln für `external` (Etappe 17) und auf der Erreichbarkeit (Etappe 18)
auf: Exportierte Routinen sind zusätzliche Wurzeln – sowohl beim verzögerten
Lowering in `ir.Lower` (`enqueue`) als auch in `analysis.Reachable`. Seit
Etappe 21 gibt es keinen Scheduler mehr; exportierte Pascal-Routinen bekommen
aber eine dünne Export-Hülle für Typwandlungen an der Host-Grenze (`Single` ↔
`f32`, `Comp` ↔ `i64`, `Boolean`-Normalisierung) und zum Leeren von `Output`
(`_Done`) vor der Rückkehr, damit interne und rekursive Aufrufe unberührt
bleiben. Ursprünglich als Etappe 19/20 geplant, nach Etappe 20 (nur `wasip1`)
und 21 (ohne Scheduler) überarbeitet und nach Rückfrage (Nov 30, 2026) ans
Ende geschoben; vor der Umsetzung am Dec 6, 2026 an den Stand nach Etappe 30
angepasst. Nur für das Ziel `wasip1`; unter `win32` (Etappen 23–26) gibt es
keine `.dll` mit Exporten, `library` mit `-target win32` ist Error 902 (in
`Compile` und `Check`).

**Entscheidungen (nach Rückfrage):**

- Exporte gibt es nur in Bibliotheken (`library`), nicht in Programmen oder
  Units: Ein Programm endet nach dem Hauptprogramm über `proc_exit`, danach
  ließe sich nichts mehr aufrufen.
- Nur für das Ziel `wasip1`; eine Bibliothek ist ein WASI-Reactor.
- Nur einfache Typen an der Grenze (Error 909); keine strukturierten
  Funktionsergebnisse, keine prozeduralen Typen, keine Dateien oder Objekte.
- Qualifizierte Namen (`UnitName.Routine`) in `exports` funktionieren wie in
  Turbo/Borland Pascal 7.
- `begin … end.` ist in einer `library` Pflicht wie in Delphi (`begin` darf
  nicht weggelassen werden).
- Leere Exportnamen (`name ''`) sind verboten (Error 916).
- Wieder aufgenommen nach Rückfrage (Nov 29, 2026); präzisiert Dec 6, 2026.

#### Sprache

```pascal
library Mathe;

type
  PLongInt = ^LongInt;

function Quadrat(X: LongInt): LongInt;
begin
  Quadrat := X * X
end;

function Summe(P: Pointer; N: LongInt): Int64;
var
  I: LongInt;
begin
  Result := 0;
  for I := 0 to N - 1 do
    Result := Result + PLongInt(LongInt(P) + 4 * I)^
end;

exports
  Quadrat,
  Quadrat name 'square',
  Summe;

begin
  { Initialisierung, läuft einmal in _initialize }
end.
```

| Thema | Festlegung |
| --- | --- |
| Kopf | `library Name;` statt `program Name;` (Name ist Pflicht). `library` und `exports` bleiben normale Bezeichner; der Parser erkennt sie nur am Anfang der Datei bzw. als Abschnitt im Deklarationsteil auf oberster Ebene, wie Standarddirektiven. `exports` in einem Programm, einer Unit oder einer verschachtelten Prozedur ist Error 5 (Syntax error). |
| `exports` | Ein oder mehrere Abschnitte im Deklarationsteil der Bibliothek (nach den Routinen, die sie nennen), wie in BP 7/Delphi. Einträge `[UnitName.]Routine [name 'exportname']`, durch Komma getrennt; dieselbe Routine darf unter mehreren Namen exportiert werden. Qualifizierte Namen folgen TP/BP 7: `UnitName` ist eine eingebundene Unit (oder `System`), `Routine` eine Routine aus deren `interface`. Ohne `name` ist der Exportname der unqualifizierte Pascal-Name der Routine in der deklarierten Schreibweise (`MeineUnit.Foo` → `Foo`; `Dos.GetEnv` geht nicht: Strings, Error 909). `index` und `resident` aus BP 7 werden nicht unterstützt (Error 902). |
| Erlaubt | Routinen auf oberster Ebene der Bibliothek oder im Interface einer Unit, auch `external` (dann wird der Import weitergereicht). Nicht erlaubt: Standardroutinen (`GetMem`, `WriteLn` …), Objektmethoden und Bezeichner, die keine Routine sind → Error 143. |
| Namen | Exportnamen sind case-sensitive eindeutig (wie in WASM), dürfen nicht leer sein (`name ''`) und nicht mit den internen Exporten kollidieren (`memory`, `_initialize`, `_start`, `_exit`, `__rt_*`, alles mit `_` am Anfang); sonst Error 916 („Duplicate or reserved export name“, `ErrInvalidExportName`). |
| Typen | wie bei `external` (Etappe 17, Error 909), **ohne** prozedurale Typen (auch `stdcall`/`cdecl`-Prozedurtypen sind an `exports` Error 909, weil die WASM-Funktionstabelle privat ist) und ohne `File`/`Object` (auch nicht als `var`-Parameter). Alle skalaren Typen sind erlaubt (inkl. `LongWord`/`Cardinal`, `PWideChar`, `LongBool`, `Single`, `Comp`), `var`- und untypisierte Parameter sowie strukturierte `const`-Parameter als Adresse im dokumentierten Layout (z. B. String: Längenbyte + Bytes); keine strukturierten Funktionsergebnisse. Speicher für den Host stellt die Bibliothek bei Bedarf selbst bereit (eigene exportierte Routinen mit `GetMem`/`FreeMem`). |
| Hauptblock | `begin … end.` der Bibliothek ist Pflicht (wie in Delphi; `begin` darf nicht weggelassen werden) und läuft in `_initialize`, nach den Initialisierungsteilen der Units, genau einmal. |

#### Modul (WASI Reactor)

- Exporte: `memory`, `_initialize` statt `_start`, `_exit` und die
  `__rt_*`-Globalen wie bisher (`tpwa.lines` ebenso), dazu je Exporteintrag
  eine Funktion.
- **Export-Hüllen:** Jede exportierte Pascal-Routine erhält eine dünne
  Hüllfunktion (bei Mehrfachexport derselben Routine geteilt): Sie wandelt
  `Single` (`f32` ↔ `f64`) und `Comp` (`i64` ↔ `f64`), normalisiert
  eingehende `Boolean`-Parameter (`lowByteBool`), ruft die eigentliche
  Routine auf und leert vor der Rückkehr `Output` (`_Done`). Interne und
  rekursive Pascal-Aufrufe rufen weiter die eigentliche Routine direkt auf.
  Re-exportierte `external`-Routinen werden direkt als Import exportiert
  (`codegen` nimmt auch Importe auf, die nur exportiert und nirgends in
  Pascal aufgerufen werden).
- `_initialize` führt Laufzeit- und Unit-Initialisierung und den Hauptblock
  aus, leert `Output` (`_Done`) und kehrt zurück (kein `_Halt(0)` / kein
  `proc_exit`). Der Host ruft es einmal vor allen anderen Exporten
  (WASI-Reactor-Konvention).
- **Ein- und Ausgabe:** `ReadLn` und `Delay` blockieren wie in Programmen
  (kein Scheduler). `_initialize` und jede exportierte Pascal-Routine leeren
  vor der Rückkehr `Output` (`_Done`), damit Ausgaben von Host und Bibliothek
  in der richtigen Reihenfolge erscheinen. Andere offene Textdateien leert
  der Pascal-Code selbst mit `Flush`/`Close` (wie beim Programmende).
- **`Halt` und Laufzeitfehler** in einer exportierten Routine oder in
  `_initialize`:
  - Bei `Halt(Code)` laufen die Exit-Prozeduren, `Output` wird geleert, dann
    endet die Instanz über `proc_exit(Code)`.
  - Bei einem Laufzeitfehler (Trap) ruft der Go-Runner wie bei `Run` den
    Export `_exit` auf (Exit-Prozeduren laufen, `Output` wird geleert,
    Instanz endet über `proc_exit`) und liefert `*runner.RuntimeError` (oder
    `*runner.ExitError{Code}`, falls eine Exit-Prozedur `ErrorAddr := nil`
    setzt). Fremde WASI-Hosts (`wasmtime`, `node:wasi`), die `_exit` nicht
    kennen, sehen bei einem Laufzeitfehler einen WASM-Trap.
  - Nach `Halt` oder einem Laufzeitfehler ist die Instanz unbrauchbar; jeder
    weitere Aufruf liefert einen Fehler. `Close` schließt die Instanz ohne
    Exit-Prozeduren (WASI-Reactor kennt kein `_finalize`).
  - `// TP-ANNAHME`: In BP 7 beendete `Halt` in einer DLL den ganzen Prozess.

#### Go-API

```go
lib, err := runner.Load(ctx, res.Wasm, runner.Options{Stdout: os.Stdout})
if err != nil { … }            // auch Fehler aus _initialize
defer lib.Close(ctx)

r, err := lib.Call(ctx, "square", runner.EncodeI32(7))
fmt.Println(runner.DecodeI32(r[0]))    // 49
```

- `compiler.Result`: neues Feld `Library bool`, damit Aufrufer und `pascal
  run` Bibliotheken direkt erkennen können. `compiler.Check` lehnt `library`
  mit `TargetWin32` ebenso mit Error 902 ab wie `Compile`.
- `runner.Load(ctx, wasm, opts) (*Library, error)`: instanziiert mit
  `WithStartFunctions()` und ruft `_initialize` selbst (damit Traps in
  `_initialize` die `__rt_*`-Globalen auslesbar lassen); bei Fehlern wird
  die Runtime geschlossen. Ein abgelaufener `Load`-Context darf eine
  erfolgreich geladene `Library` nicht nachträglich schließen. `Options` wie
  bei `Run` (Stdin/Stdout/Stderr, Dirs, Env, Imports aus Etappe 17). Ein
  Modul ohne `_initialize` (also ein Programm) ist ein Fehler, ebenso
  `runner.Run` mit einer Bibliothek. Fehlende Importe meldet `Load` wie
  `Run` vor dem Start.
- `(*Library).Call(ctx, name string, args ...uint64) ([]uint64, error)`:
  ruft einen Pascal-Export auf; interne Namen (mit `_` am Anfang, insb.
  `_initialize` und `_exit`), unbekannte Namen, falsche Argumentzahl sowie
  Aufrufe nach `Close`/`Halt`/Trap sind Fehler. Bei `Halt` (auch `Halt(0)`)
  oder unterdrückter Fehlermeldung (`ErrorAddr := nil`) liefert `Call` (bzw.
  `Load`) `*runner.ExitError{Code int}`, bei Laufzeitfehlern
  `*runner.RuntimeError`.
- Wert-Helfer in `runner` ohne `wazero/api` in der öffentlichen API:
  `EncodeI32`/`DecodeI32`, `EncodeU32`/`DecodeU32`, `EncodeI64`/`DecodeI64`,
  `EncodeF32`/`DecodeF32`, `EncodeF64`/`DecodeF64`.
- `(*Library).Memory() runner.Memory` (dieselbe Schnittstelle wie bei
  Host-Funktionen aus Etappe 17), `Exports() []string` (nur die
  Pascal-Exporte ohne `memory`, `_initialize`, `_exit`, `__rt_*`),
  `Close(ctx) error` (idempotent).
- Nebenläufigkeit: Eine `Library` ist nicht für gleichzeitige oder
  re-entrante Aufrufe (z. B. aus einem `Imports`-Callback zurück in
  `lib.Call`) gedacht; dokumentieren, ein Mutex schützt `Call` und `Close`
  vor Datenrennen.

#### CLI

- `pascal build mathe.pas` erzeugt bei einer Bibliothek `mathe.wasm` wie
  gewohnt (mit `-target win32` bzw. `-o mathe.exe`: Error 902).
- `pascal run` mit einer Bibliothek: Fehler
  `pascal: mathe.pas ist eine Bibliothek; mit pascal build übersetzen`. Kein
  eigener Befehl zum Aufrufen einzelner Exporte in dieser Etappe.

#### Tests

- `testdata/etappe31/`: Bibliothek mit Exporten aller erlaubten Typen
  (`LongInt`, `LongWord`, `Int64`, `Real`, `Single`, `Comp`, `Boolean`,
  `LongBool`, `Char`, `WideChar`, `Pointer`, `PWideChar`, `var`-Parameter,
  strukturierter `const`-Parameter), Umbenennung mit `name`, doppelter Export
  derselben Routine, qualifizierter Export aus einer Unit (`UnitName.Routine`
  mit und ohne `name`), Re-Export einer `external`-Routine, Initialisierung
  mit Ausgabe, Export mit Ausgabe zwischen zwei Host-Ausgaben (Reihenfolge),
  Export mit `ReadLn` (`.in`) und `Delay`, Export mit `Halt` und Export mit
  Laufzeitfehler (Exit-Prozedur läuft, danach Fehler beim Host; Folgeruf
  schlägt fehl).
- Neuer Harness-Zweig (`harness_test.go`, dokumentiert in
  `testdata/README.md`): Bibliotheken mit `*.calls` werden über
  `runner.Load` geladen und nach der Aufrufliste (`*.calls`: Aufrufe mit
  typisierten Argumenten/Ergebnissen, Host-Ausgaben dazwischen,
  Speicherhilfen für Pointer/`var`/`const`) aufgerufen, Ergebnisse und
  Ausgaben gegen `*.out` verglichen. `TestCompileWin32` und
  `TestProgramsWin32` (`win32_test.go`) überspringen Fälle mit `*.calls`.
- Fehlertests: `exports` in einem Programm (5), `exports` in einer Unit (5),
  `exports` in einer lokalen Prozedur (5), fehlendes `begin` in einer
  `library` (36), Standardroutine/Objektmethode/Nicht-Routine in `exports`
  (143), String-Wertparameter / Record-Ergebnis / Prozedurtyp / `var`-Objekt
  in `exports` (909), doppelter, leerer (`name ''`) und reservierter
  Exportname (`_foo`, `memory`) (916), `index` in `exports` (902), `library`
  mit `-target win32` (902).
- Erreichbarkeit (Etappe 18): eine nicht exportierte, ungenutzte Routine
  fehlt im Modul, eine nur über `exports` erreichte Routine ist da.
- `runner`: `Load` mit Programm → Fehler, `Run` mit Bibliothek → Fehler,
  `Call` mit unbekanntem oder internem Namen (`_initialize`, `_exit`),
  falscher Argumentzahl, nach `Halt`/Laufzeitfehler und nach `Close` →
  Fehler; Fehler in `_initialize` schließt die Instanz sauber.

#### Doku

- `PLAN.md`: Tabelle der Erweiterungen (`library`/`exports` aus BP 7/
  Delphi), Go-API-Abschnitt ergänzen, Etappe abhaken.
- `README.md`: Abschnitt „Bibliotheken“ mit dem Pascal-Beispiel oben und
  dem Go-Aufruf; Hinweis, dass andere WASI-Hosts (wasmtime, `node:wasi`)
  das Modul als Reactor laden (`_initialize` zuerst).
- Neues `docs/bibliotheken.md`: Aufrufkonvention, Typen, Layout von Strings
  und Records, Initialisierung, Fehlerverhalten (`Halt`, Laufzeitfehler,
  Exit-Prozeduren, fremde Hosts).
- `docs/abweichungen.md`: Zeilen für Etappe 31 (kein `exports` in Units,
  kein `index`/`resident`, Verhalten von `Halt` und Laufzeitfehlern, Leeren
  von `Output`, Exportnamen).
- `testdata/README.md`, `CLAUDE.md`, `CHANGELOG.md`.

**Fertig, wenn:** eine Bibliothek lässt sich übersetzen, über
`runner.Load` laden und ihre Exporte aus Go aufrufen (auch solche mit
Ein- und Ausgabe und allen erlaubten Typen); `Halt` und Laufzeitfehler
kommen als Fehler beim Host an; alle bisherigen Tests (inkl. `win32`) sind
grün.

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
