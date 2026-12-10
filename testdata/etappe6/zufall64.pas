{ Random mit Bereichen über High(LongInt): zwei Schritte des Generators
  ergeben eine 64-Bit-Zahl. Kleinere Bereiche liefern dieselbe Folge wie
  bisher, auch mit einem Int64 als Argument. }
program Zufall64;

var
  G, R, Mx, Mn: Int64;
  Q: QWord;
  A: LongInt;
  I: Integer;

begin
  RandSeed := 42;
  A := Random(1000);
  RandSeed := 42;
  G := 1000;
  WriteLn('gleiche Folge: ', Random(G) = A);

  RandSeed := 1;
  G := 5000000000;
  Mx := 0;
  Mn := G;
  for I := 1 to 10000 do
  begin
    R := Random(G);
    if (R < 0) or (R >= G) then
      WriteLn('ausserhalb: ', R);
    if R > Mx then
      Mx := R;
    if R < Mn then
      Mn := R
  end;
  WriteLn('ueber 2^32: ', Mx > 4294967296, ', klein: ', Mn < 1000000);

  RandSeed := 7;
  for I := 1 to 3 do
    Write(Random(10000000000), ' ');
  WriteLn;
  RandSeed := 7;
  WriteLn(Random(4294967296), ' ', Random(High(Int64)));

  Q := 6000000000;
  WriteLn('QWord: ', Random(Q) < Q);
  G := 0;
  Write(Random(G), ' ');
  G := -5;
  WriteLn(Random(G))
end.
