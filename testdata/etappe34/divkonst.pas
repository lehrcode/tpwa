program divkonst;
{ Etappe 34: div und mod durch Konstanten (win32: Schieben und
  Multiplikation statt idiv), gleiche Ausgabe wie unter wasip1 }
const
  Werte: array[1..12] of LongInt = (0, 1, -1, 7, -7, 100, -100, 99999,
    -100001, 2147483647, -2147483647, -2147483648);
var
  I: Integer;
  X: LongInt;
  W: LongWord;
  B: Byte;

procedure Zeile(X: LongInt);
begin
  Write(X, ':');
  Write(' ', X div 2, ' ', X mod 2);
  Write(' ', X div -2, ' ', X mod -2);
  Write(' ', X div 3, ' ', X mod 3);
  Write(' ', X div 7, ' ', X mod 7);
  Write(' ', X div -7, ' ', X mod -7);
  Write(' ', X div 10, ' ', X mod 10);
  Write(' ', X div 100000, ' ', X mod 100000);
  Write(' ', X div $40000000, ' ', X mod $40000000);
  Write(' ', X div 2147483647, ' ', X mod 2147483647);
  Write(' ', X div 1, ' ', X mod 1);
  WriteLn
end;

procedure ZeileW(W: LongWord);
begin
  Write(W, ':');
  Write(' ', W div 2, ' ', W mod 2);
  Write(' ', W div 3, ' ', W mod 3);
  Write(' ', W div 7, ' ', W mod 7);
  Write(' ', W div 10, ' ', W mod 10);
  Write(' ', W div 100000, ' ', W mod 100000);
  Write(' ', W div 2147483647, ' ', W mod 2147483647);
  Write(' ', W div LongWord($80000000), ' ', W mod LongWord($80000000));
  Write(' ', W div LongWord(3000000000), ' ', W mod LongWord(3000000000));
  Write(' ', W div 1, ' ', W mod 1);
  WriteLn
end;

function Zaehle(var N: Integer): LongInt;
begin
  Inc(N);
  Zaehle := N * 10
end;

begin
  for I := 1 to 12 do
    Zeile(Werte[I]);
  for I := 1 to 12 do
    ZeileW(LongWord(Werte[I]));
  ZeileW(4294967295);
  ZeileW(3000000000);
  ZeileW(2999999999);
  { Low(LongInt) durch -1 und Teiler mit kleinen Typen }
  X := -2147483647;
  WriteLn(X div -1, ' ', X mod -1);
  B := 250;
  WriteLn(B div 7, ' ', B mod 7, ' ', B div 8, ' ', B mod 8);
  { der Dividend wird auch bei 1 ausgewertet }
  I := 0;
  X := Zaehle(I) div 1 + Zaehle(I) mod 1;
  WriteLn(X, ' ', I);
  { in Ausdrücken mit mehreren Divisionen }
  W := 123456789;
  WriteLn(W div 10 mod 10, ' ', (W div 1000) mod 1000, ' ', W mod 97 * 3)
end.
