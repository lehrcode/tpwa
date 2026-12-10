program RegvarRekursion;
{ Etappe 40: Rekursion mit vielen Registervariablen. Unter win64 belegt
  Tief alle sieben gesicherten Ganzzahlregister und xmm6-xmm15; jede Ebene
  muss sie fuer den Aufrufer sichern und wiederherstellen. }

function Tief(N: Integer; F: Double): Double;
var
  A, B, C, D, E, G, H, I: Integer;
  X0, X1, X2, X3, X4, X5, X6, X7, X8, X9, X10: Double;
begin
  A := N; B := N * 2; C := N * 3; D := N * 4; E := N * 5; G := N * 6; H := N * 7;
  X0 := F; X1 := F * 2; X2 := F * 3; X3 := F * 4; X4 := F * 5;
  X5 := F * 6; X6 := F * 7; X7 := F * 8; X8 := F * 9; X9 := F * 10; X10 := 0;
  for I := 1 to 3 do
  begin
    A := A + 1; B := B + 1; C := C + 1; D := D + 1; E := E + 1; G := G + 1; H := H + 1;
    X0 := X0 + 0.5; X1 := X1 + 0.5; X2 := X2 + 0.5; X3 := X3 + 0.5; X4 := X4 + 0.5;
    X5 := X5 + 0.5; X6 := X6 + 0.5; X7 := X7 + 0.5; X8 := X8 + 0.5; X9 := X9 + 0.5;
    X10 := X10 + I
  end;
  if N > 0 then
    X10 := X10 + Tief(N - 1, F + 1);
  { nach dem Aufruf muessen alle Werte noch stimmen }
  Tief := A + B + C + D + E + G + H + X0 + X1 + X2 + X3 + X4 + X5 + X6 + X7 + X8 + X9 + X10
end;

var
  K: Integer;
  R: Double;
begin
  for K := 0 to 4 do
  begin
    R := Tief(K, 1.25);
    WriteLn(K, ': ', R:0:2)
  end
end.
