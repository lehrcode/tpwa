{ Etappe 32: $M mit Stack und 0 ist heapmax 0, also kein Heap (bis 0.10.0 war
  die zweite Zahl heapmin) }
program ZweiNull;
{$M 65536,0}
var
  P: Pointer;
begin
  WriteLn('MemAvail: ', MemAvail);
  GetMem(P, 1)
end.
