program DllAufruf;
{ Nur Windows (Etappe 25): Funktionen aus kernel32.dll (stdcall) und
  msvcrt.dll (cdecl) direkt, Rueckruf an qsort mit cdecl. }
type
  PLong = ^LongInt;
  TCompare = function(A, B: Pointer): LongInt; cdecl;

function GetTickCount: LongInt; stdcall; external 'kernel32.dll' name 'GetTickCount';
function StrLen(P: PChar): LongInt; cdecl; external 'msvcrt' name 'strlen';
function CAbs(X: LongInt): LongInt; cdecl; external 'msvcrt' name 'abs';
procedure QSort(Base: Pointer; N, Size: LongInt; Cmp: TCompare); cdecl; external 'msvcrt' name 'qsort';
function Pow(X, Y: Double): Double; cdecl; external 'msvcrt' name 'pow';
function LLAbs(X: Int64): Int64; cdecl; external 'msvcrt' name '_abs64';

var
  Calls: Integer;
  A: array[1..8] of LongInt;
  I: Integer;
  T: LongInt;

function Compare(A, B: Pointer): LongInt; cdecl;
begin
  Inc(Calls);
  Compare := PLong(A)^ - PLong(B)^
end;

function Twice(X: Single; Y: LongInt): Single; stdcall;
begin
  Twice := X * 2 + Y
end;

begin
  T := GetTickCount;
  WriteLn(T <> 0);
  WriteLn(StrLen('Hallo Welt'), ' ', CAbs(-42), ' ', Pow(2, 10):0:1, ' ', LLAbs(-5000000000));
  A[1] := 5; A[2] := -3; A[3] := 8; A[4] := 0; A[5] := 100; A[6] := -50; A[7] := 7; A[8] := 1;
  Calls := 0;
  QSort(@A, 8, SizeOf(LongInt), Compare);
  for I := 1 to 8 do
    Write(A[I], ' ');
  WriteLn(Calls > 0);
  WriteLn(Twice(1.25, 3):0:2)
end.
