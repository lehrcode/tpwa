program Offen;
type
  TV = procedure(const A: array of string);
  TO1 = object
    constructor Init;
    procedure M(A: array of Byte); virtual;
  end;

constructor TO1.Init;
begin
end;

procedure TO1.M(A: array of Byte);
begin
end;

function F(var A: array of Real; B: array of LongInt): LongInt;
const
  L = Low(A);
begin
  F := High(B)
end;

begin
end.
