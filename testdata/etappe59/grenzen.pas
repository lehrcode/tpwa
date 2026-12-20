program Grenzen;
{ Etappe 59: Grenzen der langen Pfade. Ein Pfad hat hoechstens 4095 Byte
  (auch erst nach dem Aufloesen gegen das aktuelle Verzeichnis), sonst
  Fehler 3; Ergebnisse, die nicht in einen string passen, sind leer mit
  Fehler 3 statt gekuerzt. Ausgegeben werden Laengen, damit die Ausgabe
  auf allen Zielen gleich ist. }
uses Dos, WinDos, Strings;
const
  Tiefe = 39;   { 39 Verzeichnisse mit 100 Zeichen: 3939 Byte }
var
  Start, B, D, N, X: array[0..fsPathName] of Char;
  Pre, I, E: Integer;
  Name: array[0..100] of Char;
  P: PChar;
  F: Text;
  S, Lang: string;
  R: TSearchRec;
  W: Word;

{ P mit L Zeichen: Teile aus neun Buchstaben und "/" }
procedure Fuelle(L: Integer);
var
  I: Integer;
begin
  for I := 0 to L - 1 do
    if I mod 10 = 9 then
      P[I] := '/'
    else
      P[I] := Chr(Ord('a') + I mod 10);
  P[L] := #0
end;

begin
  GetCurDir(Start, 0);
  Pre := StrLen(Start);
  if (Start[Pre - 1] <> '/') and (Start[Pre - 1] <> '\') then
    Inc(Pre);
  GetMem(P, 5000);
  { FileExpand: 4095 Byte gehen, 4096 nicht }
  Fuelle(4095 - Pre);
  DosError := 0;
  FileExpand(B, P);
  WriteLn('FileExpand 4095: ', DosError, ' ', StrLen(B));
  Fuelle(4096 - Pre);
  FileExpand(B, P);
  WriteLn('FileExpand 4096: ', DosError, ' ', StrLen(B));
  Fuelle(4096);
  SetCurDir(P);
  WriteLn('SetCurDir 4096: ', DosError);
  CreateDir(P);
  WriteLn('CreateDir 4096: ', DosError);
  FindFirst(P, faAnyFile, R);
  WriteLn('FindFirst 4096: ', DosError);
  { FileSplit mit langen Teilen }
  Fuelle(4000);
  P[3999] := '/';
  for I := 4000 to 4699 do
    P[I] := 'n';
  P[4700] := '.';
  for I := 4701 to 4760 do
    P[I] := 'e';
  P[4761] := #0;
  DosError := 0;
  W := FileSplit(P, D, N, X);
  WriteLn('FileSplit: ', W, ' ', DosError, ' ', StrLen(D), ' ', StrLen(N), ' ', StrLen(X));
  for I := 4700 to 4769 do
    P[I] := 'n';
  P[4770] := #0;
  W := FileSplit(P, D, N, X);
  WriteLn('FileSplit (Name zu lang): ', W, ' ', DosError, ' ', StrLen(D), ' ', StrLen(N), ' ', StrLen(X));
  { FSearch: Ergebnis ueber 255 Byte }
  FillChar(Lang, SizeOf(Lang), 'v');
  Lang[0] := #100;
  MkDir(Lang);
  ChDir(Lang);
  FillChar(S, SizeOf(S), 'w');
  S[0] := #200;
  Assign(F, S);
  Rewrite(F);
  Close(F);
  ChDir('..');
  Dos.DosError := 0;
  WriteLn('FSearch (nicht da): [', FSearch(S, 'nichtda'), '] ', Dos.DosError);
  WriteLn('FSearch (zu lang): [', FSearch(S, Lang), '] ', Dos.DosError);
  StrPCopy(B, Lang);
  StrCat(B, '/');
  StrPCopy(StrEnd(B), S);
  StrPCopy(D, S);
  StrPCopy(N, Lang);
  DosError := 0;
  FileSearch(X, D, N);
  WriteLn('FileSearch: ', DosError, ' ', StrComp(X, B) = 0);
  ChDir(Lang);
  Erase(F);
  ChDir('..');
  RmDir(Lang);
  { ein aktuelles Verzeichnis mit fast 4095 Byte }
  for I := 0 to 99 do
    Name[I] := Chr(Ord('a') + I mod 26);
  Name[100] := #0;
  for I := 1 to Tiefe do
  begin
    CreateDir(Name);
    SetCurDir(Name);
    if DosError <> 0 then
      WriteLn('SetCurDir ', I, ': ', DosError)
  end;
  GetCurDir(B, 0);
  WriteLn('Tiefe: ', StrLen(B) - Pre + 1);
  {$I-}
  Assign(F, 'kurz');
  Rewrite(F);
  E := IOResult;
  WriteLn('Rewrite kurz: ', E);
  Close(F);
  FillChar(S, SizeOf(S), 'x');
  S[0] := #250;
  Assign(F, S);
  Reset(F);
  E := IOResult;
  WriteLn('Reset (ueber 4095): ', E);
  Rewrite(F);
  E := IOResult;
  WriteLn('Rewrite (ueber 4095): ', E);
  MkDir(S);
  E := IOResult;
  WriteLn('MkDir (ueber 4095): ', E);
  ChDir(S);
  E := IOResult;
  WriteLn('ChDir (ueber 4095): ', E);
  GetDir(0, S);
  E := IOResult;
  WriteLn('GetDir: [', S, '] ', E);
  Dos.DosError := 0;
  WriteLn('FExpand: [', FExpand('kurz'), '] ', Dos.DosError);
  Assign(F, 'kurz');
  Erase(F);
  E := IOResult;
  WriteLn('Erase kurz: ', E);
  {$I+}
  for I := Tiefe downto 1 do
  begin
    SetCurDir('..');
    RemoveDir(Name);
    if DosError <> 0 then
      WriteLn('RemoveDir ', I, ': ', DosError)
  end;
  GetCurDir(B, 0);
  WriteLn('zurueck: ', StrComp(B, Start) = 0)
end.
