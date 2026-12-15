import test from 'node:test';
import assert from 'node:assert/strict';
import { registerHooks } from 'node:module';

test('extension.activate registriert Folding-, Semantik-, Formatierungs-Provider und Befehl', async () => {
  const registered = {
    folding: null,
    semantic: null,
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
    SemanticTokensLegend: class {
      constructor(tokenTypes) {
        this.tokenTypes = tokenTypes;
      }
    },
    SemanticTokensBuilder: class {
      constructor(legend) {
        this.legend = legend;
        this.tokens = [];
      }
      push(line, char, length, type) {
        this.tokens.push([line, char, length, this.legend.tokenTypes[type]]);
      }
      build() {
        return this.tokens;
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
      registerDocumentSemanticTokensProvider(selector, provider, legend) {
        registered.semantic = { selector, provider, legend };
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

  // Das Modul `vscode` gibt es nur im Editor; der Import bekommt hier die Attrappe.
  globalThis.mockVscode = mockVscode;
  const source = Object.keys(mockVscode)
    .map((name) => `export const ${name} = globalThis.mockVscode.${name};`)
    .join('\n');
  const hooks = registerHooks({
    resolve(specifier, context, nextResolve) {
      if (specifier !== 'vscode') return nextResolve(specifier, context);
      return { url: `data:text/javascript,${encodeURIComponent(source)}`, shortCircuit: true };
    },
  });

  try {
    const ext = await import('../src/extension.js');
    const context = { subscriptions: [] };
    ext.activate(context);

    assert.equal(context.subscriptions.length, 5);
    assert.deepEqual(registered.folding.selector, { language: 'tpwa-pascal' });
    assert.deepEqual(registered.semantic.selector, { language: 'tpwa-pascal' });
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

    // Semantik-Provider Smoke-Test
    const methods = registered.semantic.provider.provideDocumentSemanticTokens({
      getText: () => 'procedure TFigur.Zeige;\nbegin\nend;',
    });
    assert.deepEqual(methods, [
      [0, 10, 6, 'type'],
      [0, 17, 5, 'method'],
    ]);
  } finally {
    hooks.deregister();
    delete globalThis.mockVscode;
  }
});
