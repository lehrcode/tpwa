program StellenPcG;
{ Etappe 34: Fehler in einer Laufzeitroutine meldet die Stelle des Aufrufers }
var
  F: Text;
  I: LongInt;
begin
  for I := 1 to 3 do
    WriteLn(I);
  Assign(F, 'gibtesnicht.txt');
  Reset(F);
  WriteLn('nicht erreicht')
end.
