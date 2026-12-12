program OhneKonstruktor210;
{ virtueller Aufruf ohne Konstruktor (global): Runtime error 210 }
type
  TBasis = object
    N: Integer;
    procedure Rufe;
    procedure Zeige; virtual;
  end;

procedure TBasis.Rufe;
begin
  Zeige
end;

procedure TBasis.Zeige;
begin
  WriteLn('nie')
end;

var
  B: TBasis;
begin
  B.N := 1;
  WriteLn(B.N);
  B.Rufe
end.
