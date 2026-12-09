program StellenPcA;
{ Etappe 34: Zugriff über nil im Rumpf einer Schleife ohne Aufrufe }
var
  P: ^LongInt;
  I, S: LongInt;
begin
  S := 0;
  P := nil;
  for I := 1 to 10 do
  begin
    S := S + I;
    if I = 5 then
      S := S + P^
  end;
  WriteLn(S)
end.
