program AssignPChar;
{ Etappe 59: Assign nimmt weiter nur einen string, kein PChar (wie TP 7.0) }
var
  F: Text;
  P: PChar;
begin
  P := 'datei.txt';
  Assign(F, P)
end.
