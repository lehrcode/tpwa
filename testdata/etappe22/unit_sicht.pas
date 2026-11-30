program UnitSicht;
{ Überschriebene virtuelle Methode darf ihre Sichtbarkeit nicht verringern }
uses Geom;
type
  TNeu = object(TBasis)
  private
    procedure Zeige; virtual;
  end;

procedure TNeu.Zeige;
begin
end;

begin
end.
