program T;
type
  TA = array[1..2] of Byte;
var
  X: TA;

procedure P(A: array of Byte);
begin
  TA(A)[1] := 1
end;

begin
end.
