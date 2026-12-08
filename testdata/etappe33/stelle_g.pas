program StelleG;
{ Fehler in einer while-Bedingung, nachdem der Rumpf mit einem Aufruf
  einer eigenen Routine endete: gemeldet wird die Zeile der Bedingung }
var
  R: Real;

procedure Eigen;
var
  X: LongInt;
begin
  X := 1;
  X := X + 1
end;

begin
  R := 3;
  while Ln(R) > -100 do
  begin
    R := R - 1;
    Eigen
  end
end.
