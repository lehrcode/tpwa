program Suche;
{ WinDos: FindFirst/FindNext mit Platzhaltern und Attributen, DosError 18
  am Ende und fuer eine fehlende Datei, 3 fuer einen fehlenden Pfad;
  GetFAttr, GetFTime und UnpackTime. }
uses WinDos, Strings;
var
  F: Text;
  G: file;
  A: Word;
  T: LongInt;
  DT: TDateTime;

procedure Liste(Muster: PChar; Attr: Word);
var
  S: TSearchRec;
  Namen: array[1..20] of string;
  N, I, J: Integer;
  H, Z: string;
begin
  N := 0;
  FindFirst(Muster, Attr, S);
  while DosError = 0 do
  begin
    Inc(N);
    Str(S.Attr, Z);
    Namen[N] := StrPas(S.Name) + '/' + Z;
    if S.Attr and faDirectory = 0 then
    begin
      Str(S.Size, Z);
      Namen[N] := Namen[N] + '/' + Z
    end;
    FindNext(S)
  end;
  for I := 1 to N - 1 do
    for J := I + 1 to N do
      if Namen[J] < Namen[I] then
      begin
        H := Namen[I]; Namen[I] := Namen[J]; Namen[J] := H
      end;
  Write(Muster, ':');
  for I := 1 to N do
    Write(' ', Namen[I]);
  WriteLn(' (', DosError, ')')
end;

begin
  Assign(F, 'a.txt'); Rewrite(F); Write(F, 'abc'); Close(F);
  Assign(F, 'b.txt'); Rewrite(F); Close(F);
  Assign(F, 'c.pas'); Rewrite(F); Close(F);
  Assign(F, '.versteckt.txt'); Rewrite(F); Close(F);
  MkDir('ordner');
  Assign(F, 'ordner/innen.txt'); Rewrite(F); Write(F, 'zwoelf Bytes'); Close(F);
  Liste('*.txt', 0);
  Liste('?.txt', faArchive);
  Liste('*.*', 0);
  Liste('*', faDirectory);
  Liste('*.txt', faHidden);
  Liste('*', faAnyFile);
  Liste('ordner\*.*', faAnyFile);
  Liste('gibts.nicht', faAnyFile);
  Liste('fehlt\*.*', faAnyFile);
  Assign(G, 'a.txt');
  GetFAttr(G, A);
  WriteLn('GetFAttr a.txt: ', A, ' ', DosError);
  Assign(G, 'ordner');
  GetFAttr(G, A);
  WriteLn('GetFAttr ordner: ', A, ' ', DosError);
  Assign(G, 'fehlt.txt');
  GetFAttr(G, A);
  WriteLn('GetFAttr fehlt.txt: ', DosError);
  Assign(G, 'a.txt');
  Reset(G, 1);
  GetFTime(G, T);
  Close(G);
  UnpackTime(T, DT);
  WriteLn('GetFTime: ', DosError, ' ', (DT.Year >= 2024) and (DT.Year <= 2107), ' ', DT.Month in [1..12],
    ' ', DT.Day in [1..31], ' ', DT.Hour < 24, ' ', DT.Sec mod 2 = 0);
  DT.Year := 2026; DT.Month := 12; DT.Day := 18; DT.Hour := 23; DT.Min := 59; DT.Sec := 58;
  PackTime(DT, T);
  FillChar(DT, SizeOf(DT), 0);
  UnpackTime(T, DT);
  WriteLn('PackTime: ', T, ' ', DT.Year, '-', DT.Month, '-', DT.Day, ' ', DT.Hour, ':', DT.Min, ':', DT.Sec)
end.
