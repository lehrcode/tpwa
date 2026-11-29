program RoGlobal;
var
  T: PChar = 'Hallo';
begin
  WriteLn(T[0]);
  T[0] := 'h';
  WriteLn('nie')
end.
