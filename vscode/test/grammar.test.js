import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

const grammarPath = path.resolve(import.meta.dirname, '..', 'syntaxes', 'tpwa-pascal.tmLanguage.json');
const grammar = JSON.parse(fs.readFileSync(grammarPath, 'utf8'));

// Wandelt einen TextMate-Pattern-String mit führendem (?i) in ein JS-RegExp um.
function tmRegex(pattern) {
  let flags = '';
  let src = pattern;
  if (src.startsWith('(?i)')) {
    flags = 'i';
    src = src.slice(4);
  }
  return new RegExp(src, flags);
}

test('control-char färbt bei Pointer-Typen (^LongInt, ^Char, ^T) nicht den ersten Buchstaben', () => {
  const controlRe = tmRegex(grammar.repository['control-char'].match);
  const pointerRe = tmRegex(grammar.repository['pointer-type'].patterns[1].match);

  // Pointer-Typen und Dereferenzierungen dürfen NICHT als control-char matchen
  for (const sample of [
    'PLongInt = ^LongInt;',
    'PChar = ^Char;',
    'PWideChar = ^WideChar;',
    'P = ^_TTextBuf;',
    'P = ^string;',
    'X := P^;',
    'X := P^[ I ];',
    'X := GetPtr()^[ 0 ];',
  ]) {
    assert.equal(controlRe.exec(sample), null, `control-char darf nicht matchen auf: ${sample}`);
  }

  // Ein-Buchstaben-Pointer-Typen nach : oder of werden vorab von pointer-type abgefangen
  for (const sample of ['var P: ^T;', 'type A = array[1..3] of ^T;']) {
    const m = pointerRe.exec(sample);
    assert.ok(m, `pointer-type muss matchen auf: ${sample}`);
    assert.equal(m[3], '^');
    // T selbst wird nicht konsumiert
    assert.ok(!m[0].includes('T'));
  }

  // Echte Steuerzeichen müssen weiter matchen
  for (const [sample, want] of [
    ['const CR = ^M;', '^M'],
    ["Write('a'^M^J);", '^M^J'],
    ['const ESC = ^[;', '^['],
  ]) {
    const m = controlRe.exec(sample);
    assert.ok(m, `control-char muss matchen auf: ${sample}`);
    assert.equal(m[0], want);
  }
});

test('absolute-clause erkennt absolute nur hinter dem Typ einer Variable', () => {
  const re = tmRegex(grammar.repository['absolute-clause'].match);

  for (const line of ['  Laenge: Byte absolute Text;', '  B: array[0..3] of Byte ABSOLUTE Strings.Puffer ;']) {
    const m = re.exec(line);
    assert.ok(m, `absolute-clause muss matchen auf: ${line}`);
    assert.equal(m[1].toLowerCase(), 'absolute');
  }
  for (const line of ['  absolute := 10;', '  Absolute, X: LongInt;', 'procedure Absolute;']) {
    assert.equal(re.exec(line), null, `absolute-clause darf nicht matchen auf: ${line}`);
  }
});

test('types erkennt QWord (case-insensitive), USize nicht mehr', () => {
  const typeRe = tmRegex(grammar.repository['types'].match);
  for (const sample of ['var N: QWord;', 'var n: qword;', 'type P = ^QWORD;']) {
    const m = typeRe.exec(sample);
    assert.ok(m, `types muss matchen auf: ${sample}`);
    assert.equal(m[0].toLowerCase(), 'qword');
  }
  assert.equal(typeRe.exec('var N: USize;'), null);
});

test('type-section erkennt P = ^C als Zeiger und endet am nächsten Abschnitt', () => {
  const section = grammar.repository['type-section'];
  const declRe = tmRegex(grammar.repository['pointer-decl'].match);
  assert.equal(declRe.exec('  P = ^C;')[2], '^');
  assert.ok(section.patterns.some((p) => p.include === '#pointer-decl'));
  assert.ok(!grammar.patterns.some((p) => p.include === '#pointer-decl'), 'nur im type-Teil');

  const endRe = tmRegex(section.end);
  for (const line of ['const', 'VAR', 'begin', 'procedure X;', 'implementation']) {
    assert.ok(endRe.exec(line), line);
  }
  assert.equal(endRe.exec('  constante = Byte;'), null);
});

test('proc-decl trennt Typ und Methode', () => {
  const re = tmRegex(grammar.repository['proc-decl'].match);
  assert.deepEqual(re.exec('constructor TFigur.Init(X: Byte);').slice(1), ['constructor', 'TFigur', '.', 'Init']);
  assert.deepEqual(re.exec('procedure Zeige;').slice(1), ['procedure', undefined, undefined, 'Zeige']);
});

test('method-call erkennt Methodenaufrufe', () => {
  const regexes = grammar.repository['method-call'].patterns.map((p) => tmRegex(p.match));
  const method = (line) => {
    for (const re of regexes) {
      const m = re.exec(line);
      if (m) return m[2];
    }
    return null;
  };
  assert.equal(method('  inherited Init(X);'), 'Init');
  assert.equal(method('  X := K.Flaeche(1);'), 'Flaeche');
  assert.equal(method('  K.Zeige;'), 'Zeige');
  assert.equal(method('  if A then Liste[I]^.Zeige else'), 'Zeige');
  for (const line of ['  X := K.Feld;', '  K.Feld := 1;', '  F.BufEnd := 0;', '  F: Geom.TFigur;', '  [1..(N)]']) {
    assert.equal(method(line), null, line);
  }
});
