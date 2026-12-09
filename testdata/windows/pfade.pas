program Pfade;
{ Nur Windows (Etappe 25): native Pfade. Relativ zum aktuellen Verzeichnis,
  "/" und "\" gelten beide, "/" am Anfang ist die Wurzel des Laufwerks. }
uses Dos;
var
  Start, D: string;
  E: Integer;
  F: Text;
  S: string;
  Info: SearchRec;

function EndsWith(const S, T: string): Boolean;
begin
  EndsWith := Copy(S, Length(S) - Length(T) + 1, Length(T)) = T
end;

begin
  GetDir(0, Start);
  {$I-}
  MkDir('a');
  MkDir('a/b');
  E := IOResult;
  WriteLn('MkDir: ', E);
  ChDir('a\b');
  E := IOResult;
  GetDir(0, D);
  WriteLn('ChDir: ', E, ' ', D = Start + '\a\b');
  Assign(F, 'datei.txt');
  Rewrite(F);
  WriteLn(F, 'Hallo aus a\b, äöü');
  Close(F);
  ChDir('..\..');
  GetDir(0, D);
  WriteLn('zurueck: ', D = Start);
  Assign(F, 'a/b/datei.txt');
  Reset(F);
  ReadLn(F, S);
  Close(F);
  WriteLn(S, ' ', IOResult);
  WriteLn('FExpand: ', FExpand('a/b/datei.txt') = Start + '\a\b\datei.txt', ' ',
    FExpand('x\..\a') = Start + '\a', ' ', EndsWith(FExpand('/x/y'), '\x\y'),
    ' ', Copy(FExpand('/x'), 1, 3) = Copy(Start, 1, 3));
  FindFirst('a\b\*.txt', AnyFile, Info);
  WriteLn('FindFirst: ', DosError, ' ', Info.Name, ' ', Info.Size);
  ChDir('fehlt');
  E := IOResult;
  WriteLn('ChDir fehlt: ', E);
  RmDir('a');
  E := IOResult;
  WriteLn('RmDir nicht leer: ', E);
  Assign(F, 'a/b/datei.txt');
  Rename(F, 'a/umbenannt.txt');
  E := IOResult;
  WriteLn('Rename: ', E);
  Erase(F);
  E := IOResult;
  WriteLn('Erase: ', E);
  RmDir('a\b');
  RmDir('a');
  E := IOResult;
  WriteLn('RmDir: ', E);
  Assign(F, 'a/umbenannt.txt');
  Reset(F);
  E := IOResult;
  WriteLn('weg: ', E)
end.
