// Schreibt die eingebauten Bezeichner aus src/builtins.js in die Grammatik (`npm run grammar`).
// VS Code liest Grammatiken nur als statisches JSON, sie können nichts importieren.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { BUILTINS } from '../src/builtins.js';

const GRAMMAR = path.join(import.meta.dirname, '..', 'syntaxes', 'tpwa-pascal.tmLanguage.json');

// Art in BUILTINS -> Regel der Grammatik
const RULES = {
  type: 'types',
  constant: 'constants',
  special: 'special',
  routine: 'builtin-functions',
  variable: 'builtin-variables',
};

/**
 * Ersetzt nur die Muster der fünf Regeln; der übrige Text behält seine Formatierung.
 *
 * @param {string} json Text der Grammatik
 * @returns {string}
 */
export function withBuiltins(json) {
  for (const [kind, rule] of Object.entries(RULES)) {
    const names = BUILTINS[kind].map((name) => name.toLowerCase()).join('|');
    const re = new RegExp(`("${rule}": \\{\\s*"name": "[^"]*",\\s*"match": )"[^"]*"`);
    if (!re.test(json)) throw new Error(`Regel ${rule} nicht gefunden`);
    json = json.replace(re, (_, head) => head + JSON.stringify(`(?i)\\b(${names})\\b`));
  }
  return json;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  fs.writeFileSync(GRAMMAR, withBuiltins(fs.readFileSync(GRAMMAR, 'utf8')));
}
