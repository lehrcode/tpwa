program Arrays;
{ Etappe 40: globale Arrays mit Index (win64: [Index*Groesse+Adresse]),
  Untergrenzen 0, 1 und -5, Elemente mit 1, 2, 4, 8 und 12 Byte, Index in
  einer Registervariable und im Speicher; das letzte Array liegt am Ende
  der Daten. }
type
  T12 = record
    A, B, C: LongInt
  end;
var
  A1: array[0..9] of Byte;
  A2: array[1..10] of Word;
  A4: array[-5..4] of LongInt;
  A8: array[0..9] of Int64;
  A12: array[-5..4] of T12;
  Ende: array[1..100000] of LongInt;
  I, S: Integer;
  K: Integer;

procedure Speicher;
var
  P: ^Integer;
  J: Integer;
begin
  { J im Speicher, weil die Adresse genommen wird }
  P := @J;
  J := 3;
  WriteLn(A1[J], ' ', A2[J + 1], ' ', A4[J - 5], ' ', A8[J], ' ', A12[J - 5].B, ' ', P^)
end;

begin
  for I := 0 to 9 do
  begin
    A1[I] := I * 30;
    A2[I + 1] := I * 7000;
    A4[I - 5] := (I - 5) * 100000;
    A8[I] := Int64(I) * 10000000000;
    A12[I - 5].A := I;
    A12[I - 5].B := I * I;
    A12[I - 5].C := -I
  end;
  for I := 1 to 100000 do
    Ende[I] := I;
  S := 0;
  for I := 0 to 9 do
    S := S + A1[I] + A2[I + 1] + A4[I - 5] + A12[I - 5].A + A12[I - 5].B + A12[I - 5].C;
  WriteLn('S = ', S);
  WriteLn('A8 = ', A8[0] + A8[9], ' ', A8[5]);
  WriteLn('Ende = ', Ende[1], ' ', Ende[100000], ' ', Ende[99999] + Ende[2]);
  K := -5;
  WriteLn(A4[K], ' ', A12[K].A, ' ', A12[K + 9].C);
  Speicher
end.
