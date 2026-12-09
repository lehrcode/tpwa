{ Etappe 32: heapmax bis High(Cardinal); der Heap ist hoechstens so gross wie
  der verfuegbare Bereich (wasip1: bis HeapTop, win32: die gelungene
  Reserve) }
program Gross;
{$M 1048576,0,4000000000}
var
  P: Pointer;
begin
  WriteLn('MemAvail > 0: ', MemAvail > 0);
  WriteLn('MemAvail <= 4000000000: ', MemAvail <= 4000000000);
  WriteLn('MaxAvail = MemAvail: ', MaxAvail = MemAvail);
  GetMem(P, 1000000);
  FreeMem(P, 1000000);
  WriteLn('GetMem ok')
end.
