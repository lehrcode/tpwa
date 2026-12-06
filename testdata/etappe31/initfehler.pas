library InitFehler;

var
  AltExit: Pointer;
  X: LongInt;

procedure Aufraeumen;
begin
  WriteLn('Init-ExitProc: Code=', ExitCode);
  ExitProc := AltExit
end;

procedure Nichts;
begin
end;

exports
  Nichts;

begin
  AltExit := ExitProc;
  ExitProc := @Aufraeumen;
  X := 0;
  WriteLn(1 div X)
end.
