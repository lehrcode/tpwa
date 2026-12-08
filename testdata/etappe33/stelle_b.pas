program StelleB;
{ Fehler nach einem Aufruf einer eigenen Routine in derselben Anweisung }
type
  PLongInt = ^LongInt;

var
  X: LongInt;

function Eigen(N: LongInt): LongInt;
var
  Y: LongInt;
begin
  Y := N * 2;
  Eigen := Y
end;

begin
  X := Eigen(1) + PLongInt(Ptr(0, $7FFFFFF0))^;
  WriteLn(X)
end.
