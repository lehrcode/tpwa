program AbsoluteOpt;
{ Ziel und Überlagerung abwechselnd in Schleifen: Registervariablen und
  gemerkte Werte dürfen nichts Veraltetes sehen }
type
  TByte4 = array[0..3] of Byte;

var
  G: LongInt;
  GB: TByte4 absolute G;
  GD: Double;
  GI: Int64 absolute GD;

procedure Lokal;
var
  X, I, S: LongInt;
  B: TByte4 absolute X;
  Y: LongInt absolute X;
  D: Double;
  DI: Int64 absolute D;
begin
  X := 0;
  S := 0;
  for I := 1 to 1000 do
  begin
    X := X + I;
    B[1] := B[1] xor 5;
    S := S + X;
    Y := Y + 1;
    S := S xor Y + X;
    if X > 100000 then
      B[2] := 0
  end;
  WriteLn(X, ' ', Y, ' ', S);
  D := 1;
  for I := 1 to 52 do
  begin
    DI := DI + 1;
    D := D * 1.5;
    DI := DI and not Int64(1)
  end;
  WriteLn(D: 0: 3, ' ', DI)
end;

procedure Schleifen;
var
  W: LongWord;
  B: Byte absolute W;
  Q: Int64;
  QI: LongInt absolute Q;
  C: Char absolute W;
  WC: WideChar absolute W;
  S: string[10];
  SA: string[10] absolute S;
  N: LongInt;
  A: array[1..3] of string[10];
begin
  W := $FFFFFF00;
  N := 0;
  for B := 1 to 10 do
    N := N + B;
  WriteLn(N, ' ', W);
  W := 0;
  for B := 255 downto 250 do
    Inc(N, W);
  WriteLn(N, ' ', W);
  for B in [3, 5, 200] do
    Write(W, ' ');
  WriteLn;
  for C in 'abc' do
    Write(W, ' ');
  WriteLn;
  W := 0;
  for WC in 'äb€' do
    Write(W, ' ');
  WriteLn;
  Q := 0;
  for QI := 1 to 3 do
    Write(Q, ' ');
  WriteLn;
  A[1] := 'eins'; A[2] := 'zwei'; A[3] := 'drei';
  for SA in A do
    Write(S, ' ');
  WriteLn
end;

procedure Global;
var
  I: LongInt;
begin
  G := 1;
  for I := 1 to 100 do
  begin
    G := G * 3;
    GB[0] := GB[0] + 1;
    G := G + GB[3]
  end;
  WriteLn(G);
  GD := 2;
  for I := 1 to 10 do
  begin
    GI := GI + $10000000000000;
    GD := GD + 1
  end;
  WriteLn(GD: 0: 0)
end;

begin
  Lokal;
  Schleifen;
  Global
end.
