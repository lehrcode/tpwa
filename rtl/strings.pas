{ Unit Strings von TPWA (PLAN.md, Etappe 19): nullterminierte Strings
  wie in Turbo Pascal 7. Laengen und Groessen sind Cardinal (vorzeichenlos,
  plattformabhaengig) statt Word, damit auch Texte ueber 64 KB richtig
  gemessen werden. Bytes, nicht Zeichen: UTF-8 bleibt eine Bytefolge, #0
  beendet den String. }
unit Strings;

interface

function StrLen(Str: PChar): Cardinal;
function StrEnd(Str: PChar): PChar;
function StrMove(Dest, Source: PChar; Count: Cardinal): PChar;
function StrCopy(Dest, Source: PChar): PChar;
function StrECopy(Dest, Source: PChar): PChar;
function StrLCopy(Dest, Source: PChar; MaxLen: Cardinal): PChar;
function StrPCopy(Dest: PChar; Source: string): PChar;
function StrCat(Dest, Source: PChar): PChar;
function StrLCat(Dest, Source: PChar; MaxLen: Cardinal): PChar;
function StrComp(Str1, Str2: PChar): Integer;
function StrIComp(Str1, Str2: PChar): Integer;
function StrLComp(Str1, Str2: PChar; MaxLen: Cardinal): Integer;
function StrLIComp(Str1, Str2: PChar; MaxLen: Cardinal): Integer;
function StrScan(Str: PChar; Chr: Char): PChar;
function StrRScan(Str: PChar; Chr: Char): PChar;
function StrPos(Str1, Str2: PChar): PChar;
function StrUpper(Str: PChar): PChar;
function StrLower(Str: PChar): PChar;
function StrPas(Str: PChar): string;
function StrNew(Str: PChar): PChar;
procedure StrDispose(Str: PChar);

implementation

{ Kleinbuchstabe nach ASCII }
function LowCase(C: Char): Char;
begin
  if (C >= 'A') and (C <= 'Z') then
    LowCase := Chr(Ord(C) + 32)
  else
    LowCase := C
end;

{ Vergleicht mit Limited hoechstens MaxLen Bytes, sonst unbegrenzt; mit
  Fold ohne Ruecksicht auf Gross-/Kleinschreibung. }
function Compare(Str1, Str2: PChar; MaxLen: Cardinal; Limited, Fold: Boolean): Integer;
var
  I: Cardinal;
  A, B: Char;
begin
  I := 0;
  while not Limited or (I < MaxLen) do
  begin
    A := Str1[I];
    B := Str2[I];
    if Fold then
    begin
      A := UpCase(A);
      B := UpCase(B)
    end;
    if A <> B then
    begin
      Compare := Ord(A) - Ord(B);
      Exit
    end;
    if A = #0 then
      Break;
    Inc(I)
  end;
  Compare := 0
end;

function StrLen(Str: PChar): Cardinal;
var
  N: Cardinal;
begin
  N := 0;
  while Str[N] <> #0 do
    Inc(N);
  StrLen := N
end;

function StrEnd(Str: PChar): PChar;
begin
  StrEnd := Str + StrLen(Str)
end;

function StrMove(Dest, Source: PChar; Count: Cardinal): PChar;
begin
  if Count > 0 then
    Move(Source^, Dest^, Count);
  StrMove := Dest
end;

function StrCopy(Dest, Source: PChar): PChar;
begin
  StrCopy := StrMove(Dest, Source, StrLen(Source) + 1)
end;

function StrECopy(Dest, Source: PChar): PChar;
var
  N: Cardinal;
begin
  N := StrLen(Source);
  StrMove(Dest, Source, N + 1);
  StrECopy := Dest + N
end;

function StrLCopy(Dest, Source: PChar; MaxLen: Cardinal): PChar;
var
  N: Cardinal;
begin
  N := 0;
  while (N < MaxLen) and (Source[N] <> #0) do
    Inc(N);
  StrMove(Dest, Source, N);
  Dest[N] := #0;
  StrLCopy := Dest
end;

function StrPCopy(Dest: PChar; Source: string): PChar;
var
  I: Integer;
begin
  for I := 1 to Length(Source) do
    Dest[I - 1] := Source[I];
  Dest[Length(Source)] := #0;
  StrPCopy := Dest
end;

function StrCat(Dest, Source: PChar): PChar;
begin
  StrCopy(StrEnd(Dest), Source);
  StrCat := Dest
end;

function StrLCat(Dest, Source: PChar; MaxLen: Cardinal): PChar;
var
  N: Cardinal;
begin
  N := StrLen(Dest);
  if N < MaxLen then
    StrLCopy(Dest + N, Source, MaxLen - N);
  StrLCat := Dest
end;

function StrComp(Str1, Str2: PChar): Integer;
begin
  StrComp := Compare(Str1, Str2, 0, False, False)
end;

function StrIComp(Str1, Str2: PChar): Integer;
begin
  StrIComp := Compare(Str1, Str2, 0, False, True)
end;

function StrLComp(Str1, Str2: PChar; MaxLen: Cardinal): Integer;
begin
  StrLComp := Compare(Str1, Str2, MaxLen, True, False)
end;

function StrLIComp(Str1, Str2: PChar; MaxLen: Cardinal): Integer;
begin
  StrLIComp := Compare(Str1, Str2, MaxLen, True, True)
end;

{ Wie in TP findet StrScan auch das abschliessende #0. }
function StrScan(Str: PChar; Chr: Char): PChar;
begin
  while (Str^ <> Chr) and (Str^ <> #0) do
    Inc(Str);
  if Str^ = Chr then
    StrScan := Str
  else
    StrScan := nil
end;

function StrRScan(Str: PChar; Chr: Char): PChar;
var
  Found: PChar;
begin
  Found := nil;
  repeat
    if Str^ = Chr then
      Found := Str;
    if Str^ = #0 then
      Break;
    Inc(Str)
  until False;
  StrRScan := Found
end;

{ TP-ANNAHME: Ein leeres Str2 wird nicht gefunden (nil), wie in TP 7. }
function StrPos(Str1, Str2: PChar): PChar;
var
  N: Cardinal;
begin
  StrPos := nil;
  N := StrLen(Str2);
  if N = 0 then
    Exit;
  while Str1^ <> #0 do
  begin
    if Compare(Str1, Str2, N, True, False) = 0 then
    begin
      StrPos := Str1;
      Exit
    end;
    Inc(Str1)
  end
end;

function StrUpper(Str: PChar): PChar;
var
  I: Cardinal;
begin
  I := 0;
  while Str[I] <> #0 do
  begin
    Str[I] := UpCase(Str[I]);
    Inc(I)
  end;
  StrUpper := Str
end;

function StrLower(Str: PChar): PChar;
var
  I: Cardinal;
begin
  I := 0;
  while Str[I] <> #0 do
  begin
    Str[I] := LowCase(Str[I]);
    Inc(I)
  end;
  StrLower := Str
end;

function StrPas(Str: PChar): string;
var
  N: Integer;
begin
  Result := '';
  N := 0;
  while (N < 255) and (Str[N] <> #0) do
  begin
    Result := Result + Str[N];
    Inc(N)
  end
end;

{ Wie in TP ergeben nil und '' nil. }
function StrNew(Str: PChar): PChar;
var
  N: Cardinal;
  P: PChar;
begin
  StrNew := nil;
  if Str = nil then
    Exit;
  N := StrLen(Str);
  if N = 0 then
    Exit;
  GetMem(P, N + 1);
  if P = nil then  { HeapError lieferte 1 }
    Exit;
  StrMove(P, Str, N + 1);
  StrNew := P
end;

procedure StrDispose(Str: PChar);
begin
  if Str <> nil then
    FreeMem(Str, StrLen(Str) + 1)
end;

end.
