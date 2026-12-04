{ heapmax aus $M begrenzt den Heap (unter wasip1 und win32 gleich) }
program HeapMax;
{$M 65536,0,100000}
var
  P: Pointer;
  N: LongInt;
begin
  WriteLn('MemAvail: ', MemAvail, ', MaxAvail: ', MaxAvail);
  N := 0;
  repeat
    GetMem(P, 10000);
    Inc(N)
  until MaxAvail < 10000;
  WriteLn(N, ' Bloecke, Rest ', MemAvail);
  FreeMem(P, 10000);
  WriteLn('nach FreeMem: ', MaxAvail);
  GetMem(P, 10000);
  GetMem(P, 10000)
end.
