program Konstanten;
{ Char-Arrays als Wert von PChar-Konstanten und initialisierten Variablen }
uses Einheit;
type
  TBuf = array[0..7] of Char;
  TRec = record N: Integer; P: PChar end;
  TText = record N: Integer; A: TBuf end;
const
  F: array[0..5] of Char = 'fest!'#0;
  N = 2;
var
  B: TBuf; M: array[1..3] of TBuf; R: TText; U: TBuf absolute B;
  X: Integer = 5;   { im Datensegment, B im BSS }
const
  P0: PChar = B; P1: PChar = B + N; P2: PChar = 1 + B; P3: PChar = B + 4 - 1 + 2;
  PF: PChar = F; PF2: PChar = F + 1;
  PM: PChar = M[2]; PM1: PChar = M[3] + 1;
  PR: PChar = R.A; PR1: PChar = R.A + 1;
  PU: PChar = U + 1; PE: PChar = Puffer; PE1: PChar = Einheit.Puffer + 2; PEF: PChar = Fest + 1;
  L: array[0..3] of PChar = (B, 'Text', F + 2, nil);
  Q: TRec = (N: 7; P: B + 1);
  Z: Pointer = B + 3;
  C: ^Char = B;
var
  V: PChar = B; V1: PChar = B + 1;
  W: array[1..2] of TRec = ((N: 1; P: F), (N: 2; P: M[1]));
procedure Lokal(I: Integer);
const
  K: array[0..3] of Char = 'lok'#0;
  PK: PChar = K + 1;
var
  V2: PChar = B + 2; V3: PChar = K; T: TRec = (N: 3; P: F + 3);
begin
  WriteLn(I, ' ', PK, ' ', V2, ' ', V3, ' ', T.P);
  V2 := nil; V3 := nil; T.P := nil;
  if I > 0 then Lokal(I - 1)
end;
procedure Fuell(var A: TBuf; D: Char);
var I: Integer;
begin for I := 0 to 6 do A[I] := Chr(Ord(D) + I); A[7] := #0 end;
begin
  Fuell(B, 'a'); Fuell(M[1], 'A'); Fuell(M[2], 'H'); Fuell(M[3], 'O'); Fuell(R.A, '1');
  WriteLn(P0, ' ', P1, ' ', P2, ' ', P3, ' ', P0 = B, ' ', P1 - P0);
  WriteLn(PF, ' ', PF2, ' ', PM, ' ', PM1, ' ', PR, ' ', PR1);
  WriteLn(PU, ' ', PE, ' ', PE1, ' ', UP, ' ', PEF);
  WriteLn(L[0], ' ', L[1], ' ', L[2], ' ', L[3] = nil, ' ', Q.N, Q.P, ' ', PChar(Z), ' ', C^, X);
  WriteLn(V, ' ', V1, ' ', W[1].P, ' ', W[2].P);
  V1^ := '!'; Inc(V); WriteLn(V, ' ', B);
  Lokal(1)
end.
