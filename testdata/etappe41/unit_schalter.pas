program UnitSchalter;
{ In einer Unit wirken O, D und R nur in IFOPT }
uses SchalterUnit;
var
  B: Byte;
  I: Integer;
begin
  Zeige;
  I := 300;
  B := I;               { ohne R+ im Programm: nicht geprüft }
  WriteLn(B);
end.
