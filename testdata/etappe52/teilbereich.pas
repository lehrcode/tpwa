program Teilbereich;
{ SizeOf, Length und 64-Bit-Konstanten als Grenzen: es zaehlt der Wert }
const
  N = SizeOf(Pointer);
  M = Length('abc');
type
  TBytes = array[1..SizeOf(Pointer)] of Byte;
  TZero = array[0..SizeOf(Pointer) - 1] of Byte;
  TNamed = array[1..N, 1..M] of Byte;
  TRange = 1..SizeOf(Pointer);
  TSet = set of 0..SizeOf(Pointer);
  TInt64 = Int64(1)..5;
  TQWord = QWord(1)..QWord(5);
  TWide = array[1..SizeOf(Word) * 4] of Word;
var
  P, Q: Pointer;
  B: TBytes;
  Z: TZero absolute B;
  X: TNamed;
  R: TRange;
  S: TSet;
  I: Integer;
  K: Int64;
  W: TWide;
begin
  P := @I;
  Move(P, B, SizeOf(P));
  Move(B, Q, SizeOf(Q));
  WriteLn(P = Q, ' ', SizeOf(B) = SizeOf(P), ' ', High(B) = N, ' ', Low(B), Low(Z));
  for I := 1 to SizeOf(Pointer) do B[I] := I;
  K := 2;
  WriteLn(B[K], Z[K], B[SizeOf(Word)], B[High(TBytes)] = N);
  X[N, M] := 9;
  WriteLn(X[High(X), High(X[1])], ' ', SizeOf(X) = N * M);
  R := High(TRange);
  WriteLn(R = SizeOf(Pointer), ' ', SizeOf(R));
  S := [0, N];
  for I := 0 to 20 do
    if I in S then Write(I = 0, I = N, ' ');
  WriteLn;
  WriteLn(Low(TInt64), High(TInt64), SizeOf(TInt64), Low(TQWord), High(TQWord), SizeOf(TQWord));
  for I := Low(W) to High(W) do W[I] := I * I;
  WriteLn(W[8], ' ', SizeOf(W))
end.
