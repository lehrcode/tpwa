{ Teil von system.pas (Etappe 59): Pfade bis _PathMax Bytes, Teil ohne
  Systemaufrufe. Eingebunden mit $I vor den Sys-Routinen, damit die Zeilen
  der uebrigen Laufzeit gleich bleiben.

  Das aktuelle Verzeichnis steht in CurDir (CurLen Bytes): unter wasip1
  und Linux relativ zur Wurzel ohne "/" davor ('' = die Wurzel), unter
  Windows nur ein langes (rtl/windows/path.inc). }

{ Laenge eines Strings mit #0 }
function ZLen(P: PChar): Integer;
var
  N: Integer;
begin
  N := 0;
  while P[N] <> #0 do
    Inc(N);
  ZLen := N
end;

function IsSep(C: Char): Boolean;
begin
  IsSep := (C = '/') or (C = '\')
end;

{ Laenge von Ordner (bis zum letzten "/" oder "\" einschliesslich) und
  Name ohne Endung (bis vor dem letzten Punkt) wie FSplit; der Rest ist die
  Endung. TP nimmt den ersten Punkt (Abweichung, Etappe 58). }
procedure _FSplitP(Path: PChar; Len: Integer; var DirLen, NameLen: Integer);
var
  I, P: Integer;
begin
  I := Len;
  while (I > 0) and not IsSep(Path[I - 1]) do
    Dec(I);
  DirLen := I;
  P := Len;
  while (P > I) and (Path[P - 1] <> '.') do
    Dec(P);
  if P > I then
    NameLen := P - 1 - I
  else
    NameLen := Len - I
end;

{ Meldet, ob Name auf Pattern passt (* und ?), ohne Ruecksicht auf Gross-/
  Kleinschreibung (wie DOS). ? steht fuer ein Byte. }
function Matches(Pattern: PChar; PLen: Integer; Name: PChar; NLen: Integer): Boolean;
var
  M, N, StarM, StarN: Integer;
begin
  M := 0;
  N := 0;
  StarM := -1;
  StarN := 0;
  while N < NLen do
  begin
    if (M < PLen) and ((Pattern[M] = '?') or (_UpCase(Pattern[M]) = _UpCase(Name[N]))) then
    begin
      Inc(M);
      Inc(N)
    end
    else if (M < PLen) and (Pattern[M] = '*') then
    begin
      StarM := M;
      StarN := N;
      Inc(M)
    end
    else if StarM >= 0 then
    begin
      M := StarM + 1;
      Inc(StarN);
      N := StarN
    end
    else
    begin
      Matches := False;
      Exit
    end
  end;
  while (M < PLen) and (Pattern[M] = '*') do
    Inc(M);
  Matches := M >= PLen
end;

{ TP-ANNAHME: Wie unter DOS passt "*.*" (allgemein ein Muster, das auf ".*"
  endet) auch auf Namen ohne Punkt. }
function DosMatches(Pattern: PChar; PLen: Integer; Name: PChar; NLen: Integer): Boolean;
var
  I: Integer;
begin
  DosMatches := True;
  if Matches(Pattern, PLen, Name, NLen) then
    Exit;
  if (PLen >= 2) and (Pattern[PLen - 2] = '.') and (Pattern[PLen - 1] = '*') then
  begin
    for I := 0 to NLen - 1 do
      if Name[I] = '.' then
      begin
        DosMatches := False;
        Exit
      end;
    DosMatches := Matches(Pattern, PLen - 2, Name, NLen)
  end
  else
    DosMatches := False
end;

{ Attribute wie in Dos: Directory fuer Verzeichnisse, Hidden fuer Namen
  mit "." am Anfang }
function AttrOf(Name: PChar; Kind: LongInt): Byte;
var
  A: Byte;
begin
  A := 0;
  if Kind = _KindDir then
    A := $10;
  if Name[0] = '.' then
    A := A or $02;
  AttrOf := A
end;
