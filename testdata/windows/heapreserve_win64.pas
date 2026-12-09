{ Nur win64 (Etappe 38): Der Adressraum reicht unter win64 fuer eine
  Reserve weit ueber 4 GB; sie gelingt ganz und begrenzt MemAvail. Belegt
  (MEM_COMMIT) wird nur, was GetMem braucht; Adressen ueber 4 GB prueft
  win64/adressen. }
program HeapReserve64;
{$M 1048576,0,17179869184}
var
  P: Pointer;
begin
  WriteLn('MemAvail = 16 GB: ', MemAvail = 17179869184);
  GetMem(P, 1048576);
  WriteLn('GetMem ok');
  WriteLn('MemAvail danach: ', MemAvail = 17179869184 - 1048576)
end.
