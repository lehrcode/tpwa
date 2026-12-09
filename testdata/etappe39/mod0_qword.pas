program Mod0QWord;
{ Etappe 39: mod 0 mit QWord ist Runtime error 200 an der Stelle; die
  Exit-Prozedur laeuft danach mit ExitCode 200. }
var
  A, B: QWord;

procedure Ende;
begin
  WriteLn('Exit-Prozedur, ExitCode ', ExitCode)
end;

function Rest(X, Y: QWord): QWord;
begin
  Rest := X mod Y
end;

begin
  ExitProc := @Ende;
  A := High(QWord);
  B := 0;
  WriteLn(Rest(A, 10));
  WriteLn(Rest(A, B))
end.
