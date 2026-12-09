{ Etappe 34: Werte im Block merken – Schreiben über Adressen, var-Parameter,
  Aufrufe und verschachtelte Routinen müssen gemerkte Werte ungültig machen. }
program Merken;

var
  G, H: Integer;
  P: ^Integer;
  R: Real;

procedure SetzeVar(var X: Integer; W: Integer);
begin
  X := W
end;

procedure SetzeG;
begin
  G := 77
end;

procedure Aussen;
var
  L, M: Integer;
  Q: ^Integer;

  procedure Innen;
  begin
    L := L + 100
  end;

begin
  L := 1;
  M := L + 1;
  Innen;
  WriteLn('L nach Innen: ', L, ' M=', M);
  Q := @L;
  L := 5;
  M := L;
  Q^ := 9;
  WriteLn('L ueber Zeiger: ', L, ' M=', M)
end;

procedure VarPar(var A: Integer; var B: Integer);
var
  T: Integer;
begin
  T := A;
  B := 42;
  WriteLn('A=', A, ' T=', T)
end;

begin
  G := 1;
  H := G;
  SetzeVar(G, 2);
  WriteLn('G=', G, ' H=', H);
  G := 3;
  SetzeG;
  WriteLn('G=', G);
  New(P);
  G := 4;
  P := @G;
  P^ := 5;
  WriteLn('G=', G);
  H := 6;
  VarPar(H, H);
  R := 1.5;
  R := R * 2;
  P := @H;
  P^ := Trunc(R);
  WriteLn('H=', H, ' R=', R:0:1);
  Aussen
end.
