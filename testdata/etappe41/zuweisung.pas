{$R+}
program Zuweisung;
{ Bereichsprüfung: Zuweisung an Byte }
var
  B: Byte;
  W: Word;
  I: Integer;
begin
  B := 254;
  B := B + 1;
  WriteLn(B);
  W := 65535;
  I := -1;
  WriteLn(W, ' ', I);
  B := B + 1;
  WriteLn('nicht erreicht');
end.
