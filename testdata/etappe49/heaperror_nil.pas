{$M 65536,0,100000}
program HeapErrNil;
{ HeapError wieder nil: Runtime error 203 wie ohne Funktion }
var
  P: Pointer;

function HeapFunc(Size: Cardinal): Integer;
begin
  HeapFunc := 1
end;

begin
  HeapError := @HeapFunc;
  GetMem(P, 200000);
  WriteLn(P = nil);
  HeapError := nil;
  GetMem(P, 200000)
end.
