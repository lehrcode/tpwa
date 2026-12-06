'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { computeFoldingRanges } = require('../src/folding');

function findRange(ranges, start) {
  return ranges.find((r) => r.start === start);
}

test('faltet record, object, case, repeat..until und begin mitten in der Zeile', () => {
  const src = [
    'program Demo;',           // 0
    'type',                    // 1
    '  TRec = record',         // 2
    '    A: Integer;',         // 3
    '    case Tag: Byte of',   // 4 (Varianten-case ohne eigenes end)
    '      0: (X: Integer);',  // 5
    '      1: (Y: Real);',     // 6
    '  end;',                  // 7
    '  TObj = object',         // 8
    '    V: Integer;',         // 9
    '    procedure Run;',      // 10 (Methodenkopf ohne Rumpf)
    '  end;',                  // 11
    'begin',                   // 12
    '  if True then begin',    // 13
    '    repeat',              // 14
    '      case X of',         // 15
    '        1: A := 1;',      // 16
    '      end;',              // 17
    '    until Done;',         // 18
    '  end;',                  // 19
    'end.',                    // 20
  ].join('\n');

  const ranges = computeFoldingRanges(src);
  assert.deepEqual(findRange(ranges, 1), { start: 1, end: 11 });   // type
  assert.deepEqual(findRange(ranges, 2), { start: 2, end: 6 });    // record (Varianten-case stört nicht)
  assert.deepEqual(findRange(ranges, 8), { start: 8, end: 10 });   // object
  assert.deepEqual(findRange(ranges, 12), { start: 12, end: 19 }); // begin..end.
  assert.deepEqual(findRange(ranges, 13), { start: 13, end: 18 }); // if..begin..end
  assert.deepEqual(findRange(ranges, 14), { start: 14, end: 17 }); // repeat..until
  assert.deepEqual(findRange(ranges, 15), { start: 15, end: 16 }); // case..end
});

test('faltet mehrzeilige Kommentare auch mit Text in erster und letzter Zeile', () => {
  const src = [
    '{ Erste Zeile mit Text',   // 0
    '  zweite Zeile',            // 1
    '  dritte Zeile mit Ende }', // 2
    '(* Beginn',                 // 3
    '   Ende *)',                // 4
    '{ einzeilig }',             // 5
    'begin',                     // 6
    "  S := 'begin end';",       // 7 (Strings dürfen Folding nicht stören)
    'end.',                      // 8
  ].join('\n');

  const ranges = computeFoldingRanges(src);
  assert.deepEqual(findRange(ranges, 0), { start: 0, end: 2, kind: 'comment' });
  assert.deepEqual(findRange(ranges, 3), { start: 3, end: 4, kind: 'comment' });
  assert.equal(findRange(ranges, 5), undefined);
  assert.deepEqual(findRange(ranges, 6), { start: 6, end: 7 });
});

test('faltet Routinen inkl. verschachtelter Routinen, ignoriert forward und external', () => {
  const src = [
    'program R;',                                    // 0
    'procedure Later; forward;',                     // 1
    "function Ext: Integer; external 'k32' name 'X';", // 2
    'procedure Outer;',                              // 3
    'var',                                           // 4
    '  A: Integer;',                                 // 5
    '  procedure Inner;',                            // 6
    '  begin',                                       // 7
    '    A := 1',                                    // 8
    '  end;',                                        // 9
    'begin',                                         // 10
    '  Inner',                                       // 11
    'end;',                                          // 12
    'begin',                                         // 13
    '  Outer',                                       // 14
    'end.',                                          // 15
  ].join('\n');

  const ranges = computeFoldingRanges(src);
  assert.equal(findRange(ranges, 1), undefined);
  assert.equal(findRange(ranges, 2), undefined);
  assert.deepEqual(findRange(ranges, 3), { start: 3, end: 12 });   // Outer komplett
  assert.deepEqual(findRange(ranges, 4), { start: 4, end: 5 });    // var von Outer
  assert.deepEqual(findRange(ranges, 6), { start: 6, end: 9 });    // Inner komplett
  assert.deepEqual(findRange(ranges, 7), { start: 7, end: 8 });    // begin von Inner
  assert.deepEqual(findRange(ranges, 10), { start: 10, end: 11 }); // begin von Outer
});

test('faltet Unit-Abschnitte (interface, implementation) und {$IFDEF}..{$ELSE}..{$ENDIF}', () => {
  const src = [
    'unit U;',         // 0
    'interface',       // 1
    'var',             // 2
    '  X: Integer;',   // 3
    'procedure Foo;',  // 4
    'implementation',  // 5
    '{$IFDEF WIN32}',  // 6
    'procedure Foo;',  // 7
    'begin',           // 8
    '  X := 1',        // 9
    'end;',            // 10
    '{$ELSE}',         // 11
    'procedure Foo;',  // 12
    'begin',           // 13
    '  X := 2',        // 14
    'end;',            // 15
    '{$ENDIF}',        // 16
    'end.',            // 17
  ].join('\n');

  const ranges = computeFoldingRanges(src);
  assert.deepEqual(findRange(ranges, 1), { start: 1, end: 4 });                     // interface
  assert.deepEqual(findRange(ranges, 2), { start: 2, end: 3 });                     // var
  assert.deepEqual(findRange(ranges, 5), { start: 5, end: 16 });                    // implementation
  assert.deepEqual(findRange(ranges, 6), { start: 6, end: 10, kind: 'region' });    // {$IFDEF}
  assert.deepEqual(findRange(ranges, 7), { start: 7, end: 10 });                    // Foo (WIN32)
  assert.deepEqual(findRange(ranges, 11), { start: 11, end: 15, kind: 'region' });  // {$ELSE}
  assert.deepEqual(findRange(ranges, 12), { start: 12, end: 15 });                  // Foo (ELSE)
});

test('faltet library mit mehrzeiligem exports-Abschnitt (ohne Bezeichner library/exports zu stören)', () => {
  const src = [
    'library Mathe;',                // 0
    'var',                           // 1
    '  library, exports: LongInt;',  // 2
    'function Quadrat(X: LongInt): LongInt;', // 3
    'begin',                         // 4
    '  Quadrat := X * X',            // 5
    'end;',                          // 6
    'exports',                       // 7
    '  Quadrat,',                    // 8
    "  Quadrat name 'square',",      // 9
    '  HilfsUnit.MalZwei;',          // 10
    '',                              // 11
    'begin',                         // 12
    '  library := 1;',               // 13
    '  exports := 2',                // 14
    'end.',                          // 15
  ].join('\n');

  const ranges = computeFoldingRanges(src);
  assert.deepEqual(findRange(ranges, 1), { start: 1, end: 2 });   // var
  assert.deepEqual(findRange(ranges, 3), { start: 3, end: 6 });   // Quadrat
  assert.deepEqual(findRange(ranges, 7), { start: 7, end: 10 });  // exports
  assert.deepEqual(findRange(ranges, 12), { start: 12, end: 14 }); // begin..end.
});

test('berechnet Folding-Bereiche ohne Fehler für reale Repo-Dateien', () => {
  const repoRoot = path.resolve(__dirname, '..', '..');
  for (const rel of ['demos/fenster.pas', 'demos/notepad.pas', 'rtl/dos.pas', 'rtl/system.pas', 'testdata/etappe31/mathe.pas']) {
    const src = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    const ranges = computeFoldingRanges(src);
    assert.ok(ranges.length > 5, `${rel} sollte Folding-Bereiche liefern`);
    for (const r of ranges) {
      assert.ok(r.end > r.start, `Ungültiger Bereich in ${rel}: ${r.start}..${r.end}`);
    }
  }
});
