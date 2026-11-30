program Halt3;
{ Etappe 23: Schleife, if, Ausgabe einer Konstante und Halt(3) – das erste
  Programm, das auch als win32-.exe läuft. }
var
  I, S: Integer;
begin
  S := 0;
  for I := 1 to 10 do
    if Odd(I) then
      S := S + I;
  if S = 25 then
    WriteLn('Summe stimmt');
  Halt(3)
end.
