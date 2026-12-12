program T;
type
  TA = array[1..2] of Byte;

function F: TA;
begin
  Result[1] := 0
end;

procedure P(var A: array of Byte);
begin
end;

begin
  P(F)
end.
