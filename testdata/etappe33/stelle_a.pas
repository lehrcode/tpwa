program StelleA;
{ Fehler nach einem Aufruf einer Laufzeitroutine in derselben Anweisung }
type
  PLongInt = ^LongInt;

var
  S: string;
  X: LongInt;
begin
  S := 'Hallo';
  X := Pos('l', S) + PLongInt(Ptr(0, $7FFFFFF0))^;
  WriteLn(X)
end.
