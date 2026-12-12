program NilUmwandlung;
var
  P: Pointer;
begin
  P := nil;
  WriteLn(1);
  WriteLn(Byte(P^))
end.
