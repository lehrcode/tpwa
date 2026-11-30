program DisposeOhneDestruktor;
{ Das zweite Argument von Dispose muss ein Destruktor sein }
type
  PA = ^TA;
  TA = object
    procedure M;
  end;

procedure TA.M;
begin
end;

var
  P: PA;
begin
  Dispose(P, M)
end.
