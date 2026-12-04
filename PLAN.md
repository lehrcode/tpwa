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

**Direktiven:** Unterstützt werden `{$I datei}`, `{$I-}`/`{$I+}` mit `IOResult`, `{$V-}`/`{$V+}` (seit Etappe 22a), `{$APPTYPE CONSOLE|GUI}` (wie Delphi, seit Etappe 23) sowie `{$DEFINE}`, `{$UNDEF}`, `{$IFDEF}`, `{$IFNDEF}`, `{$IFOPT}`, `{$ELSE}` und `{$ENDIF}` (`{$UNDEF}` und `{$IFOPT}` seit Etappe 1, weil TP 4.0 sie kennt). Von {$M} wird nur die Stackgröße ausgewertet (siehe Größengrenzen). Alle anderen werden ignoriert, auch `{$A-}` (TP 5.0; Records und Arrays sind immer natürlich ausgerichtet), aber für `{$IFOPT}` mitgeführt. Boolesche Ausdrücke werden immer mit Kurzschlussauswertung berechnet (entspricht `{$B-}`).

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
- Der Schatten-Stack hat standardmäßig 1 MB. Einstellbar über die Option `-stack` oder `{$M stack,heapmin,heapmax}` im Hauptprogramm; ausgewertet wird nur der erste Wert. Ein Überlauf bricht mit `Runtime error 202` ab, wie in TP.
- Der Heap wächst bei Bedarf mit `memory.grow`; eine einzelne Anforderung per `New`/`GetMem` darf ebenfalls größer als 64 KB sein. Ist kein Speicher mehr zu bekommen: `Runtime error 203`. `MemAvail` und `MaxAvail` liefern `LongInt`-Werte auch jenseits von 640 KB.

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
| 30 | Ressourcen in der `.exe`: `{$R}`, `{$ICON}`, `{$MANIFEST}`, `{$INCLUDE}` | geplant |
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
  rücken ans Ende (heute Etappe 29, weiterhin nur `wasip1`).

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
obj.File  ──► pe   (PE32-.exe, Importtabelle)          [später: elf]
```

- `compiler/internal/x86`: Encoder (Befehle → Bytes) und Codegenerator aus
  der IR. Kennt keine Windows-Details außer der Aufrufkonvention externer
  Funktionen, die als Parameter hereinkommt.
- `compiler/internal/obj`: neutrales Objektmodell (Abschnitte, Symbole,
  Relocations absolut/relativ, Importe als Modul + Name).
- `compiler/internal/pe`: schreibt aus `obj.File` eine PE32-Datei (feste
  Basisadresse 0x400000, keine `.reloc` nötig, `IMAGE_FILE_LARGE_ADDRESS_AWARE`
  **nicht** gesetzt, damit Adressen als `LongInt` positiv bleiben).
- Die Laufzeit bleibt eine Pascal-Unit; nur ihre unterste Schicht hat je
  Ziel eine eigene Fassung (`{$IFDEF WASIP1}` / `{$IFDEF WIN32}`), siehe
  Etappe 25. Vordefiniertes Symbol `WIN32`; `TPWA`, `VER60` usw. bleiben.

**Speichermodell:** echte 32-Bit-Zeiger statt eines nachgebildeten
linearen Speichers. Der Heap-Allocator der Laufzeit bleibt unverändert:
`_HeapBase`, `_MemSize` und `_MemGrow` bilden unter `win32` einen mit
`VirtualAlloc` reservierten Adressbereich nach (Größe über `{$M}` bzw. eine
Option, Vorgabe 256 MB reserviert, Commit bei Bedarf), Seitengröße wie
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

### Etappe 30: Ressourcen in der `.exe` – `{$R}`, `{$ICON}`, `{$MANIFEST}`, `{$INCLUDE}`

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

### Etappe 31: Bibliotheken mit `library` und `exports`

**Ziel:** Aus Pascal-Quelltext entsteht ein WASM-Modul, dessen Routinen ein
Host (Go, `node:wasi`, wasmtime …) aufrufen kann. Baut auf `Int64` und den
Typregeln für `external` (Etappe 17) und auf der Erreichbarkeit (Etappe 18)
auf: Exportierte Routinen sind zusätzliche Wurzeln. Seit Etappe 21 gibt es
keinen Scheduler mehr; exportierte Routinen brauchen deshalb keine Hülle.
Ursprünglich als Etappe 19/20 geplant, nach Etappe 20 (nur `wasip1`) und 21
(ohne Scheduler) überarbeitet und nach Rückfrage (Nov 30, 2026) ans Ende
geschoben. Nur für das Ziel `wasip1`; unter `win32` (Etappen 23–26) gibt es
keine `.dll` mit Exporten, `library` mit `-target win32` ist Error 902.

**Entscheidungen (nach Rückfrage):**

- Exporte gibt es nur in Bibliotheken (`library`), nicht in Programmen:
  Ein Programm endet nach dem Hauptprogramm über `proc_exit`, danach ließe
  sich nichts mehr aufrufen.
- Nur für das Ziel `wasip1`; eine Bibliothek ist ein WASI-Reactor.
- Nur einfache Typen an der Grenze, dieselben wie bei `external`
  (Etappe 17, Error 909); keine strukturierten Funktionsergebnisse.
- Wieder aufgenommen nach Rückfrage (Nov 29, 2026).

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
| Kopf | `library Name;` statt `program Name;`. `library` und `exports` bleiben normale Bezeichner; der Parser erkennt sie nur am Anfang der Datei bzw. als Abschnitt im Hauptblock, wie Standarddirektiven. |
| `exports` | Ein oder mehrere Abschnitte im Deklarationsteil der Bibliothek (nach den Routinen, die sie nennen), wie in BP 7/Delphi. Einträge `Routine [name 'exportname']`, durch Komma getrennt; dieselbe Routine darf unter mehreren Namen exportiert werden. Ohne `name` ist der Exportname der Pascal-Name in der deklarierten Schreibweise. Routinen aus Units dürfen exportiert werden (`Dos.GetEnv` geht nicht: Strings, Error 909). |
| Erlaubt | Routinen auf oberster Ebene einer Bibliothek oder Unit, auch `external` (dann wird der Import weitergereicht). Verschachtelte Routinen → Error 143. |
| Namen | Exportnamen sind eindeutig und dürfen nicht mit den internen Exporten kollidieren (`memory`, `_initialize`, `_start`, `_exit`, `__rt_*`, alles mit `_` am Anfang); sonst die nächste freie eigene Nummer „Duplicate or reserved export name“. |
| Typen | wie bei `external` (Etappe 17); `var`/`const`-Parameter mit strukturiertem Typ als Adresse im dokumentierten Layout (z. B. String: Längenbyte + Bytes). Speicher für den Host stellt die Bibliothek bei Bedarf selbst bereit (eigene exportierte Routinen mit `GetMem`/`FreeMem`). |
| Hauptblock | `begin … end.` der Bibliothek läuft in `_initialize`, nach den Initialisierungsteilen der Units, genau einmal. |

#### Modul (WASI Reactor)

- Exporte: `memory`, `_initialize` statt `_start`, `_exit` und die
  `__rt_*`-Globalen wie bisher (`tpwa.lines` ebenso), dazu je
  Exporteintrag eine Funktion.
- `_initialize` führt Laufzeit- und Unit-Initialisierung und den Hauptblock
  aus und kehrt zurück (kein `proc_exit`). Der Host ruft es einmal vor allen
  anderen Exporten (WASI-Reactor-Konvention).
- **Ein- und Ausgabe:** `ReadLn` und `Delay` blockieren wie in Programmen
  (kein Scheduler). Jede exportierte Routine leert vor der Rückkehr die
  Ausgabepuffer von `Output` (und offenen Textdateien wie bei `Flush`),
  damit Ausgaben von Host und Bibliothek in der richtigen Reihenfolge
  erscheinen; ebenso `_initialize`.
- **`Halt` und Laufzeitfehler** in einer exportierten Routine oder in
  `_initialize`: Die Exit-Prozeduren laufen wie bei Programmen, die Meldung
  „Runtime error …“ geht an stderr, dann endet die Instanz über
  `proc_exit`. Danach ist sie unbrauchbar; der Host bekommt einen Fehler
  (in Go: `*runner.RuntimeError` bzw. ein Fehler mit Exit-Code).
  `// TP-ANNAHME`: In BP 7 beendete `Halt` in einer DLL den ganzen Prozess.

#### Go-API

```go
lib, err := runner.Load(ctx, res.Wasm, runner.Options{Stdout: os.Stdout})
if err != nil { … }            // auch Fehler aus _initialize
defer lib.Close(ctx)

r, err := lib.Call(ctx, "square", 7)   // []uint64 wie die WASM-Werte
fmt.Println(int32(r[0]))               // 49
```

- `runner.Load(ctx, wasm, opts) (*Library, error)`: instanziiert, ruft
  `_initialize`; `Options` wie bei `Run` (Stdin/Stdout/Stderr, Dirs, Env,
  Imports aus Etappe 17). Ein Modul ohne `_initialize` (also ein Programm)
  ist ein Fehler, ebenso `runner.Run` mit einer Bibliothek. Fehlende
  Importe meldet `Load` wie `Run` vor dem Start.
- `(*Library).Call(ctx, name string, args ...uint64) ([]uint64, error)`:
  Werte wie in wazero (`api.EncodeI32`, `EncodeF64` …) — beim Umsetzen
  prüfen, ob kleine Hilfsfunktionen in `runner` (`runner.I32(x)`,
  `runner.F64(x)`) ohne wazero-Typen in der API besser sind.
- `(*Library).Memory() runner.Memory` (dieselbe Schnittstelle wie bei
  Host-Funktionen aus Etappe 17), `Exports() []string`, `Close(ctx)`.
- Nebenläufigkeit: Eine `Library` ist nicht für gleichzeitige Aufrufe
  gedacht (eine Instanz, ein Speicher); dokumentieren, ein Mutex schützt
  vor Datenrennen.

#### CLI

- `pascal build mathe.pas` erzeugt bei einer Bibliothek `mathe.wasm` wie
  gewohnt.
- `pascal run` mit einer Bibliothek: Fehler „mathe.pas is a library; use
  pascal build“. Kein eigener Befehl zum Aufrufen einzelner Exporte in
  dieser Etappe.

#### Tests

- `testdata/etappe28/`: Bibliothek mit Exporten aller erlaubten Typen
  (`LongInt`, `Int64`, `Real`, `Single`, `Boolean`, `Char`, `Pointer`,
  `var`-Parameter), Umbenennung mit `name`, doppelter Export derselben
  Routine, Export aus einer Unit, Initialisierung mit Ausgabe, Export mit
  Ausgabe zwischen zwei Host-Ausgaben (Reihenfolge), Export, der `ReadLn`
  (`.in`) und `Delay` benutzt, Export mit Laufzeitfehler (Exit-Prozedur läuft, danach
  Fehler beim Host). Neuer Harness-Zweig: Bibliotheken werden über
  `runner.Load` geladen und nach einer Aufrufliste (`*.calls`) aufgerufen,
  Ergebnisse und Ausgaben gegen `*.out` verglichen.
- Fehlertests: `exports` in einem Programm, verschachtelte Routine (143),
  String-Parameter (909), Record-Ergebnis (909), doppelter und reservierter
  Exportname, `exports` in einer Unit.
- Erreichbarkeit (Etappe 18): eine nicht exportierte, ungenutzte Routine
  fehlt im Modul, eine exportierte ist da.
- `runner`: `Load` mit Programm → Fehler, `Run` mit Bibliothek → Fehler,
  `Call` mit unbekanntem Namen und falscher Argumentzahl → Fehler.

#### Doku

- `PLAN.md`: Tabelle der Erweiterungen (`library`/`exports` aus BP 7/
  Delphi), Etappe abhaken.
- `README.md`: Abschnitt „Bibliotheken“ mit dem Pascal-Beispiel oben und
  dem Go-Aufruf; Hinweis, dass andere WASI-Hosts (wasmtime, `node:wasi`)
  das Modul als Reactor laden (`_initialize` zuerst).
- `docs/units.md` oder neues `docs/bibliotheken.md`: Aufrufkonvention,
  Typen, Layout von Strings und Records, Initialisierung, Fehlerverhalten.
- `docs/abweichungen.md`: Zeilen für Etappe 31 (Verhalten von `Halt` und
  Laufzeitfehlern, Leeren der Ausgabe, Exportnamen).
- `CLAUDE.md`, `CHANGELOG.md`.

**Fertig, wenn:** eine Bibliothek lässt sich übersetzen, über
`runner.Load` laden und ihre Exporte aus Go aufrufen (auch solche mit
Ein- und Ausgabe); Laufzeitfehler kommen als Fehler beim Host an; alle
bisherigen Tests sind grün.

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
