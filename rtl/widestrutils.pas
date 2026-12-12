{ Unit WideStrUtils von TPWA (PLAN.md, Etappe 27): nullterminierte
  UTF-16-Strings (PWideChar), die Gegenstuecke zur Unit Strings mit
  vorangestelltem W. Laengen, Groessen und Positionen zaehlen Elemente zu
  2 Byte (ein Zeichen ab U+10000 belegt zwei); Gross-/Kleinschreibung nur
  fuer ASCII. WStrPCopy und WStrPas wandeln UTF-8 <-> UTF-16 wie
  StringToWideChar und WideCharToString. }
unit WideStrUtils;

interface

function WStrLen(Str: PWideChar): Cardinal;
function WStrEnd(Str: PWideChar): PWideChar;
function WStrMove(Dest, Source: PWideChar; Count: Cardinal): PWideChar;
function WStrCopy(Dest, Source: PWideChar): PWideChar;
function WStrECopy(Dest, Source: PWideChar): PWideChar;
function WStrLCopy(Dest, Source: PWideChar; MaxLen: Cardinal): PWideChar;
function WStrPCopy(Dest: PWideChar; Source: string): PWideChar;
function WStrCat(Dest, Source: PWideChar): PWideChar;
function WStrLCat(Dest, Source: PWideChar; MaxLen: Cardinal): PWideChar;
function WStrComp(Str1, Str2: PWideChar): Integer;
function WStrIComp(Str1, Str2: PWideChar): Integer;
function WStrLComp(Str1, Str2: PWideChar; MaxLen: Cardinal): Integer;
function WStrLIComp(Str1, Str2: PWideChar; MaxLen: Cardinal): Integer;
function WStrScan(Str: PWideChar; Chr: WideChar): PWideChar;
function WStrRScan(Str: PWideChar; Chr: WideChar): PWideChar;
function WStrPos(Str1, Str2: PWideChar): PWideChar;
function WStrUpper(Str: PWideChar): PWideChar;
function WStrLower(Str: PWideChar): PWideChar;
function WStrPas(Str: PWideChar): string;
function WStrNew(Str: PWideChar): PWideChar;
procedure WStrDispose(Str: PWideChar);

implementation

{ Gross- bzw. Kleinbuchstabe nach ASCII }
function UpW(C: WideChar): WideChar;
begin
  if (Ord(C) >= Ord('a')) and (Ord(C) <= Ord('z')) then
    UpW := WideChar(Ord(C) - 32)
  else
    UpW := C
end;

function LowW(C: WideChar): WideChar;
begin
  if (Ord(C) >= Ord('A')) and (Ord(C) <= Ord('Z')) then
    LowW := WideChar(Ord(C) + 32)
  else
    LowW := C
end;

{ Vergleicht mit Limited hoechstens MaxLen Elemente, sonst unbegrenzt; mit
  Fold ohne Ruecksicht auf Gross-/Kleinschreibung. }
function Compare(Str1, Str2: PWideChar; MaxLen: Cardinal; Limited, Fold: Boolean): Integer;
var
  I: Cardinal;
  A, B: WideChar;
begin
  I := 0;
  while not Limited or (I < MaxLen) do
  begin
    A := Str1[I];
    B := Str2[I];
    if Fold then
    begin
      A := UpW(A);
      B := UpW(B)
    end;
    if A <> B then
    begin
      Compare := Ord(A) - Ord(B);
      Exit
    end;
    if Ord(A) = 0 then
      Break;
    Inc(I)
  end;
  Compare := 0
end;

function WStrLen(Str: PWideChar): Cardinal;
var
  N: Cardinal;
begin
  N := 0;
  while Ord(Str[N]) <> 0 do
    Inc(N);
  WStrLen := N
end;

function WStrEnd(Str: PWideChar): PWideChar;
begin
  WStrEnd := Str + WStrLen(Str)
end;

function WStrMove(Dest, Source: PWideChar; Count: Cardinal): PWideChar;
begin
  if Count > 0 then
    Move(Source^, Dest^, 2 * Count);
  WStrMove := Dest
end;

function WStrCopy(Dest, Source: PWideChar): PWideChar;
begin
  WStrCopy := WStrMove(Dest, Source, WStrLen(Source) + 1)
end;

function WStrECopy(Dest, Source: PWideChar): PWideChar;
var
  N: Cardinal;
begin
  N := WStrLen(Source);
  WStrMove(Dest, Source, N + 1);
  WStrECopy := Dest + N
end;

function WStrLCopy(Dest, Source: PWideChar; MaxLen: Cardinal): PWideChar;
var
  N: Cardinal;
begin
  N := 0;
  while (N < MaxLen) and (Ord(Source[N]) <> 0) do
    Inc(N);
  WStrMove(Dest, Source, N);
  Dest[N] := WideChar(0);
  WStrLCopy := Dest
end;

{ Source (UTF-8) als UTF-16; ein string hat hoechstens 255 Elemente }
function WStrPCopy(Dest: PWideChar; Source: string): PWideChar;
begin
  WStrPCopy := StringToWideChar(Source, Dest, 256)
end;

function WStrCat(Dest, Source: PWideChar): PWideChar;
begin
  WStrCopy(WStrEnd(Dest), Source);
  WStrCat := Dest
end;

function WStrLCat(Dest, Source: PWideChar; MaxLen: Cardinal): PWideChar;
var
  N: Cardinal;
begin
  N := WStrLen(Dest);
  if N < MaxLen then
    WStrLCopy(Dest + N, Source, MaxLen - N);
  WStrLCat := Dest
end;

function WStrComp(Str1, Str2: PWideChar): Integer;
begin
  WStrComp := Compare(Str1, Str2, 0, False, False)
end;

function WStrIComp(Str1, Str2: PWideChar): Integer;
begin
  WStrIComp := Compare(Str1, Str2, 0, False, True)
end;

function WStrLComp(Str1, Str2: PWideChar; MaxLen: Cardinal): Integer;
begin
  WStrLComp := Compare(Str1, Str2, MaxLen, True, False)
end;

function WStrLIComp(Str1, Str2: PWideChar; MaxLen: Cardinal): Integer;
begin
  WStrLIComp := Compare(Str1, Str2, MaxLen, True, True)
end;

{ Wie StrScan findet WStrScan auch das abschliessende #0. }
function WStrScan(Str: PWideChar; Chr: WideChar): PWideChar;
begin
  while (Str^ <> Chr) and (Ord(Str^) <> 0) do
    Inc(Str);
  if Str^ = Chr then
    WStrScan := Str
  else
    WStrScan := nil
end;

function WStrRScan(Str: PWideChar; Chr: WideChar): PWideChar;
var
  Found: PWideChar;
begin
  Found := nil;
  repeat
    if Str^ = Chr then
      Found := Str;
    if Ord(Str^) = 0 then
      Break;
    Inc(Str)
  until False;
  WStrRScan := Found
end;

{ Wie StrPos: ein leeres Str2 wird nicht gefunden (nil). }
function WStrPos(Str1, Str2: PWideChar): PWideChar;
var
  N: Cardinal;
begin
  WStrPos := nil;
  N := WStrLen(Str2);
  if N = 0 then
    Exit;
  while Ord(Str1^) <> 0 do
  begin
    if Compare(Str1, Str2, N, True, False) = 0 then
    begin
      WStrPos := Str1;
      Exit
    end;
    Inc(Str1)
  end
end;

function WStrUpper(Str: PWideChar): PWideChar;
var
  I: Cardinal;
begin
  I := 0;
  while Ord(Str[I]) <> 0 do
  begin
    Str[I] := UpW(Str[I]);
    Inc(I)
  end;
  WStrUpper := Str
end;

function WStrLower(Str: PWideChar): PWideChar;
var
  I: Cardinal;
begin
  I := 0;
  while Ord(Str[I]) <> 0 do
  begin
    Str[I] := LowW(Str[I]);
    Inc(I)
  end;
  WStrLower := Str
end;

{ UTF-16 bis #0 als UTF-8, nach 255 Bytes an einer Zeichengrenze
  abgeschnitten }
function WStrPas(Str: PWideChar): string;
begin
  WStrPas := WideCharToString(Str)
end;

{ Wie StrNew ergeben nil und '' nil. }
function WStrNew(Str: PWideChar): PWideChar;
var
  N: Cardinal;
  P: PWideChar;
begin
  WStrNew := nil;
  if Str = nil then
    Exit;
  N := WStrLen(Str);
  if N = 0 then
    Exit;
  GetMem(P, 2 * (N + 1));
  if P = nil then  { HeapError lieferte 1 }
    Exit;
  WStrMove(P, Str, N + 1);
  WStrNew := P
end;

procedure WStrDispose(Str: PWideChar);
begin
  if Str <> nil then
    FreeMem(Str, 2 * (WStrLen(Str) + 1))
end;

end.
