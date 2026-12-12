program Nil216;
type
  TProc = procedure;
var
  P: Pointer;
begin
  WriteLn('vorher');
  P := nil;
  TProc(P)
end.
