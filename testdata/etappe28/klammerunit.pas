unit KlammerUnit;
{ Interface mit leeren Klammern, Implementierung ohne (Etappe 28) }
interface
procedure Hallo();
function Zahl(): Integer;
implementation
procedure Hallo;
begin
  WriteLn('Hallo aus der Unit')
end;
function Zahl(): Integer;
begin
  Zahl := 7
end;
end.
