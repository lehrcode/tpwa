'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const Module = require('node:module');

test('extension.activate registriert Folding-, Formatierungs-Provider und Befehl', () => {
  const registered = {
    folding: null,
    docFormat: null,
    rangeFormat: null,
    commands: [],
  };

  const mockVscode = {
    FoldingRangeKind: { Comment: 1, Imports: 2, Region: 3 },
    FoldingRange: class {
      constructor(start, end, kind) {
        this.start = start;
        this.end = end;
        this.kind = kind;
      }
    },
    Range: class {
      constructor(sl, sc, el, ec) {
        this.start = { line: sl, character: sc };
        this.end = { line: el, character: ec };
      }
    },
    TextEdit: {
      replace(range, newText) {
        return { range, newText };
      },
    },
    workspace: {
      getConfiguration() {
        return { get: (_k, def) => def };
      },
    },
    window: { activeTextEditor: null },
    languages: {
      registerFoldingRangeProvider(selector, provider) {
        registered.folding = { selector, provider };
        return { dispose() {} };
      },
      registerDocumentFormattingEditProvider(selector, provider) {
        registered.docFormat = { selector, provider };
        return { dispose() {} };
      },
      registerDocumentRangeFormattingEditProvider(selector, provider) {
        registered.rangeFormat = { selector, provider };
        return { dispose() {} };
      },
    },
    commands: {
      registerCommand(id, cb) {
        registered.commands.push({ id, cb });
        return { dispose() {} };
      },
    },
  };

  const origLoad = Module._load;
  Module._load = function (request, parent, isMain) {
    if (request === 'vscode') return mockVscode;
    return origLoad.call(this, request, parent, isMain);
  };

  try {
    delete require.cache[require.resolve('../src/extension')];
    const ext = require('../src/extension');
    const context = { subscriptions: [] };
    ext.activate(context);

    assert.equal(context.subscriptions.length, 4);
    assert.deepEqual(registered.folding.selector, { language: 'tpwa-pascal' });
    assert.deepEqual(registered.docFormat.selector, { language: 'tpwa-pascal' });
    assert.deepEqual(registered.rangeFormat.selector, { language: 'tpwa-pascal' });
    assert.equal(registered.commands[0].id, 'tpwa.formatDocument');

    // Folding-Provider Smoke-Test
    const fakeDoc = {
      uri: 'file:///demo.pas',
      lineCount: 4,
      getText() {
        return 'program A;\nBEGIN\nX:=1;\nEND.';
      },
      lineAt(ln) {
        return { text: this.getText().split('\n')[ln] };
      },
    };
    const folds = registered.folding.provider.provideFoldingRanges(fakeDoc);
    assert.equal(folds.length, 1);
    assert.equal(folds[0].start, 1);
    assert.equal(folds[0].end, 2);

    // Formatierungs-Provider Smoke-Test
    const edits = registered.docFormat.provider.provideDocumentFormattingEdits(fakeDoc, {
      tabSize: 2,
      insertSpaces: true,
    });
    assert.equal(edits.length, 1);
    assert.equal(edits[0].newText, 'program A;\nbegin\n  X := 1;\nend.\n');
  } finally {
    Module._load = origLoad;
  }
});
