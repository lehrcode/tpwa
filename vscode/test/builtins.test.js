import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { BUILTINS, builtinKind } from '../src/builtins.js';
import { withBuiltins } from '../scripts/grammar.js';

const vscodeDir = path.resolve(import.meta.dirname, '..');
const repoRoot = path.resolve(vscodeDir, '..');

test('builtinKind ist unabhängig von Groß- und Kleinschreibung', () => {
  assert.equal(builtinKind('Integer'), 'type');
  assert.equal(builtinKind('STRING'), 'type');
  assert.equal(builtinKind('writeln'), 'routine');
  assert.equal(builtinKind('MaxInt'), 'constant');
  assert.equal(builtinKind('ExitCode'), 'variable');
  assert.equal(builtinKind('Result'), 'special');
  assert.equal(builtinKind('Hallo'), undefined);
  assert.equal(builtinKind('constructor'), undefined);
});

test('kein Name steht doppelt in der Liste', () => {
  const names = Object.values(BUILTINS).flat().map((name) => name.toLowerCase());
  assert.deepEqual(names.filter((name, i) => names.indexOf(name) !== i), []);
});

test('die Grammatik stimmt mit builtins.js überein (sonst `npm run grammar`)', () => {
  const json = fs.readFileSync(path.join(vscodeDir, 'syntaxes', 'tpwa-pascal.tmLanguage.json'), 'utf8');
  assert.equal(json, withBuiltins(json));
});

test('die Liste enthält alle Standardroutinen des Compilers und der Units', () => {
  const universe = fs.readFileSync(path.join(repoRoot, 'compiler/internal/check/universe.go'), 'utf8');
  const names = [...universe.matchAll(/\{"(\w+)", B\w+, (?:true|false)\}/g)].map((m) => m[1]);
  assert.ok(names.length > 80, 'builtinProcs in universe.go gelesen');

  for (const unit of ['system', 'crt', 'dos', 'windos', 'strings', 'widestrutils']) {
    const src = fs.readFileSync(path.join(repoRoot, 'rtl', `${unit}.pas`), 'utf8');
    const decl = src.slice(0, src.search(/^implementation\b/im));
    const routines = [...decl.matchAll(/^\s*(?:procedure|function)\s+(\w+)/gim)].map((m) => m[1]);
    assert.ok(routines.length > 0, unit);
    names.push(...routines);
  }
  // Namen mit _ sind Hilfsroutinen der Laufzeit.
  assert.deepEqual(names.filter((name) => !name.startsWith('_') && !builtinKind(name)), []);
});
