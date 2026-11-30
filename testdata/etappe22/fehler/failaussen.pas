program FailAussen;
{ Fail außerhalb eines Konstruktors }
type
  TA = object
    procedure M;
  end;

procedure TA.M;
begin
  Fail
end;

begin
end.
