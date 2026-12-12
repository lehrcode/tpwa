type
  PR = ^TR;
  TR = record X: Integer end;
var
  PP: ^PR;
begin
  with PP do
    X := 1
end.
