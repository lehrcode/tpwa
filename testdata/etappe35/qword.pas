program QWordTest;
{ Etappe 35: QWord, Integer/Cardinal je Ziel }
const
  Gross = 18446744073709551615;
  Mitte = 9223372036854775808;
  HexMax = $FFFFFFFFFFFFFFFF;
  Teil = High(QWord) div 3;
type
  TFarbe = (Rot, Gruen, Blau);
var
  Q, R, S: QWord;
  I64: Int64;
  L: LongInt;
  W: LongWord;
  B: Byte;
  D: Double;
  C: Cardinal;
  I: Integer;
  Code: Integer;
  Txt: string;
  N: LongInt;
  T: QWord;
begin
  { Literale und Grenzen }
  WriteLn(Gross, ' ', Mitte, ' ', Teil);
  Q := HexMax;
  WriteLn(Q, ' ', Q = Gross);
  WriteLn(High(QWord), ' ', Low(QWord), ' ', SizeOf(QWord));
  Q := $FFFFFFFF;
  WriteLn(Q);
  Q := 0;
  WriteLn(Q);

  { Rechnen nahe High(QWord) und 2^63 }
  Q := Gross;
  R := Q + 1;
  WriteLn(R);
  R := Q * 2;
  WriteLn(R);
  Q := Mitte;
  WriteLn(Q - 1, ' ', Q + Q, ' ', Q div 3, ' ', Q mod 7);
  Q := Gross;
  WriteLn(Q div 10, ' ', Q mod 10, ' ', Q shr 60, ' ', Q shr 1);
  WriteLn(Q div 4294967296, ' ', Q mod 4294967296);
  R := 1000000007;
  WriteLn(Q div R, ' ', Q mod R);
  WriteLn(not Q, ' ', Q and $FF, ' ', Q xor 1);
  Q := 1;
  WriteLn(Q shl 63, ' ', (Q shl 63) shr 63);

  { gemischte Operanden und Vergleiche }
  Q := Gross;
  L := -1;
  WriteLn(Q > L, ' ', Q < L, ' ', L < Q, ' ', Q = L, ' ', Q <> L);
  I64 := -1;
  WriteLn(Q > I64, ' ', Q >= I64, ' ', I64 <= Q, ' ', Q = I64);
  Q := 5;
  WriteLn(Q > L, ' ', Q < I64, ' ', Q > -1);
  I64 := 5;
  WriteLn(Q = I64, ' ', Q <= I64);
  W := 4000000000;
  B := 200;
  Q := 10;
  WriteLn(Q + W, ' ', Q * B, ' ', W - Q);
  I64 := Q - 20;
  WriteLn(I64);
  WriteLn(Q + L);
  I64 := -Q;
  WriteLn(I64);
  Q := Gross;
  I64 := Q;
  WriteLn(I64);
  L := Q;
  WriteLn(L);
  B := Q;
  WriteLn(B);
  Q := L;
  WriteLn(Q);

  { Umwandlung nach Double }
  Q := Gross;
  D := Q;
  WriteLn(D);
  Q := Mitte;
  Q := Q + 1;
  D := Q;
  WriteLn(D, ' ', D = 9223372036854775808.0);
  Q := 123456789;
  WriteLn(Q / 2:0:1, ' ', Q + 0.5:0:1);
  D := High(QWord);
  WriteLn(D);

  { Str, Val }
  Q := Gross;
  Str(Q, Txt);
  WriteLn(Txt, ' ', Length(Txt));
  Str(Q:25, Txt);
  WriteLn('[', Txt, ']');
  Val('18446744073709551615', Q, Code);
  WriteLn(Q, ' ', Code);
  Val('18446744073709551616', Q, Code);
  WriteLn(Code);
  Val('$FFFFFFFFFFFFFFFF', Q, Code);
  WriteLn(Q, ' ', Code);
  Val('-1', Q, Code);
  WriteLn(Code);
  Val('12x', Q, Code);
  WriteLn(Code);
  Val('  42', Q, Code);
  WriteLn(Q, ' ', Code);

  { Ordinal }
  Q := 41;
  Inc(Q);
  WriteLn(Q, ' ', Succ(Q), ' ', Pred(Q), ' ', Odd(Q), ' ', Ord(Q), ' ', Abs(Q));
  Q := Gross;
  Inc(Q);
  WriteLn(Q);
  Dec(Q);
  WriteLn(Q);
  Dec(Q, 10);
  WriteLn(Q);

  { for bis High(QWord) }
  N := 0;
  S := 0;
  for T := High(QWord) - 3 to High(QWord) do
  begin
    Inc(N);
    S := T
  end;
  WriteLn(N, ' ', S);
  N := 0;
  for T := 2 downto 0 do
    Inc(N);
  WriteLn(N);

  { case }
  for Q := 0 to 4 do
    case Q of
      0: Write('null ');
      1..2: Write('klein ');
    else
      Write('sonst ')
    end;
  WriteLn;
  Q := Gross;
  case Q of
    $FFFFFFFF: WriteLn('falsch');
    9223372036854775808..18446744073709551614: WriteLn('gross');
    18446744073709551615: WriteLn('maximal');
  end;
  Q := $FFFFFFFF;
  case Q of
    $FFFFFFFF: WriteLn('4294967295');
  else
    WriteLn('falsch')
  end;
  I64 := -5;
  case I64 of
    -10..-1: WriteLn('negativ');
  else
    WriteLn('falsch')
  end;

  { Integer und Cardinal }
  WriteLn(SizeOf(Integer), ' ', SizeOf(Cardinal), ' ', High(Cardinal), ' ', MaxInt = High(Integer));
  C := $FFFFFFFF;
  I := $FFFFFFFF;
  WriteLn(C, ' ', I);
  C := SizeOf(TFarbe);
  WriteLn(C, ' ', MemAvail > 0);
  C := MemAvail;
  WriteLn(C > 1000);
  I := Trunc(-2.5);
  WriteLn(I, ' ', Round(2.5));
end.
