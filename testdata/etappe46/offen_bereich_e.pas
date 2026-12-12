{$R+}
program OffenBereichE;
{ Index vom Typ QWord, der nach dem Kürzen passen könnte }
var
  Feld: array[1..4] of Byte;
  X: QWord;

function Lies(const A: array of Byte; I: QWord): LongInt;
begin
  Lies := A[I]
end;

begin
  WriteLn(Lies(Feld, 3));
  X := $FFFFFFFFFFFFFFFF;
  WriteLn(Lies(Feld, X))
end.
