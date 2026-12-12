program DoppeltRoutine;
procedure A; begin end;
var P: Pointer;
begin
  P := @@A;
end.
