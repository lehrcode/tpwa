type
  PR = ^TR;
  TR = record X: Integer end;
var
  PP: ^PR;
begin
  PP.X := 1
end.
