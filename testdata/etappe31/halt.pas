library HaltLib;

var
  AltExit: Pointer;

procedure Aufraeumen;
begin
  WriteLn('ExitProc bei Halt: Code=', ExitCode);
  ExitProc := AltExit
end;

procedure Stoppe(Code: LongInt);
begin
  WriteLn('Vor Halt');
  Halt(Code)
end;

function Ping: LongInt;
begin
  Ping := 1
end;

exports
  Stoppe,
  Ping;

begin
  AltExit := ExitProc;
  ExitProc := @Aufraeumen
end.
