program RegvarHalt;
{ Etappe 40: Halt in einer Schleife mit Registervariablen; die
  Exit-Prozedur sieht den Stand der globalen Variable, die sie ausgibt. }
var
  Stand: Integer;

procedure Ende;
begin
  WriteLn('Exit-Prozedur: Stand ', Stand, ', ExitCode ', ExitCode)
end;

procedure Rechne;
var
  I, S: Integer;
begin
  S := 0;
  for I := 1 to 100 do
  begin
    S := S + I;
    Stand := S;
    if S > 100 then
      Halt(3)
  end
end;

var
  K: Integer;
begin
  ExitProc := @Ende;
  for K := 1 to 3 do
    WriteLn('K = ', K);
  Rechne;
  WriteLn('nicht erreicht')
end.
