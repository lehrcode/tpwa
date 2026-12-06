'use strict';

const { tokenize, ROUTINE_DIRECTIVES } = require('./lexer');

const SECTION_KEYWORDS = new Set(['type', 'const', 'var', 'uses', 'label']);
const ROUTINE_KEYWORDS = new Set(['procedure', 'function', 'constructor', 'destructor']);
const NO_BODY_DIRECTIVES = new Set(['forward', 'external', 'inline']);

/**
 * Prüft ab dem Token-Index `idx` einer Routine-Deklaration (`procedure`/`function`/
 * `constructor`/`destructor`), ob die Deklaration einen Rumpf (`begin ... end`)
 * bekommt oder per `forward`/`external`/`inline` ohne Rumpf endet.
 *
 * @param {Array} codeTokens Alle Code-Tokens (ohne Kommentare/Direktiven)
 * @param {number} idx Index des Routine-Schlüsselworts
 * @returns {boolean} true, wenn ein Rumpf erwartet wird
 */
function routineHasBody(codeTokens, idx) {
  let i = idx + 1;
  let parenDepth = 0;
  let bracketDepth = 0;

  // Bis zum abschließenden ';' der Signatur laufen
  while (i < codeTokens.length) {
    const tok = codeTokens[i];
    if (tok.kind === 'symbol') {
      if (tok.text === '(') parenDepth++;
      else if (tok.text === ')' && parenDepth > 0) parenDepth--;
      else if (tok.text === '[' || tok.text === '(.') bracketDepth++;
      else if ((tok.text === ']' || tok.text === '.)') && bracketDepth > 0) bracketDepth--;
      else if (tok.text === ';' && parenDepth === 0 && bracketDepth === 0) {
        i++;
        break;
      }
    }
    // Sicherheitsabbruch bei unvollständigem Code
    if (
      parenDepth === 0 &&
      bracketDepth === 0 &&
      tok.kind === 'keyword' &&
      (tok.lower === 'begin' || tok.lower === 'end' || tok.lower === 'implementation')
    ) {
      return tok.lower === 'begin';
    }
    i++;
  }

  // Direktiven nach dem ersten ';' prüfen (z. B. `stdcall; external 'kernel32' name 'Foo';` oder `forward;`)
  while (i < codeTokens.length) {
    const tok = codeTokens[i];
    if (tok.kind === 'keyword' && tok.lower === 'inline') {
      return false;
    }
    if (tok.kind !== 'ident' || !ROUTINE_DIRECTIVES.has(tok.lower)) {
      break;
    }
    const dir = tok.lower;
    if (NO_BODY_DIRECTIVES.has(dir)) {
      return false;
    }
    // Direktive plus eventuelle Argumente bis zum nächsten ';' überspringen
    i++;
    while (i < codeTokens.length) {
      if (codeTokens[i].kind === 'symbol' && codeTokens[i].text === ';') {
        i++;
        break;
      }
      i++;
    }
  }

  return true;
}

/**
 * Findet die letzte nicht-leere Zeile vor `beforeLine` (exklusiv), die noch zum
 * Abschnitt ab `startLine` gehört. Kommentare, die nach einer Leerzeile direkt vor
 * dem nächsten Block stehen (Doku-Kommentare), werden nicht mit eingeschlossen.
 *
 * @param {string[]} lines
 * @param {number} startLine
 * @param {number} beforeLine
 * @param {Map<number, Array>} tokensByLine
 * @returns {number}
 */
function findSectionEndLine(lines, startLine, beforeLine, tokensByLine) {
  let end = beforeLine - 1;
  while (end > startLine && lines[end].trim() === '') {
    end--;
  }

  // Prüfen, ob direkt vor beforeLine ein Kommentarblock liegt, dem eine Leerzeile
  // vorausgeht (typischer Doku-Kommentar für die nächste Prozedur/Sektion).
  let candidate = end;
  while (candidate > startLine) {
    const lineTokens = tokensByLine.get(candidate) || [];
    const hasOnlyCommentOrBlank =
      lines[candidate].trim() === '' ||
      (lineTokens.length > 0 && lineTokens.every((t) => t.kind === 'comment'));
    if (!hasOnlyCommentOrBlank) {
      break;
    }
    if (lines[candidate].trim() === '') {
      // Leerzeile vor dem Kommentar gefunden → Kommentar gehört zur nächsten Deklaration
      end = candidate - 1;
      while (end > startLine && lines[end].trim() === '') {
        end--;
      }
      break;
    }
    candidate--;
  }

  return end;
}

/**
 * Berechnet alle Folding-Bereiche für TPWA-Pascal-Quelltext.
 *
 * @param {string} text
 * @returns {Array<{ start: number, end: number, kind?: 'comment'|'region' }>}
 */
function computeFoldingRanges(text) {
  const lines = text.split(/\r\n|\r|\n/);
  const allTokens = tokenize(text);
  const rawRanges = [];

  // Tokens nach Zeilen gruppieren (für Abschnittsende-Erkennung)
  const tokensByLine = new Map();
  for (const tok of allTokens) {
    for (let ln = tok.line; ln <= tok.endLine; ln++) {
      let arr = tokensByLine.get(ln);
      if (!arr) {
        arr = [];
        tokensByLine.set(ln, arr);
      }
      arr.push(tok);
    }
  }

  // 1. Mehrzeilige Kommentare und bedingte Compiler-Direktiven ({$IFDEF}...{$ELSE}...{$ENDIF})
  const condStack = [];
  const codeTokens = [];

  for (const tok of allTokens) {
    if (tok.kind === 'comment') {
      if (tok.endLine > tok.line) {
        rawRanges.push({ start: tok.line, end: tok.endLine, kind: 'comment' });
      }
      continue;
    }
    if (tok.kind === 'directive') {
      const name = tok.directive;
      if (name === 'IFDEF' || name === 'IFNDEF' || name === 'IFOPT') {
        condStack.push({ startLine: tok.line });
      } else if (name === 'ELSE') {
        if (condStack.length > 0) {
          const open = condStack.pop();
          const endLine = tok.line - 1;
          if (endLine > open.startLine) {
            rawRanges.push({ start: open.startLine, end: endLine, kind: 'region' });
          }
          condStack.push({ startLine: tok.line });
        }
      } else if (name === 'ENDIF') {
        if (condStack.length > 0) {
          const open = condStack.pop();
          const endLine = tok.line - 1;
          if (endLine > open.startLine) {
            rawRanges.push({ start: open.startLine, end: endLine, kind: 'region' });
          }
        }
      }
      continue;
    }
    codeTokens.push(tok);
  }

  // 2. Blöcke, Routinen und Abschnitte über den Code-Token-Strom
  const blockStack = []; // { kind: 'begin'|'record'|'object'|'case'|'repeat', startLine: number }
  const routineStack = []; // { startLine: number, blockDepth: number, hasBody: boolean }
  const sectionStack = []; // offene Deklarationsabschnitte (type/const/var/uses/label) je Routine-Ebene

  let inInterface = false;
  let interfaceStartLine = -1;
  let implementationStartLine = -1;
  let parenDepth = 0;
  let bracketDepth = 0;

  function closeOpenSection(beforeLine) {
    while (sectionStack.length > 0 && sectionStack[sectionStack.length - 1].routineDepth === routineStack.length) {
      const sec = sectionStack.pop();
      const endLine = findSectionEndLine(lines, sec.startLine, beforeLine, tokensByLine);
      if (endLine > sec.startLine) {
        rawRanges.push({ start: sec.startLine, end: endLine });
      }
    }
  }

  for (let i = 0; i < codeTokens.length; i++) {
    const tok = codeTokens[i];
    const prev = i > 0 ? codeTokens[i - 1] : null;
    const next = i + 1 < codeTokens.length ? codeTokens[i + 1] : null;

    if (tok.kind === 'symbol') {
      if (tok.text === '(') parenDepth++;
      else if (tok.text === ')' && parenDepth > 0) parenDepth--;
      else if (tok.text === '[' || tok.text === '(.') bracketDepth++;
      else if ((tok.text === ']' || tok.text === '.)') && bracketDepth > 0) bracketDepth--;
      continue;
    }

    // Kontextabhängiger exports-Abschnitt auf oberster Ebene einer library
    if (
      tok.kind === 'ident' &&
      tok.lower === 'exports' &&
      blockStack.length === 0 &&
      routineStack.length === 0 &&
      parenDepth === 0 &&
      bracketDepth === 0 &&
      next &&
      next.kind === 'ident'
    ) {
      closeOpenSection(tok.line);
      sectionStack.push({ kind: 'exports', startLine: tok.line, routineDepth: routineStack.length });
      continue;
    }

    if (tok.kind !== 'keyword') continue;

    const kw = tok.lower;
    const topBlock = blockStack.length > 0 ? blockStack[blockStack.length - 1] : null;
    const inRecordOrObject = topBlock && (topBlock.kind === 'record' || topBlock.kind === 'object');

    // Unit-Abschnitte: interface / implementation
    if (kw === 'interface' && blockStack.length === 0 && parenDepth === 0) {
      closeOpenSection(tok.line);
      inInterface = true;
      interfaceStartLine = tok.line;
      continue;
    }

    if (kw === 'implementation' && blockStack.length === 0 && parenDepth === 0) {
      closeOpenSection(tok.line);
      if (interfaceStartLine >= 0) {
        const endLine = findSectionEndLine(lines, interfaceStartLine, tok.line, tokensByLine);
        if (endLine > interfaceStartLine) {
          rawRanges.push({ start: interfaceStartLine, end: endLine });
        }
        interfaceStartLine = -1;
      }
      inInterface = false;
      implementationStartLine = tok.line;
      continue;
    }

    // Deklarationsabschnitte: type, const, var, uses, label (nicht in Parameterlisten oder Blöcken)
    if (
      SECTION_KEYWORDS.has(kw) &&
      blockStack.length === 0 &&
      parenDepth === 0 &&
      bracketDepth === 0
    ) {
      closeOpenSection(tok.line);
      sectionStack.push({ kind: kw, startLine: tok.line, routineDepth: routineStack.length });
      continue;
    }

    // Routinen: procedure, function, constructor, destructor
    if (
      ROUTINE_KEYWORDS.has(kw) &&
      !inRecordOrObject &&
      parenDepth === 0 &&
      bracketDepth === 0 &&
      blockStack.length === 0
    ) {
      // Prozedurale Typen ausschließen: `TProc = procedure(...)`, `P: procedure;`, `array of procedure`
      const isProcType =
        prev &&
        ((prev.kind === 'symbol' && (prev.text === '=' || prev.text === ':')) ||
          (prev.kind === 'keyword' && prev.lower === 'of'));

      if (!isProcType) {
        closeOpenSection(tok.line);
        if (!inInterface && routineHasBody(codeTokens, i)) {
          routineStack.push({
            startLine: tok.line,
            blockDepth: blockStack.length,
            hasBody: false,
          });
        }
      }
      continue;
    }

    // Blocköffner
    if (kw === 'begin') {
      if (blockStack.length === 0) {
        closeOpenSection(tok.line);
        if (routineStack.length > 0) {
          const topRoutine = routineStack[routineStack.length - 1];
          if (!topRoutine.hasBody && topRoutine.blockDepth === blockStack.length) {
            topRoutine.hasBody = true;
          }
        }
      }
      blockStack.push({ kind: 'begin', startLine: tok.line });
      continue;
    }

    if (kw === 'record') {
      blockStack.push({ kind: 'record', startLine: tok.line });
      continue;
    }

    if (kw === 'object') {
      blockStack.push({ kind: 'object', startLine: tok.line });
      continue;
    }

    if (kw === 'case') {
      // Varianten-Teil `case Tag: Byte of` innerhalb eines `record` hat kein eigenes `end`!
      if (!topBlock || topBlock.kind !== 'record') {
        blockStack.push({ kind: 'case', startLine: tok.line });
      }
      continue;
    }

    if (kw === 'repeat') {
      blockStack.push({ kind: 'repeat', startLine: tok.line });
      continue;
    }

    // Blockende: until
    if (kw === 'until') {
      for (let s = blockStack.length - 1; s >= 0; s--) {
        if (blockStack[s].kind === 'repeat') {
          const open = blockStack.splice(s, 1)[0];
          const endLine = tok.line - 1;
          if (endLine > open.startLine) {
            rawRanges.push({ start: open.startLine, end: endLine });
          }
          break;
        }
      }
      continue;
    }

    // Blockende: end
    if (kw === 'end') {
      // Abschließendes `end.` einer Unit (ohne eigenen `begin`-Block)
      const isUnitEnd = blockStack.length === 0 && next && next.kind === 'symbol' && next.text === '.';
      if (isUnitEnd) {
        closeOpenSection(tok.line);
        if (implementationStartLine >= 0) {
          const endLine = findSectionEndLine(lines, implementationStartLine, tok.line, tokensByLine);
          if (endLine > implementationStartLine) {
            rawRanges.push({ start: implementationStartLine, end: endLine });
          }
          implementationStartLine = -1;
        }
        continue;
      }

      // Passenden offenen Block schließen (repeat wird nicht durch end geschlossen)
      let popped = null;
      for (let s = blockStack.length - 1; s >= 0; s--) {
        if (blockStack[s].kind !== 'repeat') {
          popped = blockStack.splice(s, 1)[0];
          break;
        }
      }

      if (popped) {
        const endLine = tok.line - 1;
        if (endLine > popped.startLine) {
          rawRanges.push({ start: popped.startLine, end: endLine });
        }

        // Gehört dieses `end` zum Hauptblock der obersten Routine?
        if (popped.kind === 'begin' && routineStack.length > 0) {
          const topRoutine = routineStack[routineStack.length - 1];
          if (topRoutine.hasBody && blockStack.length === topRoutine.blockDepth) {
            routineStack.pop();
            if (tok.line > topRoutine.startLine) {
              rawRanges.push({ start: topRoutine.startLine, end: tok.line });
            }
          }
        }

        // Abschließendes `end.` eines Unit-Init-Blocks schließt auch `implementation`
        if (
          blockStack.length === 0 &&
          implementationStartLine >= 0 &&
          next &&
          next.kind === 'symbol' &&
          next.text === '.'
        ) {
          const implEnd = tok.line - 1;
          if (implEnd > implementationStartLine) {
            rawRanges.push({ start: implementationStartLine, end: implEnd });
          }
          implementationStartLine = -1;
        }
      }
    }
  }

  // Deduplizieren pro Startzeile (bei gleicher Startzeile größeren Bereich behalten)
  const byStart = new Map();
  for (const r of rawRanges) {
    if (r.end <= r.start) continue;
    const prev = byStart.get(r.start);
    if (!prev || r.end > prev.end) {
      byStart.set(r.start, r);
    }
  }

  return Array.from(byStart.values()).sort((a, b) => a.start - b.start);
}

module.exports = {
  computeFoldingRanges,
  routineHasBody,
};
