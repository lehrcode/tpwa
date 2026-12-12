{$M 65536,0,100000}
program HeapErr203StrNew;
{ Ergebnis 0 in StrNew: die Stelle ist der Aufruf im Programm }
uses Strings;
var
  P: Pointer;
  L: array[0..60000] of Char;

function HeapFunc(Size: Cardinal): Integer;
begin
  if Size > 0 then
    WriteLn('voll ', Size);
  HeapFunc := 0
end;

begin
  HeapError := @HeapFunc;
  GetMem(P, 50000);
  FillChar(L, 60000, 'x');
  L[60000] := #0;
  WriteLn(StrNew(L) = nil)
end.
