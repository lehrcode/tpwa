{ Teil von system.pas (Windows, Etappe 59): Pfade bis _PathMax Bytes.
  Eingebunden mit $I, damit die Zeilen der uebrigen Laufzeit gleich
  bleiben.

  Lange Pfade bekommen fuer die Windows-API das Praefix \\?\ bzw. \\?\UNC\
  (WPath); so gelten sie ohne LongPathsEnabled in der Registry und ohne
  longPathAware im Manifest. Das aktuelle Verzeichnis ist das des
  Betriebssystems, solange es kurz genug fuer SetCurrentDirectoryW ist;
  ein laengeres fuehrt die Laufzeit selbst in CurDir (UTF-8, absolut,
  CurLen > 0), und relative Namen loest dann HostPathP auf. Das
  Verzeichnis des Betriebssystems bleibt dabei beim letzten kurzen (dort
  startet Dos.Exec Programme). }
const
  WPrefixMin = 248;   { ab dieser Laenge mit \\?\ (Grenze von CreateDirectoryW) }
  WCurMax = 258;      { laengstes Verzeichnis fuer SetCurrentDirectoryW (MAX_PATH - 2) }

type
  { UTF-16 mit #0: ein Pfad bis _PathMax Einheiten, dazu das Praefix bzw.
    das aktuelle Verzeichnis des Betriebssystems vor einem relativen Namen }
  TWPath = array[0..4607] of Word;
  { ein Name, verbunden mit dem langen aktuellen Verzeichnis }
  TJoin = array[0..8191] of Char;
  TWJoin = array[0..8191] of Word;

{ UTF-8 (Len Bytes) als UTF-16 mit #0 nach W; Laenge in Einheiten, -1,
  wenn es nicht passt }
function ToW(P: PChar; Len: Integer; var W: array of Word): Integer;
var
  N: Integer;
begin
  N := 0;
  if Len > 0 then
  begin
    N := MultiByteToWideChar(65001, 0, Cardinal(P), Len, Cardinal(@W[0]), High(W));
    if N = 0 then
    begin
      ToW := -1;
      Exit
    end
  end;
  W[N] := 0;
  ToW := N
end;

{ N Einheiten UTF-16 aus W als UTF-8 mit #0 nach Dest (hoechstens Max
  Bytes); Laenge in Bytes, -1 (Dest leer), wenn es nicht passt }
function FromW(var W: array of Word; N: Integer; Dest: PChar; Max: Integer): Integer;
var
  L: Integer;
begin
  L := 0;
  if N > 0 then
  begin
    L := WideCharToMultiByte(65001, 0, Cardinal(@W[0]), N, Cardinal(Dest), Max, 0, 0);
    if L = 0 then
    begin
      Dest[0] := #0;
      FromW := -1;
      Exit
    end
  end;
  Dest[L] := #0;
  FromW := L
end;

{ Laenge des Wurzelteils von CurDir: "C:" bzw. "\\server\share" }
function CurRoot: Integer;
var
  I, N: Integer;
begin
  CurRoot := 2;
  if CurDir[1] = ':' then
    Exit;
  I := 2;
  N := 0;
  while I < CurLen do
  begin
    if IsSep(CurDir[I]) then
    begin
      Inc(N);
      if N = 2 then
        Break
    end;
    Inc(I)
  end;
  CurRoot := I
end;

{ Name (Len Bytes) hinter dem langen aktuellen Verzeichnis nach J: relativ
  ("x"), ab der Wurzel seines Laufwerks ("\x") oder mit seinem Laufwerk
  ("C:x"); Laenge, -1 bei einem absoluten Namen oder einem anderen
  Laufwerk (dann gilt das Verzeichnis des Betriebssystems fuer dieses). }
function JoinCur(Name: PChar; Len: Integer; var J: TJoin): Integer;
var
  Base, Skip, L: Integer;
begin
  JoinCur := -1;
  Skip := 0;
  if (Len >= 2) and (Name[1] = ':') then
  begin
    if (Len >= 3) and IsSep(Name[2]) then
      Exit;
    if (CurDir[1] <> ':') or (_UpCase(Name[0]) <> _UpCase(CurDir[0])) then
      Exit;
    Base := CurLen;
    Skip := 2
  end
  else if (Len >= 1) and IsSep(Name[0]) then
  begin
    if (Len >= 2) and IsSep(Name[1]) then
      Exit;
    Base := CurRoot
  end
  else
    Base := CurLen;
  Move(CurDir, J, Base);
  L := Base;
  if (Skip < Len) and not IsSep(Name[Skip]) and not IsSep(J[L - 1]) then
  begin
    J[L] := '\';
    Inc(L)
  end;
  Move(Name[Skip], J[L], Len - Skip);
  JoinCur := L + Len - Skip
end;

{ vollstaendiger Pfad zu Name (UTF-8, Len Bytes, leer = ".") in UTF-16
  nach W, ohne \\?\: gegen das lange aktuelle Verzeichnis, wenn eins gilt,
  sonst ueber GetFullPathNameW gegen das des Betriebssystems ("/", "." und
  ".." aufgeloest). Laenge in Einheiten, -1, wenn er in UTF-8 laenger als
  _PathMax Bytes ist. }
function FullW(Name: PChar; Len: Integer; var W: TWPath): Integer;
var
  J: TJoin;
  T: TWJoin;
  N: Integer;
begin
  FullW := -1;
  if Len > _PathMax then
    Exit;
  if Len = 0 then
  begin
    Name := '.';
    Len := 1
  end;
  if CurLen > 0 then
  begin
    N := JoinCur(Name, Len, J);
    if N >= 0 then
    begin
      Name := @J;
      Len := N
    end
  end;
  if ToW(Name, Len, T) < 0 then
    Exit;
  N := GetFullPathNameW(Cardinal(@T), High(W) + 1, Cardinal(@W), 0);
  if (N = 0) or (N > High(W)) then
    Exit;
  if WideCharToMultiByte(65001, 0, Cardinal(@W), N, 0, 0, 0, 0) > _PathMax then
    Exit;
  FullW := N
end;

{ Pfad fuer die Sys-Routinen: Name unveraendert (leer als "."), wenn er
  kurz ist und kein langes aktuelles Verzeichnis gilt (Windows loest dann
  selbst auf, "/" und "\" gelten beide, "/" am Anfang ist die Wurzel des
  aktuellen Laufwerks; Etappe 25), sonst vollstaendig. Ergebnis 0 oder 3
  (laenger als _PathMax Bytes, auch erst durch das Aufloesen). }
function HostPathP(Name: PChar; Len: Integer; var P: _TPathBuf): Integer;
var
  W: TWPath;
  N: Integer;
begin
  HostPathP := 3;
  N := FullW(Name, Len, W);
  if N < 0 then
    Exit;
  if (CurLen > 0) or (N >= WPrefixMin) then
    FromW(W, N, @P, _PathMax)
  else if Len = 0 then
  begin
    P[0] := '.';
    P[1] := #0
  end
  else
  begin
    Move(Name^, P, Len);
    P[Len] := #0
  end;
  HostPathP := 0
end;

{ Pfad P (UTF-8 mit #0, von HostPathP) als UTF-16 fuer die Windows-API:
  ab WPrefixMin Zeichen vollstaendig mit \\?\ bzw. \\?\UNC\ (dort gelten
  weder "/" noch "." und ".."; GetFullPathNameW hat sie vorher
  aufgeloest), sonst unveraendert. Liefert die Adresse von W. }
function WPath(P: PChar; var W: TWPath): Cardinal;
var
  T: TWPath;
  N, M, S: Integer;
begin
  WPath := Cardinal(@W);
  N := ToW(P, ZLen(P), W);
  if N < 0 then
  begin
    W[0] := 0;
    Exit
  end;
  if (N >= 4) and (W[0] = 92) and (W[1] = 92) and ((W[2] = 63) or (W[2] = 46)) and (W[3] = 92) then
    Exit;   { schon \\?\ bzw. \\.\ }
  M := GetFullPathNameW(Cardinal(@W), High(T) - 8, Cardinal(@T[8]), 0);
  if (M < WPrefixMin) or (M >= High(T) - 8) then
    Exit;
  if (T[8] = 92) and (T[9] = 92) then
  begin
    { \\server\share\... -> \\?\UNC\server\share\... }
    S := 2;
    T[2] := 92; T[3] := 92; T[4] := 63; T[5] := 92;
    T[6] := Ord('U'); T[7] := Ord('N'); T[8] := Ord('C')
  end
  else
  begin
    S := 4;
    T[4] := 92; T[5] := 92; T[6] := 63; T[7] := 92
  end;
  Move(T[S], W, (M + 9 - S) * 2)
end;

{ ChDir: kurze Verzeichnisse setzt das Betriebssystem (das lange der
  Laufzeit entfaellt), laengere fuehrt die Laufzeit selbst, wenn es sie
  als Verzeichnis gibt. Ergebnis 0 oder 3. }
function ChDirCore(Name: PChar; Len: Integer): Integer;
var
  W, V: TWPath;
  P: _TPathBuf;
  N, L: Integer;
  D: array[0..8] of LongInt;   { WIN32_FILE_ATTRIBUTE_DATA }
begin
  ChDirCore := 3;
  if Len = 0 then
    Exit;
  N := FullW(Name, Len, W);
  if N < 0 then
    Exit;
  if N <= WCurMax then
  begin
    if SetCurrentDirectoryW(Cardinal(@W)) = 0 then
      Exit;
    CurLen := 0
  end
  else
  begin
    L := FromW(W, N, @P, _PathMax);
    if (L < 0) or (GetFileAttributesExW(WPath(@P, V), 0, Cardinal(@D)) = 0) or (D[0] and $10 = 0) then
      Exit;
    while (L > 3) and IsSep(P[L - 1]) do
      Dec(L);
    Move(P, CurDir, L);
    CurDir[L] := #0;
    CurLen := L
  end;
  ChDirCore := 0
end;

{ aktuelles Verzeichnis nach Dest (hoechstens Max Bytes); Drive 1 = A:
  usw. das des Laufwerks (das lange der Laufzeit auf seinem Laufwerk).
  Laenge, -1 (Dest leer), wenn es nicht passt. }
function GetDirCore(Drive: LongInt; Dest: PChar; Max: Integer): Integer;
var
  W, V: TWPath;
  N: LongInt;
  D: array[0..1] of Char;
begin
  if (CurLen > 0) and ((Drive = 0) or ((CurDir[1] = ':') and (_UpCase(CurDir[0]) = Chr(Ord('A') + Drive - 1)))) then
  begin
    GetDirCore := -1;
    Dest[0] := #0;
    if CurLen > Max then
      Exit;
    Move(CurDir, Dest^, CurLen);
    Dest[CurLen] := #0;
    GetDirCore := CurLen;
    Exit
  end;
  if Drive = 0 then
    N := GetCurrentDirectoryW(High(W) + 1, Cardinal(@W))
  else
  begin
    D[0] := Chr(Ord('A') + Drive - 1);
    D[1] := ':';
    ToW(@D, 2, V);
    N := GetFullPathNameW(Cardinal(@V), High(W) + 1, Cardinal(@W), 0)
  end;
  if (N < 0) or (N > High(W)) then
    N := 0;
  GetDirCore := FromW(W, N, Dest, Max)
end;
