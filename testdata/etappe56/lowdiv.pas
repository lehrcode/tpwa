program LowDiv;
{ Etappe 56: Low(LongInt) div -1 mit Variablen (idiv läuft über). }
var
  A, B: LongInt;

procedure Teile;
begin
  WriteLn(A div B)
end;

begin
  A := Low(LongInt);
  B := -1;
  Teile
end.
