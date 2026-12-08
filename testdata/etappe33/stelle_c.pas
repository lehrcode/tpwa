program StelleC;
{ Fehler in einer Laufzeitroutine: Stelle des Aufrufs }
{$M 16384,0,65536}
var
  P: Pointer;
  R: Real;
begin
  R := 2;
  R := Ln(R);
  WriteLn('vor GetMem');
  GetMem(P, 1000000);
  WriteLn('nicht erreicht')
end.
