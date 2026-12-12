program DerefNil;
{ Zugriff auf ein Feld ueber nil ohne ^: Runtime error 216 }
type
  TR = record
    W, X: Integer
  end;
var
  P: ^TR;
begin
  P := nil;
  WriteLn('vor');
  with P do X := 1
end.
