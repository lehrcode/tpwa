program StelleE;
{ Zweite Anweisung in derselben Zeile nach einem Aufruf }
type
  PLongInt = ^LongInt;

var
  X: LongInt;

procedure Eigen;
var
  Y: LongInt;
begin
  Y := 1;
  X := Y
end;

begin
  X := 0;
  Eigen; X := PLongInt(Ptr(0, $7FFFFFF0))^;
  WriteLn(X)
end.
