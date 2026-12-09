program Erstes;
{ Erstes 64-Bit-Windows-Programm (Etappe 36): Schleife, if, WriteLn und Halt(3). }
var
  I, S: Integer;
begin
  S := 0;
  for I := 1 to 10 do
    if I mod 2 = 0 then
      S := S + I;
  WriteLn('Summe = ', S);
  if S = 30 then
    Halt(3);
  Halt(1)
end.
