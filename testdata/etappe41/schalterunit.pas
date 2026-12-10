unit SchalterUnit;
{$R+,O-}
interface
procedure Zeige;
implementation
procedure Zeige;
var
  B: Byte;
  I: Integer;
begin
  {$IFOPT R+} WriteLn('Unit R+'); {$ENDIF}
  {$IFOPT O-} WriteLn('Unit O-'); {$ENDIF}
  I := 300;
  B := I;
  WriteLn('Unit ', B);
end;
end.
