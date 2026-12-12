{$R+}
program Bereich201;
var
  B: array[1..SizeOf(Pointer)] of Byte;
  I: Integer;
begin
  I := SizeOf(Pointer);
  B[I] := 1;
  WriteLn(B[I]);
  I := I + 1;
  B[I] := 1
end.
