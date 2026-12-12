program DisposeNil;
var
  P: ^Integer;
begin
  P := nil;
  WriteLn('vor');
  Dispose(P)
end.
