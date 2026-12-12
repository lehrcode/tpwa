{$R+}
program OffenBereichD;
{ Index vom Typ Int64, der nach dem Kürzen passen könnte }
var
  Feld: array[1..4] of Byte;
  X: Int64;

function Lies(const A: array of Byte; I: Int64): LongInt;
begin
  Lies := A[I]
end;

begin
  WriteLn(Lies(Feld, 3));
  X := $100000000;
  WriteLn(Lies(Feld, X))
end.
