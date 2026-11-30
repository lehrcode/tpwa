program Frames;
{ Grosse Frames (Seitenpruefung des Stacks), verschachtelte Routinen mit
  Zugriff auf Int64, Real und Single der umschliessenden Routine,
  Rekursion. }
var
  Total: Int64;

procedure Big(N: Integer);
var
  A: array[1..5000] of Integer;
  I: Integer;
begin
  for I := 1 to 5000 do
    A[I] := I;
  Total := Total + A[5000] + A[1];
  if N > 0 then
    Big(N - 1)
end;

procedure Outer(K: Int64; F: Real);
var
  S: Single;
  L: Int64;
  procedure Inner(D: Integer);
    procedure Deepest;
    begin
      L := L + K * D;
      S := S + F;
      F := F * 2
    end;
  begin
    Deepest;
    Deepest
  end;
begin
  S := 0.5;
  L := 0;
  Inner(3);
  WriteLn(L, ' ', S:0:3, ' ', F:0:3)
end;

function Fak(N: Integer): Int64;
begin
  if N <= 1 then
    Fak := 1
  else
    Fak := N * Fak(N - 1)
end;

function Ack(M, N: LongInt): LongInt;
begin
  if M = 0 then
    Ack := N + 1
  else if N = 0 then
    Ack := Ack(M - 1, 1)
  else
    Ack := Ack(M - 1, Ack(M, N - 1))
end;

begin
  Total := 0;
  Big(20);
  WriteLn(Total);
  Outer(10000000000, 1.25);
  WriteLn(Fak(20), ' ', Ack(2, 3))
end.
