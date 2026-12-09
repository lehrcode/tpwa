program StellenPcH;
{ Etappe 34: Fehler in einer Schleifenbedingung }
var
  A, B: LongInt;
begin
  A := 100;
  B := 3;
  while A div B > 0 do
  begin
    A := A - 10;
    B := B - 1
  end;
  WriteLn(A)
end.
