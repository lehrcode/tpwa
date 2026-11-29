program FrFreeMem;
var
  G: array[1..16] of Byte;
  P: Pointer;
begin
  GetMem(P, 16);
  FreeMem(P, 16);
  WriteLn('Heap ok');
  P := @G;
  FreeMem(P, 16)
end.
