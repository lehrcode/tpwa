program NilParameter;
var
  P: Pointer;

procedure Q(var X);
begin
  WriteLn(2)
end;

begin
  P := nil;
  WriteLn(1);
  Q(P^)
end.
