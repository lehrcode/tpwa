'use strict';

// Reservierte Wörter von TPWA (entspricht compiler/internal/lexer/token.go).
const RESERVED_KEYWORDS = new Set([
  'and',
  'array',
  'begin',
  'case',
  'const',
  'constructor',
  'destructor',
  'div',
  'do',
  'downto',
  'else',
  'end',
  'file',
  'for',
  'function',
  'goto',
  'if',
  'implementation',
  'in',
  'inherited',
  'inline',
  'interface',
  'label',
  'mod',
  'nil',
  'not',
  'object',
  'of',
  'or',
  'packed',
  'procedure',
  'program',
  'record',
  'repeat',
  'set',
  'shl',
  'shr',
  'string',
  'then',
  'to',
  'type',
  'unit',
  'until',
  'uses',
  'var',
  'while',
  'with',
  'xor',
]);

// Kontextabhängige Standarddirektiven (dürfen auch Bezeichner sein).
const ROUTINE_DIRECTIVES = new Set([
  'assembler',
  'cdecl',
  'external',
  'far',
  'forward',
  'inline',
  'interrupt',
  'near',
  'stdcall',
  'virtual',
]);

function isAsciiLetter(ch) {
  return (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z');
}

function isDigit(ch) {
  return ch >= '0' && ch <= '9';
}

function isHexDigit(ch) {
  return isDigit(ch) || (ch >= 'A' && ch <= 'F') || (ch >= 'a' && ch <= 'f');
}

function isIdentStart(ch) {
  return isAsciiLetter(ch) || ch === '_';
}

function isIdentPart(ch) {
  return isIdentStart(ch) || isDigit(ch);
}

function isControlCharTarget(ch) {
  if (!ch) return false;
  const code = ch.charCodeAt(0);
  // '@' (64) bis '_' (95) sowie 'a' (97) bis 'z' (122)
  return (code >= 64 && code <= 95) || (code >= 97 && code <= 122);
}

/**
 * Zerlegt TPWA-Pascal-Quelltext in eine flache Token-Liste mit Zeilen-/Spaltenangaben.
 * Kommentare ({ ... }, (* ... *)) und Direktiven ({$...}, (*$...*)) bleiben als eigene
 * Tokens erhalten, damit sowohl Code-Folding als auch der Formatierer sie sauber verarbeiten.
 *
 * @param {string} text
 * @returns {Array<{
 *   kind: 'keyword'|'ident'|'number'|'string'|'char'|'control'|'symbol'|'comment'|'directive',
 *   text: string,
 *   lower: string,
 *   line: number,
 *   col: number,
 *   endLine: number,
 *   endCol: number,
 *   offset: number,
 *   endOffset: number,
 *   directive?: string,
 * }>}
 */
function tokenize(text) {
  const tokens = [];
  const len = text.length;
  let i = 0;
  let line = 0;
  let col = 0;

  // Letztes Code-Token (ohne Kommentare/Direktiven) zur Erkennung von ^M vs. Zeiger/Dereferenzierung.
  let prevCode = null;

  function advance() {
    const ch = text[i];
    i++;
    if (ch === '\r') {
      if (i < len && text[i] === '\n') {
        i++;
      }
      line++;
      col = 0;
    } else if (ch === '\n') {
      line++;
      col = 0;
    } else {
      col++;
    }
  }

  function isControlCharHere() {
    if (i + 1 >= len) return false;
    const next = text[i + 1];
    if (!isControlCharTarget(next)) return false;
    // Wenn danach noch Bezeichnerzeichen folgen (z. B. ^Char, ^TFigur), ist es ein Zeigertyp.
    if (i + 2 < len && isIdentPart(text[i + 2])) return false;
    if (!prevCode) return false;
    // Nach Ausdrucksende (Bezeichner, ), ], ^) ist ^ die Dereferenzierung.
    if (
      prevCode.kind === 'ident' ||
      (prevCode.kind === 'symbol' &&
        (prevCode.text === ')' || prevCode.text === ']' || prevCode.text === '.)' || prevCode.text === '^'))
    ) {
      return false;
    }
    // Nach Typ-Kontext (=, :, of) ist ^C ein Zeigertyp auf Typ C.
    if (prevCode.kind === 'symbol' && prevCode.text === ':') return false;
    if (prevCode.kind === 'keyword' && prevCode.lower === 'of') return false;
    // Nach String/Char/Control-Zeichen ist ^M immer ein Steuerzeichen (z. B. 'abc'^M^J).
    if (prevCode.kind === 'string' || prevCode.kind === 'char' || prevCode.kind === 'control') {
      return true;
    }
    // Nach Operatoren/Zuweisung/Komma/(/[ kann ^M ein Zeichenliteral sein.
    if (
      prevCode.kind === 'symbol' &&
      (prevCode.text === ':=' ||
        prevCode.text === ',' ||
        prevCode.text === '(' ||
        prevCode.text === '[' ||
        prevCode.text === '+' ||
        prevCode.text === '<>' ||
        prevCode.text === '<' ||
        prevCode.text === '<=' ||
        prevCode.text === '>' ||
        prevCode.text === '>=')
    ) {
      return true;
    }
    return false;
  }

  function pushToken(kind, startOffset, startLine, startCol, extra) {
    const raw = text.slice(startOffset, i);
    const tok = {
      kind,
      text: raw,
      lower: kind === 'keyword' || kind === 'ident' ? raw.toLowerCase() : raw,
      line: startLine,
      col: startCol,
      endLine: line,
      endCol: col,
      offset: startOffset,
      endOffset: i,
    };
    if (extra) {
      Object.assign(tok, extra);
    }
    tokens.push(tok);
    if (kind !== 'comment' && kind !== 'directive') {
      prevCode = tok;
    }
  }

  function extractDirectiveName(raw) {
    const match = raw.match(/^(?:\{\s*\$|\(\*\s*\$)([A-Za-z]+)/);
    return match ? match[1].toUpperCase() : '';
  }

  while (i < len) {
    const ch = text[i];

    // Whitespace überspringen
    if (ch === ' ' || ch === '\t' || ch === '\r' || ch === '\n' || ch === '\f' || ch === '\v') {
      advance();
      continue;
    }

    const startOffset = i;
    const startLine = line;
    const startCol = col;

    // { ... } Kommentar oder Direktive
    if (ch === '{') {
      const isDirective = i + 1 < len && text[i + 1] === '$';
      advance();
      while (i < len && text[i] !== '}') {
        advance();
      }
      if (i < len && text[i] === '}') {
        advance();
      }
      const raw = text.slice(startOffset, i);
      if (isDirective) {
        pushToken('directive', startOffset, startLine, startCol, {
          directive: extractDirectiveName(raw),
        });
      } else {
        pushToken('comment', startOffset, startLine, startCol);
      }
      continue;
    }

    // (* ... *) Kommentar oder Direktive
    if (ch === '(' && i + 1 < len && text[i + 1] === '*') {
      const isDirective = i + 2 < len && text[i + 2] === '$';
      advance();
      advance();
      while (i < len && !(text[i] === '*' && i + 1 < len && text[i + 1] === ')')) {
        advance();
      }
      if (i + 1 < len && text[i] === '*' && text[i + 1] === ')') {
        advance();
        advance();
      }
      const raw = text.slice(startOffset, i);
      if (isDirective) {
        pushToken('directive', startOffset, startLine, startCol, {
          directive: extractDirectiveName(raw),
        });
      } else {
        pushToken('comment', startOffset, startLine, startCol);
      }
      continue;
    }

    // String-Literal '...'
    if (ch === "'") {
      advance();
      while (i < len) {
        if (text[i] === "'") {
          advance();
          if (i < len && text[i] === "'") {
            // Escaped ''
            advance();
            continue;
          }
          break;
        }
        if (text[i] === '\r' || text[i] === '\n') {
          // Ungeschlossener String bricht am Zeilenende ab
          break;
        }
        advance();
      }
      pushToken('string', startOffset, startLine, startCol);
      continue;
    }

    // Zeichenkonstante #13 oder #$FF
    if (ch === '#') {
      advance();
      if (i < len && text[i] === '$') {
        advance();
        while (i < len && isHexDigit(text[i])) {
          advance();
        }
      } else {
        while (i < len && isDigit(text[i])) {
          advance();
        }
      }
      pushToken('char', startOffset, startLine, startCol);
      continue;
    }

    // Steuerzeichen ^M (nur im Zeichenkontext)
    if (ch === '^' && isControlCharHere()) {
      advance();
      advance();
      pushToken('control', startOffset, startLine, startCol);
      continue;
    }

    // Bezeichner oder reserviertes Schlüsselwort
    if (isIdentStart(ch)) {
      advance();
      while (i < len && isIdentPart(text[i])) {
        advance();
      }
      const raw = text.slice(startOffset, i);
      const lower = raw.toLowerCase();
      pushToken(RESERVED_KEYWORDS.has(lower) ? 'keyword' : 'ident', startOffset, startLine, startCol);
      continue;
    }

    // Hex-Zahl $FF
    if (ch === '$' && i + 1 < len && isHexDigit(text[i + 1])) {
      advance();
      while (i < len && isHexDigit(text[i])) {
        advance();
      }
      pushToken('number', startOffset, startLine, startCol);
      continue;
    }

    // Dezimal- oder Gleitkommazahl (achtet auf .. Bereichsoperator wie 1..10)
    if (isDigit(ch)) {
      while (i < len && isDigit(text[i])) {
        advance();
      }
      if (i < len && text[i] === '.' && !(i + 1 < len && text[i + 1] === '.')) {
        advance();
        while (i < len && isDigit(text[i])) {
          advance();
        }
      }
      if (i < len && (text[i] === 'e' || text[i] === 'E')) {
        let j = i + 1;
        if (j < len && (text[j] === '+' || text[j] === '-')) j++;
        if (j < len && isDigit(text[j])) {
          advance();
          if (i < len && (text[i] === '+' || text[i] === '-')) advance();
          while (i < len && isDigit(text[i])) advance();
        }
      }
      pushToken('number', startOffset, startLine, startCol);
      continue;
    }

    // Zweizeichen-Symbole
    if (i + 1 < len) {
      const two = ch + text[i + 1];
      if (
        two === ':=' ||
        two === '<=' ||
        two === '>=' ||
        two === '<>' ||
        two === '..' ||
        two === '(.' ||
        two === '.)'
      ) {
        advance();
        advance();
        pushToken('symbol', startOffset, startLine, startCol);
        continue;
      }
    }

    // Einzelzeichen-Symbol
    advance();
    pushToken('symbol', startOffset, startLine, startCol);
  }

  return tokens;
}

module.exports = {
  RESERVED_KEYWORDS,
  ROUTINE_DIRECTIVES,
  tokenize,
};
