unit OffenUnit;

interface

procedure UnitVerarbeite(var A: array of LongInt);
function UnitSumme(A: array of LongInt): LongInt;

implementation

procedure UnitVerarbeite;
begin
  A[0] := A[0] + High(A)
end;

function UnitSumme(A: array of LongInt): LongInt;
var
  S: LongInt;
begin
  S := 0;
  while High(A) >= 0 do
  begin
    S := S + A[High(A)];
    A[0] := 0;
    Break
  end;
  UnitSumme := S
end;

end.
