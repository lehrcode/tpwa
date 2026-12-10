{$R+}
program ChrTest;
{ Bereichsprüfung: Chr (TP-ANNAHME) }
var
  I: Integer;
begin
  I := 72;
  WriteLn(Chr(I), Chr(I + 33));
  I := 256;
  WriteLn(Chr(I));
  WriteLn('nicht erreicht');
end.
