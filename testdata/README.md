# testdata/

Pascal-Testprogramme für den Test-Harness (`harness_test.go` im Wurzelverzeichnis).

- **Testfall** ist jedes `*.pas` (auch in Unterverzeichnissen), zu dem es eine
  `*.out` oder `*.err` mit gleichem Namen gibt. Dateien ohne beides (Units,
  `{$I}`-Includes) werden nicht als eigenes Programm übersetzt.
- `name.out`: erwartete Ausgabe. stdout und stderr landen gemeinsam darin.
  Ein Laufzeitfehler erscheint als eigene Zeile
  (`Runtime error 200 at name.pas(12) in Proc`), sonst ein Exit-Code ungleich 0
  als letzte Zeile `[Exit-Code N]`.
- `name.err`: erwartete Compilermeldung, z. B.
  `fehler/semikolon.pas(3,9): Error 85: ";" expected`. Pfade sind relativ zu `testdata/`.
- `name.in` (optional): Eingabe auf stdin.
- `name.args` (optional): weitere Kommandozeilenargumente (`ParamStr(1)` …).
- `name.env` (optional): Umgebung des Programms, je Zeile `NAME=WERT`
  (ohne Datei ist sie leer).
- `name.keys` (optional, Etappe 44): Tastendrücke für `ReadKey`/`KeyPressed`,
  rohe Bytes wie in der Datei aus `KEYBOARD_IN`. Der Harness legt sie als
  `.keyboard` in das Verzeichnis des Testfalls und setzt `KEYBOARD_IN` darauf,
  wenn `name.env` die Variable nicht schon enthält.
- Jeder Testfall bekommt ein eigenes leeres Verzeichnis als Wurzel `/` für
  Dateizugriffe. Eigene `external`-Routinen bekommen ihre Test-Importe
  (Module `test` und `gojs`) von `internal/wasmtest.Imports`.

Ohne `*.out` und damit kein Testfall sind die Laufzeitmessungen in
`bench/` (Etappe 33, von Hand gemessen, Ergebnisse in `docs/etappen.md`).
`etappe49/tp70_fehler.tsv` enthält 1907 Einzelfälle mit der Fehlernummer des
echten TP 7.0; `TestErrorCodesTP70` (`fehlercodes_test.go`) vergleicht jeden
und führt die bewussten Ausnahmen mit Grund. `etappe58/tp70_windos.tsv` hält
die Messungen der Unit `WinDos` am echten TP 7.0 neben TPWA fest (Etappe 58).
`etappe59/tief` und `etappe59/grenzen` legen Bäume aus Verzeichnissen mit
Pfaden über 1200 bzw. fast 4095 Byte an (unter wazero samt dem Pfad des
Testverzeichnisses, das deshalb nicht viel länger als 100 Zeichen sein
sollte); `windows/langnamen` legt eine Datei mit 400 Byte langem Namen unter
`TEMP` an, braucht also NTFS (unter Wine scheitert es).
`TestCodeSize` (`codesize_test.go`) vergleicht die Größe von `.text` einiger
Programme unter `win32` mit `etappe33/size.golden`, `TestCodeSizeWin64`
unter `win64` mit `win64/size.golden` (Etappe 37); größer ist ein Fehler,
`go test . -run TestCodeSize -update` schreibt beide Dateien neu.
`TestPCTable` (`pctable_test.go`, Etappe 34) prüft die Tabelle der
Code-Adressen in `.rdata` einiger `win32`-Programme: aufsteigend, gültige
Stellen, jeder Eintrag auf einem Befehlsanfang (mit `objdump`, sonst nur
die Tabelle selbst).
`TestJumpTables` (`jumptable_test.go`, Etappe 45) prüft mit `objdump`, dass
jeder Eintrag der Sprungtabellen für `case` auf einen Befehlsanfang zeigt
(`win32` und `win64`).
`TestProgramsNoOpt` und `TestProgramsWin32NoOpt` laufen wie `TestPrograms`
bzw. `TestProgramsWin32`, aber ohne Optimierungen (`NoOptimize`).

`TestProgramsWin32` (`win32_test.go`) übersetzt alle Programme mit `*.out`
für das Ziel `win32`, startet die `.exe` direkt (Windows, WSL) oder mit Wine
und erwartet dieselbe `*.out` (mit `name.in` auf stdin, `name.args` als
Kommandozeile, `name.env` zusätzlich zur geerbten Umgebung ohne `NO_COLOR` und
`name.keys` als Tastatur); ohne beides wird er übersprungen. Ausgenommen ist
die Liste `win32Skip` (mit Grund).
`TestCompileWin32` übersetzt dieselben Programme nur, auch ohne Windows.
Programme unter `windows/` laufen unter `win32` und `win64` (DLL-Aufrufe,
Pfade, GUI, Rückrufe, Konsole, Ressourcen; bis Etappe 37 `win32/`) und
fehlen in `TestPrograms`; ihre `*.out` stammt von einem Lauf unter Windows
und ist von Hand geprüft. Programme, deren Name auf `_win32` bzw. `_win64`
endet, laufen nur unter diesem Ziel (überall in `testdata/`), die unter
`win64/` nur unter `win64` (Auswahl in `forTarget`, `harness_test.go`).
`TestProgramsWin64` und `TestProgramsWin64NoOpt` (`win64_test.go`, Etappe 37)
übersetzen alle Programme mit `*.out` für `win64` (dazu die unter `win64/`)
und starten sie direkt (Windows, WSL) oder mit Wine64, sonst werden sie
übersprungen; Eingabe, Argumente, Umgebung und Tasten wie unter `win32`, Ausnahmen in
`win64Skip` (mit Grund). Weil `Integer` und `Cardinal` dort 64 Bit breit
sind, hat eine `name.win64.out` Vorrang vor `name.out` (Ausgaben mit
`SizeOf`, `MaxInt`, `High(Cardinal)`); Tests, die gerade 32-Bit-Überlauf
oder ein festes Dateiformat prüfen, rechnen mit `LongInt`.
`TestCompileWin64` übersetzt dieselben Programme mit und ohne Optimierung,
auch ohne Windows. `TestNoLinesWin64` (Etappe 39) übersetzt alle Programme,
deren Ausgabe mit einem Laufzeitfehler mit Stelle endet, mit `-nolines` und
erwartet dieselbe Ausgabe ohne „ at …“. `TestUnwindWin64` prüft die
Unwind-Daten jeder Routine gegen ihren Prolog (seit Etappe 40 auch mit
gesicherten Registern ohne Frame-Register und Blättern ohne `sub rsp`), `TestPCTableWin64` die
Tabelle der Code-Adressen wie `TestPCTable` unter `win32`.
Mit dem Registry-Wert `AllocationPreference` = `0x100000` (Speicher von
oben, unter `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Memory Management`)
lassen sich Adressen über 2 GB erzwingen, etwa für `etappe32/gross` und
`windows/heapreserve_win32`, unter `win64` auch Heap-Adressen über 4 GB
(`win64/adressen`; Code und Daten liegen seit Etappe 40 wie unter `win32` ab 0x400000). Eine `*.err` unter `windows/` prüfen `TestErrorsWin32` und
`TestErrorsWin64` mit dem jeweiligen Ziel (Fehler in Ressourcen, Etappe 30;
`-update` schreibt sie neu), `TestErrorsWin64` auch die unter `win64/`.
`TestProgramsLinux64` und `TestProgramsLinux64NoOpt` (`linux_test.go`,
Etappe 55) übersetzen alle Programme mit `*.out` für `linux64` (dazu die unter
`linux/`, die nur unter Linux laufen) und starten das ELF direkt, nur auf
linux/amd64; die Umgebung ist genau `name.env`. Vorrang hat
`name.linux64.out`, dann `name.win64.out` (gleiches Layout), dann
`name.out`; Ausnahmen in `linuxSkip` (mit Grund). `TestCompileLinux64`
übersetzt dieselben Programme auf jedem System und erwartet bei denen mit
`external` Error 902. `TestProgramsLinux32`, `…NoOpt` und
`TestCompileLinux32` (Etappe 57) tun dasselbe für `linux32` mit
`name.linux32.out` vor `name.out`; sie laufen unter linux/386 und unter
linux/amd64 mit der IA32-Emulation des Kernels (sonst übersprungen).
Seit Etappe 56 laufen dort auch die Laufzeitfehler der Hardware (über
Signale). `linux_pty_test.go` prüft `ReadKey` am Terminal mit einem
Pseudo-Terminal, `linux_tz_test.go` die Ortszeit mit den TZif-Dateien unter
`linux/zoneinfo` gegen das Paket `time` von Go, beide für beide Linux-Ziele.

`console_windows_test.go` (nur unter Windows, Etappe 44) tippt Tasten in eine
Pseudokonsole: `TestConsoleKeys` prüft `ReadKey`/`KeyPressed` mit Sondertasten
unter `win32` und `win64`, `TestPascalRunConsole` die Tastatur von
`pascal run`.

Fuzzing: `FuzzCompile` (in `compiler/fuzz_test.go`) nimmt alle Programme
unter `testdata/` als Startkorpus und übersetzt veränderte Quelltexte mit den
voreingestellten Grenzen. Befund ist ein interner Fehler, ein Hängen über 5 s
oder ein Absturz:

```bash
go test ./compiler -run '^$' -fuzz=FuzzCompile -fuzztime=10m
```

Neue Befunde legt Go unter `compiler/testdata/fuzz/FuzzCompile/` ab; sie
laufen danach bei jedem `go test` mit.

Neuer Testfall: `name.pas` schreiben, eine leere `name.out` (oder `name.err`)
anlegen und `go test . -run TestPrograms -update` ausführen. Danach den Inhalt
der erzeugten Datei prüfen. `-update` ersetzt eine `.err` durch eine `.out`
(und umgekehrt), wenn sich das Ergebnis geändert hat.
