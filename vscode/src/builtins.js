/**
 * Eingebaute Bezeichner von TPWA: Units System (ohne `uses` sichtbar), Crt, Dos, WinDos, Strings
 * und WideStrUtils. Einzige Quelle dieser Namen: `npm run grammar` schreibt sie in die Grammatik
 * der Extension, im Browser lässt sich das Modul direkt laden. Die Konstanten von Crt, Dos und
 * WinDos (`Red`, `Archive`, `faArchive`, …) fehlen absichtlich: Die Grammatik kennt die `uses`-Klausel nicht und
 * würde sonst gleichnamige eigene Bezeichner einfärben. Auch die Unit Windows fehlt.
 */
export const BUILTINS = {
  type: [
    // System; `string` ist zugleich reserviertes Wort
    'Boolean', 'LongBool', 'Char', 'WideChar', 'ShortInt', 'Byte', 'SmallInt', 'Integer', 'LongInt', 'Int64',
    'Word', 'LongWord', 'Cardinal', 'QWord', 'Real', 'Single', 'Double', 'Extended', 'Comp',
    'Pointer', 'PChar', 'PWideChar', 'Text', 'OpenString', 'string',
    // Dos
    'PathStr', 'DirStr', 'NameStr', 'ExtStr', 'DateTime', 'SearchRec', 'FileRec', 'TextRec', 'TextBuf',
    // WinDos
    'TDateTime', 'TSearchRec', 'TFileRec', 'TTextRec', 'TTextBuf', 'PTextBuf',
  ],
  constant: ['True', 'False', 'MaxInt', 'MaxLongInt', 'Pi'],
  // Bezeichner, die die Extension wie Schlüsselwörter einfärbt
  special: ['Result', 'Self', 'Low', 'High', 'Break', 'Continue'],
  routine: [
    // System: Ein- und Ausgabe, Dateien
    'Write', 'WriteLn', 'Read', 'ReadLn', 'Assign', 'Reset', 'Rewrite', 'Append', 'Close', 'Erase', 'Rename',
    'Flush', 'Truncate', 'Seek', 'BlockRead', 'BlockWrite', 'SetTextBuf', 'Eof', 'Eoln', 'SeekEof', 'SeekEoln',
    'FilePos', 'FileSize', 'IOResult', 'ChDir', 'MkDir', 'RmDir', 'GetDir',
    // System: Speicher und Zeiger
    'New', 'Dispose', 'GetMem', 'FreeMem', 'Mark', 'Release', 'MemAvail', 'MaxAvail', 'Assigned', 'Ptr', 'Addr',
    'Ofs', 'Seg', 'SizeOf', 'TypeOf', 'Fail', 'FillChar', 'Move',
    // System: Ordinalwerte, Mengen, Arithmetik
    'Inc', 'Dec', 'Succ', 'Pred', 'Ord', 'Chr', 'Odd', 'Hi', 'Lo', 'Swap', 'Include', 'Exclude',
    'Abs', 'ArcTan', 'Cos', 'Sin', 'Exp', 'Ln', 'Sqrt', 'Sqr', 'Frac', 'Int', 'Trunc', 'Round', 'Random', 'Randomize',
    // System: Strings
    'Length', 'Copy', 'Concat', 'Pos', 'Delete', 'Insert', 'Str', 'Val', 'UpCase',
    'UTF8Length', 'UTF8Next', 'UTF8Index', 'UTF8Copy', 'StringToWideChar', 'WideCharToString',
    // System: Programmablauf
    'Halt', 'Exit', 'RunError', 'ParamCount', 'ParamStr',
    // Crt
    'ClrScr', 'ClrEol', 'GotoXY', 'InsLine', 'DelLine', 'TextColor', 'TextBackground', 'HighVideo', 'LowVideo',
    'NormVideo', 'Delay', 'ReadKey', 'KeyPressed', 'Sound', 'NoSound', 'TextMode',
    // Dos
    'GetDate', 'GetTime', 'PackTime', 'UnpackTime', 'GetFAttr', 'GetFTime', 'FindFirst', 'FindNext', 'FExpand',
    'FSplit', 'FSearch', 'GetEnv', 'EnvCount', 'EnvStr', 'DosVersion', 'Exec', 'DosExitCode', 'SwapVectors',
    'DiskFree', 'DiskSize',
    // WinDos (die übrigen Routinen heißen wie in Dos)
    'FileSearch', 'FileExpand', 'FileSplit', 'GetCurDir', 'SetCurDir', 'CreateDir', 'RemoveDir', 'GetArgCount',
    'GetArgStr', 'GetEnvVar',
    // Strings
    'StrLen', 'StrEnd', 'StrMove', 'StrCopy', 'StrECopy', 'StrLCopy', 'StrPCopy', 'StrCat', 'StrLCat', 'StrComp',
    'StrIComp', 'StrLComp', 'StrLIComp', 'StrScan', 'StrRScan', 'StrPos', 'StrUpper', 'StrLower', 'StrPas', 'StrNew',
    'StrDispose',
    // WideStrUtils
    'WStrLen', 'WStrEnd', 'WStrMove', 'WStrCopy', 'WStrECopy', 'WStrLCopy', 'WStrPCopy', 'WStrCat', 'WStrLCat',
    'WStrComp', 'WStrIComp', 'WStrLComp', 'WStrLIComp', 'WStrScan', 'WStrRScan', 'WStrPos', 'WStrUpper', 'WStrLower',
    'WStrPas', 'WStrNew', 'WStrDispose',
  ],
  variable: [
    // System
    'Input', 'Output', 'RandSeed', 'FileMode', 'ExitCode', 'ExitProc', 'ErrorAddr', 'HeapError', 'HInstance',
    // Crt
    'TextAttr', 'CheckBreak', 'CheckEof', 'DirectVideo', 'CheckSnow', 'LastMode',
    // Dos und WinDos
    'DosError',
  ],
};

const KINDS = new Map();
for (const [kind, names] of Object.entries(BUILTINS)) {
  for (const name of names) KINDS.set(name.toLowerCase(), kind);
}

/**
 * Art eines eingebauten Bezeichners, unabhängig von Groß- und Kleinschreibung.
 *
 * @param {string} name
 * @returns {'type'|'constant'|'special'|'routine'|'variable'|undefined}
 */
export function builtinKind(name) {
  return KINDS.get(name.toLowerCase());
}
