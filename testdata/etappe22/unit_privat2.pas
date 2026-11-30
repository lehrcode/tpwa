program UnitPrivat2;
{ private-Methode in der Methode eines Nachfahren aus einer anderen Unit }
uses Geom;
type
  TNeu = object(TBasis)
    procedure Mehr;
  end;

procedure TNeu.Mehr;
begin
  Intern
end;

begin
end.
