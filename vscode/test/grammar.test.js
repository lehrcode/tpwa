'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const grammarPath = path.resolve(__dirname, '..', 'syntaxes', 'tpwa-pascal.tmLanguage.json');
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
  const pointerRe = tmRegex(grammar.repository['pointer-type'].match);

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
