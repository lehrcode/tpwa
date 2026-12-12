{$M 65536,0,100000}
program HeapErrFehler;
{ Laufzeitfehler in der Funktion, Exit-Prozedur mit Halt }
var
  P: Pointer;

procedure Ende;
begin
  WriteLn('Ende ', ExitCode);
  Halt(3)
end;

function HeapFunc(Size: Cardinal): Integer;
var
  I: Integer;
begin
  HeapFunc := 1;
  if Size = 0 then
    Exit;
  I := 0;
  WriteLn(10 div I)
end;

begin
  ExitProc := @Ende;
  HeapError := @HeapFunc;
  GetMem(P, 200000);
  WriteLn('nie')
end.
