type
  TObj = object
    N: Integer;
    procedure M;
    function F: Integer;
  end;
var
  O: TObj;
  P: Pointer;
  Z: ^TObj;

procedure TObj.M;
begin
end;
function TObj.F: Integer;
begin
end;
begin
  P := Addr(O.F)
end.
