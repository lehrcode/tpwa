# TPWA Pascal – VS-Code-Extension

Syntax-Highlighting, Code-Folding und Code-Formatierung für den Pascal-Dialekt
von Turbo Pascal WebAssembly (TPWA): Turbo Pascal 6.0 mit Units, Bibliotheken
(`library`/`exports`), Direktiven
(`{$DEFINE …}`, `{$I …}`), Kommentaren (`{ … }`, `(* … *)`), Strings mit `''`,
Zeichenkonstanten (`#13`, `#$FF`, `^M`), Hexzahlen (`$FF`), reservierten Wörtern
samt `object`/`constructor`/`destructor`/`inherited` und den Direktiven
`virtual`/`private`/`public`, Methodenköpfen wie `procedure TFigur.Zeige`, den
vordefinierten Typen und Bezeichnern (`Result`, `Self`, `Low`, `High`, …) sowie
den Routinen der Units System, Crt, Dos und Strings. Dateiendungen: `.pas`,
`.inc`.

## Installieren & Testen

Die Extension kommt ohne npm-Abhängigkeiten (`node_modules` /
`package-lock.json`) aus. Zum Packen genügt `npx`:

```bash
cd vscode
npm run package       # führt `npx --yes @vscode/vsce package --no-dependencies` aus
```

Im VS Code dann „Extensions“ → „…“ → „Aus VSIX installieren …“ und die
erzeugte `.vsix`-Datei wählen. Zum Entwickeln genügt es, den Ordner `vscode/`
als Workspace zu öffnen und im Extension Development Host zu starten (`F5`).

Tests laufen direkt mit Node (ohne weitere Pakete):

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
  `var`, `uses`, `label`, `exports` sowie bedingte Kompilierung mit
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

## Dateien

| Datei | Zweck |
| --- | --- |
| `package.json` | Manifest: Sprache `tpwa-pascal`, Grammatik, Befehle, Einstellungen |
| `language-configuration.json` | Klammerpaare, Blockkommentar, Auto-Closing |
| `syntaxes/tpwa-pascal.tmLanguage.json` | TextMate-Grammatik (Scope `source.pascal.tpwa`) |
| `src/extension.js` | VS-Code-Einstiegspunkt (Folding- & Formatierungs-Provider) |
| `src/lexer.js` | Pascal-Tokenizer für Folding und Formatierung |
| `src/folding.js` | Berechnung der Folding-Bereiche |
| `src/formatter.js` | Dokument- und Bereichsformatierer |
| `test/*.test.js` | Unit-Tests (`node --test`) |
