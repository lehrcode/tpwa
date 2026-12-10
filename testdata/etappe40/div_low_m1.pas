program DivLowM1;
{ Etappe 40: Low(Int64) div -1 ist Laufzeitfehler 207 an der Zeile der
  Division (div durch die Konstante -1 braucht weiter eine Stelle). }
var
  X: Int64;

procedure Teile;
var
  Y: Int64;
begin
  Y := X div 7;
  WriteLn(Y);
  Y := X div -1;
  WriteLn(Y)
end;

begin
  X := Low(Int64);
  Teile
end.
