library Fehler;

var
  AltExit: Pointer;

procedure Aufraeumen;
begin
  WriteLn('ExitProc: Code=', ExitCode);
  ExitProc := AltExit
end;

function Teile(A, B: LongInt): LongInt;
begin
  Teile := A div B
end;

exports
  Teile;

begin
  AltExit := ExitProc;
  ExitProc := @Aufraeumen
end.
