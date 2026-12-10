program RegvarExit;
{ Etappe 40: Laufzeitfehler, waehrend Werte in Registervariablen liegen.
  Gezaehlt schreibt nur die Schleife des Hauptprogramms; weil die
  Exit-Prozedur sie ausgibt, darf sie nicht ins Register. I, J, K und S
  liegen in Registern. }
var
  Gezaehlt: Integer;
  I, J, K, S: Integer;

procedure Ende;
begin
  WriteLn('Exit-Prozedur: Gezaehlt = ', Gezaehlt, ', ExitCode ', ExitCode)
end;

begin
  ExitProc := @Ende;
  K := 0;
  for I := 1 to 3 do
    for J := 1 to 4 do
      K := K + I * J;
  WriteLn('K = ', K);
  S := 0;
  for I := 1 to 10 do
  begin
    S := S + 1000 div (7 - I);
    Gezaehlt := I
  end;
  WriteLn('nicht erreicht ', S)
end.
