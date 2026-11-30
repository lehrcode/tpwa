program NewOhneKonstruktor;
{ Das zweite Argument von New muss ein Konstruktor sein }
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
  New(P, M)
end.
