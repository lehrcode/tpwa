{ Etappe 32: zwei Zahlen in $M sind Stack und heapmax (wie Free Pascal) }
program Zwei;
{$M 1048576,655360}
var
  P: Pointer;
begin
  WriteLn('MemAvail: ', MemAvail, ', MaxAvail: ', MaxAvail);
  GetMem(P, 655360);
  WriteLn('alles vergeben, Rest ', MemAvail);
  FreeMem(P, 655360);
  GetMem(P, 655361)
end.
