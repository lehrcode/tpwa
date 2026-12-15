import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { tokenize } from '../src/lexer.js';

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

function controls(src) {
  return tokenize(src)
    .filter((t) => t.kind === 'control')
    .map((t) => t.text);
}

function roles(src) {
  return tokenize(src)
    .filter((t) => t.role)
    .map((t) => `${t.text}:${t.role}`);
}

test('liest ^X nach = im const-Teil als Steuerzeichen, im type-Teil als Zeiger', () => {
  assert.deepEqual(controls('const LF = ^J; CR: Char = ^M; ESC = ^[; CRLF = ^M^J;'), ['^J', '^M', '^[', '^M', '^J']);
  assert.deepEqual(controls('type P = ^T; { x } Q = ^C; var Z: ^C;'), []);
  assert.deepEqual(controls('type P = ^T; const LF = ^J; type Q = ^C; procedure X; const A = ^B;'), ['^J', '^B']);
});

test('bleibt hinter Objekten, Records und prozeduralen Typen im type-Teil', () => {
  const src = [
    'type',
    '  TProc = procedure(var X: C; const Y: C);',
    '  A = ^C;',
    '  R = record X: ^C; case Byte of 0: (Y: ^C); end;',
    '  B = ^C;',
    '  T = object procedure Zeige(var X: C); constructor Init; end;',
    '  D = ^C;',
    'const LF = ^J;',
  ].join('\n');
  assert.deepEqual(controls(src), ['^J']);
});

test('unterscheidet of bei array/file, set und case', () => {
  assert.deepEqual(controls('type A = array[^A..^C] of ^T; F = file of ^T; S = set of ^A..^Z;'), ['^A', '^C', '^A', '^Z']);
  assert.deepEqual(controls('begin case L[1] of ^A: X; ^B..^D, ^E: Y end end.'), ['^A', '^B', '^D', '^E']);
});

test('erkennt Steuerzeichen in Ausdrücken, aber nicht hinter Operanden', () => {
  assert.deepEqual(controls('begin if C = ^M then D := ^a; if D in [^A, ^[] then S := S + ^G end.'), ['^M', '^a', '^A', '^[', '^G']);
  assert.deepEqual(controls('begin X := P^ + PP^^ + L[1]^ + F(X)^ + P ^[I] end.'), []);
});

test('markiert Methoden in Deklarationen, Köpfen und Aufrufen', () => {
  assert.deepEqual(
    roles('type T = object F: Byte; constructor Init; function Wert: Byte; end; procedure Frei; begin end;'),
    ['Init:method', 'Wert:method', 'Frei:function']
  );
  assert.deepEqual(roles('procedure TFigur.Zeige; begin inherited Zeige; end;'), ['TFigur:type', 'Zeige:method', 'Zeige:method']);
  assert.deepEqual(
    roles('begin K.Zeige; L[I]^.Init(1); if A then P^.N^.Malen else TFigur(X).Loesche; case C of 1: K.Ende end end.'),
    ['Zeige:method', 'Init:method', 'Malen:method', 'Loesche:method', 'Ende:method']
  );
  assert.deepEqual(roles('begin New(P, Init(1, 2)); Dispose(P, Done) end.'), ['Init:method', 'Done:method']);
});

test('markiert Methoden ohne Klammern im Ausdruck nur, wenn der Quelltext sie deklariert', () => {
  const decl = 'type T = object function Wert: Byte; end; ';
  assert.deepEqual(roles(`${decl}begin X := K.Wert + K.Feld end.`), ['Wert:method', 'Wert:method']);
  assert.deepEqual(roles('begin X := K.Feld; K.Feld := 1; with K.Feld do end.'), []);
});

test('hält Routinen einer Unit und qualifizierte Typen nicht für Methoden', () => {
  assert.deepEqual(roles('uses Crt; begin Crt.ClrScr; Crt.GotoXY(1, 1) end.'), ['ClrScr:function', 'GotoXY:function']);
  assert.deepEqual(roles('var F: Geom.TFigur; B: Byte absolute Daten.Puffer;'), []);
});

test('builtins.js, lexer.js, folding.js und formatter.js laufen ohne Node- und VS-Code-Module (Browser)', () => {
  for (const name of ['builtins.js', 'lexer.js', 'folding.js', 'formatter.js']) {
    const src = fs.readFileSync(path.join(import.meta.dirname, '..', 'src', name), 'utf8');
    for (const [, spec] of src.matchAll(/^import .* from '(.*)';$/gm)) {
      assert.match(spec, /^\.\/\w+\.js$/, `${name} importiert ${spec}`);
    }
    assert.doesNotMatch(src, /\b(require|process|Buffer|__dirname)\b\s*[(.]/, name);
  }
});

test('markiert Aufrufe eigener Routinen', () => {
  assert.deepEqual(
    roles("procedure Hallo(S: string); begin end; begin Hallo('x'); hallo('y'); if A then Hallo(B) end."),
    ['Hallo:function', 'Hallo:function', 'hallo:function', 'Hallo:function']
  );
  // forward, external, Interface einer Unit, Rekursion und @
  assert.deepEqual(roles('procedure A; forward; procedure B; begin A end; procedure A; begin B end;'), [
    'A:function',
    'B:function',
    'A:function',
    'A:function',
    'B:function',
  ]);
  assert.deepEqual(roles("procedure A(X: Byte); stdcall; external 'k'; procedure B; begin A(X) end;"), [
    'A:function',
    'B:function',
    'A:function',
  ]);
  assert.deepEqual(roles('unit U; interface procedure A(B: Byte); implementation procedure A; begin P := @A end; end.'), [
    'A:function',
    'A:function',
    'A:function',
  ]);
});

test('Zuweisung an den Funktionsnamen ist kein Aufruf', () => {
  assert.deepEqual(roles('function F(N: Byte): Byte; begin F := N * F(N - 1) end;'), ['F:function', 'F:function']);
});

test('Parameter und lokale Variablen verdecken eine Routine nur in ihrer eigenen Routine', () => {
  const src = [
    'procedure A; begin end;',
    'procedure B(A: Byte); begin X(A) end;',
    'procedure C; var A, D: Byte; begin X(A) end;',
    'procedure E; procedure Innen; begin end; begin Innen; A end;',
    'begin A; Innen end.',
  ].join('\n');
  assert.deepEqual(roles(src), [
    'A:function',
    'B:function',
    'C:function',
    'E:function',
    'Innen:function',
    'Innen:function',
    'A:function',
    'A:function',
  ]);
  // Feldnamen verdecken nichts
  assert.deepEqual(roles('var R: record A: Byte end; procedure A; begin end; begin A; R.A := 1 end.'), [
    'A:function',
    'A:function',
  ]);
});

test('erkennt eigene Methoden ohne Punkt im Rumpf einer Methode, Felder nicht', () => {
  const decl = 'type T = object F: Byte; procedure Zeige; procedure F2; end; ';
  assert.deepEqual(roles(`${decl}procedure T.Zeige; begin F2; X := F end; begin F2 end.`), [
    'Zeige:method',
    'F2:method',
    'T:type',
    'Zeige:method',
    'F2:method',
  ]);
});

test('unvollständiger Quelltext stört die folgenden Routinen nicht', () => {
  assert.deepEqual(roles('procedure A; begin if X then begin Y( procedure B; begin A end;'), [
    'A:function',
    'B:function',
    'A:function',
  ]);
});

test('lange Ketten und tiefe Verschachtelung brauchen keine quadratische Laufzeit', () => {
  // Quadratisch dauerte jeder Fall mehrere Sekunden, linear deutlich unter 100 ms.
  for (const part of ['a.b.', 'a[1].b(2)^.', 'New(', 'a).b;', 'procedure A; ']) {
    const src = `begin ${part.repeat(Math.ceil(100000 / part.length))}`;
    const start = performance.now();
    tokenize(src);
    const ms = performance.now() - start;
    assert.ok(ms < 1500, `${part}: ${Math.round(ms)} ms`);
  }
});
