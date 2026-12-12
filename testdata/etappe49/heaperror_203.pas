{$M 65536,0,100000}
program HeapErr203;
{ Ergebnis 0: Runtime error 203 an der Anweisung des Programms, nicht in
  der Funktion }
var
  P: Pointer;

function HeapFunc(Size: Cardinal): Integer;
begin
  if Size > 0 then
    WriteLn('voll ', Size);
  HeapFunc := 0
end;

procedure Hole(N: Cardinal);
begin
  GetMem(P, N)
end;

begin
  HeapError := @HeapFunc;
  Hole(1000);
  Hole(200000)
end.
