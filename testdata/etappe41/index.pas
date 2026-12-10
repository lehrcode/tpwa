{$R+}
program Index;
{ Bereichsprüfung: Array-Index, auch mehrdimensional }
var
  A: array[1..5] of Integer;
  M: array[0..2, -1..1] of Byte;
  I, J: Integer;

begin
  for I := 1 to 5 do A[I] := I * 10;
  for I := 0 to 2 do
    for J := -1 to 1 do
      M[I, J] := I * 3 + J + 1;
  WriteLn(A[1], ' ', A[5], ' ', M[2, 1], ' ', M[0][-1]);
  J := 2;
  WriteLn(M[1, J - 1]);
  WriteLn('jetzt');
  WriteLn(M[1, J]);
end.
