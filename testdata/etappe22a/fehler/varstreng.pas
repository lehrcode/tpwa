program VarStreng;
{ Mit $V+ (Voreinstellung) muss der String-Typ eines var-Parameters passen. }
var
  Kurz: string[10];
procedure Setze(var S: string);
begin
  S := 'x'
end;
begin
  Setze(Kurz)
end.
