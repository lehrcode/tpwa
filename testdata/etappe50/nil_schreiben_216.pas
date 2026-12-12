program NilSchreiben;
var
  P: Pointer;
begin
  P := nil;
  WriteLn(1);
  Byte(P^) := 1
end.
