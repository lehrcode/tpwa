library L;
type
  TCb = procedure(X: LongInt); stdcall;
procedure Ruf(P: TCb);
begin
end;
exports
  Ruf;
begin
end.
