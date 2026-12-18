program LowDiv64;
{ Etappe 56: Low(Int64) div -1 mit Variablen (idiv läuft über). }
var
  A, B: Int64;

procedure Teile;
begin
  WriteLn(A div B)
end;

begin
  A := Low(Int64);
  B := -1;
  Teile
end.
