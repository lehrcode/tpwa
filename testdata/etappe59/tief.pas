program Tief;
{ Etappe 59: ein Baum aus Verzeichnissen mit je 100 Zeichen bis ueber
  1200 Byte Pfadlaenge, angelegt mit WinDos.CreateDir und SetCurDir; in
  der Tiefe Dateien und Verzeichnisse mit relativen Namen ueber die
  Routinen von System und Dos. Unter Windows weit ueber MAX_PATH, ohne
  Registry-Schalter. Ausgegeben werden Laengen ab dem Verzeichnis beim
  Start, damit die Ausgabe auf allen Zielen gleich ist. }
uses Dos, WinDos, Strings;
const
  Tiefe = 12;
var
  Start, B: array[0..fsPathName] of Char;
  StartLen: Integer;
  Name: array[0..100] of Char;
  F: Text;
  S: string;
  I, E: Integer;
  R: TSearchRec;
  D: SearchRec;
  T: LongInt;
  A: Word;

{ Laenge eines Pfads ab dem Verzeichnis beim Start }
function Rel(P: PChar): Integer;
begin
  Rel := StrLen(P) - StartLen
end;

function Aktuell: Integer;
begin
  GetCurDir(B, 0);
  Aktuell := Rel(B)
end;

begin
  GetCurDir(Start, 0);
  StartLen := StrLen(Start);
  if (Start[StartLen - 1] = '/') or (Start[StartLen - 1] = '\') then
    Dec(StartLen);
  for I := 0 to 99 do
    Name[I] := Chr(Ord('a') + I mod 26);
  Name[100] := #0;
  for I := 1 to Tiefe do
  begin
    CreateDir(Name);
    if DosError <> 0 then
      WriteLn('CreateDir ', I, ': ', DosError);
    SetCurDir(Name);
    if DosError <> 0 then
      WriteLn('SetCurDir ', I, ': ', DosError)
  end;
  WriteLn('Tiefe: ', Aktuell);
  {$I-}
  { Datei mit relativem Namen: schreiben, erweitern, lesen }
  Assign(F, 'datei.txt');
  Rewrite(F);
  WriteLn(F, 'eins');
  Close(F);
  E := IOResult;

  WriteLn('Rewrite: ', E);
  Append(F);
  WriteLn(F, 'zwei');
  Close(F);
  E := IOResult;

  WriteLn('Append: ', E);
  Reset(F);
  while not Eof(F) do
  begin
    ReadLn(F, S);
    WriteLn('gelesen: ', S)
  end;
  Close(F);
  E := IOResult;

  WriteLn('Reset: ', E);
  Rename(F, 'neu.txt');
  E := IOResult;

  WriteLn('Rename: ', E);
  GetFAttr(F, A);
  WriteLn('GetFAttr: ', Dos.DosError, ' ', A);
  Reset(F);
  GetFTime(F, T);
  WriteLn('GetFTime: ', Dos.DosError, ' ', T <> 0);
  Close(F);
  { Suche und Pfade in der Tiefe }
  WinDos.FindFirst('*.txt', faAnyFile, R);
  WriteLn('WinDos.FindFirst: ', WinDos.DosError, ' ', R.Name, ' ', R.Size);
  WinDos.FindNext(R);
  WriteLn('WinDos.FindNext: ', WinDos.DosError);
  Dos.FindFirst('*.*', AnyFile, D);
  while Dos.DosError = 0 do
  begin
    WriteLn('Dos.FindFirst: ', D.Name, ' ', D.Size);
    Dos.FindNext(D)
  end;
  FileExpand(B, 'neu.txt');
  WriteLn('FileExpand: ', Rel(B));
  FileExpand(B, '..\x/../neu.txt');
  WriteLn('FileExpand ..: ', Rel(B));
  WriteLn('FSearch: ', FSearch('neu.txt', 'nichtda;.'));
  WriteLn('FExpand (zu lang): [', FExpand('neu.txt'), '] ', Dos.DosError);
  { Verzeichnisse relativ mit den Routinen von System }
  MkDir('unter');
  E := IOResult;

  WriteLn('MkDir: ', E);
  ChDir('unter');
  E := IOResult;

  WriteLn('ChDir: ', E, ' ', Aktuell);
  GetDir(0, S);
  E := IOResult;
  WriteLn('GetDir (zu lang): [', S, '] ', E);
  ChDir('..');
  E := IOResult;

  WriteLn('ChDir ..: ', E, ' ', Aktuell);
  RmDir('unter');
  E := IOResult;

  WriteLn('RmDir: ', E);
  Erase(F);
  E := IOResult;

  WriteLn('Erase: ', E);
  Reset(F);
  E := IOResult;

  WriteLn('Reset (geloescht): ', E);
  {$I+}
  { zurueck und aufraeumen }
  for I := Tiefe downto 1 do
  begin
    SetCurDir('..');
    RemoveDir(Name);
    if DosError <> 0 then
      WriteLn('RemoveDir ', I, ': ', DosError)
  end;
  GetCurDir(B, 0);
  WriteLn('zurueck: ', StrComp(B, Start) = 0);
  GetDir(0, S);
  WriteLn('GetDir: ', S = StrPas(Start));
  { wieder ein kurzes Verzeichnis: relative Namen gelten dort }
  Assign(F, 'kurz.txt');
  Rewrite(F);
  Close(F);
  WriteLn('FExpand: ', Length(FExpand('kurz.txt')) - StartLen);
  Erase(F);
  FindFirst(Name, faAnyFile, R);
  WriteLn('weg: ', DosError)
end.
