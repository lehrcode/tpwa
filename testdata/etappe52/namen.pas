program Namen;
{ Mehrere Namen vor absolute liegen alle auf derselben Variable (TP 7.0) }
type
  TObj = object
    N: LongInt;
    procedure Show;
  end;
const
  C: LongInt = 77;
var
  X: LongInt;
  A, B: Word absolute X;
  C1, C2, C3: array[0..3] of Byte absolute X;
  K, L: LongInt absolute C;
  S: string[10];
  Len, Len2: Byte absolute S;
  O: TObj;
  Big1, Big2: array[0..9] of LongInt absolute A;
  I: LongInt;

procedure TObj.Show;
var
  S1, S2: TObj absolute Self;
begin
  S1.N := S2.N + 1;
  WriteLn(N)
end;

procedure P(var V: LongInt; W: LongInt);
var
  E, F: LongInt absolute V;
  G, H: LongInt absolute W;
  Q: LongInt;
  R, T: LongInt absolute Q;
begin
  E := F + 1;
  G := H * 2;
  for R := 1 to 3 do Write(T, Q, ' ');
  WriteLn(V, ' ', W, ' ', @E = @F, ' ', @G = @H, ' ', @R = @T)
end;

begin
  X := $00010002;
  WriteLn(A, ' ', B, ' ', C1[0], C2[2]);
  B := 7;
  C3[2] := 3;
  WriteLn(X = $00030007, ' ', A, ' ', C1[0]);
  WriteLn(@A = @X, ' ', @B = @X, ' ', @C1 = @C3, ' ', SizeOf(B));
  P(X, 21);
  WriteLn(X = $00030008, ' ', K, L);
  S := 'Hallo';
  Len := 2;
  WriteLn(Len2, S);
  O.N := 4;
  O.Show;
  for I := 0 to 9 do Big1[I] := I * I;
  WriteLn(Big2[9], ' ', X, ' ', I, ' ', S)
end.
