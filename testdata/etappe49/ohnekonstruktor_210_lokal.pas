program OhneKonstruktor210;
{ virtueller Aufruf ohne Konstruktor (lokal): Runtime error 210 }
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

procedure Lokal;
var
  B: TBasis;
begin
  B.N := 1;
  WriteLn(B.N);
  B.Zeige
end;

begin
  Lokal
end.
