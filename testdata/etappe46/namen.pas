program Namen;
{ library, exports und absolute sind gewoehnliche Bezeichner }
var
  Library, Exports: Integer;

procedure Absolute;
begin
  WriteLn('absolute ', Library + Exports)
end;

begin
  library := 1;
  exports := 2;
  absolute
end.
