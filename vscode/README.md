# TPWA Pascal – VS-Code-Extension

Syntax-Highlighting, Code-Folding und Code-Formatierung für den Pascal-Dialekt
von Turbo Pascal WebAssembly (TPWA): Turbo Pascal 7.0 mit Units, Direktiven
(`{$DEFINE …}`, `{$I …}`), Kommentaren (`{ … }`, `(* … *)`), Strings mit `''`,
Zeichenkonstanten (`#13`, `#$FF`, `^M`), Hexzahlen (`$FF`), reservierten Wörtern
samt `object`/`constructor`/`destructor`/`inherited` und den Direktiven
`virtual`/`private`/`public`, Methodenköpfen wie `procedure TFigur.Zeige` und
Methodenaufrufen (`K.Zeige;`, `inherited Init(X)`), den
vordefinierten Typen und Bezeichnern (`Result`, `Self`, `Low`, `High`, …) sowie
den Routinen der Units System, Crt, Dos und Strings. Dateiendungen: `.pas`,
`.inc`.

`^X` wird wie im Compiler unterschieden: `const LF = ^J;` ist ein
Steuerzeichen, `type P = ^T;` ein Zeigertyp und `P^` die Dereferenzierung.

Der Lexer kennt keine Typen. Einen Methodenaufruf ohne Klammern mitten im
Ausdruck (`X := K.Flaeche`) erkennt er nur, wenn dieselbe Datei eine Methode
dieses Namens deklariert, sonst sieht er aus wie ein Feld. Diese Aufrufe färbt
der Editor über die semantische Hervorhebung ein; das Farbschema muss sie
unterstützen (oder `"editor.semanticHighlighting.enabled": true`).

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

## Verwendung im Browser

`src/lexer.js`, `src/folding.js` und `src/formatter.js` verwenden weder Node
noch VS Code und lassen sich ohne Bundler laden:

```html
<script type="module">
  import { tokenize } from './src/lexer.js';
  import { formatPascal } from './src/formatter.js';

  const tokens = tokenize('const LF = ^J;'); // … { kind: 'control', text: '^J', … }
  const text = formatPascal('BEGIN X:=1 END.');
</script>
```

Die Tokens haben `kind`, `text`, `line`, `col`, `offset` und `endOffset`;
Bezeichner mit erkannter Rolle zusätzlich `role` (`method`, `function`, `type`).

## Dateien

| Datei | Zweck |
| --- | --- |
| `package.json` | Manifest: Sprache `tpwa-pascal`, Grammatik, Befehle, Einstellungen |
| `language-configuration.json` | Klammerpaare, Blockkommentar, Auto-Closing |
| `syntaxes/tpwa-pascal.tmLanguage.json` | TextMate-Grammatik (Scope `source.pascal.tpwa`) |
| `src/extension.js` | VS-Code-Einstiegspunkt (Folding-, Semantik- & Formatierungs-Provider) |
| `src/lexer.js` | Pascal-Tokenizer für Folding, Formatierung und Methodennamen |
| `src/folding.js` | Berechnung der Folding-Bereiche |
| `src/formatter.js` | Dokument- und Bereichsformatierer |
| `test/*.test.js` | Unit-Tests (`node --test`) |
