# Turbo Pascal WebAssembly (TPWA)

Ein Compiler für Turbo Pascal 6.0 (mit einigen Erweiterungen aus TP 7 und
Delphi) nach WebAssembly und Windows (`win32` und `win64`), geschrieben in Go.
Die Laufzeit ist selbst in Pascal geschrieben. Übersetzte Programme laufen als
WASI-Preview-1-Modul (Ziel `wasip1`, z. B. mit wazero oder Node.js) oder als
Windows-Programm (`.exe`, Ziele `win32` für x86 und `win64` für x86-64).

```pascal
program Mittelwert;
{ Liest Zahlen bis zur Eingabe 0 und gibt den Mittelwert aus. }
uses Crt;
var
  Zahl, Summe: Real;
  Anzahl: Integer;
begin
  TextColor(Yellow);
  WriteLn('Zahlen eingeben, 0 beendet:');
  NormVideo;
  Summe := 0;
  Anzahl := 0;
  repeat
    Write('> ');
    ReadLn(Zahl);
    if Zahl <> 0 then
    begin
      Summe := Summe + Zahl;
      Inc(Anzahl)
    end
  until Zahl = 0;
  if Anzahl > 0 then
    WriteLn('Mittelwert von ', Anzahl, ' Zahlen: ', Summe / Anzahl:0:2)
end.
```

## Umfang

- **Sprache:** Turbo Pascal 6.0 mit Units, `goto`, Mengen, Zeigern,
  typisierten Konstanten und prozeduralen Typen (`type TFunc = function(X:
  Real): Real`, Funktionsparameter, Tabellen von Routinen); Exit-Prozeduren
  über `ExitProc`, auch nach Laufzeitfehlern, und `RunError`. `Comp` ist wie
  in TP eine 64-Bit-Ganzzahl im Speicher. `Integer` hat 32 Bit (unter `win64`
  64 Bit), `Word` und `SmallInt` 16 Bit wie in TP. Bereichsprüfung mit
  `{$R+}`, E/A-Prüfung mit `{$I-}`/`IOResult`. Nicht dabei sind `asm`,
  `far`/`near` und Turbo Vision.
- **Objekte** ([docs/language.md](docs/language.md#objekte)): `object`-Typen mit
  Vererbung, statischen und virtuellen Methoden, Konstruktoren und
  Destruktoren, `inherited`, `private`, `Fail`, `New(P, Init(…))`,
  `Dispose(P, Done)` und `TypeOf`; dazu `public` aus TP 7.
- **Erweiterungen:** `PChar` mit erweiterter Syntax und Unit `Strings` wie
  in TP 7 für Texte über 255 Bytes (Literale schreibgeschützt),
  initialisierte Variablen (`var A: Integer = 5;`), `Int64`,
  Host-Funktionen über `external 'modul'` (aus Go mit
  `runner.Options.Imports`), Bibliotheken mit `library` und `exports` als
  WASI-Reactor (nur `wasip1`),
  `Result`, `Break`/`Continue`, `Low`/`High`,
  `const`-Parameter, `for … in`, Funktionen mit Record- oder
  Array-Ergebnis, `SmallInt`, `WideChar`, `LongWord` (32 Bit ohne
  Vorzeichen), `QWord` (64 Bit ohne Vorzeichen) und `PWideChar` mit
  Literalen und Unit `WideStrUtils`;
  leere Klammern `P()` wie in Delphi; `LongBool`, `Exit(Wert)`,
  `Assigned`, `Include`/`Exclude` und Aufzählungen mit festen Werten;
  `Integer` und `Cardinal` sind plattformabhängig (auf 32-Bit-Zielen
  `LongInt` und `LongWord`, wie in Delphi).
- **Unicode:** Texte sind UTF-8, `string` bleibt der ShortString mit 255
  Bytes. Ein `WideChar` hält ein Zeichen bis U+FFFF (`W := 'ä'`,
  `W := #$20AC`) und wird als String zu UTF-8; `UTF8Length`, `UTF8Next`,
  `UTF8Index`, `UTF8Copy` und `for w in s do` arbeiten zeichenweise statt
  byteweise.
- **Saubere Quelltexte:** Steuerzeichen stehen in Literalen nur als `#n` oder
  `^X` (`'Zeile'#10`, `#27'[34m'`), nicht roh; Bidi-Steuerzeichen, mit denen
  ein Editor Code anders anzeigen kann, als er übersetzt wird („Trojan
  Source“), lehnt der Compiler überall ab.
- **Units:** `System`, `Crt` (Farben, `ClrScr`, `GotoXY`, `TextMode`, `Delay`,
  `ReadKey` und `KeyPressed` mit einzelnen Tasten), `Dos` (Datum und Uhrzeit
  in Ortszeit, Suche, Pfade, Umgebung, `TextRec`/`FileRec`, unter Windows
  `Exec` und `DiskFree`), `Strings` (wie in TP 7) und
  `WideStrUtils` (dasselbe für `PWideChar`), unter `win32`/`win64` dazu `Windows`
  (Fenster, Nachrichten, Menüs). Alles
  Nutzbare beschreibt [docs/language.md](docs/language.md); `WhereX`, `WhereY`
  und `Window` fehlen.
- **Ziel:** `wasip1` (WASI Preview 1; CLI mit wazero, `node:wasi`, …; der alte
  Name `wasi` gilt als Alias), `win32` und `win64`: eine `.exe` für Windows ohne
  Assembler und Linker, mit Aufrufen in DLLs (`stdcall`/`cdecl`), Rückrufen,
  `PWideChar` und GUI-Programmen (`{$APPTYPE GUI}`, Beispiel
  [demos/fenster.pas](demos/fenster.pas)) sowie Ressourcen: `.res`-Dateien
  mit `{$R}`, Programmsymbol mit `{$ICON}` und Manifest (etwa für
  DPI-Bewusstsein) mit `{$MANIFEST}`. Voraussetzungen: für `win32` ein
  x86-Prozessor mit SSE2 und Windows 2000 oder neuer, für `win64` x86-64 und
  Windows 7 oder neuer (dort ist `Integer` 64 Bit breit, `LongInt` bleibt 32
  Bit; Unterschiede in [docs/abweichungen.md](docs/abweichungen.md)). Derselbe
  Quelltext übersetzt für beide Windows-Ziele, auch die Demos. Farben und
  Cursor der Unit `Crt` brauchen eine Konsole mit VT-Sequenzen (Windows 10
  oder neuer).
- **Kleine Module:** Ins Modul kommt nur, was das Programm erreicht; „Hallo
  Welt“ ist rund 2,9 KB groß, mit `uses Crt, Dos` rund 7 KB.
- **Robust für fremde Quelltexte:** einstellbare Grenzen für Quelltextmenge,
  Schachtelung, Tokens, statische Daten und Stack, Abbruch über `ctx`,
  geprüft mit Extremfällen und Fuzzing.

Wo und warum TPWA von Turbo Pascal abweicht, steht in
[docs/abweichungen.md](docs/abweichungen.md), was sich zwischen den Versionen
geändert hat, in [CHANGELOG.md](CHANGELOG.md).

## Kommandozeile

Voraussetzung ist Go 1.27.4 oder neuer. Im ausgecheckten Repository:

```bash
go install ./cmd/pascal
```

Ohne Checkout:

```bash
go install github.com/lehrcode/tpwa/cmd/pascal@latest
```

```bash
pascal run mittel.pas
```

| Befehl | Wirkung |
| --- | --- |
| `pascal run datei.pas [arg …]` | übersetzt und führt aus (Ziel wasip1 mit wazero, Dateizugriff im Arbeitsverzeichnis) |
| `pascal build datei.pas` | erzeugt `datei.wasm` im aktuellen Verzeichnis (wie `go build`); `-target wasip1` (Standard) oder `wasi` (Alias), mit `-target win32` bzw. `win64` `datei.exe`; `-o` für den Namen, ohne `-target` bestimmt dessen Endung das Ziel (`.exe` = `win32`, `.wasm` = `wasip1`) |
| `pascal check datei.pas` | prüft nur |
| `pascal serve` | Compiler-Server: JSON-Anfragen zeilenweise auf stdin, Antworten auf stdout (siehe unten) |

Weitere Optionen: `-I pfad` (Units und Include-Dateien), `-D symbol`
(`{$DEFINE}`), `-stack n` (Schatten-Stack in Byte), `-nolines` (ohne
Zeilentabelle, wie `{$D-}`), `-noopt` (ohne Optimierungen, zur Fehlersuche im Compiler, wie `{$O-}`),
`-rangechecks` (Bereichsprüfung, Runtime error 201, wie `{$R+}`; auch bei `check`). Die Schalter `{$O-}`, `{$D-}` und `{$R+}`
gelten für das ganze Programm; widerspricht einer der Kommandozeile, ist das Error 917. Fehler erscheinen wie in Turbo Pascal, etwa
`mittel.pas(15,5): Error 85: ";" expected` für ein fehlendes Semikolon in
Zeile 14 oder `Runtime error 200 at mittel.pas(23) in Mittelwert`, wenn die
Abfrage `Anzahl > 0` fehlte und durch 0 geteilt würde.

`pascal run` reicht die Tasten des Terminals an `ReadKey` und `KeyPressed`
weiter, ohne Enter und ohne Echo; `ReadLn` liest weiter ganze Zeilen. Ohne
Terminal (Pipe, Datei) lesen beide denselben Strom. Strg+C beendet das
Programm mit Exit-Code 130.

Das Programm sieht das Arbeitsverzeichnis als Wurzel: Pfade werden darin
aufgelöst (`\` gilt als `/`, `..` über die Wurzel hinaus ist ein Fehler).
Ob Groß-/Kleinschreibung in Dateinamen zählt, bestimmt das Dateisystem
(unter Linux ja, anders als in TP); Units und `{$I}`-Dateien findet der
Compiler unabhängig davon.

## In eigene Projekte einbinden

### Go

Das Paket `compiler` braucht nur die Standardbibliothek, liest Quelltexte über
ein `fs.FS` und baut auch für `GOOS=js` und `GOOS=wasip1`. Das Paket `runner`
führt WASI-Module mit [wazero](https://wazero.io) aus.

```go
src := fstest.MapFS{"hallo.pas": {Data: []byte("program Hallo; begin WriteLn('Hallo!') end.")}}

res, err := compiler.Compile(ctx, "hallo.pas", compiler.Options{FS: src})
if err != nil {
	// Compilerfehler sind *compiler.Diagnostic mit File, Line, Col, Code, Msg
	fmt.Println(err)
	return
}

code, err := runner.Run(ctx, res.Wasm, runner.Options{
	Args:   []string{"hallo"},
	Stdin:  os.Stdin,
	Stdout: os.Stdout,
	Dirs:   map[string]string{"/": "."}, // ohne Eintrag kein Dateizugriff
})
var rte *runner.RuntimeError
switch {
case errors.As(err, &rte):
	fmt.Println(rte) // Runtime error NNN at datei.pas(zeile) in Prozedur
case err != nil:
	fmt.Println(err)
default:
	fmt.Println("Exit-Code:", code)
}
```

Programme können Funktionen des Hosts aufrufen (`external`); in Go stellt
`runner.Options.Imports` sie bereit:

```go
// function Quadrat(X: Int64): Int64; external 'host' name 'square';
code, err := runner.Run(ctx, res.Wasm, runner.Options{
	Stdout: os.Stdout,
	Imports: map[string]map[string]any{"host": {
		"square": func(x int64) int64 { return x * x },
	}},
})
```

Tastendrücke für `ReadKey` und `KeyPressed` liefert `runner.Options.Keyboard`
(Schnittstelle `runner.Keyboard` mit `Read` und `Ready`); ohne sie endet der
erste Aufruf mit Laufzeitfehler 1.

Das Modul aus `compiler.Compile` läuft auch ohne `runner`, z. B. mit
`node:wasi`. Zwei Dinge muss der Host dann selbst tun: `ReadKey` und
`KeyPressed` brauchen eine Datei mit den Tastendrücken, deren Pfad in der
Umgebungsvariablen `KEYBOARD_IN` steht
([docs/language.md](docs/language.md#tastatur)), und Exit-Prozeduren laufen
nach einem Laufzeitfehler nur, wenn der Host nach dem Trap den Export `_exit`
des Moduls aufruft (das macht `runner`).

### Bibliotheken

Mit `library` und `exports` entsteht für das Ziel `wasip1` ein WASI-Reactor,
dessen Routinen ein Host einzeln aufrufen kann (Einzelheiten in
[docs/language.md](docs/language.md#bibliotheken-library-und-exports)):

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

```go
res, err := compiler.Compile(ctx, "mathe.pas", compiler.Options{FS: src})
// res.Library == true
lib, err := runner.Load(ctx, res.Wasm, runner.Options{Stdout: os.Stdout})
if err != nil {
	return err
}
defer lib.Close(ctx)

r, err := lib.Call(ctx, "square", runner.EncodeI32(7))
fmt.Println(runner.DecodeI32(r[0])) // 49
```

Andere WASI-Hosts (`wasmtime`, `node:wasi`) laden das Modul aus
`pascal build mathe.pas` als Reactor und rufen zuerst `_initialize` auf.

Quelltexte aus fremder Hand darf `compiler.Compile` direkt übersetzen. Arbeit
und Speicher begrenzt `compiler.Options.Limits`; der Nullwert sind sichere
Voreinstellungen, jedes Feld lässt sich ändern oder mit −1 abschalten. Das
Ergebnis ist ein Modul, ein `*compiler.Diagnostic`, `ctx.Err()` oder ein
Fehler mit `compiler.ErrInternal` (abgefangene Panic im Compiler):

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
res, err := compiler.Compile(ctx, "hallo.pas", compiler.Options{
	FS:     src,
	Limits: compiler.Limits{MaxDepth: 100, MaxSourceBytes: 1 << 20},
})
var d *compiler.Diagnostic
switch {
case errors.As(err, &d):
	fmt.Println(d.Code, d) // z. B. 904 hallo.pas(…): Error 904: Nesting too deep
case errors.Is(err, compiler.ErrInternal):
	log.Println("Fehler im Compiler:", err)
case err != nil:
	fmt.Println(err) // context.DeadlineExceeded, ungültige Optionen
default:
	fmt.Println(len(res.Wasm), "Byte")
}
```

Was dabei garantiert ist und was nicht (keine harte Speichergrenze für den
ganzen Prozess), steht im Abschnitt „Einbetten in Server“ von
`go doc ./compiler`.

### Compiler-Server

`pascal serve` übersetzt im Dauerbetrieb: je Zeile auf stdin eine
JSON-Anfrage, je Anfrage genau eine JSON-Zeile auf stdout, in derselben
Reihenfolge. Quelltexte kommen nur aus der Anfrage, Hostdateien sind nicht
erreichbar. So lässt sich der Compiler aus jeder Sprache ansprechen, etwa als
Kindprozess eines Webservers.

```bash
echo '{"id": 1, "files": {"p.pas": "program P; begin WriteLn(6 * 7) end."}}' | pascal serve
```

```json
{"id":1,"wasm":"AGFzbQEAAAAB…"}
```

Anfrage: `files` (Dateiname → Quelltext, Pflicht), `binaryFiles` (Dateiname →
Inhalt in Base64, etwa `.res`/`.ico` für `{$R}`/`{$ICON}`), `main` (nötig bei mehreren
Dateien), `target` (`"wasip1"`, `"wasi"`, `"win32"` oder `"win64"`), `defines`, `stack`, `limits` (die
Felder von `compiler.Limits` in camelCase, etwa `{"maxDepth": 100}`) und
optional `id`, die die Antwort unverändert enthält. Antwort: `wasm`
(base64; bei den Zielen `win32` und `win64` `exe`) oder `kind` mit `error`; bei `"kind": "source"` zusätzlich `file`,
`line`, `column` und `code`. Weitere Arten sind `request` (kaputte Anfrage),
`internal` und `timeout`. Fehler beenden den Server nicht; er endet am Ende
der Eingabe. Optionen: `-timeout` je Anfrage (10 s), `-maxrequest` (64 MB je
Zeile), `-memory` (weiches Speicherziel des Prozesses), `-rangechecks`
(Bereichsprüfung für jede Anfrage erzwingen; `{$R-}` in einer Anfrage ist dann
Error 917, eine Antwort mit `"kind": "source"`).

In Go als Kindprozess:

```go
cmd := exec.Command("pascal", "serve", "-timeout", "5s")
in, _ := cmd.StdinPipe()
out, _ := cmd.StdoutPipe()
if err := cmd.Start(); err != nil {
	log.Fatal(err)
}
enc, dec := json.NewEncoder(in), json.NewDecoder(out)

type response struct {
	ID    int    `json:"id"`
	Wasm  []byte `json:"wasm"` // base64 im JSON, hier schon dekodiert
	Kind  string `json:"kind"` // leer bei Erfolg
	Error string `json:"error"`
}
quellen := []string{
	"program P; begin WriteLn(6 * 7) end.",
	"program P; begin x := 1 end.",
}
for i, src := range quellen {
	enc.Encode(map[string]any{"id": i, "target": "wasip1", "files": map[string]string{"p.pas": src}})
	var r response
	if err := dec.Decode(&r); err != nil {
		log.Fatal(err)
	}
	if r.Kind != "" {
		fmt.Println(r.ID, r.Kind, r.Error) // 1 source p.pas(1,18): Error 3: Unknown identifier (x)
		continue
	}
	fmt.Println(r.ID, "Modul mit", len(r.Wasm), "Byte")
}
in.Close() // Ende der Eingabe beendet den Server
cmd.Wait()
```

Der Compiler läuft im Prozess des Servers. Die Grenzen aus `compiler.Limits`
halten Zeit und Speicher je Anfrage klein, eine harte Speichergrenze gibt es
aber nicht, und ein Absturz der Go-Laufzeit (etwa Speichermangel) beendet den
Server. Für Quelltexte aus fremder Hand den Server deshalb in einem Container
mit Speichergrenze und automatischem Neustart betreiben.

## Dokumentation

| Datei | Inhalt |
| --- | --- |
| [docs/language.md](docs/language.md) | Referenz für Programmierer: Typen, Objekte, externe Routinen, Bibliotheken, Direktiven und Schalter, vordefinierte Symbole, die Units System, Crt, Dos, Strings, WideStrUtils und Windows, alle Compiler- und Laufzeitfehler |
| [docs/abweichungen.md](docs/abweichungen.md) | Wo und warum TPWA von Turbo Pascal 6.0 abweicht, nach Themen |
| [CHANGELOG.md](CHANGELOG.md) | Änderungen je Version |
| [PLAN.md](PLAN.md) | Sprachumfang, Erweiterungen, Typabbildung, Speichermodell, Architektur, offene Etappen |
| [docs/etappen.md](docs/etappen.md) | Erledigte Etappen mit allen Entscheidungen |
| [testdata/README.md](testdata/README.md) | Aufbau der Testprogramme, Fuzzing |
| [vscode/README.md](vscode/README.md) | VS-Code-Extension mit Syntax-Highlighting, Code-Folding und Formatierung für TPWA-Pascal |
| [CLAUDE.md](CLAUDE.md) | Arbeitsregeln für die Weiterentwicklung |

Die Go-Pakete sind mit Doku-Kommentaren und Beispielen versehen
(`go doc ./compiler`, `go doc ./runner`).

## Tests

```bash
go test ./...
```

Jedes Programm unter `testdata/` wird übersetzt, ausgeführt und mit der
erwarteten Ausgabe verglichen. `compiler/limits_test.go`
prüft die Grenzen mit Extremfällen (tiefe Schachtelung, riesige Arrays, lange
Zeilen, Abbruch über `ctx`). Fuzzing des Compilers:

```bash
go test ./compiler -run '^$' -fuzz=FuzzCompile -fuzztime=10m
```

## Lizenz

MIT, siehe [LICENSE](LICENSE).
