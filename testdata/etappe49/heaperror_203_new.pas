{$M 65536,0,100000}
program HeapErr203New;
{ Ergebnis 0 bei New }
type
  Feld = array[1..200000] of Byte;
var
  P: ^Feld;
  Q: ^Byte;

function HeapFunc(Size: Cardinal): Integer;
begin
  if Size > 0 then
    WriteLn('voll ', Size);
  HeapFunc := 0
end;

begin
  HeapError := @HeapFunc;
  New(Q);
  New(P)
end.
