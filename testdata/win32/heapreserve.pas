{ Nur win32 (Etappe 32): Eine Reserve von fast 4 GB gelingt nie (Code,
  DLLs und Stack liegen im selben Adressraum); sie wird halbiert, bis sie
  gelingt, und begrenzt dann MemAvail. }
program HeapReserve;
{$M 1048576,0,4000000000}
var
  P: Pointer;
begin
  WriteLn('MemAvail < 4000000000: ', MemAvail < 4000000000);
  WriteLn('MemAvail >= 65536: ', MemAvail >= 65536);
  WriteLn('Vielfaches von 64 KB: ', MemAvail mod 65536 = 0);
  GetMem(P, 1048576);
  WriteLn('GetMem ok')
end.
