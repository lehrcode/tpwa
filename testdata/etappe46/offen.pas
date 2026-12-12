program OffenTest;
{ Offene Array-Parameter (Etappe 46) }
type
  TPunkt = record
    X, Y: LongInt;
  end;
  TMenge = set of 0..31;
  TZeile = array[1..3] of LongInt;
  TFarbe = (Rot, Gruen, Blau);
  TReal7 = array[1..7] of Real;
  TPaar = array[0..1] of LongInt;

const
  Fest: array[1..4] of LongInt = (10, 20, 30, 40);
  Gruss = 'Hallo, benannt';

var
  List1: array[0..99] of Real;
  List2: TReal7;
  Einzeln: Real;
  P: Pointer;

{ aus dem Handbuch }
procedure Clear(var A: array of Real);
var
  I: Word;
begin
  for I := 0 to High(A) do
    A[I] := 0
end;

function Sum(const A: array of Real): Real;
var
  I: LongInt;
  S: Real;
begin
  S := 0;
  for I := 0 to High(A) do
    S := S + A[I];
  Sum := S
end;

procedure PrintStr(const S: array of Char);
var
  I: LongInt;
begin
  Write(High(S), ': ');
  for I := 0 to High(S) do
    if S[I] <> #0 then
      Write(S[I])
    else
      Write('#0');
  WriteLn
end;

procedure WertStr(S: array of Char);
begin
  S[0] := '*';
  PrintStr(S)
end;

procedure Bytes(A: array of Byte);
begin
  Inc(A[0]);
  Write(Low(A), '..', High(A), ' ', SizeOf(A), ' ', SizeOf(A[0]), ': ', A[0], ' ', A[High(A)]);
  WriteLn
end;

procedure Ganze(A: array of LongInt);
var
  I, S: LongInt;
begin
  S := 0;
  for I := High(A) downto 0 do
  begin
    S := S * 3 + A[I];
    A[I] := -1
  end;
  WriteLn(High(A), ' ', S, ' ', A[0])
end;

procedure Singles(A: array of Single; var B: array of Single; const C: array of Single);
begin
  A[0] := 9.5;
  B[High(B)] := A[0] + C[0];
  WriteLn(A[0]: 0: 2, ' ', B[High(B)]: 0: 2, ' ', C[0]: 0: 2)
end;

procedure Comps(A: array of Comp);
begin
  A[1] := A[0] * 2;
  WriteLn(A[1]: 0: 0)
end;

procedure Strings(A: array of string; const C: array of string);
var
  I: LongInt;
begin
  for I := 0 to High(A) do
    A[I] := A[I] + '!';
  for I := 0 to High(A) do
    Write(A[I], ' ');
  for I := 0 to High(C) do
    Write(C[I], ' ');
  WriteLn(Length(A[0]), ' ', SizeOf(A))
end;

procedure Punkte(A: array of TPunkt);
var
  I: LongInt;
begin
  for I := 0 to High(A) do
    with A[I] do
    begin
      X := X + 1;
      Write(X, ',', Y, ' ')
    end;
  WriteLn
end;

procedure Mengen(A: array of TMenge);
begin
  A[0] := A[0] + [5];
  WriteLn(5 in A[0], ' ', 1 in A[High(A)])
end;

procedure Zeilen(A: array of TZeile);
begin
  A[0][1] := A[0, 1] + 100;
  WriteLn(High(A), ' ', A[0, 1], ' ', A[High(A), 3])
end;

procedure Farben(const A: array of TFarbe);
var
  I: LongInt;
begin
  for I := 0 to High(A) do
    Write(Ord(A[I]), ' ');
  WriteLn
end;

procedure Weiter(var A: array of LongInt; const B: array of LongInt; C: array of LongInt);
begin
  A[0] := 77;
  Ganze(A);
  Ganze(B);
  Ganze(C);
  if High(A) > 0 then
    Weiter(A[1], B, C)
end;

{ rekursiv mit eigener Kopie je Aufruf }
procedure Rekursiv(A: array of LongInt; N: LongInt);
begin
  Inc(A[0], N);
  if N > 0 then
    Rekursiv(A, N - 1);
  Write(A[0], ' ')
end;

function Frueh(A, B: array of LongInt): LongInt;
begin
  A[0] := A[0] + 1;
  B[0] := B[0] + 2;
  Frueh := A[0] * 100 + B[0];
  if A[0] > 5 then
    Exit;
  Frueh := -Frueh(B, A)
end;

procedure Aussen(A: array of LongInt; var V: array of LongInt; N: LongInt);

  procedure Innen;
  var
    I: LongInt;

    procedure GanzInnen;
    begin
      A[High(A)] := High(V);
      V[High(V)] := SizeOf(A)
    end;

  begin
    for I := 0 to High(A) do
      A[I] := A[I] + N;
    GanzInnen
  end;

begin
  Innen;
  Ganze(A);
  Ganze(V)
end;

procedure Schleife(const A: array of LongInt; C: array of Char; const W: array of string);
var
  X: LongInt;
  Z: Char;
  S: string;
begin
  for X in A do
    Write(X, ' ');
  for Z in C do
    Write(Z, '-');
  for S in W do
    Write(S, ';');
  WriteLn
end;

procedure Roh(var A: array of LongInt; B: array of Byte);
var
  L: LongInt absolute A;
  BL: array[0..3] of Byte absolute B;
begin
  FillChar(A, SizeOf(A), 1);
  WriteLn(L, ' ', A[High(A)]);
  Move(A, B, SizeOf(B));
  WriteLn(BL[0], ' ', B[High(B)]);
  BL[1] := 5;
  WriteLn(B[1], ' ', @A = @A[0], ' ', @B = P)
end;

function Reihe(N: LongInt): TZeile;
var
  Z: TZeile;
begin
  Z[1] := N;
  Z[2] := N + 1;
  Z[3] := N + 2;
  Reihe := Z
end;

procedure Viele(A: LongInt; B: array of LongInt; C: Double; D: array of Real; var E: array of LongInt;
  F: string; G: array of Char; H: LongInt);
begin
  WriteLn(A, ' ', B[High(B)], ' ', C: 0: 1, ' ', D[High(D)]: 0: 1, ' ', E[High(E)], ' ', F, ' ', G[High(G)], ' ', H)
end;

var
  B5: array[1..5] of Byte;
  BNeg: array[-3..5] of LongInt;
  BZ: array[Char] of Byte;
  BF: array[TFarbe] of LongInt;
  Si: array[1..2] of Single;
  Co: array[0..1] of Comp;
  St: array[1..2] of string;
  Pu: array[1..2] of TPunkt;
  Me: array[0..1] of TMenge;
  Ze: array[1..2] of TZeile;
  Fa: array[1..3] of TFarbe;
  Ch: packed array[1..3] of Char;
  Paar: TPaar;
  PP: ^TPaar;
  L: LongInt;
  I: LongInt;
  By: Byte;
  S: string;
  E1: Char;
begin
  for I := 0 to 99 do
    List1[I] := I;
  for I := 1 to 7 do
    List2[I] := I / 2;
  Einzeln := 1.25;
  WriteLn(Sum(List1): 0: 2, ' ', Sum(List2): 0: 2, ' ', Sum(Einzeln): 0: 2, ' ', Sum(List2[3]): 0: 2);
  Clear(List1);
  Clear(Einzeln);
  Clear(List2[7]);
  WriteLn(Sum(List1): 0: 2, ' ', Sum(List2): 0: 2, ' ', Einzeln: 0: 2);

  PrintStr('Hello world');
  PrintStr('A');
  PrintStr('');
  PrintStr(Gruss);
  PrintStr(#65#66 + 'ä');
  WertStr('Hello world');
  WertStr('A');
  WertStr('');
  Ch := 'xyz';
  PrintStr(Ch);
  WertStr(Ch);
  E1 := 'q';
  WertStr(E1);
  PrintStr(E1);
  PrintStr(Ch[2]);

  for I := 1 to 5 do
    B5[I] := 10 * I;
  Bytes(B5);
  By := 7;
  Bytes(By);
  WriteLn(B5[1], ' ', By);
  for I := -3 to 5 do
    BNeg[I] := I;
  Ganze(BNeg);
  WriteLn(BNeg[-3]);
  FillChar(BZ, SizeOf(BZ), 3);
  Bytes(BZ);
  BF[Rot] := 1; BF[Gruen] := 2; BF[Blau] := 3;
  Ganze(BF);
  Ganze(Fest);
  Ganze(Fest[2]);
  Ganze(Reihe(4));

  Si[1] := 0.5; Si[2] := 0.25;
  Singles(Si, Si, Si[1]);
  WriteLn(Si[1]: 0: 2, ' ', Si[2]: 0: 2);
  Co[0] := 12345678901234.0; Co[1] := 1;
  Comps(Co);
  WriteLn(Co[1]: 0: 0);
  St[1] := 'eins'; St[2] := 'zwei';
  Strings(St, St[2]);
  WriteLn(St[1]);
  S := 'allein';
  Strings(S, St);
  Pu[1].X := 1; Pu[1].Y := 2; Pu[2].X := 3; Pu[2].Y := 4;
  Punkte(Pu);
  Punkte(Pu[2]);
  WriteLn(Pu[1].X);
  Me[0] := [1]; Me[1] := [1, 2];
  Mengen(Me);
  WriteLn(5 in Me[0]);
  Ze[1] := Reihe(1); Ze[2] := Reihe(11);
  Zeilen(Ze);
  Zeilen(Ze[2]);                 { T ist ein Array: ein Element }
  Ganze(Ze[2]);                  { alle Elemente }
  WriteLn(Ze[1, 1]);
  Fa[1] := Blau; Fa[2] := Rot; Fa[3] := Gruen;
  Farben(Fa);

  Paar[0] := 1; Paar[1] := 2;
  Weiter(Paar, Fest, BF);
  WriteLn(Paar[0], ' ', Paar[1]);
  New(PP);
  PP^[0] := 5; PP^[1] := 6;
  Ganze(PP^);
  Ganze(PP^[1]);
  Dispose(PP);

  Rekursiv(Paar, 3);
  WriteLn(Paar[0]);
  Paar[0] := 1;
  WriteLn(Frueh(Paar, Fest), ' ', Paar[0]);
  Aussen(Fest, Paar, 3);
  WriteLn(Paar[0], ' ', Paar[1]);
  Schleife(Fest, 'abc', St);
  Roh(Paar, B5);
  WriteLn(B5[1], ' ', B5[2]);
  L := 8;
  Viele(1, Fest, 2.5, Einzeln, L, 'sechs', 'sieben', 9)
end.
