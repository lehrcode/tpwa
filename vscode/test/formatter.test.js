import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { formatPascal, formatPascalRange } from '../src/formatter.js';
import { tokenize } from '../src/lexer.js';

test('formatiert Einrückung, Operatoren, Kommas, Doppelpunkte und Schlüsselwörter', () => {
  const input = [
    'PROGRAM   Demo;',
    'TYPE',
    'TPoint=RECORD',
    'X,Y:INTEGER;',
    'END;',
    'VAR',
    'P:^TPoint;',
    'A:ARRAY[0..10]OF BYTE;',
    'PROCEDURE Test(X,Y:Integer);',
    'BEGIN',
    'IF(X>0)AND(Y<>-1)THEN',
    'BEGIN',
    'X:=X+Y*2;',
    'Write(X:5:2);',
    'END',
    'ELSE',
    'X:=-Y;',
    'END;',
    'BEGIN',
    'Test(1,2)',
    'END.',
  ].join('\n');

  const expected = [
    'program Demo;',
    'type',
    '  TPoint = record',
    '    X, Y: INTEGER;',
    '  end;',
    'var',
    '  P: ^TPoint;',
    '  A: array[0..10] of BYTE;',
    'procedure Test(X, Y: Integer);',
    'begin',
    '  if (X > 0) and (Y <> -1) then',
    '  begin',
    '    X := X + Y * 2;',
    '    Write(X:5:2);',
    '  end',
    '  else',
    '    X := -Y;',
    'end;',
    'begin',
    '  Test(1, 2)',
    'end.',
    '',
  ].join('\n');

  const out = formatPascal(input);
  assert.equal(out, expected);
  assert.equal(formatPascal(out), expected);
});

test('bewahrt Strings, Zeichenverkettungen, Kommentare und Direktiven unverändert', () => {
  const input = [
    'const',
    "  Filter: PWideChar = 'Text (*.txt)'#0'*.txt'#0;",
    'var',
    '  A: Integer;   { ausgerichteter Kommentar }',
    '  B: Integer;   { zweiter Kommentar }',
    '{$IFDEF WIN32}',
    '  C: Integer;',
    '{$ENDIF}',
    '',
  ].join('\n');

  assert.equal(formatPascal(input), input);
});

test('respektiert Optionen (lowercaseKeywords: false, spaceAroundOperators: false, indentSize: 4)', () => {
  const input = ['BEGIN', 'X:=1+2;', 'END.', ''].join('\n');

  const keepCase = formatPascal(input, { lowercaseKeywords: false });
  assert.equal(keepCase, ['BEGIN', '  X := 1 + 2;', 'END.', ''].join('\n'));

  const keepSpacing = formatPascal(input, { spaceAroundOperators: false, indentSize: 4 });
  assert.equal(keepSpacing, ['begin', '    X:=1+2;', 'end.', ''].join('\n'));
});

test('formatPascalRange formatiert nur den gewählten Ausschnitt im vollen Kontext', () => {
  const input = [
    'procedure Foo;',
    'begin',
    'if A>0 then',
    'begin',
    'X:=1+2;',
    'Y:=3+4;',
    'end;',
    'end;',
  ].join('\n');

  // Nur Zeile 4 (`X:=1+2;`) selektiert – Kontext erfordert 4 Leerzeichen Einrückung!
  const res = formatPascalRange(input, 4, 4);
  assert.equal(res.startLine, 4);
  assert.equal(res.endLine, 4);
  assert.equal(res.formattedText, '    X := 1 + 2;');
});

test('formatiert alle realen Pascal-Dateien des Repos idempotent und ohne Abweichung', () => {
  const repoRoot = path.resolve(import.meta.dirname, '..', '..');
  const files = [
    'demos/fenster.pas',
    'demos/notepad.pas',
    'rtl/crt.pas',
    'rtl/dos.pas',
    'rtl/windos.pas',
    'rtl/strings.pas',
    'rtl/widestrutils.pas',
    'rtl/system.pas',
    'rtl/windows/windows.pas',
    'rtl/windows/commdlg.pas',
    'testdata/etappe22/figuren.pas',
    'testdata/etappe22/geom.pas',
    'testdata/etappe46/namen.pas',
  ];

  for (const rel of files) {
    const src = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    const formatted = formatPascal(src);
    assert.equal(formatted, src, `${rel} sollte unverändert bleiben`);
    assert.equal(formatPascal(formatted), formatted, `${rel} muss idempotent sein`);
  }
});

test('stellt Einrückung nach vollständigem Entfernen exakt wieder her', () => {
  const repoRoot = path.resolve(import.meta.dirname, '..', '..');
  for (const rel of ['demos/fenster.pas', 'demos/notepad.pas', 'rtl/crt.pas', 'testdata/etappe22/geom.pas', 'testdata/etappe46/namen.pas']) {
    const src = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    const tokens = tokenize(src);
    const lines = src.split(/\r\n|\r|\n/);
    // Folgezeilen eines mehrzeiligen Kommentars rücken so weit aus wie seine
    // erste Zeile: Der Formatierer verschiebt den Kommentar als Ganzes.
    const commentIndent = new Map();
    for (const tok of tokens) {
      if (tok.kind === 'comment' && tok.endLine > tok.line) {
        const indent = lines[tok.line].match(/^[ \t]*/)[0];
        for (let ln = tok.line + 1; ln <= tok.endLine; ln++) {
          commentIndent.set(ln, indent);
        }
      }
    }
    const eol = src.includes('\r\n') ? '\r\n' : '\n';
    const scrambled = lines
      .map((line, idx) => {
        const indent = commentIndent.get(idx);
        if (indent === undefined) return line.replace(/^[ \t]+/, '');
        return line.startsWith(indent) ? line.slice(indent.length) : line;
      })
      .join(eol);
    assert.equal(formatPascal(scrambled), src, `${rel} nach Entfernen der Einrückung`);
  }
});

test('formatiert absolute hinter dem Typ klein und lässt gleichnamige Bezeichner intakt', () => {
  const input = [
    'PROGRAM Namen;',
    'VAR',
    'Library,Exports:LongInt;',
    'S:STRING[20];',
    'L:Byte   ABSOLUTE S;',
    'B:ARRAY[0..3] OF Byte Absolute Daten.Puffer;',
    'PROCEDURE Absolute(CONST A:ARRAY OF Byte);',
    'BEGIN',
    'END;',
    'BEGIN',
    'Absolute(B)',
    'END.',
  ].join('\n');

  const expected = [
    'program Namen;',
    'var',
    '  Library, Exports: LongInt;',
    '  S: string[20];',
    '  L: Byte absolute S;',
    '  B: array[0..3] of Byte absolute Daten.Puffer;',
    'procedure Absolute(const A: array of Byte);',
    'begin',
    'end;',
    'begin',
    '  Absolute(B)',
    'end.',
    '',
  ].join('\n');

  const out = formatPascal(input);
  assert.equal(out, expected);
  assert.equal(formatPascal(out), expected);
});

test('formatiert Steuerzeichen und Zeigertypen', () => {
  const input = [
    'CONST',
    'LF=^J;ESC=^[;',
    'CRLF=^M^J;',
    'TYPE',
    'P=^C;',
    'BEGIN',
    'IF C IN[^A..^Z,^[]THEN',
    'X:=P^;',
    'Y:=1',
    'END.',
  ].join('\n');
  const expected = [
    'const',
    '  LF = ^J; ESC = ^[;',
    '  CRLF = ^M^J;',
    'type',
    '  P = ^C;',
    'begin',
    '  if C in [^A..^Z, ^[] then',
    '    X := P^;',
    '  Y := 1',
    'end.',
    '',
  ].join('\n');
  assert.equal(formatPascal(input), expected);
  assert.equal(formatPascal(expected), expected);
});

test('tief verschachtelte Blöcke brauchen keine quadratische Laufzeit je Zeile', () => {
  const start = performance.now();
  formatPascal('begin\n'.repeat(3000));
  const ms = performance.now() - start;
  assert.ok(ms < 1500, `${Math.round(ms)} ms`);
});
