program OhneKonstruktor210;
{ virtueller Aufruf ohne Konstruktor (heap): Runtime error 210 }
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
  P: ^TBasis;
begin
  New(P);
  P^.N := 1;
  WriteLn(P^.N);
  P^.Zeige
end.
