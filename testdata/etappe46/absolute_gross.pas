program AbsoluteGross;
{ Überlagerungen, die größer sind als ihr Ziel: Nachbarn bleiben heil }
type
  TFeld = array[0..15] of LongInt;

var
  VorG: LongInt;
  G: Byte;
  NachG: LongInt;
  GF: TFeld absolute G;
  I1: LongInt = 11;
  I2: Byte = 22;
  I3: LongInt = 33;
  IF2: TFeld absolute I2;
  K: LongInt;

const
  C1: Byte = 5;
  C2: LongInt = 6;

var
  CF: array[0..3] of Word absolute C1;

procedure Fuelle(var F: TFeld; N: LongInt);
var
  I: LongInt;
begin
  for I := 0 to 15 do
    F[I] := N + I
end;

procedure Lokal;
var
  A: LongInt;
  B: Byte;
  C: LongInt;
  S: string[3];
  E: LongInt;
  BF: TFeld absolute B;
  SF: array[0..299] of Byte absolute S;
  I: LongInt;
begin
  A := 1;
  C := 2;
  E := 3;
  Fuelle(BF, 100);
  for I := 0 to 299 do
    SF[I] := 1;
  WriteLn(A, ' ', C, ' ', E, ' ', B, ' ', BF[15], ' ', SF[299])
end;

procedure Wert(A: LongInt; B: Byte; C: LongInt; D: Single; E: Double; S: string; Z: LongInt);
var
  BF: TFeld absolute B;
  DF: TFeld absolute D;
  EF: TFeld absolute E;
  SF: array[0..399] of Byte absolute S;
begin
  WriteLn(B, ' ', D: 0: 2, ' ', E: 0: 2, ' ', S);
  Fuelle(BF, 1);
  Fuelle(DF, 2);
  Fuelle(EF, 3);
  SF[399] := 9;
  WriteLn(A, ' ', B, ' ', C, ' ', BF[15], ' ', DF[15], ' ', EF[15], ' ', S, ' ', SF[399], ' ', Z)
end;

function Erg(N: LongInt): Byte;
var
  F: TFeld absolute Result;
  M: LongInt;
begin
  M := N;
  Fuelle(F, N);
  Inc(F[0], M)
end;

begin
  VorG := 1;
  NachG := 2;
  Fuelle(GF, 50);
  WriteLn(VorG, ' ', G, ' ', NachG, ' ', GF[15]);
  WriteLn(I1, ' ', I2, ' ', I3, ' ', IF2[0], ' ', IF2[15]);
  Fuelle(IF2, 7);
  WriteLn(I1, ' ', I2, ' ', I3, ' ', IF2[15]);
  WriteLn(CF[0], ' ', CF[3], ' ', C2);
  for K := 1 to 2 do
    Lokal;
  Wert(1, 2, 3, 4.5, 5.25, 'sechs', 7);
  WriteLn(Erg(20), ' ', SizeOf(G))
end.
