{$R+}
program OffenBereichB;
{ Index -1, auch in einer inneren Prozedur und mit anderen Indextypen }
var
  Feld: array[1..300] of Byte;

procedure Lies(A: array of Byte; I: LongInt);

  procedure Innen(J: ShortInt; W: LongWord; Q: QWord; L: Int64; B: Byte);
  begin
    WriteLn(A[B], A[W], A[Q], A[L], A[299]);
    WriteLn(A[J])
  end;

begin
  Innen(I, 299, 299, 299, 255)
end;

begin
  Lies(Feld, 5);
  Lies(Feld, -1)
end.
