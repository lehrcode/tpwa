program Grenzen;
{ Etappe 37: Int64 und QWord an ihren Grenzen, Schieben um 63 und 64,
  div/mod durch Konstanten und Variablen mit 32 und 64 Bit }
var
  I, J, K: Int64;
  Q, R: QWord;
  L, M: LongInt;
  W: LongWord;
  N: Integer;
  B: Byte;
begin
  I := Low(Int64);
  J := High(Int64);
  WriteLn(I, ' ', J, ' ', I + J, ' ', J + 1 = I);
  WriteLn(I div 2, ' ', I mod 2, ' ', I div 7, ' ', I mod 7);
  WriteLn(J div 10, ' ', J mod 10, ' ', J div -3, ' ', J mod -3);
  WriteLn(I div 1000000007, ' ', I mod 1000000007);
  K := -1;
  WriteLn(J div K, ' ', I mod K, ' ', I mod -1, ' ', J div -1);
  K := 7;
  WriteLn(I div K, ' ', I mod K, ' ', -I div K);
  { Schieben: wie unter wasip1 mod 64 bzw. mod 32 }
  K := 1;
  N := 63;
  WriteLn(K shl 63, ' ', K shl N, ' ', I shr 63, ' ', I shr N);
  N := 64;
  WriteLn(K shl 64, ' ', K shl N, ' ', J shr N);
  L := 1;
  M := 31;
  WriteLn(L shl 31, ' ', L shl M, ' ', L shl 32);
  M := 32;
  WriteLn(L shl M);
  { QWord }
  Q := High(QWord);
  WriteLn(Q, ' ', Q div 3, ' ', Q mod 3, ' ', Q div 4294967296, ' ', Q mod 4294967296);
  WriteLn(Q div 4294967295, ' ', Q mod 4294967295, ' ', Q div 9223372036854775808, ' ', Q mod 9223372036854775808);
  R := 10;
  WriteLn(Q div R, ' ', Q mod R, ' ', Q shr 1, ' ', Q shr 63, ' ', Q shl 63);
  R := 9223372036854775809;
  WriteLn(Q div R, ' ', Q mod R, ' ', Q > R, ' ', R > 5);
  { LongWord und Byte }
  W := High(LongWord);
  WriteLn(W, ' ', W div 7, ' ', W mod 7, ' ', W div 2147483649, ' ', W shr 31);
  B := 250;
  B := B + 10;
  WriteLn(B, ' ', -B, ' ', B * 1000000);
  { div und mod durch alle kleinen Konstanten mit Vorzeichen }
  I := -1000000000007;
  for N := -9 to 9 do
    if N <> 0 then
      Write(I div N, ':', I mod N, ' ');
  WriteLn;
  L := -2147483647;
  Write(L div 3, ' ', L mod 3, ' ', L div -5, ' ', L mod -5, ' ', L div 16, ' ', L mod 16, ' ');
  WriteLn(L div -16, ' ', L mod -16);
  { Überlauf modulo 2^64 }
  I := High(Int64);
  I := I * 3;
  J := Low(Int64);
  J := J - 1;
  WriteLn(I, ' ', J, ' ', -(J - 5));
  { zum Schluss: Low(Int64) div -1 ist Laufzeitfehler 207 }
  I := Low(Int64);
  K := -1;
  WriteLn(I div K)
end.
