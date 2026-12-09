program Argumente;
{ Etappe 37: Rekursion mit mehr als vier gemischten Ganzzahl- und
  Gleitkommaargumenten (Register und Stack), Ergebnisse in rax und xmm0,
  verschachtelte Routinen mit Static Link, prozedurale Werte }
type
  TF = function(A: LongInt; X: Double; B: Int64; Y: Double; C: Byte; Z: Single): Double;

function Misch(A: LongInt; X: Double; B: Int64; Y: Double; C: Byte; Z: Single): Double;
begin
  if A <= 0 then
    Misch := X + Y + Z + B + C
  else
    Misch := Misch(A - 1, X * 2, B + A, Y - 1, C + 1, Z / 2) + A
end;

function Viele(A, B, C, D, E, F, G, H: Int64; X1, X2, X3, X4, X5: Double): Double;
begin
  Viele := A - B + C - D + E - F + G - H + X1 * X2 + X3 * X4 + X5
end;

function Fib(N: LongInt): Int64;
begin
  if N < 2 then
    Fib := N
  else
    Fib := Fib(N - 1) + Fib(N - 2)
end;

function Ebene1(A: LongInt; X: Double): Double;
var
  Z: Double;
  K: LongInt;

  function Ebene2(B: LongInt): Double;

    function Ebene3(C: LongInt; Y: Double): Double;
    begin
      K := K + C;
      Ebene3 := Z + A + B + C + X + Y
    end;

  begin
    if B > 0 then
      Ebene2 := Ebene3(B, 0.5) + Ebene2(B - 1)
    else
      Ebene2 := 0
  end;

begin
  Z := 100;
  K := 0;
  Ebene1 := Ebene2(3) + K
end;

var
  F: TF;
  R: Double;
begin
  WriteLn(Misch(5, 1.5, 10, 2.25, 3, 8):0:4);
  F := Misch;
  R := F(3, 0.5, -7, 1, 250, 0.75);
  WriteLn(R:0:4);
  WriteLn(Viele(1, 2, 3, 4, 5, 6, 7, 8, 1.5, 2, 3, 4.5, -0.25):0:4);
  WriteLn(Fib(25));
  WriteLn(Ebene1(2, 0.25):0:2)
end.
