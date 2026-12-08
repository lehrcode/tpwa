program rmw;
{ x := x op e als Rechenbefehl im Speicher (Etappe 33) }
type
  TKlein = 0..200;
  TPunkt = record
    X, Y: Integer;
    Flags: Byte
  end;
var
  G, T, I: Integer;
  B: Byte;
  W: Word;
  S: ShortInt;
  K: TKlein;
  L: LongWord;
  P: TPunkt;
  A: array[1..5] of Integer;
  BA: array[1..3] of Byte;
  PI: ^Integer;

function F: Integer;
begin
  T := 100;
  F := 1
end;

procedure Lokal;
var
  X: Integer;
  Y: Word;
begin
  X := 10;
  X := X + 5;
  X := X - 20;
  X := 3 + X;
  X := X xor 255;
  Y := 1;
  Y := Y - 2;
  WriteLn(X, ' ', Y)
end;

begin
  G := 1;
  G := G + 1;
  G := G - 1;
  G := G + 1000;
  G := G and $FF;
  G := G or $100;
  G := G xor 3;
  G := 10 - G;
  WriteLn(G);
  B := 250;
  B := B + 10;
  I := 7;
  B := B + I;
  W := 65535;
  W := W + 1;
  W := W - 1;
  W := W + 1000;
  S := 127;
  S := S + 1;
  K := 200;
  K := K + 100;
  L := 0;
  L := L - 1;
  WriteLn(B, ' ', W, ' ', S, ' ', K, ' ', L);
  Inc(G);
  Inc(G, 10);
  Dec(G, 3);
  Dec(B, 20);
  Inc(W, 70000);
  WriteLn(G, ' ', B, ' ', W);
  { F ändert T: T wird erst nach F gelesen }
  T := 1;
  T := T + F;
  WriteLn(T);
  T := 1;
  T := F + T;
  WriteLn(T);
  { Records, Arrays, Zeiger }
  P.X := 5;
  P.X := P.X + 3;
  P.Flags := 1;
  P.Flags := P.Flags or 4;
  for I := 1 to 5 do
    A[I] := I;
  for I := 1 to 5 do
    A[I] := A[I] + I * 10;
  for I := 1 to 3 do
  begin
    BA[I] := 250;
    BA[I] := BA[I] + I * 3
  end;
  New(PI);
  PI^ := 40;
  PI^ := PI^ - 50;
  WriteLn(P.X, ' ', P.Flags, ' ', A[1], ' ', A[5], ' ', BA[1], ' ', BA[3], ' ', PI^);
  Dispose(PI);
  Lokal
end.
