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

/**
 * Gültigkeitsbereiche von Routinen. Eine lokale Variable oder ein Parameter verdeckt die
 * gleichnamige Routine. Je Name liegt ein Stapel vor, damit die Suche nicht von der
 * Verschachtelungstiefe abhängt.
 */
class Scopes {
  constructor() {
    this.bindings = new Map(); // Name -> ['routine'|'other', ...], innerste Deklaration zuletzt
    this.frames = [{ names: [], inMethod: false }];
  }

  get inMethod() {
    return this.frames[this.frames.length - 1].inMethod;
  }

  open(isMethod) {
    this.frames.push({ names: [], inMethod: isMethod || this.inMethod });
  }

  close() {
    if (this.frames.length === 1) return;
    for (const name of this.frames.pop().names) this.bindings.get(name).pop();
  }

  closeAll() {
    while (this.frames.length > 1) this.close();
  }

  declare(name, kind) {
    const stack = this.bindings.get(name);
    if (stack) stack.push(kind);
    else this.bindings.set(name, [kind]);
    this.frames[this.frames.length - 1].names.push(name);
  }

  lookup(name) {
    const stack = this.bindings.get(name);
    return stack && stack[stack.length - 1];
  }
}

/** Trägt die Rollen in Routinenköpfen ein und sammelt Namen, die im ganzen Quelltext zählen. */
function assignDeclarationRoles({ code, sections }) {
  const units = new Set(['system']);
  const methods = new Set();
  const fields = new Set();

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
    if (!prev || prev.kind !== 'keyword' || !ROUTINE_KEYWORDS.has(prev.lower)) {
      if (structDepth > 0 && (isSymbol(code[i + 1], ':') || isSymbol(code[i + 1], ','))) fields.add(tok.lower);
      continue;
    }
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
  return { units, methods, fields };
}

/**
 * Trägt bei Bezeichnern die Rolle ein. Der Lexer kennt keine Typen.
 *
 * Als Methode gilt ein Name
 * - im Kopf (`procedure TFigur.Zeige`) und in der Deklaration im Objekttyp,
 * - hinter `inherited`,
 * - als zweites Argument von New und Dispose,
 * - hinter einem Punkt, wenn `(` folgt, wenn der Ausdruck eine ganze Anweisung ist (`K.Zeige;`)
 *   oder wenn der Quelltext eine Methode dieses Namens deklariert (`X := K.Flaeche`),
 * - ohne Punkt im Rumpf einer Methode, wenn der Quelltext eine Methode, aber kein Feld dieses
 *   Namens deklariert.
 *
 * Als Routine gilt ein Name im Kopf (`procedure Hallo`) und überall, wo er diese Routine nach den
 * Gültigkeitsbereichen meint. Die Zuweisung an den Funktionsnamen ist kein Aufruf.
 *
 * Die Laufzeit ist linear: Jedes Token wird einmal betrachtet, nichts läuft rückwärts.
 */
function assignRoles(context) {
  const { code, sections } = context;
  const { units, methods, fields } = assignDeclarationRoles(context);
  const scopes = new Scopes();

  // Index des Tokens vor dem Operanden (`A`, `P^`, `L[I]^`, `TFigur(X)`, `A.B`), der an dieser Stelle endet.
  const before = new Array(code.length);
  let parens = []; // { index, allocation }: offene Klammern; allocation bei New( und Dispose(
  let structDepth = 0;
  let blockDepth = 0;
  let inInterface = false;
  let headerOpen = false; // Routinenkopf gelesen, Rumpf oder Direktive steht noch aus

  function keyword(tok, i) {
    const section = sections[i];
    switch (tok.lower) {
      case 'interface':
      case 'implementation':
        inInterface = tok.lower === 'interface';
        scopes.closeAll();
        break;
      case 'record':
      case 'object':
        structDepth++;
        break;
      case 'begin':
        blockDepth++;
        structDepth = 0;
        parens = [];
        headerOpen = false;
        break;
      case 'case':
        if (section === 'body') blockDepth++;
        break;
      case 'end':
        if (section !== 'body') {
          if (structDepth > 0) structDepth--;
        } else if (blockDepth > 0 && --blockDepth === 0) {
          scopes.close();
        }
        break;
      case 'inline':
        bodyless(i);
        break;
      default: {
        const name = code[i + 1];
        if (section !== 'routine' || !ROUTINE_KEYWORDS.has(tok.lower) || !name || !name.role) break;
        if (blockDepth > 0) {
          // Der vorige Rumpf ist unvollständig.
          blockDepth = 0;
          scopes.closeAll();
        }
        structDepth = 0;
        parens = [];
        if (name.role === 'function') scopes.declare(name.lower, 'routine');
        if (!inInterface) {
          scopes.open(name.role !== 'function');
          headerOpen = true;
        }
      }
    }
  }

  /** `forward`, `external` oder `inline` hinter dem Kopf: Die Routine hat hier keinen Rumpf. */
  function bodyless(i) {
    if (headerOpen && sections[i] === 'routine' && parens.length === 0 && isSymbol(code[i - 1], ';')) {
      headerOpen = false;
      scopes.close();
    }
  }

  function declaresName(i) {
    const prev = code[i - 1];
    const first = isSymbol(prev, ';') || isSymbol(prev, ',');
    switch (sections[i]) {
      case 'routine': // Parameter
        return (
          !inInterface &&
          parens.length > 0 &&
          (first || isSymbol(prev, '(') || isKeyword(prev, 'var') || isKeyword(prev, 'const'))
        );
      case 'type':
      case 'const':
      case 'var':
        return parens.length === 0 && structDepth === 0 && (first || isKeyword(prev, sections[i]));
      default:
        return false;
    }
  }

  function callRole(tok, i) {
    const prev = code[i - 1];
    const next = code[i + 1];
    if (isKeyword(prev, 'inherited')) return 'method';
    if (isSymbol(next, ':=')) return undefined;

    if (!isSymbol(prev, '.')) {
      const kind = scopes.lookup(tok.lower);
      if (kind === 'routine') return 'function';
      return !kind && scopes.inMethod && methods.has(tok.lower) && !fields.has(tok.lower) ? 'method' : undefined;
    }

    const start = code[before[i]];
    const isStmt =
      (isSymbol(next, ';') || (next && next.kind === 'keyword' && STMT_END_KEYWORDS.has(next.lower))) &&
      (isSymbol(start, ';') ||
        isSymbol(start, ':') ||
        (start && start.kind === 'keyword' && STMT_START_KEYWORDS.has(start.lower)));
    if (!isSymbol(next, '(') && !isStmt && !methods.has(tok.lower)) return undefined;
    // `Crt.ClrScr`: Vor dem Punkt steht nur der Name einer Unit.
    return before[i] === i - 3 && units.has(code[i - 2].lower) ? 'function' : 'method';
  }

  for (let i = 0; i < code.length; i++) {
    const tok = code[i];
    const prev = code[i - 1];

    if (tok.kind === 'keyword') {
      keyword(tok, i);
    } else if (tok.kind === 'ident') {
      before[i] = isSymbol(prev, '.') && before[i - 2] !== undefined ? before[i - 2] : i - 1;
      if (tok.lower === 'forward' || tok.lower === 'external') bodyless(i);
      if (tok.role) continue;
      if (sections[i] === 'body') {
        const role = callRole(tok, i);
        if (role) tok.role = role;
      } else if (declaresName(i)) {
        scopes.declare(tok.lower, 'other');
      }
    } else if (isSymbol(tok, '^')) {
      before[i] = before[i - 1];
    } else if (isOpening(tok)) {
      const allocation =
        sections[i] === 'body' && prev && prev.kind === 'ident' && (prev.lower === 'new' || prev.lower === 'dispose');
      parens.push({ index: i, allocation });
    } else if (isClosing(tok)) {
      const open = parens.pop();
      if (open) before[i] = before[open.index - 1] !== undefined ? before[open.index - 1] : open.index - 1;
    } else if (isSymbol(tok, ',') && parens.length > 0 && parens[parens.length - 1].allocation) {
      // `New(P, Init(…))`
      parens[parens.length - 1].allocation = false;
      if (code[i + 1] && code[i + 1].kind === 'ident') code[i + 1].role = 'method';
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
