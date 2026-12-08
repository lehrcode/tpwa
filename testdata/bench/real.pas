program real;
{ Laufzeitmessung (Etappe 33): Schleife mit Real }
var
  I: Integer;
  X, Summe: Real;
begin
  Summe := 0;
  X := 0;
  for I := 1 to 20000000 do
  begin
    X := X + 0.5;
    Summe := Summe + Sqrt(X) * 1.5 - X / 3
  end;
  WriteLn(Summe:0:3)
end.
