program Aufzaehlung;
{ Aufzählungen mit festen Werten (Delphi 6, Etappe 29) }
type
  TFarbe = (Rot = 1, Gruen, Blau = 4, Weiss = 7);
  TNeg = (Minus = -3, Null = 0, Plus = 3);
  TMittel = (Anfang, Ende = 300);
  TGross = (Klein, Riesig = 70000);
  TDoppelt = (A = 1, B = 1, C);
  TBezug = (X = 5, Y = X, Z);
  TTeil = Gruen..Weiss;
var
  F: TFarbe;
  N: TNeg;
  Feld: array[TFarbe] of Integer;
  M: set of TFarbe;
  G: TGross;
  T: TTeil;
begin
  WriteLn(Ord(Rot), ' ', Ord(Gruen), ' ', Ord(Blau), ' ', Ord(Weiss), ' ', Ord(Low(TFarbe)), ' ', Ord(High(TFarbe)));
  WriteLn(SizeOf(TFarbe), ' ', SizeOf(TNeg), ' ', SizeOf(TMittel), ' ', SizeOf(TGross));
  WriteLn(Ord(Minus), ' ', Ord(B), ' ', Ord(C), ' ', Ord(Y), ' ', Ord(Z), ' ', A = B);
  for F := Low(TFarbe) to High(TFarbe) do
    Write(Ord(F), ' ');
  WriteLn;
  F := Succ(Blau);
  WriteLn(Ord(F), ' ', Ord(Pred(Gruen)), ' ', F = TFarbe(5), ' ', Ord(TFarbe(3)));
  Feld[Rot] := 10;
  Feld[Weiss] := 70;
  WriteLn(SizeOf(Feld), ' ', Feld[Rot] + Feld[Weiss]);
  M := [Rot, Weiss];
  WriteLn(Weiss in M, ' ', Blau in M);
  N := Minus;
  Inc(N);
  Dec(N, 0);
  WriteLn(Ord(N), ' ', Ord(Pred(Plus)));
  for F := Rot to Weiss do
    case F of
      Rot: Write('rot ');
      Blau, Weiss: Write('b/w ');
    else
      Write(Ord(F), '? ')
    end;
  WriteLn;
  G := Riesig;
  T := Blau;
  WriteLn(Ord(G), ' ', Ord(T), ' ', SizeOf(TTeil), ' ', Ord(High(TTeil)))
end.
