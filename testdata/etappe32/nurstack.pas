{ Etappe 32: eine Zahl in $M setzt nur die Stackgroesse; der Heap bleibt
  wie ohne $M }
program NurStack;
{$M 65536}
var
  P: Pointer;
begin
  WriteLn('MemAvail > 100000000: ', MemAvail > 100000000);
  GetMem(P, 10000000);
  WriteLn('GetMem ok')
end.
