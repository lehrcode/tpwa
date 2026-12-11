program FehlerSelektor;
{ Etappe 45: Laufzeitfehler bei der Auswertung des Selektors }
var
  N: Integer;

procedure Rechne(X: Integer);
begin
  WriteLn('vorher');
  case 100
    div X of
    0: WriteLn('null');
    1: WriteLn('eins');
    2: WriteLn('zwei');
    3: WriteLn('drei');
  else
    WriteLn('sonst');
  end;
end;

begin
  for N := 1 downto 0 do
    Rechne(N * 50);
end.
