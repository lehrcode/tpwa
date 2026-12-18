// Aufgaben (Tasks) für den Compiler `pascal`: Typ `tpwa` mit Befehl, Ziel,
// Datei und weiteren Argumenten. Ohne Abhängigkeit von `vscode`, damit die
// Tests in Node laufen; extension.js meldet den Provider an.

/** Ziele des Compilers (`pascal -target`). */
export const TARGETS = ['wasip1', 'win32', 'win64', 'linux64', 'linux32'];

/** Befehle des Compilers, für die es Aufgaben gibt. */
export const COMMANDS = ['build', 'run', 'check'];

/**
 * Kommandozeile des Compilers für eine Aufgabe.
 * @param {{command: string, target?: string, file?: string, args?: string[]}} def
 * @param {string} defaultTarget Ziel aus `tpwa.target`, wenn die Aufgabe keines nennt
 * @param {string} activeFile Datei, wenn die Aufgabe keine nennt
 * @returns {string[]}
 */
export function taskArgs(def, defaultTarget, activeFile) {
  const target = def.target || defaultTarget || 'wasip1';
  const file = def.file || activeFile;
  const args = [def.command, '-target', target, file];
  if (def.command === 'run' && Array.isArray(def.args)) {
    args.push(...def.args);
  }
  return args;
}

/**
 * Name einer Aufgabe in der Liste von VS Code, etwa „run (linux64)“.
 * @param {{command: string, target?: string}} def
 * @param {string} defaultTarget
 */
export function taskName(def, defaultTarget) {
  return `${def.command} (${def.target || defaultTarget || 'wasip1'})`;
}

/**
 * Meldet, ob `pascal run` das Ziel auf diesem System ausführen kann:
 * wasip1 überall, linux64 nur unter Linux auf x86-64 (Etappe 56), linux32
 * unter Linux auf x86-64 (IA32-Emulation) und i386 (Etappe 57).
 * @param {string} target
 * @param {string} platform process.platform
 * @param {string} arch process.arch
 */
export function canRun(target, platform, arch) {
  if (target === 'wasip1' || target === 'wasi') return true;
  if (platform !== 'linux') return false;
  return target === 'linux64' ? arch === 'x64' : target === 'linux32' && (arch === 'x64' || arch === 'ia32');
}
