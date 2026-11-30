program UnitOk;
{ Etappe 22: Nachfahr eines Objekttyps aus einer Unit; public-Teile sind
  überall sichtbar, private nur in der Unit. }
uses Geom;

type
  TAbgeleitet = object(TBasis)
    procedure Zeige; virtual;
  end;

procedure TAbgeleitet.Zeige;
begin
  WriteLn('Abgeleitet ', Wert, ' ', Doppelt);
  inherited Zeige
end;

var
  A: TAbgeleitet;
  B: TBasis;
begin
  B.Init(3);
  B.Zeige;
  Teste(B);
  A.Init(4);
  A.Zeige;
  Teste(A)
end.
