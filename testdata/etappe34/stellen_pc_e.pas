program StellenPcE;
{ Etappe 34: Fehler in der zweiten von zwei Anweisungen einer Zeile }
var
  A, B, C: LongInt;
begin
  A := 7;
  B := 0;
  C := A + 1;
  WriteLn(C);
  C := A * 2; C := C mod B;
  WriteLn(C)
end.
