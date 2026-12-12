program DoppeltConst;
type T = procedure;
procedure A; begin end;
const C: T = A;
var P: Pointer;
begin
  P := @C;
  P := @@C;
end.
