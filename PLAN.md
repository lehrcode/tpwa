# Projektplan WasmPascal: Turbo-Pascal-5.0-Compiler nach WASM in Go

Nov 24, 2026 · @Christian Winkler

## Ziel und Rahmenbedingungen

Wir bauen in Go **WasmPascal**, einen Compiler, der Turbo-Pascal-5.0-Quelltext in WebAssembly übersetzt (bis Etappe 15: Turbo Pascal 4.0). Modulpfad: `github.com/lehrcode/wasmpascal`; die CLI heißt `pascal`. Der Compiler läuft nativ und lässt sich selbst nach WASM kompilieren. Einen eigenen Interpreter gibt es nicht: `pascal run` kompiliert und führt das Modul sofort in wazero aus, im Browser übernimmt die Engine des Browsers.

**Sprachumfang:** Turbo Pascal 5.0, plus die unten genannten Erweiterungen aus TP 7 und Delphi. Das umfasst Units, Records (auch variante), Aufzählungen, Teilbereiche, Mengen, Zeiger, ShortStrings, typisierte und untypisierte Dateien, verschachtelte Prozeduren, `var`-Parameter, prozedurale Typen und Exit-Prozeduren (seit Etappe 16). Ziel ist weitgehende Quelltext-Kompatibilität, aber keine Binär- und keine Layout-Kompatibilität.

**Bewusste Vereinfachungen:**

- `goto` und `label` werden ab Etappe 8 unterstützt, über dieselbe Dispatch-Schleife wie der Scheduler (siehe dort). Nicht-lokale Sprünge aus einer Prozedur heraus erlaubt TP ohnehin nicht.
- Das Speicherlayout ist an WASM angepasst, nicht byte-genau wie unter DOS. `SizeOf` liefert die neuen Größen.
- Die Datentypen sind auf WASM abgebildet (siehe Abschnitt Typabbildung). Es gibt keine 16-Bit-Überlaufsemantik.
- Der Compiler bricht beim ersten Fehler ab, wie das Original. Es gibt keine Fehlerkorrektur im Parser.
- Das ganze Programm wird auf einmal kompiliert. Units werden immer aus dem Quelltext übersetzt, ohne `.TPU`-Dateien.
- Es gibt keine Optimierungen. Konstante Ausdrücke werden nur dort ausgewertet, wo die Sprache es verlangt. *Ausnahme ab Etappe 18:* Routinen, die das Programm nicht erreichen kann, kommen nicht ins Modul.
- Laufzeitfehler beenden das Programm mit `Runtime error NNN at datei.pas(zeile) in Prozedur`, also mit Quelltextposition statt Adresse (siehe Abschnitt Laufzeitfehler mit Zeilennummern).

**Weggelassen:** `Graph` (BGI), `Printer`, `Overlay`, `Turbo3`, `Graph3`, `inline(...)`, `external` ohne Modulname und `.OBJ`-Linking (`external 'modul'` gibt es seit Etappe 17), `interrupt`-Prozeduren, `absolute`, `Mem[]`, `Port[]`, `Intr`/`MsDos` und aus `Dos` alles außer Datum, Uhrzeit, `ParamStr`/`ParamCount` und (seit Etappe 15) den Routinen für Attribute, Dateizeit, Suche, Pfade und Umgebung; die in TP 5.0 neuen `GetCBreak`, `SetCBreak`, `GetVerify`, `SetVerify` und `SwapVectors` fehlen ebenfalls. `Sound`/`NoSound` werden zu Nicht-Operationen. Aus Crt entfallen WhereX, WhereY, Window und KeyPressed (GotoXY nach Rückfrage nachgereicht, über ANSI); ReadKey arbeitet nur im Zeilenmodus. Es gibt keinen Schatten-Bildschirm, kein Cursor-Tracking und kein Raw-Mode-Terminal. Die alte Windows-Konsole ohne ANSI-Unterstützung wird nicht unterstützt.

**Direktiven:** Unterstützt werden `{$I datei}`, `{$I-}`/`{$I+}` mit `IOResult` sowie `{$DEFINE}`, `{$UNDEF}`, `{$IFDEF}`, `{$IFNDEF}`, `{$IFOPT}`, `{$ELSE}` und `{$ENDIF}` (`{$UNDEF}` und `{$IFOPT}` seit Etappe 1, weil TP 4.0 sie kennt). Von {$M} wird nur die Stackgröße ausgewertet (siehe Größengrenzen). Alle anderen werden ignoriert, auch `{$A-}` (TP 5.0; Records und Arrays sind immer natürlich ausgerichtet), aber für `{$IFOPT}` mitgeführt. Boolesche Ausdrücke werden immer mit Kurzschlussauswertung berechnet (entspricht `{$B-}`).

**Reservierte Wörter:** die von TP 4.0, zusätzlich immer `object`, `constructor`, `destructor` und `inherited`. Sie sind für eine spätere OOP-Erweiterung im Stil von TP 5.5/6.0 vorgemerkt, haben in diesem Plan aber noch keine Bedeutung; ihre Verwendung als Bezeichner ist ein Compilerfehler. Alle anderen später eingeführten Schlüsselwörter (`asm`, `library`, `exports`) bleiben normale Bezeichner.

**Zeichensatz: durchgehend UTF-8, wie in Go.** Strings sind Byte-Folgen, die normalerweise UTF-8 enthalten. Konsole, Textdateien und Quelltext reichen die Bytes unverändert durch; es gibt keine Codepage-Umwandlung.

- Quelltext muss gültiges UTF-8 sein, sonst Compilerfehler mit Hinweis auf `iconv -f CP437 -t UTF-8`. Ein BOM am Anfang wird übersprungen.
- Bezeichner und Schlüsselwörter bestehen nur aus ASCII; in String-Literalen und Kommentaren ist beliebiges UTF-8 erlaubt.
- `string` bleibt der ShortString von TP: Längenbyte plus höchstens 255 **Bytes**. `Length` zählt Bytes (`Length('Größe')` = 7), `s[0]` bleibt das Längenbyte. Es gibt keine längeren oder dynamischen Strings.
- `Char` ist ein Byte. Ein Literal in Hochkommas, das mehr als ein Byte lang ist (`'ä'`), ist ein String und kein `Char`; wo ein `WideChar` erwartet wird, gilt ein Literal mit genau einem Zeichen bis U+FFFF als `WideChar` (seit Etappe 14).
- `WideChar` (seit Etappe 14) ist ein einzelnes Zeichen bis U+FFFF; als String eingesetzt wird es zu UTF-8. Die Hilfsfunktionen `UTF8Length`, `UTF8Next`, `UTF8Index` und `UTF8Copy` arbeiten zeichenweise, `for … in` mit `WideChar`-Laufvariable ebenso.
- In Literalen sind Steuerzeichen außer Tabulator und Noncharacters verboten (Error 907; Steuerzeichen über `#n`), Bidi-Steuerzeichen im ganzen Quelltext (Error 908).
- `Copy`, `Delete`, `Insert` und Indizierung arbeiten auf Bytes und können ein Mehrbyte-Zeichen zerschneiden.
- `UpCase` und die Groß-/Kleinschreibung von Bezeichnern betreffen nur a–z.
- `#nnn` bis 255 und `Chr(n)` über 127 erzeugen das rohe Byte; `#n` von 256 bis 65535 ist ein `WideChar` (ohne Surrogate und Noncharacters). Alte Programme, die Rahmen mit CP437-Nummern zeichnen (`#196`, `Chr(219)`), geben deshalb ungültiges UTF-8 aus; das ist eine bewusste Abweichung.
- Textdateien (`Text`) werden als UTF-8 gelesen und geschrieben, ohne Umwandlung; typisierte und untypisierte Dateien sind ohnehin Rohbytes.

**Erweiterungen aus späteren Versionen:** Diese Sprachmittel kommen über TP 5.0 hinaus dazu (bis Etappe 15 stand hier „über TP 4.0“; die Routinen der Unit `Dos` aus TP 5.0 gehören seit Etappe 16 zum Sprachumfang). Keines braucht ein neues reserviertes Wort; `Result`, `Break`, `Continue`, `Low` und `High` sind vordefinierte Bezeichner.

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
| `external 'modul' [name 'x']` | BP 7, Delphi | Import einer Host-Funktion, nur einfache Typen an der Grenze, nur Ziel WASI (Etappe 17). |
| `for … in` | Delphi 2005 | Über Arrays (alle Elemente in Indexreihenfolge), Strings (Bytes als `Char`, mit `WideChar`-Laufvariable die UTF-8-Zeichen – eigene Erweiterung, Etappe 14) und Mengen (enthaltene Elemente aufsteigend). Die Schleifenvariable ist im Rumpf schreibgeschützt. Keine Enumeratoren, da es keine Klassen gibt. |

Bewusst nicht aufgenommen: offene Array-Parameter (`array of T`) und Standardwerte für Parameter.

**Abweichungen dadurch:**

- TP-4.0-Programme, die typisierte Konstanten verändern (oft als „statische lokale Variable“ benutzt), kompilieren nicht mehr und müssen auf globale Variablen umgestellt werden.
- Ein eigener Bezeichner `Result` innerhalb einer Funktion kollidiert mit dem impliziten; außerhalb von Funktionen bleibt er nutzbar. Eigene Deklarationen namens `Break`, `Continue`, `Low` oder `High` überdecken die eingebauten, wie in TP 7.

## Architektur und Repo-Struktur

Eine Pipeline mit einem einzigen Backend: Quelltext → Lexer → Parser → AST → Typprüfung → IR als Kontrollflussgraph → WASM-Codegenerator → eigener Binär-Encoder → `.wasm`. Die Laufzeitbibliothek ist zum größten Teil in Pascal geschrieben und wird wie eine normale Unit mitübersetzt.

**Zwei Ziel-ABIs mit gemeinsamer Laufzeit:**

- `wasi`: WASI Preview 1 (`fd_write`, `fd_read`, `poll_oneoff`, `clock_time_get`, `random_get`, `path_open` usw.). Läuft in wazero, wasmtime und Node.
- `gojs`: dieselbe Import- und Exportschnittstelle wie `GOOS=js GOARCH=wasm` (Importmodul `gojs`, Exporte `run`, `resume`, `getsp`, `mem`). Läuft mit `wasm_exec.js` im Browser. Die Go-Version, deren `wasm_exec.js` wir unterstützen, wird festgelegt und die Datei mitgeliefert (festgelegt: Go 1.27.4, `web/wasm_exec.js`).

Nur die unterste Schicht der Laufzeit (I/O, Zeit, Zufall, Anhalten/Fortsetzen) unterscheidet sich zwischen den beiden Zielen.

**Abhängigkeiten:** Das Paket `compiler` nutzt nur die Go-Standardbibliothek, damit es mit `GOOS=js` und `GOOS=wasip1` baut und sich ohne Ballast einbetten lässt. `runner` und `cmd/pascal` hängen zusätzlich nur von wazero ab. Ein Raw-Mode-Terminal und `golang.org/x/term` werden nicht gebraucht.

**Go-API:** Compiler und Runner sind Bibliotheken, die sich in andere Go-Programme einbetten lassen. `cmd/pascal` ist nur eine dünne Hülle und nutzt ausschließlich diese öffentliche API. Alles andere liegt unter `compiler/internal/`.

```go
package compiler // import "github.com/lehrcode/wasmpascal/compiler"

type Target int

const (
    TargetWASI Target = iota // WASI Preview 1
    TargetGoJS               // GOOS=js-kompatibel
)

type Options struct {
    Target       Target
    FS           fs.FS    // Quelltexte; im Browser z. B. ein fstest.MapFS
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
package runner // import "github.com/lehrcode/wasmpascal/runner"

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

// Run führt ein mit TargetWASI erzeugtes Modul aus und liefert den Exit-Code (Halt).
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
cmd/pascal/         CLI: pascal build | run | check; nur über die öffentliche API
cmd/pascaljs/       Compiler für den Browser (GOOS=js): JS-Funktion pascalCompile
compiler/           Öffentliche API: Compile, Check, Options, Result, Diagnostic
  internal/
    source/         Dateien, Positionen, {$I}-Includes, bedingte Kompilierung
    lexer/          Tokens (case-insensitive, Kommentare { } (* *), #13, ^M, $hex)
    ast/            AST-Knoten
    parser/         Recursive Descent, Abbruch beim ersten Fehler
    types/          Typsystem, Scopes, Symboltabellen, Units
    check/          Typprüfung, Auflösung der Standardprozeduren
    ir/             IR als CFG, Lowering vom getypten AST
    analysis/       Aufrufgraph, Anhaltefähigkeit, adressierte Variablen
    codegen/        IR → WASM-Funktionen (strukturiert oder Zustandsmaschine)
    wasm/           Binär-Encoder (Module, Sections, LEB128, Instruktionen)
    abi/            Ziele wasi und gojs (entfällt mit Etappe 17)
rtl/                Laufzeit in Pascal: system.pas, crt.pas, dos.pas; rtl.go exportiert rtl.FS (go:embed)
runner/             Öffentliche API: Run, Options; wazero-Host, Dateisystem
web/                Browser-Demo: index.html, Loader, xterm.js-Anbindung, Node-Werkzeuge
testdata/           Pascal-Testprogramme mit erwarteter Ausgabe (*.pas + *.out)
```

&#91;embedded content: Compiler-Pipeline · 8 Stufen, 2 Ziele\]

Die Laufzeit-Units aus `rtl/` laufen durch dieselbe Pipeline wie das Anwenderprogramm; erst die letzte Schicht der Laufzeit unterscheidet zwischen `wasi` und `gojs`.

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
| Prozedurale Typen | `i32` | 4 Byte: Index in die WASM-Funktionstabelle, 0 = `nil` (seit Etappe 16) |
| Dateivariablen | Adresse (`i32`) | Laufzeit-Record (Handle, Modus, Puffer) |

**Festlegungen zu Wertebereichen (nach Etappe 1):**

- `Integer` hat den Bereich von `LongInt`; `MaxInt` = `High(Integer)` = 2147483647. `Word` bleibt 0..65535; Konstanten außerhalb davon sind Compilerfehler. *Geändert in Etappe 14:* `Word` belegt wie in TP 2 Byte und wird bei jeder Zuweisung auf 16 Bit gekürzt (`65535 + 1` ergibt 0); vorher 4 Byte ohne Kürzung.
- `Byte`, `ShortInt` und `Char` werden bei jeder Zuweisung auf 8 Bit gekürzt (`SmallInt`, `Word` und `WideChar` seit Etappe 14 entsprechend auf 16 Bit) (`ShortInt` mit Vorzeichenerweiterung), egal ob die Variable in einem WASM-Local oder im Speicher liegt. `b := b + 1` ergibt bei `b = 255` also immer 0, wie in TP mit `{$R-}`. Teilbereiche mit 1 Byte Speicher werden ebenso gekürzt.
- Die Speichergröße eines Teilbereichs richtet sich nach dem Wertebereich, nicht nach der Anzahl der Werte: `1000..1100` belegt 2 Byte (bis Etappe 13: 4 Byte), `-1..40000` belegt 4 Byte.

**Speicheraufteilung (linearer Speicher):**

1. Ab Adresse 0 eine freie Seite, die nie belegt wird. WASM kennt keinen Speicherschutz; deshalb prüft jede Dereferenzierung `p^` den Zeiger und bricht bei `nil` mit `Runtime error 216` ab.
2. Typisierte Konstanten und Konstanten des Compilers (Strings, Mengen) im Datensegment, das im Modul steht; dahinter, auf 16 Byte ausgerichtet, die nicht initialisierten globalen Variablen (BSS). Das BSS steht nicht im Modul, weil frischer WASM-Speicher ohnehin 0 ist (seit Etappe 12).
3. Schatten-Stack, wächst nach unten. Er nimmt Records, Arrays, Strings und Mengen als lokale Variablen auf, außerdem alle Locals, deren Adresse gebraucht wird (`var`-Argumente, `@x`), sowie die Frames anhaltefähiger Prozeduren.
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
- **WASM-Traps** (Speicherzugriff außerhalb des gültigen Bereichs, `unreachable`): Der Compiler schreibt die standardisierte Name Section (Funktionsnamen) und eine eigene Custom Section `wasmpascal.lines`, die Byte-Offsets im Code auf Datei und Zeile abbildet. Der Go-Runner und der Browser-Loader übersetzen einen Trap damit in dieselbe Meldung.
- Die Option `-nolines` (API: `Options.NoLines`) lässt Zeilentabelle und Name Section weg; geprüfte Fehler nennen dann nur die Fehlernummer.
- In der Go-API kommt ein Laufzeitfehler als `*runner.RuntimeError` mit `Code`, `File`, `Line` und `Proc` zurück (per `errors.As`).

**Prozeduren:**

- Skalare Parameter und Locals, deren Adresse nie gebraucht wird, sind WASM-Locals.
- `var`-Parameter werden als Adresse (`i32`) übergeben.
- Wertparameter vom Typ Record, Array, String oder Menge kopiert der Aufgerufene in seinen eigenen Frame.
- Verschachtelte Prozeduren bekommen einen Static Link als versteckten ersten Parameter: die Frame-Adresse der umschließenden Prozedur. Locals einer Prozedur, auf die eine innere Prozedur zugreift, liegen deshalb immer im Frame auf dem Schatten-Stack.
- Funktionsergebnisse vom Typ String, Record, Array oder Menge werden über eine vom Aufrufer bereitgestellte Adresse zurückgegeben.

## Scheduler und anhaltefähige Prozeduren

Das Programm kann an festgelegten Punkten anhalten und die Kontrolle an den Host zurückgeben. Das ist für das `gojs`-Ziel zwingend (`run` muss zurückkehren, `resume` setzt fort) und hält im Browser die Seite bedienbar. Unter WASI wird derselbe Mechanismus verwendet, der Host setzt dort einfach sofort fort.

**Anhaltepunkte:** `ReadLn`/`Read` auf Text-Eingabe, `ReadKey`, `Delay`, `Halt` sowie `Write`/`WriteLn`, wenn seit dem letzten Anhalten mehr als 30 ms vergangen sind. Ausgaben werden gepuffert und bei jedem Anhalten geleert.

**Analyse (Paket `analysis`):**

1. Aufrufgraph über das ganze Programm aufbauen, einschließlich der Laufzeit-Units.
2. Eine Prozedur ist anhaltefähig, wenn sie direkt oder transitiv einen Anhaltepunkt erreicht.
3. Alle anderen Prozeduren werden normal und strukturiert übersetzt und kosten nichts extra.

**Codegenerierung für anhaltefähige Prozeduren:**

- Alle Locals liegen im Frame auf dem Schatten-Stack, nicht in WASM-Locals.
- Der Rumpf wird aus dem CFG als Dispatch-Schleife über Basisblöcke erzeugt (`loop` + `br_table` über eine Zustandsvariable).
- Nach jedem Aufruf einer anhaltefähigen Prozedur wird ein globales Flag `unwinding` geprüft. Ist es gesetzt, speichert die Prozedur ihren Wiederaufnahmezustand im Frame und kehrt sofort zurück.
- Beim Fortsetzen (`rewinding`) ruft der Einstiegspunkt die Kette erneut auf. Jede Prozedur lädt ihren Zustand aus dem Frame und springt per `br_table` direkt an den gespeicherten Punkt, bis der Anhaltepunkt selbst erreicht ist und das Ergebnis (zum Beispiel die gelesene Taste) übernimmt.
- Der Frame-Zeiger jeder Ebene muss beim Fortsetzen wiederhergestellt werden; dazu werden die Frames als verkettete Liste mit gespeichertem Zustand geführt.

**Host-Seite:**

- `wasi`: Der Einstiegspunkt `_start` läuft in einer Schleife, bis das Programm endet. Eingabe geht direkt und blockierend über `fd_read`; das Terminal bleibt im normalen Zeilenmodus.
- `gojs`: `run` kehrt beim Anhalten zurück. Für `Delay` wird `runtime.scheduleTimeoutEvent` genutzt. Eingaben kommen zeilenweise über einen per `syscall/js`-Importen registrierten Callback: Der Loader sammelt die Zeile in einem einfachen Zeileneditor (Echo, Backspace, Enter) und setzt das Programm danach über `resume` fort.

**`goto` und `label`:** Eine Prozedur mit `goto` wird ebenfalls als Dispatch-Schleife übersetzt. Jedes Label beginnt einen eigenen Basisblock, `goto` setzt die Zustandsvariable und springt an den Schleifenkopf. Damit funktionieren auch Sprünge aus verschachtelten Schleifen und nicht reduzierbarer Kontrollfluss.

- Ist die Prozedur nicht zugleich anhaltefähig, bleiben ihre Locals in WASM-Locals; nur der Kontrollfluss läuft über die Schleife.
- TP erlaubt `goto` nur innerhalb desselben Blocks, nicht-lokale Sprünge entfallen also.
- Sprünge in eine `for`-Schleife hinein werden wie im Original nicht geprüft; das Verhalten ist dann undefiniert.
- Aufwand: etwa 200–400 Zeilen, weil CFG und Dispatch-Codegenerierung ohnehin vorhanden sind.

## Etappen mit Akzeptanzkriterien

Einundzwanzig Etappen (0 bis 20). Jede endet mit grünen Tests und einem Commit; die nächste beginnt erst danach. Nach jeder Etappe kurz berichten und auf Freigabe warten.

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
| 17 | `Int64`, `external` und Laufzeit ohne Intrinsics | unveröffentlicht |
| 18 | Ungenutzten Code entfernen | unveröffentlicht |

### Etappe 19: `PChar`, Unit `Strings` und initialisierte Variablen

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

#### `PChar` und erweiterte Syntax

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

#### Unit `Strings` (`rtl/strings.pas`, Pascal)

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

#### Initialisierte Variablen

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

#### Umsetzung (Hinweise)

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

#### Tests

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

#### Doku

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

### Etappe 20: Bibliotheken mit `library` und `exports`

**Ziel:** Aus Pascal-Quelltext entsteht ein WASM-Modul, dessen Routinen ein
Host (Go, `node:wasi`, wasmtime …) aufrufen kann. Baut auf `Int64` und den
Typregeln für `external` (Etappe 17) und auf der Erreichbarkeit (Etappe 18)
auf: Exportierte Routinen sind zusätzliche Wurzeln.

**Entscheidungen (nach Rückfrage):**

- Exporte gibt es nur in Bibliotheken (`library`), nicht in Programmen:
  Ein Programm endet nach dem Hauptprogramm über `proc_exit`, danach ließe
  sich nichts mehr aufrufen.
- Nur das Ziel WASI. `library` mit `-target gojs` ist Error 902.
- Nur einfache Typen an der Grenze, dieselben wie bei `external`
  (Etappe 17, Error 909); keine strukturierten Funktionsergebnisse.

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
| Namen | Exportnamen sind eindeutig und dürfen nicht mit den internen Exporten kollidieren (`memory`, `_initialize`, `_exit`, `__rt_*`, alles mit `_` am Anfang); sonst neue Nummer 912 „Duplicate or reserved export name“. |
| Typen | wie bei `external` (Etappe 17); `var`/`const`-Parameter mit strukturiertem Typ als Adresse im dokumentierten Layout (z. B. String: Längenbyte + Bytes). Speicher für den Host stellt die Bibliothek bei Bedarf selbst bereit (eigene exportierte Routinen mit `GetMem`/`FreeMem`). |
| Hauptblock | `begin … end.` der Bibliothek läuft in `_initialize`, nach den Initialisierungsteilen der Units, genau einmal. |

#### Modul (WASI Reactor)

- Exporte: `memory`, `_initialize` statt `_start`, `_exit` und die
  `__rt_*`-Globalen wie bisher, dazu je Exporteintrag eine Funktion.
- `_initialize` führt Laufzeit- und Unit-Initialisierung und den Hauptblock
  aus und kehrt zurück (kein `proc_exit`). Der Host ruft es einmal vor allen
  anderen Exporten (WASI-Reactor-Konvention).
- **Anhalten:** Erreicht eine exportierte Routine einen Anhaltepunkt
  (`ReadLn`, `Delay`, lange Ausgabe), bekommt sie eine Hülle, die wie heute
  `_start` die Fortsetzung in einer Schleife ausführt; für den Host bleibt
  der Aufruf synchron. Dasselbe gilt für `_initialize`.
- **Programmende:** In einer Bibliothek endet der Hauptblock nicht mit
  `_Halt(0)` wie bei Programmen (Etappe 16); `_initialize` kehrt nach dem
  Hauptblock zurück.
- **Ausgabe:** `Output` ist gepuffert und wird bei Programmen erst am Ende
  geschrieben (`_Done`). Die Hülle jedes Exports und `_initialize` leeren
  `Output` vor der Rückkehr zum Host, sonst sähe der Host die Ausgabe nicht.
- **Aufrufe zurück in Pascal:** Ruft eine Host-Funktion (`external`)
  während eines Exports wieder einen Export auf, darf die Hülle den
  Schatten-Stack nicht auf den Anfang zurücksetzen (wie `_start` es beim
  Fortsetzen tut), sonst überschreibt sie die Frames des äußeren Aufrufs.
  Die Hülle merkt sich den Schatten-Stack und den Zustand des Schedulers
  beim Eintritt und setzt beim Fortsetzen darauf zurück; beim Verlassen
  stellt sie beides wieder her. Ein innerer Export, der anhält, während der
  äußere noch läuft, wird so von der eigenen Hülle fortgesetzt. Test dazu.
- **Exit-Prozeduren:** Sie laufen nur nach `Halt` und nach Laufzeitfehlern,
  nicht bei `Library.Close` (eine Reactor-Instanz wird nicht „entladen“).
  In BP 7 liefen sie beim Entladen der DLL; Abweichung, in
  `docs/abweichungen.md`.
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
  ist ein Fehler, ebenso `runner.Run` mit einer Bibliothek.
- `(*Library).Call(ctx, name string, args ...uint64) ([]uint64, error)`:
  Werte wie in wazero (`api.EncodeI32`, `EncodeF64` …) — beim Umsetzen
  prüfen, ob kleine Hilfsfunktionen in `runner` (`runner.I32(x)`,
  `runner.F64(x)`) ohne wazero-Typen in der API besser sind.
- `(*Library).Memory() []byte` (Sicht auf den linearen Speicher, gültig bis
  zum nächsten Aufruf), `Exports() []string`, `Close(ctx)`.
- Nebenläufigkeit: Eine `Library` ist nicht für gleichzeitige Aufrufe
  gedacht (eine Instanz, ein Speicher); dokumentieren, ein Mutex schützt
  vor Datenrennen.

#### CLI

- `pascal build mathe.pas` erzeugt bei einer Bibliothek `mathe.wasm` wie
  gewohnt; `-target gojs` → Error 902.
- `pascal run` mit einer Bibliothek: Fehler „mathe.pas is a library; use
  pascal build“. Kein eigener Befehl zum Aufrufen einzelner Exporte in
  dieser Etappe.

#### Tests

- `testdata/etappe20/`: Bibliothek mit Exporten aller erlaubten Typen
  (`LongInt`, `Int64`, `Real`, `Single`, `Boolean`, `Char`, `Pointer`,
  `var`-Parameter), Umbenennung mit `name`, doppelter Export derselben
  Routine, Export aus einer Unit, Initialisierung mit Ausgabe, Export, der
  `Delay` benutzt, Export mit Laufzeitfehler (Exit-Prozedur läuft, danach
  Fehler beim Host). Neuer Harness-Zweig: Bibliotheken werden über
  `runner.Load` geladen und nach einer Aufrufliste (`*.calls`) aufgerufen,
  Ergebnisse und Ausgaben gegen `*.out` verglichen. Format von `*.calls`:
  je Zeile ein Aufruf `exportname arg …`, Argumente als Pascal-Literale
  passend zur Signatur des Exports (Ganzzahlen dezimal oder `$hex`, Real
  mit Punkt, `True`/`False`, `'c'` für `Char`); leere Zeilen und Zeilen mit
  `#` am Anfang zählen nicht. Der Harness schreibt nach den Ausgaben des
  Aufrufs eine Zeile `= ergebnis` (nach Ergebnistyp formatiert, bei
  Prozeduren `=`) bzw. bei einem Fehler die Meldung, und bricht danach ab.
  Ein Export mit `var`-Parameter bekommt im Test eine Adresse aus einem
  eigenen Export der Bibliothek (`GetMem`).
- Fehlertests: `exports` in einem Programm, verschachtelte Routine (143),
  String-Parameter (909), Record-Ergebnis (909), doppelter und reservierter
  Exportname (912), `library` mit `-target gojs` (902).
- Ist `node` installiert: dieselbe Bibliothek mit `node:wasi` als Reactor
  laden (`wasi.initialize(instance)`), einen Export aufrufen.
- Erreichbarkeit (Etappe 18): eine nicht exportierte, ungenutzte Routine
  fehlt im Modul, eine exportierte ist da.
- `runner`: `Load` mit Programm → Fehler, `Run` mit Bibliothek → Fehler,
  `Call` mit unbekanntem Namen und falscher Argumentzahl → Fehler.

#### Doku

- `PLAN.md`: Tabelle der Erweiterungen (`library`/`exports` aus BP 7/
  Delphi); die Etappe mit Erledigt-Notiz nach `docs/etappen.md`
  verschieben und in der Übersichtstabelle eine Zeile ergänzen.
- `README.md`: Abschnitt „Bibliotheken“ mit dem Pascal-Beispiel oben und
  dem Go-Aufruf; Hinweis auf `node:wasi` als Reactor.
- `docs/units.md` oder neues `docs/bibliotheken.md`: Aufrufkonvention,
  Typen, Layout von Strings und Records, Initialisierung, Fehlerverhalten;
  `PChar` (Etappe 19) als bequemer Weg für Texte über die Grenze, in beide
  Richtungen (auch für `external`).
- `docs/abweichungen.md`: Zeilen für Etappe 20 (nur WASI, Verhalten von
  `Halt` und Laufzeitfehlern, Exportnamen).
- `CLAUDE.md`, `CHANGELOG.md`.

**Fertig, wenn:** eine Bibliothek lässt sich übersetzen, über
`runner.Load` laden und ihre Exporte aus Go aufrufen (auch solche, die
anhalten); Laufzeitfehler kommen als Fehler beim Host an; die Bibliothek
läuft auch mit `node:wasi`; alle bisherigen Tests sind grün.

## Arbeitsregeln für Claude Code

- **Eine Etappe nach der anderen.** Am Ende jeder Etappe: Tests grün, `go vet` sauber, `gofmt` angewendet, Commit mit aussagekräftiger Nachricht, kurzer Bericht (was geht, was fehlt, offene Fragen). Dann auf Freigabe warten.
- **Tests zuerst denken.** Jede neue Sprachfunktion bekommt mindestens ein Pascal-Testprogramm in `testdata/` mit erwarteter Ausgabe. Golden-Files nur mit `-update` neu schreiben und die Diffs prüfen.
- **Abhängigkeiten:** nur Go-Standardbibliothek im Paket `compiler`; wazero nur in `runner` und `cmd`. Nichts weiteres ohne Rückfrage.
- **WASM-Tauglichkeit des Compilers:** kein `os/exec`, keine cgo-Abhängigkeiten, Dateizugriff im Compiler nur über ein `fs.FS`-artiges Interface, damit der Browser Quelltexte aus dem Speicher liefern kann. Beide `GOOS=js`- und `GOOS=wasip1`-Builds in jedem Test-Lauf prüfen.
- **Fehlermeldungen:** Format `datei.pas(zeile,spalte): Error NN: Text`, angelehnt an TP. Abbruch beim ersten Fehler.
- **Codegenerator von Anfang an auf den Scheduler auslegen:** IR immer als CFG; jede Variable muss sich wahlweise in den Frame auslagern lassen. Auch wenn die Zustandsmaschinen erst in Etappe 8 kommen.
- **Keine eigenmächtigen Erweiterungen** des Sprachumfangs. Im Zweifel das Verhalten von TP 5.0 nachbilden und Abweichungen in `docs/abweichungen.md` festhalten.
- **Keine Raterei bei TP-Verhalten:** Wenn das genaue Verhalten unklar ist (Ausgabeformat, Randfälle), eine plausible Annahme treffen, im Code mit `// TP-ANNAHME:` markieren und im Bericht nennen.
- **Laufzeit in Pascal bevorzugen.** Neue Laufzeitfunktionen zuerst in `rtl/*.pas` schreiben; nur wenn das nicht geht, als Intrinsic in Go/WASM.
- **Sprache im Code** (seit Nov 28, 2026): Bezeichner englisch, im Go-Code wie in `rtl/*.pas`; Kommentare und Doku bleiben deutsch. Ausgenommen sind die Pascal-Testprogramme in `testdata/` und die Beispiele unter `web/beispiele/`; öffentliche Namen der Units sind ohnehin die englischen TP-Namen.
- **RTL ohne Dopplungen:** Was mehrere Units brauchen, steht einmal in `rtl/system.pas` im Interface (Name mit `_`, für Programme nicht gedacht). Kein `{$I}` für gemeinsamen Code: Eingebundener Code wird je Unit erneut übersetzt; werden mehrere Kopien benutzt, stehen sie alle im Modul.
- **`PLAN.md`, `docs/etappen.md` und `docs/abweichungen.md` pflegen:** Entscheidungen kurz festhalten; eine erledigte Etappe mit ✅ und Erledigt-Notiz nach `docs/etappen.md` verschieben und in `PLAN.md` nur eine Zeile in die Übersichtstabelle setzen. Verweise im Code lauten dann `docs/etappen.md, Etappe N`.
