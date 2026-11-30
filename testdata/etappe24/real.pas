program RealTest;
{ Gleitkomma unter win32: SSE2, Single und Comp im Speicher, Trunc/Round,
  Vergleiche, Ergebnisse in ST0. }
var
  X, Y: Real;
  S: Single;
  D: Double;
  C: Comp;
  I: Integer;
  L: LongInt;

function Half(V: Real): Real;
begin
  Half := V / 2
end;

function AsSingle(V: Real): Single;
begin
  AsSingle := V
end;

function AsComp(V: Real): Comp;
begin
  AsComp := V
end;

procedure SingleParam(V: Single; var W: Single);
begin
  W := V * 3;
  WriteLn('single ', V:0:6, ' ', W:0:6)
end;

procedure CompParam(V: Comp; var W: Comp);
begin
  W := V + 1;
  WriteLn('comp ', V:0:0, ' ', W:0:0)
end;

begin
  X := 1.5;
  Y := -2.25;
  WriteLn(X + Y:0:4, ' ', X - Y:0:4, ' ', X * Y:0:4, ' ', X / Y:0:4);
  WriteLn(-X:0:2, ' ', Abs(Y):0:2, ' ', Sqrt(2):0:10, ' ', Sqr(Y):0:4);
  WriteLn(Trunc(Y), ' ', Round(Y), ' ', Trunc(X), ' ', Round(X), ' ', Round(2.5), ' ', Round(-3.5));
  WriteLn(Int(Y):0:2, ' ', Frac(Y):0:2, ' ', Int(1E20):0:0);
  WriteLn(X < Y, ' ', X > Y, ' ', X <= 1.5, ' ', X >= 1.6, ' ', X = 1.5, ' ', X <> 1.5);
  S := 0.1;
  D := 0.1;
  WriteLn(S = D, ' ', S:0:10, ' ', D:0:10);
  C := 2.5;
  WriteLn(C:0:0, ' ', AsComp(3.5):0:0, ' ', AsComp(-2.5):0:0);
  WriteLn(Half(7):0:2, ' ', AsSingle(1 / 3):0:10);
  Half(1);
  SingleParam(1 / 3, S);
  C := 41;
  CompParam(C, C);
  WriteLn(C:0:0);
  L := 1000000;
  X := L;
  I := -3;
  WriteLn(X * I:0:1, ' ', L / 3:0:5, ' ', I / 2:0:2);
  X := 0;
  for I := 1 to 10 do
    X := X + 1 / I;
  WriteLn(X:0:12);
  WriteLn(1E300 * 10 > 1E308, ' ', Trunc(-0.5), ' ', Trunc(2147483647.0));
  WriteLn(Exp(1):0:10, ' ', Ln(10):0:10, ' ', Sin(1):0:10, ' ', Cos(1):0:10, ' ', ArcTan(1) * 4:0:10)
end.
