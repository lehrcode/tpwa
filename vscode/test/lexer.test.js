'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { tokenize } = require('../src/lexer');

test('erkennt Schlüsselwörter, Bezeichner, Zahlen und Symbole', () => {
  const tokens = tokenize('if X <= $FF then Y := 1.5e-3 + 1..10;');
  assert.deepEqual(
    tokens.map((t) => [t.kind, t.text]),
    [
      ['keyword', 'if'],
      ['ident', 'X'],
      ['symbol', '<='],
      ['number', '$FF'],
      ['keyword', 'then'],
      ['ident', 'Y'],
      ['symbol', ':='],
      ['number', '1.5e-3'],
      ['symbol', '+'],
      ['number', '1'],
      ['symbol', '..'],
      ['number', '10'],
      ['symbol', ';'],
    ]
  );
});

test('erkennt Strings mit verdoppelten Hochkommas, Zeichen- und Steuerzeichenkonstanten', () => {
  const tokens = tokenize("S := 'It''s'#13#$0A^M;");
  assert.deepEqual(
    tokens.map((t) => [t.kind, t.text]),
    [
      ['ident', 'S'],
      ['symbol', ':='],
      ['string', "'It''s'"],
      ['char', '#13'],
      ['char', '#$0A'],
      ['control', '^M'],
      ['symbol', ';'],
    ]
  );
});

test('unterscheidet Zeigertyp (^Char), Dereferenzierung (P^) und Steuerzeichen (^M)', () => {
  const tokens = tokenize('type P = ^Char; begin P^ := ^M end.');
  const carets = tokens.filter((t) => t.text.startsWith('^'));
  assert.deepEqual(
    carets.map((t) => [t.kind, t.text]),
    [
      ['symbol', '^'],
      ['symbol', '^'],
      ['control', '^M'],
    ]
  );
});

test('erkennt Kommentare und Compiler-Direktiven (inkl. mehrzeiliger Kommentare)', () => {
  const src = [
    '{$IFDEF WIN32}',
    '{ Zeile 1',
    '  Zeile 2 }',
    '(* Stern',
    '   Kommentar *)',
    '(*$ENDIF*)',
  ].join('\n');

  const tokens = tokenize(src);
  assert.equal(tokens.length, 4);
  assert.equal(tokens[0].kind, 'directive');
  assert.equal(tokens[0].directive, 'IFDEF');
  assert.equal(tokens[1].kind, 'comment');
  assert.equal(tokens[1].line, 1);
  assert.equal(tokens[1].endLine, 2);
  assert.equal(tokens[2].kind, 'comment');
  assert.equal(tokens[2].line, 3);
  assert.equal(tokens[2].endLine, 4);
  assert.equal(tokens[3].kind, 'directive');
  assert.equal(tokens[3].directive, 'ENDIF');
});
