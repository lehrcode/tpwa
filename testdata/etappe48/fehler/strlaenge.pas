program StrLaenge;
{$T+}
type T10 = string[10]; T20 = string[20];
var P: ^T10; A: T10; B: T20;
begin
  P := @A;
  P := @B;
end.
