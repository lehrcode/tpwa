program Pfade;
{ WinDos: FileSplit (Rueckgabe, nil-Ziele, Platzhalter, letzter Punkt wie
  Dos.FSplit), FileExpand relativ zum aktuellen Verzeichnis und FileSearch
  ueber eine Liste von Verzeichnissen. Pfade werden ohne das aktuelle
  Verzeichnis und mit / ausgegeben, damit die Ausgabe auf allen Zielen
  gleich ist. }
uses WinDos, Strings;
var
  D: array[0..fsDirectory] of Char;
  N: array[0..fsFileName] of Char;
  E: array[0..fsExtension] of Char;
  B: array[0..fsPathName] of Char;
  Cur: array[0..fsPathName] of Char;
  F: Text;

procedure Teile(P: PChar);
var
  R: Word;
begin
  StrCopy(D, '#'); StrCopy(N, '#'); StrCopy(E, '#');
  R := FileSplit(P, D, N, E);
  WriteLn('[', P, '] ', R, ' [', D, '] [', N, '] [', E, ']')
end;

{ S ohne das aktuelle Verzeichnis, \ als / }
function Slash(S: PChar): string;
var
  T: string;
  I: Integer;
begin
  T := StrPas(S);
  for I := 1 to Length(T) do
    if T[I] = '\' then
      T[I] := '/';
  Slash := T
end;

function Rel(S: PChar): string;
var
  T, C: string;
begin
  T := Slash(S);
  C := Slash(Cur);
  if Copy(T, 1, Length(C)) = C then
    T := Copy(T, Length(C) + 1, 255);
  Rel := T
end;

procedure Voll(P: PChar);
begin
  StrCopy(B, '#');
  WriteLn('FileExpand [', P, '] [', Rel(FileExpand(B, P)), ']')
end;

procedure Suche(Name, List: PChar);
var
  P: PChar;
begin
  StrCopy(B, '#');
  P := FileSearch(B, Name, List);
  WriteLn('FileSearch [', Name, '] [', List, '] [', Rel(B), '] ', P = @B)
end;

begin
  Teile('C:\TP\BIN\TPC.EXE');
  Teile('tpc.exe');
  Teile('tpc');
  Teile('.exe');
  Teile('a.b.c');
  Teile('dir\');
  Teile('\');
  Teile('');
  Teile('*.PAS');
  Teile('a?c.txt');
  Teile('abc.t*');
  Teile('di*r\abc.txt');
  Teile('.');
  Teile('dir\.profile');
  Teile('a.');
  Teile('ABCDEFGHIJ.PASCAL');
  Teile('d/e/f.g');
  Teile('dir.d\name');
  StrCopy(N, '#');
  WriteLn('nil ', FileSplit('C:\TP\TPC.EXE', nil, N, nil), ' [', N, '] ', FileSplit('*.*', nil, nil, nil));

  MkDir('sub');
  MkDir('s2');
  Assign(F, 'sub/datei.txt'); Rewrite(F); Close(F);
  Assign(F, 's2/andere.txt'); Rewrite(F); Close(F);
  Assign(F, 'hier.txt'); Rewrite(F); Close(F);
  GetCurDir(Cur, 0);
  if (StrLen(Cur) > 0) and (Cur[StrLen(Cur) - 1] <> '/') and (Cur[StrLen(Cur) - 1] <> '\') then
    StrCat(Cur, '/');
  Voll('abc');
  Voll('sub\..\x.txt');
  Voll('.\.\q');
  Voll('sub/datei.txt');
  Voll('sub\a\..\b');
  WriteLn('Ergebnis ist Dest: ', FileExpand(B, 'x') = @B);
  Suche('datei.txt', 'sub');
  Suche('datei.txt', 'fehlt;sub');
  Suche('andere.txt', 'sub;s2');
  Suche('andere.txt', ';;s2/');
  Suche('hier.txt', 'sub');
  Suche('fehlt.txt', 'sub;s2');
  Suche('datei.txt', '');
  Suche('sub', '');
  Suche('', 'sub')
end.
