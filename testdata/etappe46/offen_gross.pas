program OffenGross;
{ Kopien über mehrere Stackseiten (4 KB, 64 KB, 600 KB) }
var
  F: array[0..150000] of LongInt;
  I, Runde: LongInt;

function Pruefe(A: array of Byte; B: array of LongInt; C: array of Byte): LongInt;
var
  Lokal: array[0..2000] of LongInt;
  J, S: LongInt;
begin
  S := 0;
  for J := 0 to High(B) do
  begin
    S := S + B[J];
    B[J] := 0
  end;
  for J := 0 to 2000 do
    Lokal[J] := J;
  for J := 0 to High(A) do
    A[J] := 255;
  for J := 0 to High(C) do
    if C[J] <> 3 then
      S := -1;
  Pruefe := S + Lokal[2000]
end;

procedure Teste(const A: array of LongInt);
var
  K: array[0..5000] of Byte;
  E: Byte;
begin
  FillChar(K, SizeOf(K), 3);
  E := 3;
  WriteLn(High(A), ' ', Pruefe(K, A, K), ' ', Pruefe(E, A, E), ' ', K[0], ' ', E)
end;

type
  T5 = array[0..1100] of LongInt;
  T64 = array[0..16500] of LongInt;
  P5 = ^T5;
  P64 = ^T64;
begin
  for I := 0 to High(F) do
    F[I] := I mod 100;
  for Runde := 1 to 3 do
  begin
    Teste(F[Runde]);
    Teste(P5(@F)^);
    Teste(P64(@F)^);
    Teste(F)
  end;
  WriteLn(F[150], ' ', F[99999])
end.
