// Reservierte Wörter von TPWA (entspricht compiler/internal/lexer/token.go).
export const RESERVED_KEYWORDS = new Set([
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
export const ROUTINE_DIRECTIVES = new Set([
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

const ROUTINE_KEYWORDS = new Set(['procedure', 'function', 'constructor', 'destructor']);

// Wörter, hinter denen eine neue Anweisung beginnt bzw. vor denen eine endet.
const STMT_START_KEYWORDS = new Set(['begin', 'then', 'else', 'do', 'repeat']);
const STMT_END_KEYWORDS = new Set(['end', 'else', 'until']);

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

function isSymbol(tok, text) {
  return Boolean(tok) && tok.kind === 'symbol' && tok.text === text;
}

function isKeyword(tok, lower) {
  return Boolean(tok) && tok.kind === 'keyword' && tok.lower === lower;
}

function isOpening(tok) {
  return isSymbol(tok, '(') || isSymbol(tok, '[') || isSymbol(tok, '(.');
}

function isClosing(tok) {
  return isSymbol(tok, ')') || isSymbol(tok, ']') || isSymbol(tok, '.)');
}

function isControlCharTarget(ch) {
  if (!ch) return false;
  const code = ch.charCodeAt(0);
  // '@' (64) bis '_' (95) sowie 'a' (97) bis 'z' (122)
  return (code >= 64 && code <= 95) || (code >= 97 && code <= 122);
}

/**
 * Verfolgt beim Lesen, in welchem Abschnitt des Programms der Lexer steht. Davon hängt ab, ob
 * `^C` ein Zeiger auf den Typ C oder ein Steuerzeichen ist: Der Compiler entscheidet das im
 * Parser (`nextType` in compiler/internal/parser/parser.go), hier genügt der Token-Strom.
 */
class Context {
  constructor() {
    /** Code-Tokens ohne Kommentare und Direktiven. */
    this.code = [];
    /** Abschnitt je Code-Token: 'type', 'const', 'var', 'label', 'uses', 'routine', 'body' oder ''. */
    this.sections = [];
    this.section = '';
    this.parenDepth = 0;
    this.structDepth = 0; // offene record/object
    this.ofOpeners = []; // array/case/set/file, deren `of` noch aussteht
    this.typeFollows = false; // Das nächste Token beginnt einen Typ.
  }

  prev(n = 1) {
    return this.code[this.code.length - n];
  }

  /** Beginnt an dieser Stelle mit `^` ein Steuerzeichen (statt Zeigertyp oder Dereferenzierung)? */
  controlCharAllowed() {
    if (this.typeFollows) return false;
    const prev = this.prev();
    if (!prev) return true;
    // Hinter einem Operanden ist ^ die Dereferenzierung.
    return !(prev.kind === 'ident' || isClosing(prev) || isSymbol(prev, '^'));
  }

  push(tok) {
    this.typeFollows = false;
    if (tok.kind === 'symbol') this.pushSymbol(tok);
    else if (tok.kind === 'keyword') this.pushKeyword(tok.lower);
    this.code.push(tok);
    this.sections.push(this.section);
  }

  pushSymbol(tok) {
    if (isOpening(tok)) {
      this.parenDepth++;
    } else if (isClosing(tok)) {
      if (this.parenDepth > 0) this.parenDepth--;
    } else if (tok.text === ';') {
      this.ofOpeners = [];
    } else if (tok.text === ':') {
      this.typeFollows = this.section !== 'body';
    } else if (tok.text === '=') {
      // `Name =` am Anfang einer Deklaration im type-Teil; `(A = ^B)` gehört nicht dazu.
      const before = this.prev(2);
      this.typeFollows =
        this.section === 'type' &&
        this.prev().kind === 'ident' &&
        (isSymbol(before, ';') || isKeyword(before, 'type'));
    }
  }

  pushKeyword(word) {
    switch (word) {
      case 'array':
      case 'case':
      case 'set':
      case 'file':
        this.ofOpeners.push(word);
        break;
      case 'of': {
        const opener = this.ofOpeners.pop();
        this.typeFollows = opener === 'array' || opener === 'file';
        break;
      }
      case 'record':
      case 'object':
        this.structDepth++;
        break;
      case 'end':
        if (this.structDepth > 0) this.structDepth--;
        break;
      case 'program':
      case 'unit':
      case 'interface':
      case 'implementation':
        this.enter('');
        break;
      case 'begin':
        this.enter('body');
        break;
      case 'type':
      case 'label':
      case 'uses':
        this.enter(word);
        break;
      case 'const':
      case 'var':
        // In Klammern ist es die Parameterart.
        if (this.parenDepth === 0) this.enter(word);
        break;
      default:
        if (ROUTINE_KEYWORDS.has(word) && this.parenDepth === 0 && this.structDepth === 0 && !this.isProcType()) {
          this.enter('routine');
        }
    }
  }

  /** Steht procedure/function hinter `=`, `:` oder `of`, also als prozeduraler Typ? */
  isProcType() {
    const prev = this.prev();
    return isSymbol(prev, '=') || isSymbol(prev, ':') || isKeyword(prev, 'of');
  }

  /** Neuer Abschnitt: Offene Klammern und Records aus unvollständigem Code zählen nicht weiter. */
  enter(section) {
    this.section = section;
    this.parenDepth = 0;
    this.structDepth = 0;
    this.ofOpeners = [];
  }
}

/** Index der öffnenden Klammer zur schließenden an `i` (oder -1). */
function matchingOpen(code, i) {
  let depth = 0;
  for (; i >= 0; i--) {
    if (isClosing(code[i])) depth++;
    else if (isOpening(code[i]) && --depth === 0) return i;
  }
  return -1;
}

/** Index des Tokens vor der Kette (`A`, `P^`, `L[I]^`, `TFigur(X)`, `A.B`), die vor dem Punkt an `dot` endet. */
function beforeChain(code, dot) {
  let k = dot;
  while (isSymbol(code[k], '.')) {
    k--;
    while (isSymbol(code[k], '^') || isClosing(code[k])) {
      k = isClosing(code[k]) ? matchingOpen(code, k) - 1 : k - 1;
    }
    if (code[k] && code[k].kind === 'ident') k--;
  }
  return k;
}

/**
 * Trägt bei Bezeichnern die Rolle ein. Der Lexer kennt keine Typen. Als Methode gilt ein Name
 * - im Kopf (`procedure TFigur.Zeige`) und in der Deklaration im Objekttyp,
 * - hinter `inherited`,
 * - als zweites Argument von New und Dispose,
 * - hinter einem Punkt, wenn `(` folgt, wenn der Ausdruck eine ganze Anweisung ist (`K.Zeige;`)
 *   oder wenn der Quelltext eine Methode dieses Namens deklariert (`X := K.Flaeche`).
 */
function assignRoles({ code, sections }) {
  const units = new Set(['system']);
  const methods = new Set();

  // 1. Deklarationen
  let structDepth = 0;
  for (let i = 0; i < code.length; i++) {
    const tok = code[i];
    if (tok.kind === 'keyword') {
      if (tok.lower === 'record' || tok.lower === 'object') structDepth++;
      else if (tok.lower === 'end') structDepth = Math.max(0, structDepth - 1);
      else if (tok.lower === 'begin') structDepth = 0;
      continue;
    }
    if (tok.kind !== 'ident') continue;
    if (sections[i] === 'uses') units.add(tok.lower);
    const prev = code[i - 1];
    if (!prev || prev.kind !== 'keyword' || !ROUTINE_KEYWORDS.has(prev.lower)) continue;
    let name = tok;
    if (isSymbol(code[i + 1], '.') && code[i + 2] && code[i + 2].kind === 'ident') {
      tok.role = 'type';
      name = code[i + 2];
    }
    if (name !== tok || structDepth > 0) {
      name.role = 'method';
      methods.add(name.lower);
    } else {
      name.role = 'function';
    }
  }

  // 2. Aufrufe
  for (let i = 0; i < code.length; i++) {
    const tok = code[i];
    if (tok.kind !== 'ident' || tok.role || sections[i] !== 'body') continue;
    const prev = code[i - 1];
    const next = code[i + 1];

    if (isKeyword(prev, 'inherited')) {
      tok.role = 'method';
    } else if (isSymbol(prev, '.')) {
      if (isSymbol(next, ':=')) continue;
      const before = beforeChain(code, i - 1);
      const start = code[before];
      const isStmt =
        (isSymbol(next, ';') || (next && next.kind === 'keyword' && STMT_END_KEYWORDS.has(next.lower))) &&
        (isSymbol(start, ';') ||
          isSymbol(start, ':') ||
          (start && start.kind === 'keyword' && STMT_START_KEYWORDS.has(start.lower)));
      if (isSymbol(next, '(') || isStmt || methods.has(tok.lower)) {
        // `Crt.ClrScr`: Vor dem Punkt steht nur der Name einer Unit.
        const inUnit = before === i - 3 && units.has(code[i - 2].lower);
        tok.role = inUnit ? 'function' : 'method';
      }
    } else if ((tok.lower === 'new' || tok.lower === 'dispose') && isSymbol(next, '(')) {
      let depth = 0;
      for (let j = i + 1; j < code.length && !isSymbol(code[j], ';'); j++) {
        if (isOpening(code[j])) depth++;
        else if (isClosing(code[j]) && --depth === 0) break;
        else if (depth === 1 && isSymbol(code[j], ',')) {
          if (code[j + 1] && code[j + 1].kind === 'ident') code[j + 1].role = 'method';
          break;
        }
      }
    }
  }
}

/**
 * Zerlegt TPWA-Pascal-Quelltext in eine flache Token-Liste mit Zeilen-/Spaltenangaben.
 * Kommentare ({ ... }, (* ... *)) und Direktiven ({$...}, (*$...*)) bleiben als eigene
 * Tokens erhalten, damit sowohl Code-Folding als auch der Formatierer sie sauber verarbeiten.
 *
 * `role` steht nur bei Bezeichnern, deren Rolle der Lexer erkennt (siehe assignRoles).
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
 *   role?: 'method'|'function'|'type',
 * }>}
 */
export function tokenize(text) {
  const tokens = [];
  const len = text.length;
  let i = 0;
  let line = 0;
  let col = 0;

  const context = new Context();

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

  // Gleiche Regel wie ctrlCharAhead in compiler/internal/lexer/lexer.go.
  function isControlCharHere() {
    if (i + 1 >= len || !isControlCharTarget(text[i + 1])) return false;
    // Wenn danach noch Bezeichnerzeichen folgen (z. B. ^Char, ^TFigur), ist es ein Zeigertyp.
    if (i + 2 < len && isIdentPart(text[i + 2])) return false;
    return context.controlCharAllowed();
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
      context.push(tok);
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

    // Steuerzeichen ^M (nicht im Typkontext und nicht hinter einem Operanden)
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

  assignRoles(context);
  return tokens;
}
