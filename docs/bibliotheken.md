# Bibliotheken (`library` und `exports`)

Mit `library` und `exports` (angelehnt an Borland Pascal 7 und Delphi, seit
Etappe 31) erzeugt TPWA ein WebAssembly-Modul als **WASI-Reactor** (nur Ziel
`wasip1`), dessen Routinen ein Host (Go über `runner.Load`, `wasmtime`,
`node:wasi` …) direkt aufrufen kann. Unter `win32` gibt es keine `.dll`-Exporte
(`library` mit `-target win32` ist Error 902).

## Syntax

```pascal
library Mathe;

uses
  HilfsUnit;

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
  Summe,
  HilfsUnit.MalZwei,
  HilfsUnit.MalZwei name 'double';

begin
  { Initialisierung, läuft einmal in _initialize }
end.
```

- **Kopf:** `library Name;` statt `program Name;` (Name ist Pflicht).
  `library` und `exports` bleiben normale Bezeichner und werden nur am
  Dateianfang bzw. als Abschnitt im Deklarationsteil auf oberster Ebene
  erkannt.
- **`exports`:** Ein oder mehrere Abschnitte im Deklarationsteil auf oberster
  Ebene der Bibliothek (nach den Routinen, die sie nennen). Einträge haben die
  Form `[UnitName.]Routine [name 'exportname']`, durch Komma getrennt.
  - Qualifizierte Namen funktionieren wie in TP/BP 7: `UnitName` ist eine
    eingebundene Unit (oder `System`), `Routine` eine Routine aus deren
    `interface`.
  - Ohne `name` ist der Exportname der unqualifizierte Pascal-Name der Routine
    in der deklarierten Schreibweise (`HilfsUnit.MalZwei` → `MalZwei`).
  - Dieselbe Routine darf unter mehreren Namen exportiert werden.
  - Exportnamen sind case-sensitive eindeutig (wie in WASM), dürfen nicht leer
    sein (`name ''`) und nicht mit internen Exporten kollidieren (`memory`,
    `_initialize`, `_start`, `_exit`, `__rt_*` – alles mit `_` am Anfang);
    sonst Error 916.
  - `exports` in einem Programm, einer Unit oder einer lokalen Prozedur ist
    Error 5. `index` und `resident` aus BP 7 werden nicht unterstützt (Error
    902).
- **Erlaubte Ziele:** Routinen auf oberster Ebene der Bibliothek oder im
  `interface` einer Unit, einschließlich `external`-Routinen (der Import wird
  direkt weitergereicht). Standardroutinen (`GetMem`, `WriteLn` …),
  Objektmethoden und Bezeichner, die keine Routine sind, melden Error 143.
- **Hauptblock:** `begin … end.` ist wie in Delphi Pflicht (`begin` darf nicht
  weggelassen werden). Er läuft genau einmal in `_initialize`, nach den
  Initialisierungsteilen aller Units.

## Typen und Speicherlayout an der Grenze

An der Export-Grenze gelten die einfachen WASM-Werttypen (wie bei `external`;
unzulässige Typen melden Error 909):

| Pascal-Typ | WASM-Wert | Hinweise |
| --- | --- | --- |
| `Byte`, `ShortInt`, `SmallInt`, `Word`, `Integer`/`LongInt`, `LongWord`/`Cardinal`, `Char`, `WideChar`, Aufzählungen, Teilbereiche | `i32` | Werte direkt übergeben |
| `Boolean` | `i32` | eingehende Werte zählen nur das unterste Byte (`<> 0` → `True`) |
| `LongBool` | `i32` | jeder Wert `<> 0` ist `True` |
| `Int64`, `Comp` | `i64` | `Comp` wird als 64-Bit-Ganzzahl übergeben und gerundet zurückgegeben |
| `Single` | `f32` | an der Grenze 32-Bit-Gleitkomma |
| `Real`, `Double`, `Extended` | `f64` | 64-Bit-Gleitkomma |
| Zeiger (`Pointer`, `^T`, `PChar`, `PWideChar`) | `i32` | lineare Adresse im Speicher `memory` |
| `var`-Parameter, untypisierte `var`/`const`-Parameter, strukturierte `const`-Parameter (`string`, `record`, `array`, `set`) | `i32` | lineare Adresse im Speicher `memory` |

**Nicht erlaubt** (Error 909): Wertparameter und Funktionsergebnisse mit
strukturiertem Typ (`string`, `record`, `array`, `set`), prozedurale Typen
(auch mit `stdcall`/`cdecl`, weil die WASM-Funktionstabelle privat ist) sowie
Dateien und Objekte (auch nicht als `var`-Parameter).

**Speicherlayout für den Host:**

- **`string` (ShortString):** 1 Längenbyte `N` (`0..255`), gefolgt von `N`
  UTF-8-Bytes (insgesamt 256 Byte reserviert).
- **`PChar`:** nullterminierte UTF-8-Bytefolge.
- **`PWideChar`:** nullterminierte UTF-16LE-Folge (2 Byte je Element).
- **`record` / `array`:** natürliche Ausrichtung der Felder/Elemente (wie in
  TPWA intern; `SizeOf` liefert die Größe).
- **Speicher anfordern:** Braucht der Host Speicher im linearen Speicher der
  Bibliothek (etwa um Strings oder Arrays zu übergeben), exportiert die
  Bibliothek eigene Hilfsroutinen mit `GetMem` und `FreeMem`.

## WASI-Reactor-Konvention und Ein-/Ausgabe

Eine übersetzte Bibliothek exportiert:

- `memory`: linearer Speicher
- `_initialize`: Initialisierung (statt `_start`); führt Laufzeit- und
  Unit-Initialisierung sowie `begin … end.` aus, leert `Output` und kehrt
  zurück (kein `proc_exit`). Der Host muss `_initialize` genau einmal vor dem
  ersten Export-Aufruf ausführen.
- `_exit` und `__rt_code`, `__rt_pos` (plus Custom Section `tpwa.lines`,
  sofern ohne `-nolines` übersetzt): Fehlerprotokoll für den Go-Runner (bis
  0.10.0 `__rt_file`, `__rt_line`, `__rt_func`; seit Etappe 33 eine
  Stellennummer in die Tabelle von `tpwa.lines`).
- Alle Exporte aus den `exports`-Abschnitten.

Jede exportierte Pascal-Routine läuft über eine dünne Export-Hülle (bei
Mehrfachexport geteilt), die `Single`/`Comp`/`Boolean` an der Grenze wandelt
und vor der Rückkehr `Output` leert (`_Done`), damit Ausgaben von Host und
Bibliothek in der richtigen Reihenfolge erscheinen. Andere offene Textdateien
leert der Pascal-Code wie gewohnt selbst mit `Flush`/`Close`. `ReadLn` und
`Delay` blockieren wie in Programmen.

## Fehlerverhalten (`Halt` und Laufzeitfehler)

- **`Halt(Code)`** (in `_initialize` oder einem Export): Exit-Prozeduren
  (`ExitProc`) laufen, `Output` wird geleert, dann endet die Instanz über
  `proc_exit(Code)`. Die Instanz ist danach nicht mehr benutzbar; in Go liefert
  `runner.Load` bzw. `(*Library).Call` einen `*runner.ExitError`.
- **Laufzeitfehler (Trap):** Der Go-Runner ruft nach dem Trap wie bei `Run`
  den Export `_exit` auf (Exit-Prozeduren laufen, `Output` wird geleert,
  Instanz endet über `proc_exit`) und liefert `*runner.RuntimeError` (oder
  `*runner.ExitError`, falls eine Exit-Prozedur `ErrorAddr := nil` setzt).
  Fremde WASI-Hosts (`wasmtime`, `node:wasi`), die `_exit` nicht kennen, sehen
  bei einem Laufzeitfehler einen WASM-Trap.
- **`Close`:** schließt die Instanz ohne Exit-Prozeduren (WASI-Reactor kennt
  kein `_finalize`).

## Verwendung in Go und anderen Hosts

```go
res, err := compiler.Compile(ctx, "mathe.pas", compiler.Options{FS: src})
// res.Library ist true

lib, err := runner.Load(ctx, res.Wasm, runner.Options{Stdout: os.Stdout})
if err != nil {
	return err // auch *runner.RuntimeError oder *runner.ExitError aus _initialize
}
defer lib.Close(ctx)

r, err := lib.Call(ctx, "square", runner.EncodeI32(7))
if err != nil {
	return err
}
fmt.Println(runner.DecodeI32(r[0])) // 49
```

Die Wert-Helfer `EncodeI32`/`DecodeI32`, `EncodeU32`/`DecodeU32`,
`EncodeI64`/`DecodeI64`, `EncodeF32`/`DecodeF32` und `EncodeF64`/`DecodeF64`
kapseln die WASM-Kodierung ohne Abhängigkeit von `wazero/api`. `lib.Memory()`
bietet Zugriff auf den linearen Speicher, `lib.Exports()` nennt alle
exportierten Pascal-Namen (alphabetisch, ohne interne `_*`-Exporte). Eine
`Library` ist nicht für gleichzeitige oder re-entrante Aufrufe (z. B. aus
einem `Imports`-Callback zurück in `lib.Call`) gedacht.

**Andere WASI-Hosts:** Das `.wasm` aus `pascal build mathe.pas` ist ein
regulärer WASI-Preview-1-Reactor (z. B. `wasi.initialize(instance)` in
`node:wasi` oder Reactor-Modus in `wasmtime`).
