program Vorfahr;
{$T+}
type
  A = object X: Integer; end;
  B = object(A) Y: Integer; end;
var PA: ^A; PB: ^B; VA: A; VB: B;
begin
  PA := @VB;
  PB := @VA;
end.
