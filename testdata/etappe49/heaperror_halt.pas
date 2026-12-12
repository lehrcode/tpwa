{$M 65536,0,100000}
program HeapErrHalt;
{ Halt in der Funktion beendet das Programm, mit Exit-Prozedur }
var
  P: Pointer;

procedure Ende;
begin
  WriteLn('Ende ', ExitCode, ' ', ErrorAddr = nil)
end;

function HeapFunc(Size: Cardinal): Integer;
begin
  HeapFunc := 1;
  if Size > 0 then
    Halt(7)
end;

begin
  ExitProc := @Ende;
  HeapError := @HeapFunc;
  GetMem(P, 200000);
  WriteLn('nie')
end.
