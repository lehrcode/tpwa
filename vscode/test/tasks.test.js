import test from 'node:test';
import assert from 'node:assert/strict';
import { canRun, taskArgs, taskName } from '../src/tasks.js';

test('taskArgs: Befehl, Ziel, Datei und Argumente nur für run', () => {
  assert.deepEqual(taskArgs({ command: 'build' }, 'linux64', 'a.pas'), ['build', '-target', 'linux64', 'a.pas']);
  assert.deepEqual(taskArgs({ command: 'run', target: 'wasip1', args: ['x', 'y'] }, 'win64', 'a.pas'), [
    'run', '-target', 'wasip1', 'a.pas', 'x', 'y',
  ]);
  assert.deepEqual(taskArgs({ command: 'check', file: 'b.pas', args: ['x'] }, '', 'a.pas'), [
    'check', '-target', 'wasip1', 'b.pas',
  ]);
});

test('taskName nennt das Ziel', () => {
  assert.equal(taskName({ command: 'run' }, 'linux64'), 'run (linux64)');
  assert.equal(taskName({ command: 'build', target: 'win32' }, 'linux64'), 'build (win32)');
});

test('canRun: wasip1 überall, linux64 unter Linux auf x86-64, linux32 auch auf i386', () => {
  assert.equal(canRun('wasip1', 'win32', 'x64'), true);
  assert.equal(canRun('linux64', 'linux', 'x64'), true);
  assert.equal(canRun('linux64', 'linux', 'arm64'), false);
  assert.equal(canRun('linux64', 'darwin', 'x64'), false);
  assert.equal(canRun('win64', 'win32', 'x64'), false);
  assert.equal(canRun('linux32', 'linux', 'x64'), true);
  assert.equal(canRun('linux32', 'linux', 'ia32'), true);
  assert.equal(canRun('linux32', 'linux', 'arm64'), false);
  assert.equal(canRun('linux32', 'win32', 'ia32'), false);
});
