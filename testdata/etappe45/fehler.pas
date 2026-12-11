program Fehler;
{ Etappe 45: Laufzeitfehler in einem Zweig der Sprungtabelle }
var
  I, N: Integer;

procedure Zweig(X: Integer);
begin
  case X of
    0: WriteLn('null');
    1: WriteLn('eins');
    2: WriteLn(10 div N);
    3: WriteLn('drei');
    4: WriteLn(20 mod N);
  else
    WriteLn('sonst');
  end;
end;

begin
  N := 0;
  for I := -1 to 4 do
    Zweig(I);
end.
