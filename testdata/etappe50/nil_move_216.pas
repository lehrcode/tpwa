program NilMove;
var
  P: Pointer;
  B: Byte;
begin
  P := nil;
  Move(P^, B, 0);
  WriteLn(1);
  Move(P^, B, 1)
end.
