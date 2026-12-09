program StellenPcC;
{ Etappe 34: Gleitkomma -> Ganzzahl außerhalb des Bereichs }
var
  R: Real;
  I: LongInt;
begin
  R := 1.5;
  I := Trunc(R);
  WriteLn(I);
  R := R * 1E30;
  I := Round(R);
  WriteLn(I)
end.
