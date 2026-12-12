{$R+}
program OffenBereichF;
{ konstanter Index über High }
var
  Feld: array[1..4] of Byte;

procedure Lies(const A: array of Byte);
begin
  WriteLn(A[3]);
  WriteLn(A[4])
end;

begin
  Lies(Feld)
end.
