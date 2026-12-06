library L;
type
  TRec = record
    X: Integer;
  end;
function Mache: TRec;
begin
  Result.X := 1
end;
exports
  Mache;
begin
end.
