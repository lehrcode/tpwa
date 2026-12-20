# CLAUDE.md – Turbo Pascal WebAssembly (TPWA)

Turbo-Pascal-7.0-Compiler (plus einige Erweiterungen aus Delphi) nach WebAssembly (`wasip1`), Windows (`win32`, `win64`) und Linux (`linux64`, `linux32`), geschrieben in Go.
Modul `github.com/lehrcode/tpwa`, CLI `pascal` (`build` | `run` | `check` | `serve`).

**Verbindlich ist [PLAN.md](PLAN.md).** Diese Datei fasst nur die Arbeitsregeln und die Typabbildung zusammen;
bei Widerspruch gilt PLAN.md. Abweichungen von TP 7.0 stehen in `docs/abweichungen.md` (nach Themen, ohne Verlauf).
`docs/language.md` ist die Referenz für Programmierer (Typen, Objekte, `external`, Direktiven, vordefinierte
Symbole, Units, Compiler- und Laufzeitfehler); bei Änderungen an Standardroutinen, `rtl/*.pas`, Direktiven oder Fehlernummern mitpflegen.

## Arbeitsregeln

- **Eine Etappe nach der anderen.** Am Ende jeder Etappe: `go test ./...` grün, `go vet ./...` sauber, `gofmt` angewendet,
  Commit, kurzer Bericht (was geht, was fehlt, offene Fragen) – dann auf Freigabe warten.
- **Tests zuerst.** Jede neue Sprachfunktion bekommt ein Testprogramm in `testdata/` (`*.pas` + `*.out` bzw. `*.err`).
  Golden-Files nur mit `-update` neu schreiben und die Diffs prüfen.
- **Abhängigkeiten:** Paket `compiler` nur Go-Standardbibliothek; wazero nur in `runner` und `cmd/pascal`, `golang.org/x/sys` nur in `cmd/pascal`. Sonst nichts ohne Rückfrage.
- **WASM-Tauglichkeit des Compilers:** kein `os/exec`, kein cgo, Dateizugriff nur über `fs.FS`.
  `GOOS=js GOARCH=wasm` und `GOOS=wasip1 GOARCH=wasm` müssen `./compiler/...` bauen (wird im Testlauf geprüft).
- **Bibliotheksregeln:** kein globaler veränderlicher Zustand, kein `os.Exit`/`log.Fatal`, kein `os.Stdin`/`os.Stdout`
  außerhalb von `cmd/pascal`; Panics abfangen und als Fehler liefern; `ctx` respektieren.
  Jede exportierte API hat Doku-Kommentar und mindestens ein `Example`-Test. `cmd/pascal` nutzt nur die öffentliche API (für `serve` zusätzlich `internal/compilereq`).
- **Fehlermeldungen:** `datei.pas(zeile,spalte): Error NN: Text`, Abbruch beim ersten Fehler.
- **Codegenerator mit CFG und auslagerbaren Variablen:** IR immer als CFG; jede Variable muss sich in den Frame auslagern lassen
  (`TestForceFrame`).
- **Keine eigenmächtigen Spracherweiterungen.** Im Zweifel TP 7.0 nachbilden, Abweichungen in `docs/abweichungen.md`.
- **Unklares TP-Verhalten:** plausible Annahme treffen, im Code mit `// TP-ANNAHME:` markieren, im Bericht nennen.
- **Laufzeit in Pascal bevorzugen** (`rtl/*.pas`); Intrinsics in Go/WASM nur, wenn es nicht anders geht.
- **Sprache im Code:** Bezeichner englisch (Go-Code und `rtl/*.pas`), Kommentare und Doku deutsch. Ausgenommen sind
  die Pascal-Testprogramme in `testdata/`.
- **RTL ohne Dopplungen:** Hilfsroutinen, die mehrere Units brauchen, stehen einmal in `rtl/system.pas` (Interface,
  Name mit `_`), nicht per `{$I}` in jeder Unit: eingebundener Code würde je Unit erneut übersetzt.
- **PLAN.md, `docs/etappen.md` und `docs/abweichungen.md` pflegen:** Entscheidungen festhalten; erledigte Etappen nach `docs/etappen.md` verschieben, in PLAN.md nur die Übersichtstabelle.

## Typabbildung und Speichermodell (Kurzfassung)

| Turbo Pascal | WASM-Wert | Im Speicher |
| --- | --- | --- |
| Byte, ShortInt, Char, Boolean | `i32` | 1 Byte; jede Zuweisung kürzt auf 8 Bit |
| LongBool | `i32` | 4 Byte; ungleich 0 = `True`, beim Lesen auf 0/1 normalisiert (`fnState.expr`, Etappe 29) |
| LongInt | `i32` | 4 Byte, −2³¹..2³¹−1 (`types.LongInt`) |
| LongWord | `i32` | 4 Byte, 0..2³²−1, Vergleiche/`div`/`mod` ohne Vorzeichen; Mischregeln in `check.IntDomain` (Etappe 27) |
| Integer, Cardinal | wie `LongInt`/`LongWord` (`Int64`/`QWord` in `Layout64`) | zweite Namen je Ziel (`types.Layout.Integer`/`.Cardinal`, Etappe 35); `MaxInt` = `High(Integer)`; `SizeOf`, `Ofs`, `MemAvail`, `MaxAvail` und Größen sind `Cardinal`, `P - Q`, `Length`, `Pos`, `Trunc`, `Round` `Integer`; `USize` gibt es nicht mehr |
| Int64 | `i64` | 8 Byte, −2⁶³..2⁶³−1; rechnet in 64 Bit, sobald ein Operand Int64 ist |
| QWord | `i64` | 8 Byte, 0..2⁶⁴−1 (Etappe 35, `types.QWord`, `Hi` = −1 als Bitmuster, Prüfungen über `types.InRange`); Konstanten mit `Value.U64` bzw. `Hex64`, `check.U64Value`; mit Typ mit Vorzeichen → `Int64`, Vergleiche mathematisch (`mixedCompare`) |
| SmallInt, Word, WideChar | `i32` | 2 Byte; jede Zuweisung kürzt auf 16 Bit (`SmallInt` mit Vorzeichen) |
| Aufzählungen, Teilbereiche | `i32` | 1 Byte, wenn alle Werte in 0..255 bzw. −128..127 passen, 2 Byte in 0..65535 bzw. −32768..32767, sonst 4 Byte |
| Real, Double, Extended | `f64` | 8 Byte |
| Comp | `f64` (Real-Typ) | 8 Byte als `i64`: Speichern rundet zur geraden, außerhalb `$8000000000000000`; Comp-Variablen liegen immer im Speicher |
| Single | `f32` | 4 Byte |
| Zeiger, `nil` | `i32` (`i64` in `Layout64`) | 4 Byte (8 Byte in `Layout64`), Adressen sind vorzeichenlos (Cast nach `Int64` mit Zero-Extension, `readOnly` mit `LtU`/`GeU`) |
| Prozedurale Typen | `i32` | 4 Byte (8 Byte in `Layout64`): Index in die Funktionstabelle (Windows: Code-Adresse), 0 = `nil`; Aufruf mit `call_indirect` |
| `string[n]`/`string` | Adresse | immer 256 Byte (Längenbyte + 255 Bytes UTF-8), beim Zuweisen auf `n` gekürzt |
| `set of T` | Adresse | immer 32 Byte, Operationen mit `v128` |
| Records, Arrays | Adresse | natürliche Ausrichtung (Feld an `min(natürlich, n)` mit `{$A n}`/`packed`, Etappe 60), Varianten als Union |
| Objekte | Adresse | wie Records, Vorfahren als Präfix; VMT-Feld (`i32`) hinter den Feldern des ersten Typs mit `virtual` oder Konstruktor |
| Dateivariablen | Adresse | Laufzeit-Record |

- **Linearer Speicher:** Seite ab Adresse 0 bleibt frei; jedes `p^` prüft lesend auf `nil`, schreibend auf `< RoEnd` (Runtime error 216) → `PChar`-Literale
  (`DataBase` bis `RoEnd`, schreibgeschützt) → Datensegment (typisierte Konstanten, initialisierte globale Variablen, im Modul) → BSS (globale Variablen, nicht im Modul) →
  Schatten-Stack (wächst nach unten, Standard 1 MB, `-stack`/`{$M}`, Überlauf = Runtime error 202) →
  Heap (Free-List, `memory.grow`, erschöpft = Runtime error 203; `{$M stack[,heapmin],heapmax}` über `_HeapMax`/`_HeapMin`,
  ohne feste Grenze bis `High(Cardinal)`; unter win32 Reserve beim Start, sonst 256 MB, bei Fehlschlag halbiert bis `heapmin`;
  `heapmin` nicht zu bekommen = Runtime error 203 vor der ersten Anweisung, Etappe 32).
- Einzelne Struktur höchstens 2 GB; die 64-KB-Grenze von TP entfällt.
- **Prozeduren:** Skalare ohne Adressbedarf sind WASM-Locals; `var`-Parameter als Adresse; Wertparameter vom Typ
  Record/Array/String/Menge kopiert der Aufgerufene; verschachtelte Prozeduren bekommen einen Static Link als
  ersten Parameter; String-, Record-, Array- und Mengenergebnisse über eine Adresse des Aufrufers.
- **Sprachmittel aus TP 7 und Erweiterungen** (Tabellen in PLAN.md): `Result`, schreibgeschützte typisierte Konstanten, `Break`/`Continue`,
  `Low`/`High`, `const`-Parameter, `for … in` (mit `WideChar` zeichenweise), Funktionsaufrufe als Anweisung (immer), strukturierte
  Funktionsergebnisse wie Delphi 1.0, `WideChar` (Delphi 2.0), `SmallInt`, `Int64`, `external`, `PChar` mit erweiterter Syntax
  und Unit `Strings` (TP 7), initialisierte Variablen (global wie Delphi, lokal je Aufruf als eigene Erweiterung),
  `public` (TP 7) bei Objekten, `absolute` auf Variablen und offene Array-Parameter `array of T` (TP 7, Etappe 46), offene String-Parameter `var S: string`/`OpenString` (TP 7, immer an, Etappe 47), `stdcall`/`cdecl` und `PWideChar` mit `StringToWideChar`/`WideCharToString`
  (Delphi, Etappe 25), `PWideChar`-Literale und Unit `WideStrUtils`, `LongWord`/`Cardinal` (Etappe 27), leere
  Klammern `()` und Unit `Windows` (nur Windows-Ziele, `rtl/windows/windows.pas`, Etappe 28), `LongBool`, `Exit(Wert)`,
  `Assigned`, `Include`/`Exclude`, Aufzählungen mit festen Werten (Etappe 29), Ressourcen `{$R}`, `{$ICON}`,
  `{$MANIFEST}` (nur win32), `{$INCLUDE}` und `HInstance` (Etappe 30), `QWord`, `case` mit `Int64`/`QWord`,
  `MSWINDOWS` und zeigergroße Typen der Unit `Windows` (Etappe 35), Schalter `{$O-}`/`{$D-}`/`{$R+}` für das ganze Programm
  (Etappe 41, wie `-noopt`/`-nolines`/`-rangechecks`; Stand der Hauptdatei nach dem Programmkopf, `lexer.Force`/`FreezeSwitches`,
  Widerspruch zur Option oder späterer Wechsel = Error 917; Bereichsprüfung mit Runtime error 201 in `ir/lower_range.go`, nicht für `Func.RTL`). `{$T+}` (TP 7, Etappe 48) gilt je Datei, Stand nach `uses`, später Error 17 (`lexer.FreezeFileSwitches`, `ast.UnaryExpr.TypedAt`, `checker.addrType`); `@@P` = Adresse der Prozedurvariable (`checker.doubleAt`). `{$V-}` (lockere String-`var`-Parameter) und `SetTextBuf` wirken seit Etappe 22a;
  `TextRec`/`FileRec` der Unit Dos sind die Laufzeit-Records `_TTextRec`/`_TFileRec` aus dem Interface von `rtl/system.pas`.
- **Objekte (Etappe 22, TP 5.5):** `types.Object`/`types.Method`, Methoden stehen in keinem Scope (`Proc.Method`,
  `Proc.Self`). `check/object.go`: Auflösung ohne Präfix with → lokale Bezeichner → Felder/Methoden über Self →
  übrige (`memberLookup`), Felder über Self laufen über `Info.WithRecs`/`Info.Self`; Methodenaufrufe sind `Call`
  mit `Method`, `Recv`, `Static`, `VMT`. `ir/lower_object.go`: Self als Adresse, Konstruktor mit VMT-Parameter und
  Boolean-Ergebnis, virtuell über das VMT-Feld (0 → 210) und `CallIndirect`; VMTs schreibgeschützt hinter den
  `PChar`-Literalen, Slots erst bei Benutzung durch einen Konstruktor gefüllt (`vmtAddr`, Erreichbarkeit).
- **Etappe 49:** `P.Name`/`with P do` ohne `^` bei Zeigern auf Records und Objekte, eine Ebene (`checker.autoDeref` setzt einen `DerefExpr` ein).
  Objektkopien (`ir/lower_objcopy.go`): Zuweisung lässt das VMT-Feld des Ziels stehen, Wertparameter und Ergebnis bekommen die VMT ihres statischen
  Typs; das VMT-Feld lokaler Variablen, Ergebnisse und Blöcke aus `New` beginnt mit 0 (→ 210). Virtuelle Methoden ohne Konstruktor sind erlaubt.
  `@Typ.Methode` und `@` auf verschachtelte Routinen sind `Pointer`, nicht aufrufbar. `HeapError` und Größe 0: `New`/`GetMem` laufen über `_NewMem` (`rtl/heap.inc`).
- **Etappe 50:** `P^` mit `P: Pointer` hat in der Typprüfung den Typ `untyped` wie ein untypisierter Parameter (Größe 0). In `ir` prüft `designator`
  diesen Zeiger nicht (`untypedDeref`); Umwandlung und Parameter prüfen über `refAddr`, `FillChar`/`Move`/`BlockRead`/`BlockWrite` nur bei Länge > 0
  (`checkRange`, `checkSource`). `New(PTyp)` als Funktion in `newDispose` (`isStmtCall` trennt Anweisung und Ausdruck). `string` ist in Ausdrücken ein Typname.
- **Etappe 51:** Klammern stehen nicht im AST; `parser.operand` liest Selektoren hinter `(…)` und meldet mit `paren`, ob der Ausdruck nur aus der Klammer
  besteht (`AssignStmt.Paren`/`CallStmt.Paren`, `checker.parenHead`). `TProc(P)` ohne Klammern: `checker.callProcVar` macht aus dem Knoten der Umwandlung einen
  `CallIndirect` mit `Call.Cast` (Typ und Art der Umwandlung), `fnState.procValue` liest darüber den Wert. `checker.expr` lehnt Prozeduren als Wert ab (143/88).
- **Etappe 52:** Teilbereichsgrenzen mit `Int64`/`QWord`-Konstanten zählen nach ihrem Wert (`check.subrangeBound`), damit `array[1..SizeOf(Pointer)]` auch in
  `Layout64` geht. Vor `absolute` sind mehrere Namen erlaubt, alle überlagern dieselbe Variable.
- **Etappe 53:** `Buf + N`, `N + Buf`, `Buf - N` mit null-basierten `Char`-/`WideChar`-Arrays (ganzzahliger Index) ergeben einen `PChar`/`PWideChar` (`checker.charPtrType`).
- **Etappe 60:** `{$A1|2|4|8}`, `{$ALIGN n}`, `{$A±}` (= 8/1) setzen `Lexer.align`, jedes Token trägt `Token.Align`; der Parser übernimmt es beim Wort `record`/`object`
  (`ast.RecordType.Align`/`ObjectType.Align`, `packed object` geht). `check.packAlign` (1 bei `packed`) begrenzt in `fieldList`/`objectDecl` die Ausrichtung jedes Felds und des VMT-Felds.
  Die Codegeneratoren lesen und schreiben unausgerichtet ohne Sonderfall.
- **Etappe 61:** Unit `CommDlg` (`rtl/windows/commdlg.pas`, nur Windows-Ziele) mit den Standarddialogen, Records wie im SDK (unter `{$IFDEF WIN32} {$A1}`), Tests
  `testdata/windows/commdlg_*`; `demos/notepad.pas` ohne eigene `external` (`compiler/etappe61_test.go`).
- **Etappe 58:** Im Implementation-Teil einer Unit gehen die Bezeichner ihres Interface den Units aus der uses-Liste der Implementation vor (`types.Scope.Impl`, `Scope.Lookup`), wie in TP 7.0.
- **Etappe 59 (lange Pfade):** Pfade bis `_PathMax` = 4095 Byte, Namen bis `_NameMax` = 765; der Pfadkern arbeitet mit Zeiger und Länge und `_TPathBuf`
  (`rtl/pathintf.inc` im Interface: `_FindFirstP`, `_FExpandP`, `_ChDirP` …; `pathcore.inc`, `curdir.inc`, `pathdir.inc`, `windows/path.inc`). `CurDir` ist ein Puffer mit `CurLen`;
  unter Windows nur ein langes aktuelles Verzeichnis (`CurLen > 0`, über 258 Zeichen), sonst das des Systems; `WPath` setzt ab 248 Zeichen `\\?\` bzw. `\\?\UNC\` davor.
  `Dos` (255 Byte, nichts wird gekürzt: `''` und Fehler 3) und `WinDos` gehen beide über diese Routinen; `Dos._PackNs` ist intern für WinDos.
- **Etappe 54:** `Char`-/`WideChar`-Arrays bis 255 Elemente sind String-Werte (`types.IsCharArray` in `isStringish`; `strAddr` kopiert alle Elemente in einen Hilfsstring,
  `_WideBufToStr`/`_UpToZero` in `rtl/charbuf.inc`). `Buf`, `Buf ± N` als Wert von `PChar`-Konstanten und initialisierten Variablen: `types.VAddr` (`checker.staticAddr`), eingetragen am Ende von `ir.Lower` (`addrRefs`), weil BSS-Adressen erst dort feststehen.
- **Fehlernummern wie TP 7.0 (Etappe 49):** Referenz ist `testdata/etappe49/tp70_fehler.tsv` (1907 am Original gemessene Fälle, `TestErrorCodesTP70`,
  bewusste Ausnahmen mit Grund in `fehlercodes_test.go`). Welche Nummer an einer Stelle kommt, entscheiden die Hilfen in `check/errcode.go`
  (`varArg`, `refCode`, `badOperands`, `stmtHead`); neue Fehlerfälle dort messen statt raten. 903, 913 und 916 werden nicht neu vergeben.
- **`PChar` (Etappe 19):** jeder Zeiger auf `Char` (`types.IsPChar`); Literale sammelt `check.Info.PCharLits`, `ir.Lower`
  legt sie zuerst ab (`roEnd`); Schreibziele gehen über `fnState.target` (`designatorW`), `FillChar`/`Move` über `checkRange`.
- **Prozedurale Typen (TP 5.0):** nur Routinen der obersten Ebene zuweisbar (sonst 143); der Tabellenindex steht
  schon in `ir` fest (`lowerer.tableIndex`, Ausdruck `ir.FuncRef`), in typisierten Konstanten und VMTs mit der Stelle in
  `Module.CodeRefs`; unter win32 werden daraus Code-Adressen. Routinen der Tabelle sind Wurzeln der Erreichbarkeit (`analysis`).
- **Adressfunktionen:** `@x`/`Addr` = lineare Adresse (bei Routinen und Prozedurvariablen der Tabellenindex), `Ofs` als `Cardinal` (vorzeichenlos), `Seg` = 0, `Ptr(seg,ofs)` ignoriert `seg`,
  `CSeg`/`DSeg`/`SSeg`/`SPtr`/`PrefixSeg`/`FreePtr`/`FreeMin` sind Compilerfehler. Vordefinierte Zielsymbole: `WASIP1`/`CPU32` bzw. `MSWINDOWS`/`WIN32`/`CPU32`/`CPUX86` (die Laufzeit fragt `MSWINDOWS` ab); PE32 setzt `IMAGE_FILE_LARGE_ADDRESS_AWARE`.
- **Laufzeitfehler:** `Runtime error NNN at datei.pas(zeile) in Prozedur` (Nummer dreistellig, nur Dateiname, ohne Verzeichnis); Traps über Name Section und Custom Section
  `tpwa.lines` (Version 2 mit Stellentabelle, Etappe 33); `-nolines` lässt beides weg. Der Code merkt eine Stellennummer vor
  (`ir.SetPos`, WASM-Global `__rt_pos`, win32 `_RtPos`), nur vor Befehlen, die abbrechen können (`ir.PlacePos`); unter win32
  seit Etappe 34 nur noch vor Aufrufen der Laufzeit, indirekten Aufrufen und Importen, sonst über die Code-Adresse
  (Einträge −1: Aufrufer über `[ebp+4]`, −2: über `[esp]`). Nach dem Trap ruft der Host den Export `_exit(code, zeile)`
  (Exit-Prozeduren, `_ErrorExit` in `rtl/system.pas`); das Programm endet mit Exit-Code `ExitCode*2+1` (Meldung)
  bzw. `ExitCode*2` (`ErrorAddr = nil`). Programmende und `Halt` laufen über `_Halt` und die Kette. Unter win32 schreibt
  der Code die Stellennummer nach `_RtPos` der Laufzeit, ein Trap ruft `_ErrorTrap`, die Meldung gibt
  `rtl/system.pas` selbst aus (Namen- und Stellentabelle in `.rdata`, Adresse in `_RtNames`); Windows-Ausnahmen über
  `SetUnhandledExceptionFilter`, Stapelüberlauf über eine Grenze im Prolog (Etappe 26).
- **Zeichensatz:** durchgehend UTF-8, `Char` = Byte, `Length` zählt Bytes, Bezeichner nur ASCII. `WideChar` = ein
  Zeichen bis U+FFFF, als String UTF-8; `UTF8…`-Routinen in `rtl/system.pas`. Im Quelltext: Steuerzeichen (außer Tab)
  und Noncharacters in Literalen verboten (907), Bidi-Steuerzeichen überall (908).

## Test-Harness

`go test ./...` führt jedes `testdata/**/*.pas` mit einer zugehörigen `*.out` oder `*.err` aus (Details in
`testdata/README.md`). `go test . -update` schreibt die erwarteten Ausgaben neu.

Parser-Golden-Tests: `compiler/internal/parser/testdata/*.pas` → `*.ast`, neu schreiben mit
`go test ./compiler/internal/parser -update`.
Symbol-Golden-Tests der Typprüfung: `compiler/internal/check/testdata/*.pas` → `*.sym`, neu schreiben mit
`go test ./compiler/internal/check -update`.

## Pipeline (Stand Etappe 61)

`source` → `lexer` → `parser` (AST) → `check` (Typprüfung, `check.Info`) → `ir.Lower` (CFG; Rümpfe lazy über Arbeitsliste, nur erreichbare) → `analysis.Prune` (erreichbare Funktionen, Etappe 18) →
`ir.PlacePos` (Stellennummern, mit `analysis.KeepsPos`; nicht bei `NoLines`; `div`/`mod` durch eine Konstante ≠ 0 bzw. ≠ −1 ohne Stelle, Etappe 40; unter win32 und win64 mit `PosOptions.HardwarePC`: `Line.ID`/`Block.PosID` für die Tabelle der Code-Adressen, Etappe 34) → `ir.Simplify` (Kontrollfluss; nicht bei `NoOptimize`, Etappe 33) →
`codegen.Generate` (Ablage, Frames, Static Links; strukturierter Kontrollfluss oder Dispatch-Schleife für
`goto`, siehe `codegen/dispatch.go`; einen Scheduler gibt es seit Etappe 21 nicht mehr) → `wasm` (Encoder). Die System-Unit
`rtl/system.pas` (eingebettet über `rtl.FS`) wird immer mitgeprüft und mitübersetzt; sie enthält die gesamte
Laufzeit in Pascal; `crt.pas`, `dos.pas`, `windos.pas` (Etappe 58, seit Etappe 59 über die Pfadroutinen der Laufzeit und `Strings`), `strings.pas`, `widestrutils.pas` und (Windows-Ziele) `windows/windows.pas`, `windows/commdlg.pas` liegen daneben und werden per `uses` gefunden (nach Programmverzeichnis und `-I`). Routinen mit `_` am Anfang ruft der Compiler direkt auf; WASI erreicht die Laufzeit über
eigene `external`-Deklarationen am Anfang des Implementation-Teils (Etappe 17). Echte Intrinsics
bleiben nur `_MemGrow`, `_MemSize`, `_HeapBase`, `_RunError`, `_GetPos`/`_SetPos` (vorgemerkte Stelle, Etappe 49) und `_Syscall` (nur `linux64`, Etappe 55; für Units der Laufzeit mit `rtl/linux/sysnr.inc`). Neue Laufzeitroutinen ohne Verschieben der Zeilen von
`system.pas` per `{$I}` auf einer vorhandenen Zeile (`rtl/qword.inc`, `rtl/random.inc`, `rtl/windows/pcpos.inc`, `rtl/linux/*.inc`, die Pfad-Includes aus Etappe 59); geänderte Stellen behalten ihre Zeilenzahl.
`external`: Aufrufe als `ir.HostCall`, Importe in Reihenfolge der ersten Verwendung; in der Funktionstabelle steht
der Import selbst, mit Single/Comp an der Grenze eine Hüllfunktion. Host-Funktionen in Go: `runner.Options.Imports`
(Adapter per Reflection, Speicher über `runner.Memory`). Laufzeitroutinen (`Func.RTL`) pflegen die Fehlerstelle nicht.
Laufzeitfehler: exportierte Globale `__rt_code`/`__rt_pos` plus Custom Section `tpwa.lines` (Version 2; `runner` liest auch
Version 1 mit `__rt_file`/`__rt_line`/`__rt_func`), ausgewertet in `runner/rterror.go`; danach Export `_exit` (Schatten-Stack zurücksetzen, `_ErrorExit`). `_start` ist das Hauptprogramm.

Ziel: `wasip1` (WASI Preview 1, seit Etappe 20; `wasi` als Alias in CLI, `serve` und `compiler.TargetWASI`).
Ziel `win32` (Etappen 23–26): `ir.Module` → `x86.Generate` (Encoder `asm.go`; Codegenerator `gen.go`,
`expr.go`, `instr.go` mit Wertestapel und Registerzuteilung in `vstack.go`, Hilfsroutinen `runtime.go`; seit Etappe 33
Relaxation kurzer Sprünge und `Asm.Reserve` in `relax.go`, Blockreihenfolge `blockOrder`, Aufrufergebnisse im Register
`native/temps.go`; seit Etappe 34 Registervariablen `ebx`/`esi`/`edi` `regvar.go` (Auswahl `analysis.Regs`/`RegCandidates`),
rotierte Schleifen `rotateLoops`, Werte im Block `cache.go`, `div`/`mod` durch Konstanten `divconst.go`, alles nur ohne
`x86.Options.NoOptimize`; Tabelle der Code-Adressen `pcMarks`/`pcTable` in `.rdata`, ausgewertet von
`rtl/windows/pcpos.inc`, per `{$I}` in `system.pas`, damit dessen Zeilen gleich bleiben; Aufrufkonvention
wie `stdcall`, Gleitkomma SSE2, Ergebnis in `eax`/`edx:eax`/`ST0`) → `obj.File` → `pe.Write` (PE32, `.data` als erster
Abschnitt an `pe.FirstSectionVA`, daher `ir.Options.DataBase`; `ir.Options.Win32`: Importe aus DLLs, Single/Comp an der
Grenze, `Func.Conv`/`FuncSig.Cdecl`/`Host.Cdecl`). Laufzeit unter `{$IFDEF WIN32}` über `kernel32.dll` (native Pfade,
UTF-16 an der Grenze, GUI ohne Input/Output); Testprogramme für beide Windows-Ziele unter `testdata/windows/` (Etappe 38; nur ein Ziel: Name auf `_win32`/`_win64`);
`compiler.Result.Exe`. Ressourcen (Etappe 30): der Lexer merkt sich `{$R}`/`{$ICON}`/`{$MANIFEST}`
(`lexer.Resource`), `compiler/resources.go` liest sie nur für win32 (Units, dann Programm; Fehler 914/915),
`pe/res.go` zerlegt `.res`/`.ico`, `pe/rsrc.go` schreibt `.rsrc` als letzten Abschnitt; Tests mit `.err` unter
`testdata/windows/` prüfen `TestErrorsWin32`/`TestErrorsWin64`. Tests: `TestCompileWin32`, `TestProgramsWin32` (direkt unter Windows/WSL, sonst Wine; Ausnahmen in
`win32Skip`).
Ziel `win64` (Etappen 36–40; Windows-Schicht der Laufzeit, Rückrufe, Unit `Windows`, Ressourcen und Demos wie `win32` seit Etappe 38, Konsolenausgabe beider Windows-Ziele über `WriteConsoleW` in `rtl/windows/console.inc`; seit Etappe 39 Vectored Exception Handler und `SetThreadStackGuarantee` für beide Windows-Ziele in `rtl/windows/veh.inc`, Tests `TestUnwindWin64`, `TestPCTableWin64`, `TestNoLinesWin64`): `compiler.TargetWin64` (`types.Layout64`, Symbole `MSWINDOWS`/`WIN64`/`CPU64`/`CPUX64`/`CPUX86_64`), `ir.Module` → `amd64.Generate` (Encoder `asm.go`; Codegenerator `gen.go`, `expr.go`, `instr.go` mit Wertestapel auf `rax`/`rcx`/`rdx`/`r8`–`r11` und `xmm0`–`xmm5` in `vstack.go`, Werte im Block `cache.go`, `div`/`mod` durch Konstanten auch mit 64 Bit `divconst.go`, Blatt-Hilfsroutinen `$memmove`/`$memset` `runtime.go`; Microsoft-x64-Aufrufe auch intern, Argumente direkt in `rcx`/`rdx`/`r8`/`r9`/`xmm0`–`xmm3`, `Copy`/`Fill` bis 64 Byte inline; Traps über `_ErrorTrap`, Stellen über `_RtPos` und die Tabelle der Code-Adressen wie `win32`; Unwind-Daten `.pdata`/`.xdata` `unwind.go`, gemeinsamer Puffer/Blockreihenfolge (seltene Blöcke mit `Trap` ans Ende, `native.Rare`, Etappe 40)/Temp-Zähler in `compiler/internal/native` mit `x86`; seit Etappe 40 Registervariablen `regvar.go` in `rbx`/`rsi`/`rdi`/`r12`–`r15` und `xmm6`–`xmm15` (`analysis.Regs.CandidatesAll`, alle Ganzzahlbreiten, Ort `lRVar` im Wertestapel), gesichert per `mov`/`movapd` in den Frame (`UWOP_SAVE_NONVOL`/`SAVE_XMM128`; mit Sicherungen ohne Frame-Register, Versätze ab `rsp`), Elemente globaler Arrays als `[idx*s+disp32]` mit `Mem.Abs`/`obj.Abs32`, wenn die Daten unter 2 GB enden, Blätter ohne Ausgabebereich (`frame.leaf`), Ergebnis direkt in `rax` vor `Return` (`returnSet`); `ir.PosOptions.InlineDiv64`) → `obj.File` (`Abs64`/`RVA32`/`Abs32`) → `pe.Write` (`Options.PE64`, PE32+ ab `pe.ImageBase64 = 0x400000` (bis Etappe 39 `0x140000000`), `FirstSectionVA64`, `.pdata`, 8-Byte-IAT/ILT, `Abs32` über 2 GB ist ein Fehler); Tests in `win64_test.go` (`TestProgramsWin64` über alle `testdata` mit `win64Skip`, `name.win64.out` vor `name.out`), `compiler/etappe36_test.go`, `compiler/etappe40_test.go`, `testdata/win64/` (mit `size.golden`), `testdata/etappe40/`.
Ziel `linux64` (Etappe 55): `compiler.TargetLinux64` (`Layout64`, Symbole `GNULINUX`/`LINUX64`/`CPU64`/`CPUX64`/`CPUX86_64`, `external` = Error 902 über `check.Config.NoExternal`), `ir.Options.Linux`
→ `amd64.Generate` mit `Options.OS = amd64.Linux` (keine `.pdata`, keine Importe; `_start` in `amd64/start.go`: `_StartSP` merken, Stapel aus `{$M}` + 64 KB Reserve + Guard-Page per `mmap`, `call main`) →
`obj.File` (mit `Symbols`) → `elf.Write` (`compiler/internal/elf`, ELF32/ELF64, `ET_EXEC` ab `elf.Base = 0x400000`, `.data` an `elf.FirstSectionVA`, je Abschnitt ein `PT_LOAD`, `PT_GNU_STACK`, `.symtab`).
Systemaufrufe über das Builtin `_Syscall(Nr, A1..A6): Integer` (`Builtin.RTLOnly`: nur in Units der Laufzeit, sonst Error 3; IR `ir.Syscall`, `amd64.syscall` in `start.go`; Routinen damit bekommen keine Registervariablen und sichern `rsi`/`rdi`).
Laufzeit: Unter `GNULINUX` gilt der `wasip1`-Zweig von `system.pas`; `rtl/linux/wasi.inc` (per `{$I}`) setzt dessen WASI-Funktionen (`_FdRead` … `_ProcExit`) als Pascal-Routinen über Syscalls um (Nummern je ABI unter `{$IFDEF CPU64}`), `rtl/linux/init.inc` (`LinuxInit`: `SIGPIPE` ignorieren, `/` als fd 3, `CurDir` aus `getcwd`, `ParamStr(0)` aus `/proc/self/exe`), `rtl/linux/intf.inc` (für `Crt`). Lokales Symbol `NATIVE` (= `MSWINDOWS` oder `GNULINUX`) für die gemeinsamen Teile mit Windows: Heap über `VirtualAlloc` (unter Linux nachgebildet mit `mmap`/`mprotect`, 64 KB ausgerichtet), Meldung von Laufzeitfehlern, Tabelle der Code-Adressen. Dateiversätze rechnet die Laufzeit überall in 64 Bit (`SysSeek`/`SeekTo`).
Tests: `linux_test.go` (`TestProgramsLinux64`/`NoOpt` nur auf linux/amd64, Liste `linuxSkip` für beide Linux-Ziele, `name.linux64.out` vor `name.win64.out` vor `name.out`, `TestLinuxClosedPipe`, Helfer `forLinux`/`compileLinux`/`needLinux`), `compiler/etappe55_test.go`, `compiler/internal/elf`, `testdata/linux/` (nur unter den Linux-Zielen, Auswahl in `forTarget`), `TestPCTableLinux64`, Sprungtabellen auch für ELF.
Etappe 56: Laufzeitfehler der Hardware über Signale (`rtl/linux/signal.inc`: `SigHandler` mit `cdecl`, `SA_SIGINFO|SA_ONSTACK|SA_RESTORER|SA_NODEFER`, Stelle über `PCPos` aus `windows/pcpos.inc`, das jetzt für beide nativen Ziele gilt; `_start` legt den Signal-Stapel oberhalb der Stapelgrenze an und schreibt die Schutzseite nach `_StackGuard`, `ir.Module.StackGuard`).
`cdecl` unter Linux = System V: `amd64.sysvEntry`/`emitSysV` (Einsprung für prozedurale Werte, `funcLabel`), `toSysV` bei `CallIndirect` mit `FuncSig.Cdecl` (`ir.funcSig` setzt es unter Linux); `gen.boundary` (Single/Comp an der Grenze) gilt nur unter Windows. Terminal: `_LxTermRaw`/`_LxTermRestore` (wasi.inc; `_FdRead` auf fd 0, `_ProcExit`, `Exec` und SIGINT stellen zurück), `Crt` `KbdTerm` mit Escape-Folgen (`EscKey`, `SpecialScan` für beide Ziele). `Dos`: `rtl/linux/dos.inc` (`LxExec` über fork/execve/wait4, `LxDiskSpace`, `LxDosVersion`). Ortszeit: `_TzOffsetAt` (`rtl/linux/tz.inc`, TZif v1–v4 und POSIX-Regeln), `Dos.Local` nimmt sie je Zeitpunkt. Syscall-Nummern einmal in `rtl/linux/sysnr.inc`.
Tests dazu: `testdata/etappe56` (alle Ziele), `testdata/linux/exec`, `schutzseite`, `linux_pty_test.go` (`/dev/ptmx`), `linux_tz_test.go` (Erwartung aus Go `time` mit `testdata/linux/zoneinfo`), `cmd/pascal` `TestRunLinux`; `pascal run -target linux64` (`runNative`).
Ziel `linux32` (Etappe 57): `compiler.TargetLinux32` (`Layout32`, Symbole `GNULINUX`/`LINUX32`/`CPU32`/`CPUX86`), `ir.Options.Linux` → `x86.Generate` mit `Options.OS = x86.Linux` (`x86/linux.go`: `_start` wie unter linux64 mit `mmap2`; `ir.Syscall` über `int 0x80`: Werte erst auf den Stapel, `ebx`/`esi`/`edi`/`ebp` sichern, laden, `ebp` zuletzt; `x86.gen.boundary` nur unter Windows, `cdecl` = Aufrufer räumt ab; Symboltabelle `syms`) → `elf.Write` (ELF32). Laufzeit: Nummern unter `{$IFDEF CPUX86}` in `rtl/linux/sysnr.inc` (`NrLlseek`, `NrFtruncate` = ftruncate64, `NrStatfs` = statfs64 mit Größe 84, `NrMmap` = mmap2, `NrClockGettime64` mit Rückfall); `LxSeek`, `LxSigAction` (5 Cardinal), Fehler nur −4095..−1 (`LxErr`), `ucontext`/`siginfo` für i386 in `signal.inc`, `Dos.Local` ohne 32-Bit-`Trunc`. Tests: `TestProgramsLinux32`/`NoOpt`, `TestCompileLinux32`, die Linux-Tests aus 55/56 über `forLinux` für beide Ziele (übersprungen ohne IA32-Emulation, `ia32Probe`), `name.linux32.out` vor `name.out`, `compiler/etappe57_test.go`, `x86/linux_test.go`, `TestPCTableLinux32`. VS-Code-Erweiterung: Aufgaben `tpwa` (`vscode/src/tasks.js`); `npm test` in `vscode/` prüft auch, dass `rtl/*.pas` formatiert ist.
Die unterste Schicht von `rtl/system.pas` (Konsole, Eingabe, Uhr, Argumente, Warten: `SysWrite`, `SysRead`,
`_Clock`, `SysArgs`, `_Sleep`) sowie Dateien und Verzeichnisse laufen über WASI-Aufrufe (unter win32 über die
Windows-API, gleiche `Sys…`-Routinen); Eingabe und `Delay`
blockieren in `fd_read` bzw. `poll_oneoff`.
Tastatur (Etappe 44): `ReadKey`/`KeyPressed` in `rtl/crt.pas` lesen die Datei aus `KEYBOARD_IN` (ohne sie unter `wasip1`
Runtime error 1, unter Windows Konsole über `ReadConsoleInputW` bzw. stdin); `check.readKeyWide` setzt `_ReadKeyW` ein, wo das
Ergebnis ein `WideChar` wird. `runner.Options.Keyboard` legt `/.keyboard` an (`runner/keyboard.go`), `pascal run` liest das
Terminal (`cmd/pascal/hostio.go`, `term_*.go`); Harness `name.keys`, Pseudokonsole in `console_windows_test.go`.
`case` (Etappe 45): ab vier dicht liegenden Marken (Schwellen `switchMinLabels` … in `ir/lower.go`, unabhängig von `-noopt`)
IR-Abschluss `ir.Switch` statt der Vergleichskette; WASM `br_table` (`codegen/structure.go` `switchTable`: alle Vorwärtsziele bekommen einen `block`),
`x86/switch.go`/`amd64/switch.go` mit Sprungtabellen in `.rdata` (`gen.pool`, nach `Finish` von `fillTables` gefüllt; `win64` absolut nur mit `gen.absTables`, sonst `lea`).
`absolute` (Etappe 46): Eine Überlagerung (`types.Var.Absolute` = Wurzel der Kette) hat keine eigene `ir.Var`; Zugriffe sind `Load`/`Store` über `Addr{Wurzel}`
(`fnState.varSym`/`directVar`, Laufvariablen über `loopVar`), die Wurzel ist `Addressed` und bekommt über `MinSize`/`MinAlign` genug Platz (`Var.Space`).
Offene Arrays (Etappe 46): `types.OpenArray` (Vergleich mit `types.Identical`, `Size` = −1), zwei IR-Parameter Adresse (`Indirect`) und High (`lowerer.highs`), `ir/lower_open.go`;
Wertparameter kopiert `ir.StackCopy` am Rumpfanfang auf den Stack (202 an der Deklaration), unter win64 ohne Registervariablen (`Func.HasStackCopy`, Unwind-Daten brauchen rbp).
Offene Strings (Etappe 47): `types.Param.Open`/`Var.Open` bei `var`-Parametern vom Typ `types.StringType`, nicht in der System-Unit und nicht an der Grenze (`checker.boundary` löscht es);
Übergabe wie offene Arrays (`Param.HasHigh`, `openParam`), Maximallänge einer String-Variable immer über `fnState.strLimit`, Index über `strIndex`; Importe in der Funktionstabelle bekommen dafür eine Hüllfunktion (`tableFunc`).
Umgebung: WASI `environ_get`; `runner.Options.Env`, Harness `name.env` (eigene `external`-Routinen bekommen ihre
Test-Importe von `internal/wasmtest.Imports`). Die Unit Dos nimmt die Ortszeit aus `UTC_OFFSET_MIN` (Minuten, beim Start gelesen).

Server: `pascal serve` (`cmd/pascal/serve.go`) liest JSON-Anfragen zeilenweise und antwortet je Zeile; Prüfen,
Übersetzen und Antworten liegen in `internal/compilereq`. Der Compiler läuft nativ im Prozess, geschützt durch
`compiler.Limits` und ein Zeitlimit je Anfrage (docs/etappen.md, Etappe 13); `-rangechecks` erzwingt die Bereichsprüfung
für jede Anfrage (`compilereq.Settings`/`HandleWith`, Etappe 41).
