{$R+}
program Int64Test;
{ Bereichsprüfung: LongInt := Int64, LongInt := LongWord, Int64 := QWord }
var
  L: LongInt;
  I: Int64;
  Q: QWord;
  W: LongWord;
begin
  I := 2147483647;
  L := I;
  WriteLn(L);
  I := -1;
  W := 7;
  L := W;
  WriteLn(L);
  Q := 5;
  I := Q - 2;
  WriteLn(I);
  I := 2147483648;
  L := I;
  WriteLn('nicht erreicht');
end.
