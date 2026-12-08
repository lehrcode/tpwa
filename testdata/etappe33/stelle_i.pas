program StelleI;
{ Zugriff über einen Zeiger in einer Anweisung ohne Aufruf, nach einer
  Anweisung, die keine Stelle braucht }
type
  PLongInt = ^LongInt;

var
  I, X: LongInt;
  P: PLongInt;

procedure Eigen;
begin
  I := 2
end;

begin
  Eigen;
  I := I + 1;
  P := Ptr(0, $7FFFFFF0);
  X := P^ + I;
  WriteLn(X)
end.
