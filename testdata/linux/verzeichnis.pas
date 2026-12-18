program Verzeichnis;
{ Viele Einträge mit FindFirst/FindNext, ChDir und relative Pfade unter
  linux64; ChDir wechselt auch das Arbeitsverzeichnis des Prozesses
  (/proc/self/cwd). }
uses Dos;
const
  N = 500;
var
  F: Text;
  S: SearchRec;
  I, Anzahl, Dirs: Integer;
  Summe: LongInt;
  Gesehen: array[1..N] of Boolean;
  Zeile, Start, D: string;
  Code: Integer;

function Ende(const S: string; K: Integer): string;
begin
  Ende := Copy(S, Length(S) - K + 1, K)
end;

begin
  MkDir('viele');
  for I := 1 to N do
  begin
    Str(I, Zeile);
    Assign(F, 'viele/datei_mit_langem_namen_' + Zeile + '.txt');
    Rewrite(F);
    WriteLn(F, I);
    Close(F)
  end;
  MkDir('viele/unter');
  FillChar(Gesehen, SizeOf(Gesehen), 0);
  Anzahl := 0; Dirs := 0; Summe := 0;
  FindFirst('viele/*', AnyFile, S);
  while DosError = 0 do
  begin
    if S.Attr and Directory <> 0 then
      Inc(Dirs)
    else
    begin
      Zeile := Copy(S.Name, 24, Length(S.Name) - 27);
      Val(Zeile, I, Code);
      if (Code = 0) and (I >= 1) and (I <= N) and not Gesehen[I] then
      begin
        Gesehen[I] := True;
        Inc(Summe, I);
        if S.Size <> Length(Zeile) + 1 then
          WriteLn('Größe falsch: ', S.Name, ' ', S.Size)
      end
      else
        WriteLn('unerwartet: ', S.Name);
      Inc(Anzahl)
    end;
    FindNext(S)
  end;
  WriteLn('Dateien: ', Anzahl, ', Summe: ', Summe, ', Verzeichnisse: ', Dirs);
  FindFirst('viele/*_42?.txt', AnyFile, S);
  Anzahl := 0;
  while DosError = 0 do
  begin
    Inc(Anzahl);
    FindNext(S)
  end;
  WriteLn('Muster: ', Anzahl);

  GetDir(0, Start);
  WriteLn('absolut: ', Start[1] = '/', ', endet auf /work: ', Ende(Start, 5) = '/work');
  ChDir('viele/unter');
  GetDir(0, D);
  WriteLn(D = Start + '/viele/unter');
  Assign(F, '../datei_mit_langem_namen_7.txt');
  Reset(F);
  ReadLn(F, Zeile);
  Close(F);
  WriteLn('relativ: ', Zeile);
  Assign(F, 'hier.txt');
  Rewrite(F);
  WriteLn(F, 'im Unterverzeichnis');
  Close(F);
  Assign(F, '/proc/self/cwd/hier.txt');
  Reset(F);
  ReadLn(F, Zeile);
  Close(F);
  WriteLn('cwd: ', Zeile);
  ChDir('../..');
  GetDir(0, D);
  WriteLn(D = Start);
  Assign(F, 'viele/unter/hier.txt');
  Rename(F, 'viele/unter/da.txt');
  Erase(F);
  {$I-}
  RmDir('viele/unter');
  Code := IOResult;
  WriteLn('RmDir: ', Code);
  ChDir('fehlt');
  Code := IOResult;
  WriteLn('ChDir fehlt: ', Code);
  {$I+}
  GetDir(0, D);
  WriteLn(D = Start)
end.
