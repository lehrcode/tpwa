{$R+}
program OffenBereichC;
{ Index vom Typ LongWord, der nach dem Kürzen passen könnte }
var
  Feld: array[1..4] of Byte;
  X: LongWord;

function Lies(const A: array of Byte; I: LongWord): LongInt;
begin
  Lies := A[I]
end;

begin
  WriteLn(Lies(Feld, 3));
  X := $FFFFFFFF;
  WriteLn(Lies(Feld, X))
end.
