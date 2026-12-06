'use strict';

const { tokenize, ROUTINE_DIRECTIVES } = require('./lexer');
const { routineHasBody } = require('./folding');

const DEFAULT_OPTIONS = {
  indentSize: 2,
  insertSpaces: true,
  lowercaseKeywords: true,
  spaceAroundOperators: true,
  trimTrailingWhitespace: true,
  insertFinalNewline: true,
};

const SECTION_KEYWORDS = new Set(['type', 'const', 'var', 'uses', 'label']);
const ROUTINE_KEYWORDS = new Set(['procedure', 'function', 'constructor', 'destructor']);
const TOP_LEVEL_KEYWORDS = new Set(['program', 'unit', 'interface', 'implementation']);
const COND_DIRECTIVES = new Set(['IFDEF', 'IFNDEF', 'IFOPT', 'ELSE', 'ENDIF']);
const BINARY_SYMBOL_OPS = new Set([':=', '=', '<>', '<', '<=', '>', '>=', '*', '/']);
const CONTINUATION_END_SYMBOLS = new Set([':=', '=', '<>', '<', '<=', '>', '>=', '+', '-', '*', '/', ',']);
const CONTINUATION_END_KEYWORDS = new Set([
  'and',
  'or',
  'xor',
  'div',
  'mod',
  'shl',
  'shr',
  'in',
  'not',
  'of',
  'to',
  'downto',
]);
const UNARY_PRECEDING_SYMBOLS = new Set([
  ':=',
  '=',
  '<>',
  '<',
  '<=',
  '>',
  '>=',
  '+',
  '-',
  '*',
  '/',
  '(',
  '[',
  '(.',
  ',',
  ':',
  ';',
  '..',
]);
const UNARY_PRECEDING_KEYWORDS = new Set([
  'then',
  'else',
  'do',
  'of',
  'to',
  'downto',
  'until',
  'if',
  'while',
  'case',
  'begin',
  'repeat',
  'and',
  'or',
  'xor',
  'not',
  'div',
  'mod',
  'shl',
  'shr',
  'in',
]);
const SPACE_BEFORE_LPAREN_KEYWORDS = new Set([
  'if',
  'while',
  'until',
  'case',
  'with',
  'for',
  'then',
  'else',
  'do',
  'of',
  'to',
  'downto',
  'and',
  'or',
  'xor',
  'not',
  'div',
  'mod',
  'shl',
  'shr',
  'in',
]);
const NO_SPACE_BEFORE_SYMBOLS = new Set([';', ',', ')', ']', '.)', '..', '.', ':']);
const NO_SPACE_AFTER_SYMBOLS = new Set(['(', '[', '(.', '.', '..', '@']);

function cloneState(state) {
  return {
    blockStack: state.blockStack.map((b) => ({ ...b })),
    routineStack: state.routineStack.map((r) => ({ ...r })),
    declSection: state.declSection ? { ...state.declSection } : null,
    pendingControl: state.pendingControl.map((p) => ({ ...p })),
    inInterface: state.inInterface,
    inRoutineHeader: state.inRoutineHeader,
    routineHeaderIndent: state.routineHeaderIndent,
    justFinishedRoutineHeader: state.justFinishedRoutineHeader,
    parenDepth: state.parenDepth,
    bracketDepth: state.bracketDepth,
    inContinuation: state.inContinuation,
    stmtStartIndent: state.stmtStartIndent,
    lastClosedIfIndent: state.lastClosedIfIndent,
  };
}

function makeIndent(level, options) {
  const n = Math.max(0, level);
  if (options.insertSpaces) {
    return ' '.repeat(n * options.indentSize);
  }
  return '\t'.repeat(n);
}

function leadingColumns(line, tabSize) {
  let cols = 0;
  for (let i = 0; i < line.length; i++) {
    const ch = line[i];
    if (ch === ' ') cols++;
    else if (ch === '\t') cols += tabSize;
    else break;
  }
  return cols;
}

/**
 * Prüft, ob die Code-Tokens einer Zeile mit einem Case-Label beginnen (z. B. `WM_PAINT:`, `1, 2..5:`).
 *
 * @param {Array} codeTokensOnLine
 * @returns {boolean}
 */
function isCaseLabelLine(codeTokensOnLine) {
  if (codeTokensOnLine.length < 2) return false;
  const first = codeTokensOnLine[0];
  if (
    first.kind === 'keyword' &&
    (first.lower === 'else' ||
      first.lower === 'end' ||
      first.lower === 'begin' ||
      first.lower === 'if' ||
      first.lower === 'for' ||
      first.lower === 'while' ||
      first.lower === 'repeat' ||
      first.lower === 'until' ||
      first.lower === 'with' ||
      first.lower === 'case' ||
      first.lower === 'goto')
  ) {
    return false;
  }

  let paren = 0;
  let bracket = 0;
  for (let i = 0; i < codeTokensOnLine.length; i++) {
    const t = codeTokensOnLine[i];
    if (t.kind === 'symbol') {
      if (t.text === '(') paren++;
      else if (t.text === ')' && paren > 0) paren--;
      else if (t.text === '[' || t.text === '(.') bracket++;
      else if ((t.text === ']' || t.text === '.)') && bracket > 0) bracket--;
      else if (paren === 0 && bracket === 0) {
        if (t.text === ':') {
          return i > 0;
        }
        if (t.text === ':=' || t.text === ';') {
          return false;
        }
      }
    }
  }
  return false;
}

/**
 * Findet die Position des `:` eines Case-Labels auf einer Zeile (oder -1).
 */
function findCaseLabelColonIndex(codeTokensOnLine) {
  let paren = 0;
  let bracket = 0;
  for (let i = 0; i < codeTokensOnLine.length; i++) {
    const t = codeTokensOnLine[i];
    if (t.kind === 'symbol') {
      if (t.text === '(') paren++;
      else if (t.text === ')' && paren > 0) paren--;
      else if (t.text === '[' || t.text === '(.') bracket++;
      else if ((t.text === ']' || t.text === '.)') && bracket > 0) bracket--;
      else if (paren === 0 && bracket === 0 && t.text === ':') {
        return i;
      }
    }
  }
  return -1;
}

/**
 * Prüft, ob ein `+` oder `-` Token unär ist (z. B. `-1`, `(-X)`, `A := -B`).
 */
function isUnarySign(tok, prevCode) {
  if (tok.kind !== 'symbol' || (tok.text !== '+' && tok.text !== '-')) {
    return false;
  }
  if (!prevCode) return true;
  if (prevCode.kind === 'symbol' && UNARY_PRECEDING_SYMBOLS.has(prevCode.text)) {
    return true;
  }
  if (prevCode.kind === 'keyword' && UNARY_PRECEDING_KEYWORDS.has(prevCode.lower)) {
    return true;
  }
  return false;
}

/**
 * Prüft, ob ein `^`-Token ein Präfix-Zeigertyp ist (`^Char`) statt Postfix-Dereferenzierung (`P^`).
 */
function isPrefixCaret(prevCode) {
  if (!prevCode) return true;
  if (
    prevCode.kind === 'ident' ||
    (prevCode.kind === 'symbol' &&
      (prevCode.text === ')' || prevCode.text === ']' || prevCode.text === '.)' || prevCode.text === '^'))
  ) {
    return false;
  }
  return true;
}

/**
 * Bestimmt, ob zwischen zwei aufeinanderfolgenden Tokens `prev` und `curr` derselben Zeile
 * ein Leerzeichen stehen soll (bei aktivem `spaceAroundOperators`).
 *
 * @param {object} prev
 * @param {object} curr
 * @param {object|null} prevCodeBeforePrev Code-Token vor `prev` (für unäres +/- und Präfix-^)
 * @param {string} origGap Original-Whitespace zwischen `prev` und `curr`
 * @param {boolean} isCurrLastOnLine
 * @param {boolean} inDeclParen true innerhalb von Routine-Parameterliste oder Varianten-Record
 * @returns {string} Whitespace-String zwischen `prev` und `curr`
 */
function spacingBetween(prev, curr, prevCodeBeforePrev, origGap, isCurrLastOnLine, inDeclParen) {
  // Trailing-Kommentar am Zeilenende: vorhandene Ausrichtungs-Leerzeichen bewahren
  if ((curr.kind === 'comment' || curr.kind === 'directive') && isCurrLastOnLine) {
    if (origGap.length > 0) {
      return origGap.replace(/\t/g, '  ');
    }
    return ' ';
  }

  // Eingebetteter Kommentar / Direktive mitten in einer Zeile
  if (curr.kind === 'comment' || curr.kind === 'directive') {
    return ' ';
  }
  if (prev.kind === 'comment' || prev.kind === 'directive') {
    if (curr.kind === 'symbol' && NO_SPACE_BEFORE_SYMBOLS.has(curr.text)) {
      return '';
    }
    return ' ';
  }

  // Verkettete String-/Zeichen-/Steuerzeichen-Literale wie `'Text'#0'Mehr'` oder `^M^J`
  if (
    origGap === '' &&
    (prev.kind === 'string' || prev.kind === 'char' || prev.kind === 'control') &&
    (curr.kind === 'string' || curr.kind === 'char' || curr.kind === 'control')
  ) {
    return '';
  }

  // Leere Anweisung in case-Zweig: `38, 109: ;`
  if (prev.kind === 'symbol' && prev.text === ':' && curr.kind === 'symbol' && curr.text === ';') {
    return ' ';
  }

  // Kein Leerzeichen vor bestimmten Symbolen
  if (curr.kind === 'symbol' && NO_SPACE_BEFORE_SYMBOLS.has(curr.text)) {
    return '';
  }

  // Kein Leerzeichen nach bestimmten Symbolen
  if (prev.kind === 'symbol' && NO_SPACE_AFTER_SYMBOLS.has(prev.text)) {
    return '';
  }

  // Doppelpunkt: in Write(X:5:2) ohne Leerzeichen nach `:`, sonst `: `
  if (prev.kind === 'symbol' && prev.text === ':') {
    return inDeclParen ? ' ' : '';
  }

  // Postfix-^ (Dereferenzierung): kein Leerzeichen davor; danach nur vor Nicht-Zugriffs-Tokens
  if (curr.kind === 'symbol' && curr.text === '^') {
    if (!isPrefixCaret(prev)) {
      return '';
    }
    return ' ';
  }
  if (prev.kind === 'symbol' && prev.text === '^') {
    if (isPrefixCaret(prevCodeBeforePrev)) {
      return '';
    }
    // Nach Postfix-^ vor `[` oder `(` kein Leerzeichen (z. B. `P^[I]` oder `Fn^(X)`)
    if (curr.kind === 'symbol' && (curr.text === '[' || curr.text === '(' || curr.text === '(.')) {
      return '';
    }
    return ' ';
  }

  // Unäres +/-: kein Leerzeichen danach
  if (prev.kind === 'symbol' && (prev.text === '+' || prev.text === '-') && isUnarySign(prev, prevCodeBeforePrev)) {
    return '';
  }

  // Vor `(`: kein Leerzeichen nach Funktions-/Typnamen, `object`, `)`, `]`, `^`
  if (curr.kind === 'symbol' && curr.text === '(') {
    if (prev.kind === 'ident') return '';
    if (prev.kind === 'keyword') {
      if (SPACE_BEFORE_LPAREN_KEYWORDS.has(prev.lower)) return ' ';
      // `object(TBasis)`, `procedure(X: Integer)`, `function(X: Integer): Boolean`, `string(...)`
      return '';
    }
    if (prev.kind === 'symbol' && (prev.text === ')' || prev.text === ']' || prev.text === '.)')) {
      return '';
    }
    return ' ';
  }

  // Vor `[` / `(.`: kein Leerzeichen nach Bezeichner, `array`, `string`, `)`, `]`
  if (curr.kind === 'symbol' && (curr.text === '[' || curr.text === '(.')) {
    if (
      prev.kind === 'ident' ||
      (prev.kind === 'keyword' && (prev.lower === 'array' || prev.lower === 'string')) ||
      (prev.kind === 'symbol' && (prev.text === ')' || prev.text === ']' || prev.text === '.)'))
    ) {
      return '';
    }
    return ' ';
  }

  // Nach Komma oder Semikolon immer 1 Leerzeichen
  if (prev.kind === 'symbol' && (prev.text === ',' || prev.text === ';')) {
    return ' ';
  }

  // Binäre Operatoren (`:=`, `=`, `<>`, `<`, `<=`, `>`, `>=`, `+`, `-`, `*`, `/`)
  if (
    (curr.kind === 'symbol' && (BINARY_SYMBOL_OPS.has(curr.text) || curr.text === '+' || curr.text === '-')) ||
    (prev.kind === 'symbol' && (BINARY_SYMBOL_OPS.has(prev.text) || prev.text === '+' || prev.text === '-'))
  ) {
    return ' ';
  }

  return ' ';
}

/**
 * Formatiert den Quelltext eines TPWA-Pascal-Dokuments.
 *
 * @param {string} text
 * @param {Partial<typeof DEFAULT_OPTIONS>} [userOptions]
 * @returns {string}
 */
function formatPascal(text, userOptions) {
  const options = { ...DEFAULT_OPTIONS, ...userOptions };
  const eol = text.includes('\r\n') ? '\r\n' : '\n';
  const rawLines = text.split(/\r\n|\r|\n/);

  // Zeilen-Startoffsets berechnen (für originalen Whitespace-Zugriff)
  const lineOffsets = new Array(rawLines.length);
  {
    let off = 0;
    for (let ln = 0; ln < rawLines.length; ln++) {
      lineOffsets[ln] = off;
      off += rawLines[ln].length;
      if (off < text.length) {
        if (text[off] === '\r' && text[off + 1] === '\n') off += 2;
        else off += 1;
      }
    }
  }

  const allTokens = tokenize(text);
  const codeTokens = allTokens.filter((t) => t.kind !== 'comment' && t.kind !== 'directive');

  // Index jedes Code-Tokens in codeTokens (für routineHasBody Lookahead und prevCode)
  const codeIndexMap = new Map();
  for (let i = 0; i < codeTokens.length; i++) {
    codeIndexMap.set(codeTokens[i], i);
  }

  // Tokens nach Startzeile gruppieren und mehrzeilige Kommentarzeilen markieren
  const tokensStartingOnLine = new Map();
  const commentContinuationInfo = new Map(); // line -> { commentStartLine }

  for (const tok of allTokens) {
    let arr = tokensStartingOnLine.get(tok.line);
    if (!arr) {
      arr = [];
      tokensStartingOnLine.set(tok.line, arr);
    }
    arr.push(tok);

    if ((tok.kind === 'comment' || tok.kind === 'directive') && tok.endLine > tok.line) {
      for (let ln = tok.line + 1; ln <= tok.endLine; ln++) {
        commentContinuationInfo.set(ln, { commentStartLine: tok.line });
      }
    }
  }

  // Einrückungs-Zustand
  let state = {
    blockStack: [], // { kind: 'begin'|'record'|'object'|'case'|'repeat', indent, inElse?, inBranchBody?, inVariantCase?, cameFromPending? }
    routineStack: [], // { baseIndent, hasBody }
    declSection: null, // { kind, indent }
    pendingControl: [], // { kind: 'if'|'else'|'do', indent }
    inInterface: false,
    inRoutineHeader: false,
    routineHeaderIndent: 0,
    justFinishedRoutineHeader: false,
    parenDepth: 0,
    bracketDepth: 0,
    inContinuation: false,
    stmtStartIndent: 0,
    lastClosedIfIndent: null,
  };

  const condStateStack = [];
  const computedLineIndent = new Array(rawLines.length).fill(0);
  const formattedLines = new Array(rawLines.length);

  // Für die Entscheidung, ob `:` innerhalb von `(...)` Deklaration/Variante oder Write(x:5) ist:
  // Stack von bools für geöffnete `(`: true = Parameterliste/Variante, false = Ausdruck/Aufruf
  const parenIsDeclStack = [];

  function currentDeclBaseIndent() {
    if (state.routineStack.length > 0) {
      const topR = state.routineStack[state.routineStack.length - 1];
      return topR.hasBody ? topR.baseIndent : topR.baseIndent;
    }
    return 0;
  }

  function currentPendingAtDepth() {
    const depth = state.blockStack.length;
    for (let i = state.pendingControl.length - 1; i >= 0; i--) {
      if (state.pendingControl[i].blockDepth === depth) {
        return state.pendingControl[i];
      }
    }
    return null;
  }

  function clearPendingAtCurrentDepth() {
    const depth = state.blockStack.length;
    while (state.pendingControl.length > 0 && state.pendingControl[state.pendingControl.length - 1].blockDepth >= depth) {
      state.pendingControl.pop();
    }
  }

  function currentBodyIndent() {
    const pending = currentPendingAtDepth();
    if (pending) {
      return pending.indent + 1;
    }
    if (state.blockStack.length > 0) {
      const top = state.blockStack[state.blockStack.length - 1];
      if (top.kind === 'case') {
        if (top.inElse) return top.indent + 1;
        if (top.inBranchBody) return top.indent + 2;
        return top.indent + 1;
      }
      if (top.kind === 'record' && top.inVariantCase) {
        return top.indent + 2;
      }
      return top.indent + 1;
    }
    if (state.declSection) {
      return state.declSection.indent + 1;
    }
    if (state.routineStack.length > 0) {
      return state.routineStack[state.routineStack.length - 1].baseIndent;
    }
    return 0;
  }

  function isLibraryHeaderToken(tok) {
    if (!tok || tok.kind !== 'ident' || tok.lower !== 'library') return false;
    const ci = codeIndexMap.get(tok);
    return ci === 0 && codeTokens.length > 1 && codeTokens[1].kind === 'ident';
  }

  function isExportsSectionToken(tok) {
    if (!tok || tok.kind !== 'ident' || tok.lower !== 'exports') return false;
    const ci = codeIndexMap.get(tok);
    return ci !== undefined && ci + 1 < codeTokens.length && codeTokens[ci + 1].kind === 'ident';
  }

  function formatLineContent(ln, lineTokens, targetIndentLevel, inExportsLine) {
    const rawLine = rawLines[ln];
    const lineOff = lineOffsets[ln];
    const indentStr = makeIndent(targetIndentLevel, options);

    if (lineTokens.length === 0) {
      return '';
    }

    // Zeile besteht nur aus einem mehrzeiligen Kommentar, der hier beginnt:
    // Nur die erste Zeile des Kommentars kommt hier an!
    let out = '';
    for (let idx = 0; idx < lineTokens.length; idx++) {
      const tok = lineTokens[idx];
      let tokText = tok.text;

      if (tok.kind === 'keyword' && options.lowercaseKeywords) {
        tokText = tok.lower;
      } else if (options.lowercaseKeywords && tok.kind === 'ident') {
        if (isLibraryHeaderToken(tok) || (inExportsLine && idx === 0 && isExportsSectionToken(tok))) {
          tokText = tok.lower;
        } else if (inExportsLine && tok.lower === 'name') {
          const ci = codeIndexMap.get(tok);
          const nextC = ci !== undefined && ci + 1 < codeTokens.length ? codeTokens[ci + 1] : null;
          if (nextC && nextC.kind === 'string') {
            tokText = tok.lower;
          }
        }
      } else if ((tok.kind === 'comment' || tok.kind === 'directive') && tok.endLine > tok.line) {
        // Nur den Teil auf der Startzeile ausgeben; Folgezeilen werden in ihren eigenen Schleifendurchläufen formatiert
        const firstPartEnd = rawLine.length;
        tokText = rawLine.slice(tok.offset - lineOff, firstPartEnd);
        if (options.trimTrailingWhitespace) {
          tokText = tokText.replace(/[ \t]+$/, '');
        }
      }

      if (idx > 0) {
        const prev = lineTokens[idx - 1];
        const origGap = rawLine.slice(prev.endOffset - lineOff, tok.offset - lineOff);

        if (!options.spaceAroundOperators) {
          out += origGap;
        } else {
          // Vorheriges Code-Token vor `prev` bestimmen
          let prevCodeBeforePrev = null;
          if (prev.kind !== 'comment' && prev.kind !== 'directive') {
            const ci = codeIndexMap.get(prev);
            if (ci > 0) prevCodeBeforePrev = codeTokens[ci - 1];
          }

          const isLast = idx === lineTokens.length - 1;
          const inDeclParen =
            parenIsDeclStack.length === 0 || parenIsDeclStack[parenIsDeclStack.length - 1] === true;
          out += spacingBetween(prev, tok, prevCodeBeforePrev, origGap, isLast, inDeclParen);
        }
      }

      out += tokText;

      // Paren-Typ-Stack für `:`-Formatierung innerhalb dieser Zeile aktuell halten
      if (tok.kind === 'symbol' && tok.text === '(') {
        const ci = codeIndexMap.get(tok);
        const prevC = ci > 0 ? codeTokens[ci - 1] : null;
        const topB = state.blockStack.length > 0 ? state.blockStack[state.blockStack.length - 1] : null;
        const isDecl =
          state.inRoutineHeader ||
          (topB && topB.kind === 'record' && topB.inVariantCase) ||
          (prevC &&
            prevC.kind === 'keyword' &&
            (prevC.lower === 'procedure' || prevC.lower === 'function'));
        parenIsDeclStack.push(Boolean(isDecl));
      } else if (tok.kind === 'symbol' && tok.text === ')') {
        if (parenIsDeclStack.length > 0) parenIsDeclStack.pop();
      }
    }

    let result = indentStr + out;
    if (options.trimTrailingWhitespace) {
      result = result.replace(/[ \t]+$/, '');
    }
    return result;
  }

  for (let ln = 0; ln < rawLines.length; ln++) {
    const rawLine = rawLines[ln];
    const trimmed = rawLine.trim();

    // 1. Fortsetzungszeile eines mehrzeiligen Kommentars
    const contInfo = commentContinuationInfo.get(ln);
    if (contInfo) {
      if (trimmed === '') {
        formattedLines[ln] = '';
        continue;
      }
      const startLn = contInfo.commentStartLine;
      const origStartCols = leadingColumns(rawLines[startLn], options.indentSize);
      const targetStartCols = computedLineIndent[startLn] * options.indentSize;
      const delta = targetStartCols - origStartCols;
      const origLineCols = leadingColumns(rawLine, options.indentSize);
      const newCols = Math.max(0, origLineCols + delta);
      const body = options.trimTrailingWhitespace ? rawLine.trimStart().replace(/[ \t]+$/, '') : rawLine.trimStart();
      formattedLines[ln] = ' '.repeat(newCols) + body;
      continue;
    }

    // 2. Leere Zeile
    const lineTokens = tokensStartingOnLine.get(ln) || [];
    if (trimmed === '' || lineTokens.length === 0) {
      formattedLines[ln] = '';
      continue;
    }

    const lineCodeTokens = lineTokens.filter((t) => t.kind !== 'comment' && t.kind !== 'directive');
    const firstTok = lineTokens[0];

    // 3. Bedingte Direktiven ({$IFDEF}, {$ELSE}, {$ENDIF}) immer an Spalte 0 + Zustand sichern/wiederherstellen
    if (lineCodeTokens.length === 0 && firstTok.kind === 'directive') {
      const dirName = firstTok.directive;
      if (COND_DIRECTIVES.has(dirName)) {
        if (dirName === 'IFDEF' || dirName === 'IFNDEF' || dirName === 'IFOPT') {
          condStateStack.push(cloneState(state));
        } else if (dirName === 'ELSE') {
          if (condStateStack.length > 0) {
            state = cloneState(condStateStack[condStateStack.length - 1]);
          }
        } else if (dirName === 'ENDIF') {
          if (condStateStack.length > 0) {
            condStateStack.pop();
          }
        }
        computedLineIndent[ln] = 0;
        formattedLines[ln] = formatLineContent(ln, lineTokens, 0);
        continue;
      }
      // Top-Level-Direktiven ({$APPTYPE}, {$ICON}, {$MANIFEST}, {$R}, {$M}, ...) auf Ebene 0,
      // Schalter wie {$I-} innerhalb von Code auf aktuellem Body-Indent
      const dirIndent = state.blockStack.length === 0 && !state.declSection ? 0 : currentBodyIndent();
      computedLineIndent[ln] = dirIndent;
      formattedLines[ln] = formatLineContent(ln, lineTokens, dirIndent);
      continue;
    }

    // 4. Reine Kommentarzeile (kein Code auf dieser Zeile)
    if (lineCodeTokens.length === 0) {
      let commentIndent = currentBodyIndent();
      // Wenn ein Kommentar direkt vor einem Top-Level-Element oder einer Routine steht (außerhalb von Blöcken/Sektionen)
      if (state.blockStack.length === 0 && !state.declSection) {
        commentIndent = currentDeclBaseIndent();
      }
      // Falls nach einer Leerzeile (oder Direktive) ein Abschnitts-/Doku-Kommentar steht,
      // vor dem nächsten Code-Token prüfen, ob ein Top-Level-Element oder eine Routine folgt.
      if (state.blockStack.length === 0 && state.declSection) {
        const prevIsBlankOrDir =
          ln === 0 ||
          rawLines[ln - 1].trim() === '' ||
          ((tokensStartingOnLine.get(ln - 1) || []).length > 0 &&
            (tokensStartingOnLine.get(ln - 1) || []).every((t) => t.kind === 'directive'));
        if (prevIsBlankOrDir) {
          let look = ln + 1;
          while (look < rawLines.length) {
            const lt = tokensStartingOnLine.get(look) || [];
            const lct = lt.filter((t) => t.kind !== 'comment' && t.kind !== 'directive');
            if (lct.length > 0) {
              const firstNext = lct[0];
              if (
                (firstNext.kind === 'keyword' &&
                  (ROUTINE_KEYWORDS.has(firstNext.lower) ||
                    SECTION_KEYWORDS.has(firstNext.lower) ||
                    TOP_LEVEL_KEYWORDS.has(firstNext.lower) ||
                    firstNext.lower === 'begin')) ||
                isLibraryHeaderToken(firstNext) ||
                (state.routineStack.length === 0 && isExportsSectionToken(firstNext))
              ) {
                commentIndent = currentDeclBaseIndent();
              }
              break;
            }
            look++;
          }
        }
      }
      computedLineIndent[ln] = commentIndent;
      formattedLines[ln] = formatLineContent(ln, lineTokens, commentIndent);
      continue;
    }

    // 5. Code-Zeile: Einrückung bestimmen
    const firstCode = lineCodeTokens[0];
    const firstKw = firstCode.kind === 'keyword' ? firstCode.lower : null;
    const topBlock = state.blockStack.length > 0 ? state.blockStack[state.blockStack.length - 1] : null;
    const inRecordOrObject = topBlock && (topBlock.kind === 'record' || topBlock.kind === 'object');

    let lineIndent;

    // 5a. Fortsetzungszeile aus vorheriger Zeile (offene Klammern oder unvollständiger Ausdruck)
    if (state.parenDepth > 0 || state.bracketDepth > 0) {
      const startsWithClose =
        firstCode.kind === 'symbol' &&
        (firstCode.text === ')' || firstCode.text === ']' || firstCode.text === '.)');
      lineIndent = startsWithClose ? state.stmtStartIndent : state.stmtStartIndent + 1;
    } else if (state.inContinuation) {
      lineIndent = state.stmtStartIndent + 1;
    } else if (
      state.justFinishedRoutineHeader &&
      firstCode.kind === 'ident' &&
      ROUTINE_DIRECTIVES.has(firstCode.lower) &&
      state.blockStack.length === 0
    ) {
      // Direktive wie `external 'kernel32.dll' name '...';` auf Folgezeile unter Funktionskopf
      lineIndent = state.routineHeaderIndent + 1;
    } else if (
      ((firstKw && TOP_LEVEL_KEYWORDS.has(firstKw)) || isLibraryHeaderToken(firstCode)) &&
      state.blockStack.length === 0
    ) {
      state.declSection = null;
      state.pendingControl = [];
      state.lastClosedIfIndent = null;
      if (firstKw === 'interface') state.inInterface = true;
      if (firstKw === 'implementation') state.inInterface = false;
      lineIndent = 0;
    } else if (
      ((firstKw && SECTION_KEYWORDS.has(firstKw)) ||
        (state.routineStack.length === 0 && isExportsSectionToken(firstCode))) &&
      state.blockStack.length === 0
    ) {
      state.pendingControl = [];
      state.lastClosedIfIndent = null;
      lineIndent = currentDeclBaseIndent();
      state.declSection = { kind: firstKw || 'exports', indent: lineIndent };
    } else if (firstKw && ROUTINE_KEYWORDS.has(firstKw) && !inRecordOrObject && state.blockStack.length === 0) {
      const ci = codeIndexMap.get(firstCode);
      const prevC = ci > 0 ? codeTokens[ci - 1] : null;
      const isProcType =
        prevC &&
        ((prevC.kind === 'symbol' && (prevC.text === '=' || prevC.text === ':')) ||
          (prevC.kind === 'keyword' && prevC.lower === 'of'));
      if (isProcType) {
        lineIndent = currentBodyIndent();
      } else {
        state.declSection = null;
        state.pendingControl = [];
        state.lastClosedIfIndent = null;
        // Verschachtelte Routine bekommt +1 gegenüber äußerer Routine
        const nestedBase =
          state.routineStack.length > 0
            ? state.routineStack[state.routineStack.length - 1].baseIndent + 1
            : 0;
        lineIndent = nestedBase;
      }
    } else if (firstKw === 'begin') {
      state.lastClosedIfIndent = null;
      const pendingHere = currentPendingAtDepth();
      if (pendingHere) {
        // `begin` direkt nach `if ... then`, `else`, `for ... do`, `while ... do`, `with ... do`
        const p = state.pendingControl.pop();
        lineIndent = p.indent;
        // Merken, ob dieses `begin` aus `if`/`else` kam (für `end` + `else`)
        state._nextBeginFromPending = p.kind;
      } else if (state.blockStack.length === 0) {
        state.declSection = null;
        lineIndent = currentDeclBaseIndent();
        state._nextBeginFromPending = null;
      } else if (topBlock && topBlock.kind === 'case' && !topBlock.inElse && topBlock.inBranchBody) {
        lineIndent = topBlock.indent + 2;
        state._nextBeginFromPending = null;
      } else {
        lineIndent = currentBodyIndent();
        state._nextBeginFromPending = null;
      }
    } else if (firstKw === 'end') {
      clearPendingAtCurrentDepth();
      state.lastClosedIfIndent = null;
      if (state.blockStack.length === 0) {
        state.declSection = null;
        lineIndent = 0;
      } else {
        // Passenden Nicht-Repeat-Block oben suchen
        let matchIdx = state.blockStack.length - 1;
        while (matchIdx >= 0 && state.blockStack[matchIdx].kind === 'repeat') {
          matchIdx--;
        }
        lineIndent = matchIdx >= 0 ? state.blockStack[matchIdx].indent : 0;
      }
    } else if (firstKw === 'until') {
      clearPendingAtCurrentDepth();
      state.lastClosedIfIndent = null;
      let matchIdx = state.blockStack.length - 1;
      while (matchIdx >= 0 && state.blockStack[matchIdx].kind !== 'repeat') {
        matchIdx--;
      }
      lineIndent = matchIdx >= 0 ? state.blockStack[matchIdx].indent : currentBodyIndent();
    } else if (firstKw === 'else') {
      const depth = state.blockStack.length;
      if (state.lastClosedIfIndent !== null) {
        // `else` nach `if ... then begin ... end`
        lineIndent = state.lastClosedIfIndent;
        state.lastClosedIfIndent = null;
      } else {
        // `else` zu einem Einzeiler-`if ... then` auf derselben Block-Ebene
        let popIdx = state.pendingControl.length - 1;
        while (
          popIdx >= 0 &&
          state.pendingControl[popIdx].blockDepth === depth &&
          state.pendingControl[popIdx].kind !== 'if'
        ) {
          popIdx--;
        }
        if (popIdx >= 0 && state.pendingControl[popIdx].blockDepth === depth && state.pendingControl[popIdx].kind === 'if') {
          const p = state.pendingControl.splice(popIdx)[0];
          lineIndent = p.indent;
        } else if (topBlock && topBlock.kind === 'case') {
          // `else`-Zweig im `case`
          lineIndent = topBlock.indent;
          topBlock.inElse = true;
          topBlock.inBranchBody = false;
        } else {
          lineIndent = currentBodyIndent();
        }
      }
    } else if (
      topBlock &&
      topBlock.kind === 'object' &&
      firstCode.kind === 'ident' &&
      (firstCode.lower === 'private' || firstCode.lower === 'public')
    ) {
      lineIndent = topBlock.indent;
    } else if (
      topBlock &&
      topBlock.kind === 'case' &&
      !topBlock.inElse &&
      !currentPendingAtDepth() &&
      isCaseLabelLine(lineCodeTokens)
    ) {
      lineIndent = topBlock.indent + 1;
      topBlock.inBranchBody = false;
    } else if (
      topBlock &&
      topBlock.kind === 'record' &&
      firstKw === 'case'
    ) {
      lineIndent = topBlock.indent + 1;
    } else {
      state.lastClosedIfIndent = null;
      lineIndent = currentBodyIndent();
    }

    // Start-Indent einer neuen Anweisung merken (falls sie über mehrere Zeilen geht)
    if (state.parenDepth === 0 && state.bracketDepth === 0 && !state.inContinuation) {
      state.stmtStartIndent = lineIndent;
    }

    computedLineIndent[ln] = lineIndent;

    // 6. Routine-Header-Flag vor dem Formatieren der Zeile aktualisieren, damit `:` in Parametern korrekt formatiert wird
    const lineStartsRoutineHeader =
      firstKw &&
      ROUTINE_KEYWORDS.has(firstKw) &&
      state.blockStack.length === 0 &&
      (() => {
        const ci = codeIndexMap.get(firstCode);
        const prevC = ci > 0 ? codeTokens[ci - 1] : null;
        return !(
          prevC &&
          ((prevC.kind === 'symbol' && (prevC.text === '=' || prevC.text === ':')) ||
            (prevC.kind === 'keyword' && prevC.lower === 'of'))
        );
      })();

    const lineStartsObjectMethodHeader =
      firstKw &&
      ROUTINE_KEYWORDS.has(firstKw) &&
      topBlock &&
      topBlock.kind === 'object';

    if (lineStartsRoutineHeader || lineStartsObjectMethodHeader) {
      state.inRoutineHeader = true;
      state.routineHeaderIndent = lineIndent;
    }

    // Zeile formatieren
    const inExportsLine = Boolean(state.declSection && state.declSection.kind === 'exports');
    formattedLines[ln] = formatLineContent(ln, lineTokens, lineIndent, inExportsLine);

    // 7. Zustand anhand aller Code-Tokens dieser Zeile fortschreiben
    state.justFinishedRoutineHeader = false;

    // Wenn Zeile ein Case-Label war (im normalen case), prüfen ob danach noch ein Statement folgt
    let caseLabelColonPos = -1;
    if (
      topBlock &&
      topBlock.kind === 'case' &&
      !topBlock.inElse &&
      !currentPendingAtDepth() &&
      isCaseLabelLine(lineCodeTokens)
    ) {
      caseLabelColonPos = findCaseLabelColonIndex(lineCodeTokens);
      if (caseLabelColonPos === lineCodeTokens.length - 1) {
        // Nur das Label auf dieser Zeile (z. B. `WM_PAINT:`) → nächste Zeile ist Branch-Body (+2)
        topBlock.inBranchBody = true;
      }
    }

    let openedPendingOnLine = false;

    for (let ti = 0; ti < lineCodeTokens.length; ti++) {
      const tok = lineCodeTokens[ti];
      const ci = codeIndexMap.get(tok);
      const prevC = ci > 0 ? codeTokens[ci - 1] : null;
      const nextC = ci + 1 < codeTokens.length ? codeTokens[ci + 1] : null;

      if (tok.kind === 'symbol') {
        if (tok.text === '(') {
          state.parenDepth++;
        } else if (tok.text === ')' && state.parenDepth > 0) {
          state.parenDepth--;
        } else if (tok.text === '[' || tok.text === '(.') {
          state.bracketDepth++;
        } else if ((tok.text === ']' || tok.text === '.)') && state.bracketDepth > 0) {
          state.bracketDepth--;
        } else if (tok.text === ';' && state.parenDepth === 0 && state.bracketDepth === 0) {
          // Semikolon beendet Routine-Header, `uses`-Klausel, Einzeiler-Control und Case-Branch-Body
          if (state.inRoutineHeader) {
            state.inRoutineHeader = false;
            state.justFinishedRoutineHeader = true;
          }
          if (state.declSection && (state.declSection.kind === 'uses' || state.declSection.kind === 'exports')) {
            state.declSection = null;
          }
          clearPendingAtCurrentDepth();
          if (
            state.blockStack.length > 0 &&
            state.blockStack[state.blockStack.length - 1].kind === 'case' &&
            ti > caseLabelColonPos
          ) {
            state.blockStack[state.blockStack.length - 1].inBranchBody = false;
          }
        }
        continue;
      }

      if (tok.kind !== 'keyword') continue;
      const kw = tok.lower;
      const curTop = state.blockStack.length > 0 ? state.blockStack[state.blockStack.length - 1] : null;
      const curInRecOrObj = curTop && (curTop.kind === 'record' || curTop.kind === 'object');

      if (
        ROUTINE_KEYWORDS.has(kw) &&
        !curInRecOrObj &&
        state.blockStack.length === 0 &&
        state.parenDepth === 0 &&
        state.bracketDepth === 0
      ) {
        const isProcType =
          prevC &&
          ((prevC.kind === 'symbol' && (prevC.text === '=' || prevC.text === ':')) ||
            (prevC.kind === 'keyword' && prevC.lower === 'of'));
        if (!isProcType && !state.inInterface && routineHasBody(codeTokens, ci)) {
          state.routineStack.push({ baseIndent: lineIndent, hasBody: false });
        }
        continue;
      }

      if (kw === 'begin') {
        let beginIndent;
        let fromPending = null;
        if (ti === 0) {
          beginIndent = lineIndent;
          fromPending = state._nextBeginFromPending || null;
          state._nextBeginFromPending = null;
        } else {
          // `begin` mitten in der Zeile (z. B. `if x then begin` oder `WM_PAINT: begin`)
          if (currentPendingAtDepth()) {
            const p = state.pendingControl.pop();
            beginIndent = p.indent;
            fromPending = p.kind;
          } else {
            beginIndent = lineIndent;
          }
        }
        if (state.blockStack.length === 0 && state.routineStack.length > 0) {
          const topR = state.routineStack[state.routineStack.length - 1];
          if (!topR.hasBody) {
            topR.hasBody = true;
          }
        }
        state.blockStack.push({ kind: 'begin', indent: beginIndent, cameFromPending: fromPending });
        openedPendingOnLine = false;
        continue;
      }

      if (kw === 'record') {
        state.blockStack.push({ kind: 'record', indent: lineIndent, inVariantCase: false });
        continue;
      }

      if (kw === 'object') {
        state.blockStack.push({ kind: 'object', indent: lineIndent });
        continue;
      }

      if (kw === 'case') {
        if (curTop && curTop.kind === 'record') {
          curTop.inVariantCase = true;
        } else {
          state.blockStack.push({
            kind: 'case',
            indent: lineIndent,
            inElse: false,
            inBranchBody: false,
          });
        }
        continue;
      }

      if (kw === 'repeat') {
        state.blockStack.push({ kind: 'repeat', indent: lineIndent });
        continue;
      }

      if (kw === 'until') {
        for (let s = state.blockStack.length - 1; s >= 0; s--) {
          if (state.blockStack[s].kind === 'repeat') {
            state.blockStack.splice(s, 1);
            break;
          }
        }
        continue;
      }

      if (kw === 'end') {
        // Passenden offenen Block schließen
        let popped = null;
        for (let s = state.blockStack.length - 1; s >= 0; s--) {
          if (state.blockStack[s].kind !== 'repeat') {
            popped = state.blockStack.splice(s, 1)[0];
            break;
          }
        }
        if (popped) {
          if (popped.kind === 'begin' && popped.cameFromPending === 'if') {
            // Wenn nach diesem `end` kein `;` folgt, könnte die nächste Zeile `else` sein
            const followedBySemicolon = nextC && nextC.kind === 'symbol' && nextC.text === ';';
            state.lastClosedIfIndent = followedBySemicolon ? null : popped.indent;
          }
          // Routine-Rumpf abgeschlossen?
          if (popped.kind === 'begin' && state.routineStack.length > 0) {
            const topR = state.routineStack[state.routineStack.length - 1];
            if (topR.hasBody && state.blockStack.length === 0) {
              state.routineStack.pop();
            }
          }
        }
        continue;
      }

      // Einzeiler-Steuerkonstrukte am Zeilenende (`if ... then`, `else`, `for/while/with ... do`)
      if (state.parenDepth === 0 && state.bracketDepth === 0) {
        if (kw === 'then' && ti === lineCodeTokens.length - 1) {
          state.pendingControl.push({ kind: 'if', indent: state.stmtStartIndent, blockDepth: state.blockStack.length });
          openedPendingOnLine = true;
        } else if (kw === 'do' && ti === lineCodeTokens.length - 1) {
          state.pendingControl.push({ kind: 'do', indent: state.stmtStartIndent, blockDepth: state.blockStack.length });
          openedPendingOnLine = true;
        } else if (kw === 'else' && ti === lineCodeTokens.length - 1) {
          // Nur wenn es kein `case ... else` ist
          if (!(curTop && curTop.kind === 'case' && curTop.inElse)) {
            state.pendingControl.push({ kind: 'else', indent: lineIndent, blockDepth: state.blockStack.length });
            openedPendingOnLine = true;
          }
        }
      }
    }

    // 8. Fortsetzungszeile erkennen (z. B. Ausdruck bricht nach `+`, `and`, `,` um)
    const lastCode = lineCodeTokens[lineCodeTokens.length - 1];
    state.inContinuation = false;
    if (state.parenDepth === 0 && state.bracketDepth === 0 && !openedPendingOnLine) {
      if (
        lastCode.kind === 'symbol' &&
        CONTINUATION_END_SYMBOLS.has(lastCode.text) &&
        !(
          lastCode.text === ',' &&
          state.blockStack.length === 0 &&
          state.declSection &&
          (state.declSection.kind === 'uses' || state.declSection.kind === 'exports')
        )
      ) {
        state.inContinuation = true;
      } else if (lastCode.kind === 'keyword' && CONTINUATION_END_KEYWORDS.has(lastCode.lower)) {
        // `case X of` ist KEINE Fortsetzungszeile!
        if (!(lastCode.lower === 'of' && state.blockStack.length > 0 && state.blockStack[state.blockStack.length - 1].kind === 'case')) {
          // Varianten-Record `case Tag: Byte of` ist ebenfalls keine Fortsetzungszeile
          if (
            !(
              lastCode.lower === 'of' &&
              state.blockStack.length > 0 &&
              state.blockStack[state.blockStack.length - 1].kind === 'record' &&
              state.blockStack[state.blockStack.length - 1].inVariantCase
            )
          ) {
            state.inContinuation = true;
          }
        }
      }
    }
  }

  let output = formattedLines.join(eol);
  if (options.insertFinalNewline) {
    // Abschließenden Zeilenumbruch genau einmal sicherstellen (außer komplett leere Datei)
    if (output.length > 0) {
      output = output.replace(/(?:\r\n|\r|\n)+$/, '') + eol;
    }
  }
  return output;
}

/**
 * Formatiert einen Zeilenbereich [startLine, endLine] (0-basiert, inklusiv) im Kontext
 * des gesamten Dokuments, sodass die Einrückung auch für selektierte Ausschnitte stimmt.
 *
 * @param {string} text
 * @param {number} startLine
 * @param {number} endLine
 * @param {Partial<typeof DEFAULT_OPTIONS>} [userOptions]
 * @returns {{ startLine: number, endLine: number, formattedText: string }}
 */
function formatPascalRange(text, startLine, endLine, userOptions) {
  const eol = text.includes('\r\n') ? '\r\n' : '\n';
  const rawLines = text.split(/\r\n|\r|\n/);
  const fullFormatted = formatPascal(text, { ...userOptions, insertFinalNewline: false });
  const formattedLines = fullFormatted.split(/\r\n|\r|\n/);

  const clampedStart = Math.max(0, Math.min(startLine, rawLines.length - 1));
  const clampedEnd = Math.max(clampedStart, Math.min(endLine, rawLines.length - 1));

  return {
    startLine: clampedStart,
    endLine: clampedEnd,
    formattedText: formattedLines.slice(clampedStart, clampedEnd + 1).join(eol),
  };
}

module.exports = {
  DEFAULT_OPTIONS,
  formatPascal,
  formatPascalRange,
};
