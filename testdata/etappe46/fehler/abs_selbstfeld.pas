program T;
type
  TO1 = object
    X: LongInt;
    procedure P;
  end;

procedure TO1.P;
var
  A: Byte absolute X;
begin
end;

begin
end.
