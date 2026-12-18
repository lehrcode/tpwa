import * as vscode from 'vscode';
import { computeFoldingRanges } from './folding.js';
import { formatPascal, formatPascalRange } from './formatter.js';
import { tokenize } from './lexer.js';
import { canRun, taskArgs, taskName, COMMANDS } from './tasks.js';

const LANGUAGE_ID = 'tpwa-pascal';

// Rollen aus dem Lexer, die der Editor zusätzlich zur Grammatik einfärbt.
const SEMANTIC_TOKEN_TYPES = ['method', 'function', 'type'];

function readFormatOptions(document, editorOptions) {
  const cfg = vscode.workspace.getConfiguration('tpwa.format', document.uri);
  const tabSize =
    editorOptions && typeof editorOptions.tabSize === 'number' && editorOptions.tabSize > 0
      ? editorOptions.tabSize
      : 2;
  const insertSpaces =
    editorOptions && typeof editorOptions.insertSpaces === 'boolean'
      ? editorOptions.insertSpaces
      : true;

  return {
    indentSize: tabSize,
    insertSpaces,
    lowercaseKeywords: cfg.get('lowercaseKeywords', true),
    spaceAroundOperators: cfg.get('spaceAroundOperators', true),
    trimTrailingWhitespace: cfg.get('trimTrailingWhitespace', true),
    insertFinalNewline: cfg.get('insertFinalNewline', true),
  };
}

// Aufgabe aus ihrer Definition: pascal <befehl> -target <ziel> <datei> [args]
// im Ordner der Datei, Meldungen über den Problem-Matcher $tpwa.
function makeTask(def, scope) {
  const cfg = vscode.workspace.getConfiguration('tpwa.compiler');
  const target = cfg.get('target', 'wasip1');
  const editor = vscode.window.activeTextEditor;
  const active = editor && editor.document.languageId === LANGUAGE_ID ? editor.document.fileName : '${file}';
  const exec = new vscode.ProcessExecution(cfg.get('path', 'pascal'), taskArgs(def, target, active), {
    cwd: '${fileDirname}',
  });
  const task = new vscode.Task(def, scope || vscode.TaskScope.Workspace, taskName(def, target), 'tpwa', exec, ['$tpwa']);
  if (def.command === 'build') task.group = vscode.TaskGroup.Build;
  return task;
}

function fullDocumentRange(document) {
  const lastLine = Math.max(0, document.lineCount - 1);
  const lastChar = document.lineAt(lastLine).text.length;
  return new vscode.Range(0, 0, lastLine, lastChar);
}

/**
 * @param {vscode.ExtensionContext} context
 */
export function activate(context) {
  const selector = { language: LANGUAGE_ID };

  const foldingProvider = vscode.languages.registerFoldingRangeProvider(selector, {
    provideFoldingRanges(document) {
      const ranges = computeFoldingRanges(document.getText());
      return ranges.map((r) => {
        let kind;
        if (r.kind === 'comment') kind = vscode.FoldingRangeKind.Comment;
        else if (r.kind === 'region') kind = vscode.FoldingRangeKind.Region;
        return new vscode.FoldingRange(r.start, r.end, kind);
      });
    },
  });

  // Methodenaufrufe ohne Klammern (`X := K.Flaeche`) erkennt die Grammatik nicht, der Lexer schon.
  const legend = new vscode.SemanticTokensLegend(SEMANTIC_TOKEN_TYPES);
  const semanticTokensProvider = vscode.languages.registerDocumentSemanticTokensProvider(
    selector,
    {
      provideDocumentSemanticTokens(document) {
        const builder = new vscode.SemanticTokensBuilder(legend);
        for (const tok of tokenize(document.getText())) {
          if (tok.role) {
            builder.push(tok.line, tok.col, tok.text.length, SEMANTIC_TOKEN_TYPES.indexOf(tok.role));
          }
        }
        return builder.build();
      },
    },
    legend
  );

  const docFormattingProvider = vscode.languages.registerDocumentFormattingEditProvider(selector, {
    provideDocumentFormattingEdits(document, options) {
      const original = document.getText();
      const formatted = formatPascal(original, readFormatOptions(document, options));
      if (formatted === original) {
        return [];
      }
      return [vscode.TextEdit.replace(fullDocumentRange(document), formatted)];
    },
  });

  const rangeFormattingProvider = vscode.languages.registerDocumentRangeFormattingEditProvider(selector, {
    provideDocumentRangeFormattingEdits(document, range, options) {
      let startLine = range.start.line;
      let endLine = range.end.line;
      if (range.end.character === 0 && endLine > startLine) {
        endLine--;
      }
      const original = document.getText();
      const result = formatPascalRange(original, startLine, endLine, readFormatOptions(document, options));
      const replaceRange = new vscode.Range(
        result.startLine,
        0,
        result.endLine,
        document.lineAt(result.endLine).text.length
      );
      if (document.getText(replaceRange) === result.formattedText) {
        return [];
      }
      return [vscode.TextEdit.replace(replaceRange, result.formattedText)];
    },
  });

  const formatCommand = vscode.commands.registerCommand('tpwa.formatDocument', async () => {
    const editor = vscode.window.activeTextEditor;
    if (!editor || editor.document.languageId !== LANGUAGE_ID) {
      return;
    }
    const document = editor.document;
    const editorOpts = {
      tabSize: typeof editor.options.tabSize === 'number' ? editor.options.tabSize : 2,
      insertSpaces: typeof editor.options.insertSpaces === 'boolean' ? editor.options.insertSpaces : true,
    };
    const opts = readFormatOptions(document, editorOpts);
    const selection = editor.selection;

    if (selection && !selection.isEmpty) {
      let startLine = selection.start.line;
      let endLine = selection.end.line;
      if (selection.end.character === 0 && endLine > startLine) {
        endLine--;
      }
      const result = formatPascalRange(document.getText(), startLine, endLine, opts);
      const replaceRange = new vscode.Range(
        result.startLine,
        0,
        result.endLine,
        document.lineAt(result.endLine).text.length
      );
      if (document.getText(replaceRange) !== result.formattedText) {
        await editor.edit((eb) => eb.replace(replaceRange, result.formattedText));
      }
      return;
    }

    const original = document.getText();
    const formatted = formatPascal(original, opts);
    if (formatted !== original) {
      await editor.edit((eb) => eb.replace(fullDocumentRange(document), formatted));
    }
  });

  // Aufgaben build, run und check für die Datei im Editor (Etappe 56);
  // run nur, wenn das Ziel hier läuft.
  const taskProvider = vscode.tasks.registerTaskProvider('tpwa', {
    provideTasks() {
      const target = vscode.workspace.getConfiguration('tpwa.compiler').get('target', 'wasip1');
      return COMMANDS.filter((c) => c !== 'run' || canRun(target, process.platform, process.arch)).map((command) =>
        makeTask({ type: 'tpwa', command })
      );
    },
    resolveTask(task) {
      return task.definition && task.definition.command ? makeTask(task.definition, task.scope) : undefined;
    },
  });

  context.subscriptions.push(
    foldingProvider,
    semanticTokensProvider,
    docFormattingProvider,
    rangeFormattingProvider,
    formatCommand,
    taskProvider
  );
}

export function deactivate() {}
