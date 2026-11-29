# Projektplan Turbo Pascal WebAssembly (TPWA): Turbo-Pascal-5.0-Compiler nach WASM in Go

Nov 24, 2026 · @Christian Winkler

## Ziel und Rahmenbedingungen

Wir bauen in Go **Turbo Pascal WebAssembly** (kurz **TPWA**; bis Version 0.3 hieß das Projekt WasmPascal, Modul `github.com/lehrcode/wasmpascal`), einen Compiler, der Turbo-Pascal-5.0-Quelltext in WebAssembly übersetzt (bis Etappe 15: Turbo Pascal 4.0). Modulpfad: `github.com/lehrcode/tpwa`; die CLI heißt `pascal`. Der Compiler läuft nativ; das Paket `compiler` lässt sich auch selbst nach WASM kompilieren (`GOOS=js`/`GOOS=wasip1`). Einen eigenen Interpreter gibt es nicht: `pascal run` kompiliert und führt das Modul sofort in wazero aus.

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
- `string` bleibt der ShortString von TP: Längenbyte plus höchstens 255 **Bytes**. `Length` zählt Bytes (`Length('Größe')` = 7), `s[0]` bleibt das Längenbyte. Es gibt keine dynamischen Strings; längere Texte gehen seit Etappe 19 über `PChar` (nullterminiert, Unit `Strings`), ohne automatische Umwandlung zwischen `string` und `PChar`.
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
| `PChar`, erweiterte Syntax, Unit `Strings` | TP 7 | Nullterminierte Strings: Literale und null-basierte `Char`-Arrays an `PChar`, `P[I]`, `P ± N`, `P - Q`, `Write`; Literale sind schreibgeschützt (Etappe 19). |
| Initialisierte globale Variablen | Delphi | `var A: Integer = 5;` im Datensegment, beschreibbar (Etappe 19). |
| Initialisierte lokale Variablen | eigene Erweiterung | wie global, aber bei jedem Aufruf neu gesetzt (Etappe 19). |
| `for … in` | Delphi 2005 | Über Arrays (alle Elemente in Indexreihenfolge), Strings (Bytes als `Char`, mit `WideChar`-Laufvariable die UTF-8-Zeichen – eigene Erweiterung, Etappe 14) und Mengen (enthaltene Elemente aufsteigend). Die Schleifenvariable ist im Rumpf schreibgeschützt. Keine Enumeratoren, da es keine Klassen gibt. |

Bewusst nicht aufgenommen: offene Array-Parameter (`array of T`) und Standardwerte für Parameter.

**Abweichungen dadurch:**

- TP-4.0-Programme, die typisierte Konstanten verändern (oft als „statische lokale Variable“ benutzt), kompilieren nicht mehr und müssen auf globale Variablen umgestellt werden.
- Ein eigener Bezeichner `Result` innerhalb einer Funktion kollidiert mit dem impliziten; außerhalb von Funktionen bleibt er nutzbar. Eigene Deklarationen namens `Break`, `Continue`, `Low` oder `High` überdecken die eingebauten, wie in TP 7.

## Architektur und Repo-Struktur

Eine Pipeline mit einem einzigen Backend: Quelltext → Lexer → Parser → AST → Typprüfung → IR als Kontrollflussgraph → WASM-Codegenerator → eigener Binär-Encoder → `.wasm`. Die Laufzeitbibliothek ist zum größten Teil in Pascal geschrieben und wird wie eine normale Unit mitübersetzt.

**Ziel-ABI `wasip1` (seit Etappe 20):**

- WASI Preview 1 (`fd_write`, `fd_read`, `poll_oneoff`, `clock_time_get`, `random_get`, `path_open` usw.), wie `GOOS=wasip1`. Läuft in wazero, wasmtime und Node. Der alte Name `wasi` wird als Alias weiter angenommen (CLI `-target wasi`, `"target": "wasi"` bei `serve`, `compiler.TargetWASI` in der Go-API).

Die gesamte Laufzeit (I/O, Zeit, Zufall, Anhalten/Fortsetzen, Dateien) läuft über WASI-Aufrufe.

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
    analysis/       Aufrufgraph, Anhaltefähigkeit, adressierte Variablen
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
| Prozedurale Typen | `i32` | 4 Byte: Index in die WASM-Funktionstabelle, 0 = `nil` (seit Etappe 16) |
| Dateivariablen | Adresse (`i32`) | Laufzeit-Record (Handle, Modus, Puffer) |

**Festlegungen zu Wertebereichen (nach Etappe 1):**

- `Integer` hat den Bereich von `LongInt`; `MaxInt` = `High(Integer)` = 2147483647. `Word` bleibt 0..65535; Konstanten außerhalb davon sind Compilerfehler. *Geändert in Etappe 14:* `Word` belegt wie in TP 2 Byte und wird bei jeder Zuweisung auf 16 Bit gekürzt (`65535 + 1` ergibt 0); vorher 4 Byte ohne Kürzung.
- `Byte`, `ShortInt` und `Char` werden bei jeder Zuweisung auf 8 Bit gekürzt (`SmallInt`, `Word` und `WideChar` seit Etappe 14 entsprechend auf 16 Bit) (`ShortInt` mit Vorzeichenerweiterung), egal ob die Variable in einem WASM-Local oder im Speicher liegt. `b := b + 1` ergibt bei `b = 255` also immer 0, wie in TP mit `{$R-}`. Teilbereiche mit 1 Byte Speicher werden ebenso gekürzt.
- Die Speichergröße eines Teilbereichs richtet sich nach dem Wertebereich, nicht nach der Anzahl der Werte: `1000..1100` belegt 2 Byte (bis Etappe 13: 4 Byte), `-1..40000` belegt 4 Byte.

**Speicheraufteilung (linearer Speicher):**

1. Ab Adresse 0 eine freie Seite, die nie belegt wird. WASM kennt keinen Speicherschutz; deshalb prüft jede Dereferenzierung `p^` den Zeiger und bricht bei `nil` mit `Runtime error 216` ab.
2. Typisierte Konstanten, Konstanten des Compilers (Strings, Mengen) und initialisierte globale Variablen im Datensegment, das im Modul steht; an seinem Anfang (`DataBase` bis `RoEnd`) die `PChar`-Literale, schreibgeschützt: Jeder Schreibzugriff über einen Zeiger prüft `Adresse < RoEnd` statt `= 0` (Runtime error 216, seit Etappe 19); dahinter, auf 16 Byte ausgerichtet, die nicht initialisierten globalen Variablen (BSS). Das BSS steht nicht im Modul, weil frischer WASM-Speicher ohnehin 0 ist (seit Etappe 12).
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
- **WASM-Traps** (Speicherzugriff außerhalb des gültigen Bereichs, `unreachable`): Der Compiler schreibt die standardisierte Name Section (Funktionsnamen) und eine eigene Custom Section `tpwa.lines`, die Byte-Offsets im Code auf Datei und Zeile abbildet. Der Go-Runner übersetzt einen Trap damit in dieselbe Meldung.
- Die Option `-nolines` (API: `Options.NoLines`) lässt Zeilentabelle und Name Section weg; geprüfte Fehler nennen dann nur die Fehlernummer.
- In der Go-API kommt ein Laufzeitfehler als `*runner.RuntimeError` mit `Code`, `File`, `Line` und `Proc` zurück (per `errors.As`).

**Prozeduren:**

- Skalare Parameter und Locals, deren Adresse nie gebraucht wird, sind WASM-Locals.
- `var`-Parameter werden als Adresse (`i32`) übergeben.
- Wertparameter vom Typ Record, Array, String oder Menge kopiert der Aufgerufene in seinen eigenen Frame.
- Verschachtelte Prozeduren bekommen einen Static Link als versteckten ersten Parameter: die Frame-Adresse der umschließenden Prozedur. Locals einer Prozedur, auf die eine innere Prozedur zugreift, liegen deshalb immer im Frame auf dem Schatten-Stack.
- Funktionsergebnisse vom Typ String, Record, Array oder Menge werden über eine vom Aufrufer bereitgestellte Adresse zurückgegeben.

## Scheduler und anhaltefähige Prozeduren

Das Programm kann an festgelegten Punkten anhalten und die Kontrolle an den Host zurückgeben. Der Host (WASI) setzt nach dem Anhalten sofort fort.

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

**Host-Seite:** Der Einstiegspunkt `_start` läuft in einer Schleife, bis das Programm endet. Eingabe geht direkt und blockierend über `fd_read`; das Terminal bleibt im normalen Zeilenmodus. Mit Etappe 21 entfällt der Scheduler.

**`goto` und `label`:** Eine Prozedur mit `goto` wird ebenfalls als Dispatch-Schleife übersetzt. Jedes Label beginnt einen eigenen Basisblock, `goto` setzt die Zustandsvariable und springt an den Schleifenkopf. Damit funktionieren auch Sprünge aus verschachtelten Schleifen und nicht reduzierbarer Kontrollfluss.

- Ist die Prozedur nicht zugleich anhaltefähig, bleiben ihre Locals in WASM-Locals; nur der Kontrollfluss läuft über die Schleife.
- TP erlaubt `goto` nur innerhalb desselben Blocks, nicht-lokale Sprünge entfallen also.
- Sprünge in eine `for`-Schleife hinein werden wie im Original nicht geprüft; das Verhalten ist dann undefiniert.
- Aufwand: etwa 200–400 Zeilen, weil CFG und Dispatch-Codegenerierung ohnehin vorhanden sind.

## Etappen mit Akzeptanzkriterien

Zweiundzwanzig Etappen (0 bis 21). Jede endet mit grünen Tests und einem Commit; die nächste beginnt erst danach. Nach jeder Etappe kurz berichten und auf Freigabe warten.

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

### Etappe 20: Nur noch das Ziel `wasip1` (erledigt, siehe [docs/etappen.md](docs/etappen.md))

### Etappe 21: Scheduler entfernen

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

#### Was entfällt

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

#### Tests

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

#### Doku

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

## Arbeitsregeln für Claude Code

- **Eine Etappe nach der anderen.** Am Ende jeder Etappe: Tests grün, `go vet` sauber, `gofmt` angewendet, Commit mit aussagekräftiger Nachricht, kurzer Bericht (was geht, was fehlt, offene Fragen). Dann auf Freigabe warten.
- **Tests zuerst denken.** Jede neue Sprachfunktion bekommt mindestens ein Pascal-Testprogramm in `testdata/` mit erwarteter Ausgabe. Golden-Files nur mit `-update` neu schreiben und die Diffs prüfen.
- **Abhängigkeiten:** nur Go-Standardbibliothek im Paket `compiler`; wazero nur in `runner` und `cmd`. Nichts weiteres ohne Rückfrage.
- **WASM-Tauglichkeit des Compilers:** kein `os/exec`, keine cgo-Abhängigkeiten, Dateizugriff im Compiler nur über ein `fs.FS`-artiges Interface, damit Quelltexte aus dem Speicher kommen können. Beide `GOOS=js`- und `GOOS=wasip1`-Builds in jedem Test-Lauf prüfen.
- **Fehlermeldungen:** Format `datei.pas(zeile,spalte): Error NN: Text`, angelehnt an TP. Abbruch beim ersten Fehler.
- **Codegenerator von Anfang an auf den Scheduler auslegen:** IR immer als CFG; jede Variable muss sich wahlweise in den Frame auslagern lassen. Auch wenn die Zustandsmaschinen erst in Etappe 8 kommen.
- **Keine eigenmächtigen Erweiterungen** des Sprachumfangs. Im Zweifel das Verhalten von TP 5.0 nachbilden und Abweichungen in `docs/abweichungen.md` festhalten.
- **Keine Raterei bei TP-Verhalten:** Wenn das genaue Verhalten unklar ist (Ausgabeformat, Randfälle), eine plausible Annahme treffen, im Code mit `// TP-ANNAHME:` markieren und im Bericht nennen.
- **Laufzeit in Pascal bevorzugen.** Neue Laufzeitfunktionen zuerst in `rtl/*.pas` schreiben; nur wenn das nicht geht, als Intrinsic in Go/WASM.
- **Sprache im Code** (seit Nov 28, 2026): Bezeichner englisch, im Go-Code wie in `rtl/*.pas`; Kommentare und Doku bleiben deutsch. Ausgenommen sind die Pascal-Testprogramme in `testdata/`; öffentliche Namen der Units sind ohnehin die englischen TP-Namen.
- **RTL ohne Dopplungen:** Was mehrere Units brauchen, steht einmal in `rtl/system.pas` im Interface (Name mit `_`, für Programme nicht gedacht). Kein `{$I}` für gemeinsamen Code: Eingebundener Code wird je Unit erneut übersetzt; werden mehrere Kopien benutzt, stehen sie alle im Modul.
- **`PLAN.md`, `docs/etappen.md` und `docs/abweichungen.md` pflegen:** Entscheidungen kurz festhalten; eine erledigte Etappe mit ✅ und Erledigt-Notiz nach `docs/etappen.md` verschieben und in `PLAN.md` nur eine Zeile in die Übersichtstabelle setzen. Verweise im Code lauten dann `docs/etappen.md, Etappe N`.
