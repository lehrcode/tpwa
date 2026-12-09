program StellenPcB;
{ Etappe 34: idiv durch 0 in einer Variablen }
var
  A, B, C: LongInt;
begin
  A := 10;
  B := 0;
  WriteLn('vorher');
  C := A div B;
  WriteLn(C)
end.
