program UnitPrivat;
{ private-Feld von außerhalb der Unit }
uses Geom;
var
  B: TBasis;
begin
  B.Init(1);
  B.Geheim := 2
end.
