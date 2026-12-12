program T;
type
  TA = array[1..2] of Byte;
var
  X: TA;

procedure Q(const A: TA);
begin
end;

procedure P(A: array of Byte);
begin
  Q(A)
end;

begin
end.
