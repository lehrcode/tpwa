# TPWA Pascal – VS-Code-Extension

Syntax-Highlighting für den Pascal-Dialekt von Turbo Pascal WebAssembly
(TPWA): Turbo Pascal 6.0 mit Units, Direktiven (`{$DEFINE …}`, `{$I …}`),
Kommentaren (`{ … }`, `(* … *)`), Strings mit `''`, Zeichenkonstanten
(`#13`, `#$FF`, `^M`), Hexzahlen (`$FF`), reservierten Wörtern samt
`object`/`constructor`/`destructor`/`inherited` und den Direktiven
`virtual`/`private`/`public`, Methodenköpfen wie `procedure TFigur.Zeige`,
den vordefinierten Typen und Bezeichnern (`Result`, `Self`, `Low`, `High`,
…) sowie den Routinen der Units
System, Crt, Dos und Strings. Dateiendungen: `.pas`, `.inc`.

## Installieren

Zum Packen wird `vsce` (npm) gebraucht:

```bash
cd vscode
npm install -g @vscode/vsce
vsce package          # erzeugt tpwa-pascal-0.8.0.vsix
```

Im VS Code dann „Extensions“ → „…“ → „Aus VSIX installieren …“ und die
VSIX-Datei wählen. Zum Entwickeln genügt es, den Projektordner als
Workspace zu öffnen und im Extension Development Host zu starten (F5).

## Code-Folding

Über `folding.markers` in `language-configuration.json` lassen sich einklappen:

- Code-Blöcke: `begin` … `end` (auch `end;`/`end.`), `record` … `end`,
  `case` … `end`, `object` … `end` — Startwort am Zeilenanfang, `end` am
  Zeilenanfang; verschachtelte Blöcke werden gestapelt.
- Mehrzeilige Kommentare: öffnende Klammer `{` bzw. `(*` (allein) am
  Zeilenende, schließende `}` bzw. `*)` (allein) am Zeilenanfang.

## Dateien

| Datei | Zweck |
| --- | --- |
| `package.json` | Manifest: Sprache `tpwa-pascal`, Grammatik, Sprachkonfiguration |
| `language-configuration.json` | Klammerpaare, Blockkommentar, Auto-Closing, Folding-Marker |
| `syntaxes/tpwa-pascal.tmLanguage.json` | TextMate-Grammatik (Scope `source.pascal.tpwa`) |
