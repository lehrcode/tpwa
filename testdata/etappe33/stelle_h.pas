program StelleH;
{ Fehler in einer until-Bedingung: gemeldet wird die Zeile der Bedingung }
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
  repeat
    R := R - 1;
    Eigen
  until
    Ln(R) < -100
end.
