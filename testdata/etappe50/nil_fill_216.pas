program NilFill;
var
  P: Pointer;
begin
  P := nil;
  FillChar(P^, 0, 1);
  WriteLn(1);
  FillChar(P^, 1, 1)
end.
