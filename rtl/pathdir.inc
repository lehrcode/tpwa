{ Teil von system.pas (Etappe 59): Pfade, Attribute und Suche fuer die
  Units Dos und WinDos (rtl/pathintf.inc). Eingebunden mit $I, damit die
  Zeilen der uebrigen Laufzeit gleich bleiben. }

{ vollstaendiger Pfad zu Name nach Dest wie FExpand; Laenge, -1 (Dest
  leer), wenn er nicht in Max Bytes passt }
{$IFDEF MSWINDOWS}
function FullPathLen(Name: PChar; Len: Integer; Dest: PChar; Max: Integer): Integer;
var
  W: TWPath;
  N: Integer;
begin
  N := FullW(Name, Len, W);
  if N < 0 then
  begin
    Dest[0] := #0;
    FullPathLen := -1
  end
  else
    FullPathLen := FromW(W, N, Dest, Max)
end;

{$ELSE}
function FullPathLen(Name: PChar; Len: Integer; Dest: PChar; Max: Integer): Integer;
var
  P: _TPathBuf;
  L: Integer;
begin
  FullPathLen := -1;
  Dest[0] := #0;
  if (NormPathP(Name, Len, True, P, L) <> 0) or (L + 1 > Max) then
    Exit;
  Dest[0] := '/';
  Move(P, Dest[1], L + 1);
  FullPathLen := L + 1
end;

{$ENDIF}

{ FExpand mit string (Exec unter Linux); zu lang: '' }
function _FullPath(Name: string): string;
var
  B: array[0..255] of Char;
  L: Integer;
begin
  L := FullPathLen(@Name[1], Length(Name), @B, 255);
  if L < 0 then
    L := 0;
  Move(B, Result[1], L);
  Result[0] := Chr(L)
end;

function _FExpandP(Name: PChar; Len: Integer; Dest: PChar; Max: Integer): Integer;
begin
  _FExpandP := 0;
  if FullPathLen(Name, Len, Dest, Max) < 0 then
    _FExpandP := 3
end;

function _FSearchP(Name: PChar; Len: Integer; List: PChar; ListLen: Integer; Dest: PChar; Max: Integer): Integer;
var
  P: _TPathBuf;
  I, J, L: Integer;
  Kind, Size: LongInt;
  M: Real;
begin
  _FSearchP := 0;
  Dest[0] := #0;
  L := -1;
  if (FileStatCore(Name, Len, Kind, Size, M) = 0) and (Kind = _KindFile) then
  begin
    Move(Name^, P, Len);
    L := Len
  end;
  I := 0;
  while (L < 0) and (I < ListLen) do
  begin
    J := I;
    while (J < ListLen) and (List[J] <> ';') do
      Inc(J);
    if (J > I) and (J - I + 1 + Len <= _PathMax) then
    begin
      Move(List[I], P, J - I);
      L := J - I;
      if not IsSep(P[L - 1]) then
      begin
        P[L] := '/';
        Inc(L)
      end;
      Move(Name^, P[L], Len);
      L := L + Len;
      if (FileStatCore(@P, L, Kind, Size, M) <> 0) or (Kind <> _KindFile) then
        L := -1
    end;
    I := J + 1
  end;
  if L < 0 then
    Exit;
  if L > Max then
  begin
    _FSearchP := 3;
    Exit
  end;
  Move(P, Dest^, L);
  Dest[L] := #0
end;

{ Hidden nach dem letzten Teil des vollstaendigen Pfads, damit auch "."
  und ".." den Namen des Verzeichnisses meinen }
function _FileAttrP(Name: PChar; Len: Integer; var Attr: Word): Integer;
var
  B: _TPathBuf;
  Kind, Size: LongInt;
  M: Real;
  L: Integer;
begin
  Attr := 0;
  _FileAttrP := FileStatCore(Name, Len, Kind, Size, M);
  if Result <> 0 then
    Exit;
  L := FullPathLen(Name, Len, @B, _PathMax);
  if L < 0 then
    L := 0;
  while (L > 0) and not IsSep(B[L - 1]) do
    Dec(L);
  Attr := AttrOf(@B[L], Kind)
end;

{ -------------------------------------------------------------- Suche }

{ Zustand einer Suche im Heap: Ordner (DirLen Bytes) und Muster (PatLen
  Bytes) stehen hintereinander in Text, der nur so lang wie noetig ist. }
type
  PSearch = ^TSearch;
  TSearch = record
    Handle: Cardinal;
    Cookie: Int64;
    Attr: Word;
    MaxName, DirLen, PatLen: Integer;
    Text: array[0.._PathMax] of Char
  end;

function SearchSize(DirLen, PatLen: Integer): Cardinal;
begin
  SearchSize := SizeOf(TSearch) - _PathMax + Cardinal(DirLen + PatLen)
end;

function _FindNextP(var State: Pointer; var F: _TFound): Integer;
var
  Z: PSearch;
  P: _TPathBuf;
  Kind, Size: LongInt;
  N, D: Integer;
begin
  _FindNextP := 18;
  Z := State;
  if Z = nil then
    Exit;
  while DirNextP(Z^.Handle, Z^.Cookie, @F.Name, Kind) do
  begin
    N := ZLen(@F.Name);
    if (N > Z^.MaxName) or ((F.Name[0] = '.') and ((N = 1) or ((N = 2) and (F.Name[1] = '.')))) then
      Continue;
    if not DosMatches(@Z^.Text[Z^.DirLen], Z^.PatLen, @F.Name, N) then
      Continue;
    { Art, Groesse und Zeit ueber den Pfad (folgt symbolischen Verweisen) }
    D := Z^.DirLen;
    Move(Z^.Text, P, D);
    if not IsSep(P[D - 1]) and (P[D - 1] <> ':') then
    begin
      P[D] := '/';
      Inc(D)
    end;
    if D + N > _PathMax then
      Continue;
    Move(F.Name, P[D], N);
    if FileStatCore(@P, D + N, Kind, Size, F.MTime) <> 0 then
      Continue;
    F.Attr := AttrOf(@F.Name, Kind);
    if (F.Attr and $10 <> 0) and (Z^.Attr and $10 = 0) then
      Continue;
    if (F.Attr and $02 <> 0) and (Z^.Attr and $02 = 0) then
      Continue;
    if Kind = _KindDir then
      F.Size := 0
    else
      F.Size := Size;
    _FindNextP := 0;
    Exit
  end;
  { Ende: Zustand freigeben }
  DirClose(Z^.Handle);
  _FreeMem(Z, SearchSize(Z^.DirLen, Z^.PatLen));
  State := nil
end;

{ Ordner ist Path bis vor dem letzten Trenner, die Wurzel ("/", "C:\")
  mit ihm, ohne Trenner "."; Muster der Rest. }
function _FindFirstP(Path: PChar; Len: Integer; Attr: Word; MaxName: Integer; var State: Pointer; var F: _TFound): Integer;
var
  I, D: Integer;
  Dir: PChar;
  Z: PSearch;
  H: Cardinal;
begin
  State := nil;
  F.Name[0] := #0;
  _FindFirstP := 3;
  if Len > _PathMax then
    Exit;
  I := Len;
  while (I > 0) and not IsSep(Path[I - 1]) do
    Dec(I);
  Dir := Path;
  if I = 0 then
  begin
    Dir := '.';
    D := 1
  end
  else if (I = 1) or (Path[I - 2] = ':') then
    D := I
  else
    D := I - 1;
  _FindFirstP := DirOpenP(Dir, D, H);
  if Result <> 0 then
    Exit;
  Z := _GetMem(SearchSize(D, Len - I));
  Z^.Handle := H;
  Z^.Cookie := 0;
  Z^.Attr := Attr;
  Z^.MaxName := MaxName;
  Z^.DirLen := D;
  Z^.PatLen := Len - I;
  Move(Dir^, Z^.Text, D);
  Move(Path[I], Z^.Text[D], Len - I);
  State := Z;
  _FindFirstP := _FindNextP(State, F)
end;
