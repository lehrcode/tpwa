program LongWordTest;
{ LongWord/Cardinal (Etappe 27): 32 Bit ohne Vorzeichen, Mischregeln wie
  Delphi, Konstanten im LongWord-Zusammenhang. }
type
  TGross = 3000000000..4000000000;
  TAlle = 0..$FFFFFFFF;
var
  W, V: LongWord;
  C: Cardinal;
  I: Integer;
  B: Byte;
  L: Int64;
  R: Real;
  G: TGross;
  A: TAlle;
  S: string;
  Code: Integer;
  F: file of LongWord;
  K: LongWord;
  Tab: array[0..255] of LongWord;

procedure Erhoehe(var X: LongWord);
begin
  Inc(X)
end;

function Crc32(const S: string): LongWord;
var
  Crc: LongWord;
  J: Integer;
  N: Integer;
begin
  Crc := $FFFFFFFF;
  for J := 1 to Length(S) do
    Crc := Tab[(Crc xor Ord(S[J])) and $FF] xor (Crc shr 8);
  Crc32 := Crc xor $FFFFFFFF
end;

procedure Tabelle;
var
  N, J: Integer;
  X: LongWord;
begin
  for N := 0 to 255 do
  begin
    X := N;
    for J := 1 to 8 do
      if X and 1 <> 0 then
        X := (X shr 1) xor $EDB88320
      else
        X := X shr 1;
    Tab[N] := X
  end
end;

begin
  W := High(LongWord);
  WriteLn(W, ' ', Low(Cardinal), ' ', SizeOf(LongWord), ' ', W = $FFFFFFFF, ' ', W = 4294967295);
  W := W + 1;
  WriteLn('Ueberlauf: ', W);
  W := 0;
  W := W - 1;
  WriteLn('Unterlauf: ', W, ' ', W > 0, ' ', W > 2147483647);
  V := 3000000000;
  WriteLn(V div 7, ' ', V mod 7, ' ', V shr 28, ' ', V shl 1, ' ', not V);
  W := $80000000;
  WriteLn(W, ' ', W < V, ' ', W >= $80000000, ' ', W and $FF);
  I := -1;
  WriteLn('gemischt: ', W + I, ' ', V - 3000000001, ' ', W < I, ' ', -W);
  L := W;
  R := V;
  WriteLn(L, ' ', R:0:0, ' ', V * 2);
  B := 200;
  C := 4000000000;
  WriteLn(C + B, ' ', C div B);
  Erhoehe(C);
  WriteLn('var: ', C);
  W := 4294967290;
  K := 0;
  for V := W to High(LongWord) do
    Inc(K);
  Write(K, ' ');
  K := 0;
  for V := 3 downto 0 do
    Inc(K);
  WriteLn(K);
  for W := 4294967294 to 4294967295 do
    case W of
      0..99: WriteLn('klein');
      $80000000..$FFFFFFFE: WriteLn('gross ', W);
      4294967295: WriteLn('Maximum');
    end;
  G := 3500000000;
  A := $FFFFFFFF;
  WriteLn(G, ' ', A, ' ', SizeOf(G), ' ', High(TAlle));
  WriteLn(Ord(G), ' ', Succ(G), ' ', Pred(A), ' ', Abs(V), ' ', Sqr(LongWord(70000)));
  Str(A, S);
  WriteLn(S, ' ', LongWord(-1), ' ', LongInt(A), ' ', LongWord($FFFF0000) shr 16);
  Val('4294967295', W, Code);
  Write(W, ' ', Code);
  Val('$80000000', W, Code);
  Write(' ', W, ' ', Code);
  Val('4294967296', W, Code);
  Write(' ', Code);
  Val('-1', W, Code);
  WriteLn(' ', Code);
  Assign(F, 'lw.dat');
  Rewrite(F);
  W := 4000000001;
  Write(F, W);
  Reset(F);
  Read(F, V);
  WriteLn('Datei: ', V, ' ', FileSize(F));
  Close(F);
  Tabelle;
  WriteLn('CRC32: ', Crc32('123456789'), ' ', Crc32('123456789') = $CBF43926);
  WriteLn(W:12, '|', High(LongWord):1, ' ', High(LongWord) + 1, ' ', $FFFFFFFF = High(LongWord), ' ', $FFFFFFFF < 0)
end.
