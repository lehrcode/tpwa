program Typen;
{ Etappe 45: case mit Sprungtabelle ueber alle Ordinaltypen; jeweils Werte
  unter, in und ueber der Spanne sowie in Luecken }
type
  TFarbe = (Rot, Gelb, Gruen, Blau, Grau, Weiss, Schwarz);
  TFern = (Eins = 1000, Zwei, Drei, Fuenf = 1004, Sechs);
  TTeil = -3..12;
var
  I: Integer;
  B: Byte;
  C: Char;
  S: ShortInt;

procedure MitByte(X: Byte);
begin
  case X of
    250: Write('a');
    251, 252: Write('b');
    254: Write('c');
    255: Write('d');
  else
    Write('.');
  end;
end;

procedure MitChar(X: Char);
begin
  case X of
    '0'..'9': Write('Z');
    'a'..'z': Write('k');
    'A'..'Z': Write('G');
    '_': Write('U');
    '+', '-': Write('V');
  else
    Write('.');
  end;
end;

procedure MitWide(X: WideChar);
begin
  case X of
    #$20AC: Write('E');
    #$20AD: Write('K');
    #$20AE: Write('T');
    #$20B0: Write('P');
  else
    Write('.');
  end;
end;

procedure MitShort(X: ShortInt);
begin
  case X of
    -128: Write('a');
    -127: Write('b');
    -126..-125: Write('c');
    -123: Write('d');
  else
    Write('.');
  end;
end;

procedure MitShort2(X: ShortInt);
begin
  case X of
    -2: Write('a');
    -1: Write('b');
    0: Write('c');
    1: Write('d');
    3: Write('e');
  end;
  Write('|');
end;

procedure MitFarbe(F: TFarbe);
begin
  case F of
    Gelb: Write('gelb ');
    Gruen: Write('gruen ');
    Blau: Write('blau ');
    Weiss: Write('weiss ');
  else
    Write('- ');
  end;
end;

procedure MitFern(F: TFern);
begin
  case F of
    Eins: Write('1 ');
    Zwei: Write('2 ');
    Drei: Write('3 ');
    Sechs: Write('6 ');
  else
    Write('- ');
  end;
end;

procedure MitTeil(T: TTeil);
begin
  case T of
    -3: Write('a');
    -2: Write('b');
    0: Write('c');
    5: Write('d');
    12: Write('e');
  else
    Write('.');
  end;
end;

procedure MitLong(X: LongInt);
begin
  case X of
    -5: Write('a');
    -4: Write('b');
    -3: Write('c');
    -1: Write('d');
    0: Write('e');
    2: Write('f');
  else
    Write('.');
  end;
end;

procedure MitLongRand(X: LongInt);
begin
  case X of
    -2147483647 - 1: Write('a');
    -2147483647: Write('b');
    -2147483646: Write('c');
    -2147483644: Write('d');
  else
    Write('.');
  end;
  case X of
    2147483647: Write('A');
    2147483646: Write('B');
    2147483645: Write('C');
    2147483643: Write('D');
  else
    Write('-');
  end;
end;

procedure MitLongWord(X: LongWord);
begin
  case X of
    2147483646: Write('a');
    2147483647: Write('b');
    2147483648: Write('c');
    2147483649: Write('d');
  else
    Write('.');
  end;
  case X of
    4294967292: Write('A');
    4294967293: Write('B');
    4294967294: Write('C');
    4294967295: Write('D');
  else
    Write('-');
  end;
end;

procedure MitInt64(X: Int64);
begin
  case X of
    1099511627774: Write('a');
    1099511627775: Write('b');
    1099511627776: Write('c');
    1099511627777: Write('d');
    1099511627780: Write('e');
  else
    Write('.');
  end;
  case X of
    -2: Write('A');
    -1: Write('B');
    0: Write('C');
    1: Write('D');
  else
    Write('-');
  end;
end;

procedure MitInt64Rand(X: Int64);
begin
  case X of
    Low(Int64): Write('a');
    Low(Int64) + 1: Write('b');
    Low(Int64) + 2: Write('c');
    Low(Int64) + 4: Write('d');
  else
    Write('.');
  end;
  case X of
    0: Write('A');
    1: Write('B');
    2: Write('C');
    3: Write('D');
  else
    Write('-');
  end;
end;

procedure MitQWord(X: QWord);
begin
  case X of
    18446744073709551610: Write('a');
    18446744073709551612: Write('b');
    18446744073709551614: Write('c');
    18446744073709551615: Write('d');
  else
    Write('.');
  end;
  case X of
    9223372036854775806: Write('A');
    9223372036854775807: Write('B');
    9223372036854775808: Write('C');
    9223372036854775809: Write('D');
  else
    Write('-');
  end;
end;

procedure MitInteger(X: Integer);
begin
  case X of
    100: Write('a');
    101: Write('b');
    102: Write('c');
    104: Write('d');
    -1: Write('e');
  else
    Write('.');
  end;
  case X of
    0: Write('A');
    1: Write('B');
    2: Write('C');
    3: Write('D');
  else
    Write('-');
  end;
end;

procedure MitBoolean(X: Boolean);
begin
  case X of
    False: Write('f');
    True: Write('t');
  end;
end;

var
  L: LongInt;
  W: LongWord;
  Q: QWord;
  K: Int64;
begin
  Write('Byte:     ');
  MitByte(0); MitByte(249);
  for I := 250 to 255 do MitByte(I);
  WriteLn;
  Write('Char:     ');
  for C := ' ' to #127 do MitChar(C);
  MitChar(#0); MitChar(#255);
  WriteLn;
  Write('WideChar: ');
  for I := $20AA to $20B2 do MitWide(WideChar(I));
  MitWide('A'); MitWide(#$FFFD);
  WriteLn;
  Write('ShortInt: ');
  for S := -128 to -120 do MitShort(S);
  MitShort(127); MitShort(0);
  Write(' ');
  for S := -4 to 5 do MitShort2(S);
  MitShort2(127); MitShort2(-128);
  WriteLn;
  Write('Farbe:    ');
  for I := Ord(Rot) to Ord(Schwarz) do MitFarbe(TFarbe(I));
  WriteLn;
  Write('Fern:     ');
  for I := 1000 to 1005 do MitFern(TFern(I));
  WriteLn;
  Write('Teil:     ');
  for I := -3 to 12 do MitTeil(I);
  WriteLn;
  Write('LongInt:  ');
  for L := -8 to 5 do MitLong(L);
  MitLong(2147483647); MitLong(-2147483647 - 1);
  Write(' ');
  L := -2147483647 - 1;
  for I := 0 to 6 do MitLongRand(L + I);
  L := 2147483647;
  for I := 0 to 6 do MitLongRand(L - I);
  MitLongRand(0); MitLongRand(-1);
  WriteLn;
  Write('LongWord: ');
  W := 2147483644;
  for I := 0 to 7 do MitLongWord(W + LongWord(I));
  Write(' ');
  W := 4294967295;
  for I := 0 to 5 do MitLongWord(W - LongWord(I));
  MitLongWord(0); MitLongWord(1);
  WriteLn;
  Write('Int64:    ');
  K := 1099511627772;
  for I := 0 to 10 do MitInt64(K + I);
  Write(' ');
  for I := -4 to 3 do MitInt64(I);
  K := 4294967296;
  MitInt64(K); MitInt64(K - 1); MitInt64(-K); MitInt64(K + 1);
  Write(' ');
  K := Low(Int64);
  for I := 0 to 6 do MitInt64Rand(K + I);
  K := High(Int64);
  MitInt64Rand(K); MitInt64Rand(-1); MitInt64Rand(2); MitInt64Rand(4);
  K := 4294967296;
  MitInt64Rand(K); MitInt64Rand(K + 2);
  WriteLn;
  Write('QWord:    ');
  Q := High(QWord);
  for I := 0 to 7 do MitQWord(Q - QWord(I));
  MitQWord(0); MitQWord(1); MitQWord(5);
  Write(' ');
  Q := 9223372036854775804;
  for I := 0 to 7 do MitQWord(Q + QWord(I));
  WriteLn;
  Write('Integer:  ');
  for I := 98 to 106 do MitInteger(I);
  Write(' ');
  for I := -3 to 5 do MitInteger(I);
  MitInteger(MaxInt); MitInteger(-MaxInt - 1);
  WriteLn;
  Write('Boolean:  ');
  MitBoolean(False); MitBoolean(True);
  WriteLn;
  { Selektor als Ausdruck mit Byte-Bereich }
  B := 254;
  Write('Ausdruck: ');
  for I := 1 to 6 do
  begin
    case B + I of
      254, 255: Write('a');
      256: Write('b');
      257: Write('c');
      259: Write('d');
    else
      Write('.');
    end;
    Inc(B, 0);
  end;
  for I := 0 to 7 do
    case I and 3 of
      0: Write('0');
      1: Write('1');
      2: Write('2');
      3: Write('3');
    end;
  WriteLn;
end.
