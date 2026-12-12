program HeapErrWachsend;
{ ohne heapmax: Der Heap waechst, erst eine unmoegliche Groesse scheitert }
var
  P: Pointer;
  Oben, Voll: Integer;

function HeapFunc(Size: Cardinal): Integer;
begin
  HeapFunc := 1;
  if Size = 0 then
    Inc(Oben)
  else
    Inc(Voll)
end;

begin
  HeapError := @HeapFunc;
  GetMem(P, 3000000);
  WriteLn(P <> nil, ' ', Oben, ' ', Voll);
  FreeMem(P, 3000000);
  GetMem(P, High(Cardinal) - 100);
  WriteLn(P = nil, ' ', Oben, ' ', Voll)
end.
