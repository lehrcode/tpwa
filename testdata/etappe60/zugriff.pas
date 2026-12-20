program Zugriff;
{ Etappe 60: Lesen und Schreiben unausgerichteter Felder eines packed
  record in allen Typen, var-Parameter darauf, Rechnen im Speicher,
  Mengen, Kopie und Vergleich, Arrays aus gepackten Records, with und
  eine typisierte Datei. Jedes Feld liegt hinter einem Byte. }
type
  TFarbe = (Rot, Gruen, Blau);
  TProc = procedure(X: LongInt);
  TKlein = packed record
    B: Byte;
    W: Word;
  end;
  TAlles = packed record
    B0: Byte; W: Word;
    B1: Byte; I: SmallInt;
    B2: Byte; L: LongInt;
    B3: Byte; LW: LongWord;
    B4: Byte; I64: Int64;
    B5: Byte; Q: QWord;
    B6: Byte; Sg: Single;
    B7: Byte; D: Double;
    B8: Byte; R: Real;
    B9: Byte; E: Extended;
    BA: Byte; C: Comp;
    BB: Byte; P: ^LongInt;
    BC: Byte; S: string[12];
    BD: Byte; M: set of Char;
    BE: Byte; WC: WideChar;
    BF: Byte; F: TFarbe;
    BG: Byte; Bo: Boolean;
    BH: Byte; LB: LongBool;
    BI: Byte; Pr: TProc;
    BJ: Byte; K: TKlein;
    BK: Byte; Ca: Cardinal;
  end;
  TSatz = packed record
    Nr: Byte;
    Wert: LongInt;
    Faktor: Double
  end;

var
  A, B: TAlles;
  Ziel: LongInt;
  Feld: array[1..5] of TSatz;
  T: TSatz;
  Dat: file of TSatz;
  Roh: file;
  I: Integer;
  Summe: Double;

procedure Zeige(X: LongInt);
begin
  WriteLn('Prozedurvariable: ', X)
end;

procedure Verdopple(var X: LongInt);
begin
  X := X * 2
end;

procedure Halbiere(var X: Double);
begin
  X := X / 2
end;

procedure Setze(var X: Int64; Wert: Int64);
begin
  X := Wert
end;

procedure Fuelle(var R: TAlles);
begin
  R.B0 := 1; R.W := 65000;
  R.I := -12345;
  R.L := -123456789;
  R.LW := 4000000000;
  R.I64 := -1234567890123456789;
  R.Q := 18000000000000000000;
  R.Sg := 1.5;
  R.D := 3.25;
  R.R := -0.125;
  R.E := 1E300;
  R.C := 123456789012.0;
  R.P := @Ziel;
  R.S := 'unausgerichtet';
  R.M := ['a', 'z', #200];
  R.WC := #$20AC;
  R.F := Blau;
  R.Bo := True;
  R.LB := True;
  R.Pr := Zeige;
  R.K.B := 7; R.K.W := 4711;
  R.Ca := 123456
end;

function Gleich(var X, Y: TAlles): Boolean;
begin
  Gleich := (X.W = Y.W) and (X.I = Y.I) and (X.L = Y.L) and (X.LW = Y.LW) and (X.I64 = Y.I64) and
    (X.Q = Y.Q) and (X.Sg = Y.Sg) and (X.D = Y.D) and (X.R = Y.R) and (X.E = Y.E) and (X.C = Y.C) and
    (X.P = Y.P) and (X.S = Y.S) and (X.M = Y.M) and (X.WC = Y.WC) and (X.F = Y.F) and (X.Bo = Y.Bo) and
    (X.LB = Y.LB) and (X.K.B = Y.K.B) and (X.K.W = Y.K.W) and (X.Ca = Y.Ca)
end;

begin
  FillChar(A, SizeOf(A), $FF);
  Fuelle(A);
  WriteLn(A.W, ' ', A.I, ' ', A.L, ' ', A.LW, ' ', A.I64, ' ', A.Q);
  WriteLn(A.Sg:0:2, ' ', A.D:0:2, ' ', A.R:0:3, ' ', A.E, ' ', A.C:0:0);
  Ziel := 42;
  WriteLn(A.P^, ' ', A.S, ' ', 'a' in A.M, ' ', 'b' in A.M, ' ', #200 in A.M, ' ', Ord(A.WC), ' ', Ord(A.F), ' ',
    A.Bo, ' ', A.LB, ' ', A.K.B, ' ', A.K.W, ' ', A.Ca);
  A.Pr(7);
  { die Bytes dazwischen sind unberuehrt }
  WriteLn(A.B1, ' ', A.B5, ' ', A.BB, ' ', A.BK);
  { var-Parameter auf unausgerichtete Felder }
  Verdopple(A.L);
  Halbiere(A.D);
  Setze(A.I64, 99);
  WriteLn(A.L, ' ', A.D:0:3, ' ', A.I64);
  { Rechnen im Speicher }
  Inc(A.W, 500);
  Dec(A.LW);
  A.L := A.L + 1000;
  A.I64 := A.I64 * 3 + 1;
  A.D := A.D * 4;
  A.Sg := A.Sg + A.Sg;
  A.M := A.M + ['b'] - ['z'];
  Include(A.M, 'q');
  A.S := A.S + '!';
  A.Ca := A.Ca shl 1;
  WriteLn(A.W, ' ', A.LW, ' ', A.L, ' ', A.I64, ' ', A.D:0:3, ' ', A.Sg:0:1, ' ', 'b' in A.M, ' ', 'z' in A.M,
    ' ', 'q' in A.M, ' ', A.S, ' ', A.Ca);
  { Kopie und Vergleich }
  B := A;
  WriteLn('Kopie: ', Gleich(A, B));
  B.Q := B.Q - 1;
  WriteLn('geaendert: ', Gleich(A, B));
  { Arrays aus gepackten Records und with }
  for I := 1 to 5 do
    with Feld[I] do
    begin
      Nr := I;
      Wert := I * 1000;
      Faktor := I / 4
    end;
  Summe := 0;
  for I := 1 to 5 do
    Summe := Summe + Feld[I].Wert * Feld[I].Faktor;
  WriteLn('Summe: ', Summe:0:2);
  { typisierte Datei }
  Assign(Dat, 'saetze.dat');
  Rewrite(Dat);
  for I := 1 to 5 do
    Write(Dat, Feld[I]);
  Close(Dat);
  Assign(Roh, 'saetze.dat');
  Reset(Roh, 1);
  WriteLn('Bytes: ', FileSize(Roh), ' = ', 5 * SizeOf(TSatz));
  Close(Roh);
  Reset(Dat);
  Seek(Dat, 3);
  Read(Dat, T);
  WriteLn('Satz 4: ', T.Nr, ' ', T.Wert, ' ', T.Faktor:0:2);
  Close(Dat);
  Erase(Dat)
end.
