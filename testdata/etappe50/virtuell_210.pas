program Virtuell210;
type
  PObj = ^TObj;
  TObj = object
    constructor Init;
    procedure Zeige; virtual;
  end;
var
  O: PObj;

constructor TObj.Init;
begin
end;

procedure TObj.Zeige;
begin
  WriteLn(2)
end;

begin
  O := New(PObj);
  WriteLn(1);
  O^.Zeige
end.
