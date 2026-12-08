program bubble;
{ Laufzeitmessung (Etappe 33): Bubblesort }
const
  N = 8000;
var
  A: array[1..N] of Integer;
  I, J, T, Seed: Integer;
begin
  Seed := 12345;
  for I := 1 to N do
  begin
    Seed := (Seed * 1103515245 + 12345) and $7FFFFFFF;
    A[I] := Seed mod 100000
  end;
  for I := N downto 2 do
    for J := 1 to I - 1 do
      if A[J] > A[J + 1] then
      begin
        T := A[J];
        A[J] := A[J + 1];
        A[J + 1] := T
      end;
  WriteLn(A[1], ' ', A[N div 2], ' ', A[N])
end.
