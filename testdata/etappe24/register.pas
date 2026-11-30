program Register;
{ Tiefe Ausdruecke: mehr Zwischenwerte als Register, damit Werte in den
  Frame ausgelagert werden (Ganzzahl, Int64, Real), dazu Byte-Register
  (Vergleiche, Byte-Variablen) und feste Register (div, shl, Kopien). }
type
  TRec = record
    A, B: Integer;
    C: Byte;
    S: string[10];
  end;
var
  A, B, C, D, E, F, G, H: Integer;
  L1, L2, L3, L4: Int64;
  R1, R2, R3: Real;
  X: array[1..10] of Integer;
  Bs: array[1..10] of Byte;
  P: ^Integer;
  Rec, Rec2: TRec;
  Ok: Boolean;
  I: Integer;

function F3(P, Q, R: Integer): Integer;
begin
  F3 := P * 100 + Q * 10 + R
end;

begin
  A := 1; B := 2; C := 3; D := 4; E := 5; F := 6; G := 7; H := 8;
  WriteLn(((A + B) * (C + D)) + ((E + F) * (G + H)) - ((A * H) div (B + C)) * ((D - E) * (F - G)));
  WriteLn((A + (B + (C + (D + (E + (F + (G + (H + (A * (B * (C * (D - (E shl (F mod 4)))))))))))))));
  WriteLn((A < B) and (C < D) or (E > F) and not (G = H), ' ', (A shl C) shr B, ' ', H div C, ' ', H mod C, ' ', -H div C);
  L1 := 100000; L2 := 300000; L3 := -7; L4 := 3;
  WriteLn((L1 * L2 + L3 * L4) - ((L1 + L2) * (L3 - L4)) + (L1 div L4) * (L2 mod L4), ' ', (L1 < L2) = (L3 < L4));
  R1 := 1.5; R2 := 2.5; R3 := -0.5;
  WriteLn(((R1 + R2) * (R1 - R2) + (R2 * R3 - R1 / R2)) * ((R1 + (R2 + (R3 + (R1 * (R2 * (R3 + (R1 - (R2 / (R3 + 4)))))))))):0:6);
  for I := 1 to 10 do
  begin
    X[I] := I * I;
    Bs[I] := I * 30;
  end;
  WriteLn(X[X[2]] + X[X[3] - 6] * X[(A + B) * 2] - X[Bs[1] div 10], ' ', Bs[9], ' ', Bs[10] + Bs[9]);
  New(P);
  P^ := 42;
  P^ := P^ * 2 + X[P^ div 21];
  WriteLn(P^, ' ', F3(X[2], X[3] - 9, A + B));
  Dispose(P);
  Rec.A := 7; Rec.B := -1; Rec.C := 255; Rec.S := 'Hallo';
  Rec2 := Rec;
  Rec2.C := Rec2.C + 1;
  Rec2.S := Rec2.S + ' Welt!';
  WriteLn(Rec2.A, ' ', Rec2.B, ' ', Rec2.C, ' ', Rec2.S, ' ', Rec.S);
  Ok := (Rec.C > 200) and (Rec2.C = 0) and (Rec.A * Rec.B < 0) and (Rec.S < Rec2.S);
  WriteLn(Ok, ' ', Ord(Ok), ' ', Ord(not Ok));
  FillChar(X, SizeOf(X), 0);
  Move(Bs[2], Bs[1], 9);
  WriteLn(X[5], ' ', Bs[1], ' ', Bs[9], ' ', Bs[10]);
end.
