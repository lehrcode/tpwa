# TPWA Pascal – VS-Code-Extension

Syntax-Highlighting, Code-Folding und Code-Formatierung für den Pascal-Dialekt
von Turbo Pascal WebAssembly (TPWA): Turbo Pascal 7.0 mit Units, Direktiven
(`{$DEFINE …}`, `{$I …}`), Kommentaren (`{ … }`, `(* … *)`), Strings mit `''`,
Zeichenkonstanten (`#13`, `#$FF`, `^M`), Hexzahlen (`$FF`), reservierten Wörtern
samt `object`/`constructor`/`destructor`/`inherited` und den Direktiven
`virtual`/`private`/`public`, Methodenköpfen wie `procedure TFigur.Zeige` und
Aufrufen von Methoden (`K.Zeige;`, `inherited Init(X)`) und eigenen Routinen, den
vordefinierten Typen und Bezeichnern (`Result`, `Self`, `Low`, `High`, …) sowie
den Routinen der Units System, Crt, Dos, Strings und WideStrUtils.
Dateiendungen: `.pas`, `.inc`.

`^X` wird wie im Compiler unterschieden: `const LF = ^J;` ist ein
Steuerzeichen, `type P = ^T;` ein Zeigertyp und `P^` die Dereferenzierung.

Aufrufe von Routinen aus derselben Datei (`Hallo('x')`) erkennt der Lexer nach
den Gültigkeitsbereichen: Ein Parameter oder eine lokale Variable gleichen
Namens bleibt ungefärbt. Routinen aus anderen eigenen Units kennt er nicht.

Typen kennt der Lexer ebenfalls nicht. Einen Methodenaufruf ohne Klammern mitten
im Ausdruck (`X := K.Flaeche`) erkennt er nur, wenn dieselbe Datei eine Methode
dieses Namens deklariert, sonst sieht er aus wie ein Feld.

Beides färbt der Editor über die semantische Hervorhebung ein; das Farbschema
muss sie unterstützen (oder `"editor.semanticHighlighting.enabled": true`).

## Installieren & Testen

Die Extension besteht aus ES-Modulen und braucht VS Code ab 1.100.

Die Extension kommt ohne npm-Abhängigkeiten (`node_modules` /
`package-lock.json`) aus. Zum Packen genügt `npx`:

```bash
cd vscode
npm run package       # führt `npx --yes @vscode/vsce package --no-dependencies` aus
```

Im VS Code dann „Extensions“ → „…“ → „Aus VSIX installieren …“ und die
erzeugte `.vsix`-Datei wählen. Zum Entwickeln genügt es, den Ordner `vscode/`
als Workspace zu öffnen und im Extension Development Host zu starten (`F5`).

Tests laufen direkt mit Node ab 22.15 (ohne weitere Pakete):

```bash
cd vscode
npm test
```

## Code-Folding

Ein eigener `FoldingRangeProvider` (mit Pascal-Lexer, der Strings und
Kommentare berücksichtigt) klappt zuverlässig ein:

- **Blöcke** (auch mitten in der Zeile): `begin` … `end`, `record` … `end`
  (inkl. Varianten-`case`), `object` … `end`, `case` … `end`, `repeat` … `until`.
- **Routinen als Ganzes:** `procedure`, `function`, `constructor` und
  `destructor` samt lokalem `var`/`const`/`type`-Teil bis zum abschließenden
  `end;` (auch verschachtelte Routinen; `forward`/`external` bleiben
  unberücksichtigt).
- **Mehrzeilige Kommentare:** `{ … }` und `(* … *)` auch dann, wenn Text in
  der ersten oder letzten Zeile steht.
- **Abschnitte & Direktiven:** `interface`, `implementation`, `type`, `const`,
  `var`, `uses`, `label` sowie bedingte Kompilierung mit
  `{$IFDEF}`/`{$IFNDEF}`/`{$IFOPT}` … `{$ELSE}` … `{$ENDIF}`.

## Code-Formatierung

Über das Rechtsklick-Kontextmenü im Editor stehen **„Dokument formatieren“**
(`Shift+Alt+F`) und bei markiertem Text **„Auswahl formatieren“**
(`Ctrl+K Ctrl+F`) bereit; zusätzlich gibt es den Befehl **„TPWA Pascal: Code
formatieren“** in der Befehlspalette (`Ctrl+Shift+P`).

Der Formatierer richtet sich am Stil der TPWA-Quelltexte aus (Standard:
2 Leerzeichen Einrückung) und lässt sich über folgende Einstellungen anpassen:

| Einstellung | Standard | Wirkung |
| --- | --- | --- |
| `tpwa.format.lowercaseKeywords` | `true` | Reservierte Schlüsselwörter kleinschreiben (`BEGIN` → `begin`) |
| `tpwa.format.spaceAroundOperators` | `true` | Leerzeichen um Operatoren, nach Kommas und Doppelpunkten vereinheitlichen |
| `tpwa.format.trimTrailingWhitespace` | `true` | Nachgestellte Leerzeichen am Zeilenende entfernen |
| `tpwa.format.insertFinalNewline` | `true` | Abschließenden Zeilenumbruch sicherstellen |

## Aufgaben (Tasks)

Die Erweiterung bietet für die Datei im Editor die Aufgaben `build`, `run` und
`check` des Compilers `pascal` an („Terminal“ → „Aufgabe ausführen …“ → `tpwa`).
Compilerfehler erscheinen über den Problem-Matcher `$tpwa` unter „Probleme“.
Das Ziel kommt aus der Einstellung `tpwa.compiler.target` (`wasip1`, `win32`,
`win64`, `linux64` oder `linux32`), der Pfad zum Compiler aus `tpwa.compiler.path`
(Standard `pascal` aus `PATH`). `run` steht nur zur Wahl, wenn das Ziel hier
läuft: `wasip1` überall, `linux64` unter Linux auf x86-64, `linux32` dort
(mit der IA32-Emulation des Kernels) und auf i386. In `tasks.json`
lassen sich Ziel, Datei und Argumente je Aufgabe festlegen:

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "type": "tpwa",
      "command": "run",
      "target": "linux64",
      "file": "${workspaceFolder}/hallo.pas",
      "args": ["eins", "zwei"],
      "problemMatcher": ["$tpwa"]
    }
  ]
}
```

## Verwendung im Browser

`src/lexer.js`, `src/folding.js`, `src/formatter.js` und `src/builtins.js`
verwenden weder Node noch VS Code und lassen sich ohne Bundler laden:

```html
<script type="module">
  import { tokenize } from './src/lexer.js';
  import { formatPascal } from './src/formatter.js';
  import { BUILTINS, builtinKind } from './src/builtins.js';

  const tokens = tokenize('const LF = ^J;'); // … { kind: 'control', text: '^J', … }
  const text = formatPascal('BEGIN X:=1 END.');
  builtinKind('writeln'); // 'routine'
  BUILTINS.type; // ['Boolean', …]
</script>
```

Die Tokens haben `kind`, `text`, `line`, `col`, `offset` und `endOffset`;
Bezeichner mit erkannter Rolle zusätzlich `role` (`method`, `function`, `type`).
Beim Einfärben geht `role` vor `builtinKind`, weil ein Programm eingebaute Namen
selbst deklarieren darf.

`BUILTINS` enthält die eingebauten Bezeichner der Units System, Crt, Dos, Strings
und WideStrUtils nach Art (`type`, `constant`, `special`, `routine`, `variable`),
ohne die Konstanten von Crt und Dos. Die Liste wird nur in `src/builtins.js`
gepflegt. VS Code liest Grammatiken nur als statisches JSON, deshalb schreibt
`npm run grammar` die Namen nach jeder Änderung in die Grammatik; die Tests
melden eine veraltete Grammatik und fehlende Standardroutinen.

## Dateien

| Datei | Zweck |
| --- | --- |
| `package.json` | Manifest: Sprache `tpwa-pascal`, Grammatik, Befehle, Einstellungen, Aufgaben |
| `language-configuration.json` | Klammerpaare, Blockkommentar, Auto-Closing |
| `syntaxes/tpwa-pascal.tmLanguage.json` | TextMate-Grammatik (Scope `source.pascal.tpwa`) |
| `src/extension.js` | VS-Code-Einstiegspunkt (Folding-, Semantik-, Formatierungs- & Task-Provider) |
| `src/tasks.js` | Kommandozeile der Aufgaben für `pascal` |
| `src/lexer.js` | Pascal-Tokenizer für Folding, Formatierung und Methodennamen |
| `src/builtins.js` | Eingebaute Bezeichner (Quelle für Grammatik und Browser, nicht im `.vsix`) |
| `src/folding.js` | Berechnung der Folding-Bereiche |
| `src/formatter.js` | Dokument- und Bereichsformatierer |
| `scripts/grammar.js` | Schreibt `src/builtins.js` in die Grammatik (`npm run grammar`) |
| `test/*.test.js` | Unit-Tests (`node --test`) |
