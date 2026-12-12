type
  TObj = object
    procedure M;
  end;
var
  P: Pointer;

procedure TObj.M;
begin
  P := @M
end;

begin
end.
