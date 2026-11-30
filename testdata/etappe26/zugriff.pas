program Zugriff;
{ Ein Zugriff außerhalb des Speichers, den keine Prüfung abfängt: unter
  wasip1 ein WASM-Trap, unter win32 eine Zugriffsverletzung (Ausnahmefilter,
  Etappe 26). Beides ist Runtime error 216 an der Stelle, danach laufen die
  Exit-Prozeduren. }
type
  PLong = ^LongInt;
var
  P: PLong;

procedure Ende;
begin
  WriteLn('Exit-Prozedur, ExitCode ', ExitCode)
end;

procedure Lies;
begin
  P := Ptr(0, $7FFFFFF0);
  WriteLn(P^)
end;

begin
  ExitProc := @Ende;
  WriteLn('vorher');
  Lies
end.
