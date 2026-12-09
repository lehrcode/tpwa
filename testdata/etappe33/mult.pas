program mult;
{ Multiplikation mit Konstanten: shl, add, neg, lea statt imul (Etappe 33);
  mit LongInt, damit auch unter win64 der 32-Bit-Ueberlauf geprueft wird }
var
  I, J: LongInt;
  B: Byte;
  W: Word;
  S: ShortInt;
  Aufrufe: LongInt;
  Werte: array[1..7] of LongInt;

function F: LongInt;
begin
  Aufrufe := Aufrufe + 1;
  F := 7
end;

procedure Zeige(X: LongInt);
begin
  WriteLn(X, ': ', X * 0, ' ', X * 1, ' ', X * (-1), ' ', X * 2, ' ', X * (-2), ' ',
    X * 3, ' ', X * 5, ' ', X * 9, ' ', X * 1024, ' ', X * $40000000, ' ',
    X * (-8), ' ', X * (-MaxLongInt - 1), ' ', X * 6, ' ', 4 * X)
end;

begin
  Werte[1] := 0;
  Werte[2] := 1;
  Werte[3] := -1;
  Werte[4] := 7;
  Werte[5] := 12345;
  Werte[6] := MaxLongInt;
  Werte[7] := -MaxLongInt - 1;
  for I := 1 to 7 do
    Zeige(Werte[I]);
  { Kürzung bei kleinen Typen }
  B := 200;
  B := B * 2;
  W := 40000;
  W := W * 3;
  S := -100;
  S := S * 3;
  WriteLn(B, ' ', W, ' ', S);
  B := 3;
  B := B * 128;
  S := 5;
  S := S * (-32);
  WriteLn(B, ' ', S);
  { F * 0 ruft F trotzdem auf }
  Aufrufe := 0;
  J := F * 0;
  WriteLn(J, ' ', Aufrufe);
  J := 0 * F;
  WriteLn(J, ' ', Aufrufe);
  { 0 - x }
  J := 17;
  J := 0 - J;
  WriteLn(J)
end.
