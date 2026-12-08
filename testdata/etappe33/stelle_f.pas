program StelleF;
{ Fehler in einer Exit-Prozedur }
var
  Alt: Pointer;
  R: Real;

procedure Ende;
begin
  ExitProc := Alt;
  R := 0;
  WriteLn(Ln(R))
end;

begin
  Alt := ExitProc;
  ExitProc := @Ende;
  WriteLn('Hauptprogramm')
end.
