{ Etappe 32: heapmin wird beim Start bereitgestellt }
program HeapMin;
{$M 1048576,1048576,2097152}
var
  P, Q: Pointer;
begin
  WriteLn('MemAvail: ', MemAvail, ', MaxAvail: ', MaxAvail);
  GetMem(P, 1048576);
  GetMem(Q, 1048576);
  WriteLn('2 MB vergeben, Rest ', MemAvail);
  FreeMem(P, 1048576);
  FreeMem(Q, 1048576);
  WriteLn('MemAvail: ', MemAvail)
end.
