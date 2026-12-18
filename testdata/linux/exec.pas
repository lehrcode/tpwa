program ExecTest;
{ Exec unter linux64 (Etappe 56): das eigene Programm als Kind mit
  Argumenten nach den Regeln von Windows, Exit-Code, Ende durch SIGINT
  ($100) und andere Signale (128 + Nummer), Fehler in DosError. }
uses Dos;
var
  I: Integer;
begin
  if ParamCount > 0 then
  begin
    for I := 1 to ParamCount do
      WriteLn('  Kind ', I, ': [', ParamStr(I), ']');
    Halt(ParamCount)
  end;
  Exec(ParamStr(0), 'eins "zwei drei" vier\"fünf "a\\"b c\\\"d');
  WriteLn('DosError ', DosError, ', DosExitCode ', DosExitCode);
  Exec('/bin/sh', '-c "exit 42"');
  WriteLn('DosError ', DosError, ', DosExitCode ', DosExitCode);
  Exec('/bin/sh', '-c "kill -INT $$"');
  WriteLn('SIGINT: DosError ', DosError, ', DosExitCode ', DosExitCode);
  Exec('/bin/sh', '-c "kill -KILL $$"');
  WriteLn('SIGKILL: DosError ', DosError, ', DosExitCode ', DosExitCode);
  Exec('gibt-es-nicht', '');
  WriteLn('fehlt: DosError ', DosError);
  Exec('/proc', '');
  WriteLn('Verzeichnis: DosError ', DosError);
  WriteLn('DiskFree ', DiskFree(0) > 0, ', DiskSize ', DiskSize(0) >= DiskFree(0), ', C: ', DiskFree(3));
  WriteLn('DosVersion ', Lo(DosVersion) >= 2)
end.
