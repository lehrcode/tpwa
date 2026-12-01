program SmallIntVar;
{ SmallInt bleibt ein eigener Typ: als var-Argument für Integer Error 26 }
procedure P(var X: Integer);
begin
end;
var
  S: SmallInt;
begin
  P(S)
end.
