program VarStreng;
{ Mit $V+ (Voreinstellung) muss der String-Typ eines var-Parameters passen.
  Nur var S: string ist offen und nimmt jeden String (Etappe 47). }
type
  Str20 = string[20];
var
  Kurz: string[10];
procedure Setze(var S: Str20);
begin
  S := 'x'
end;
begin
  Setze(Kurz)
end.
