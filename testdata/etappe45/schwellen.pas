program Schwellen;
{ Etappe 45: Grenzen zwischen Vergleichskette und Sprungtabelle; welcher
  Weg gewaehlt wird, prueft TestSwitchThresholds. Hier nur die Ausgabe. }
var
  I: LongInt;
  S: LongInt;
  Q: QWord;

procedure DreiMarken(X: LongInt);
begin
  case X of
    0: Write('a');
    1: Write('b');
    2: Write('c');
  else
    Write('.');
  end;
end;

procedure DreiBereiche(X: LongInt);
begin
  case X of
    0..9: Write('a');
    10..19: Write('b');
    25..29: Write('c');
  else
    Write('.');
  end;
end;

procedure VierMarken(X: LongInt);
begin
  case X of
    0: Write('a');
    1: Write('b');
    2: Write('c');
    3: Write('d');
  else
    Write('.');
  end;
end;

procedure VierBereiche(X: LongInt);
begin
  case X of
    0..9: Write('a');
    10..19: Write('b');
    25..29: Write('c');
    40..49: Write('d');
  else
    Write('.');
  end;
end;

{ vier Werte, Spanne 16 = 4 * 4 }
procedure Dicht(X: LongInt);
begin
  case X of
    0: Write('a');
    5: Write('b');
    10: Write('c');
    15: Write('d');
  else
    Write('.');
  end;
end;

{ vier Werte, Spanne 17 }
procedure Verstreut(X: LongInt);
begin
  case X of
    0: Write('a');
    5: Write('b');
    10: Write('c');
    16: Write('d');
  else
    Write('.');
  end;
end;

{ vier Bereiche, Spanne 256 = 64 * 4 }
procedure BreitTabelle(X: LongInt);
begin
  case X of
    0..63: Write('a');
    64..127: Write('b');
    128..191: Write('c');
    192..255: Write('d');
  else
    Write('.');
  end;
end;

{ vier Bereiche, Spanne 257 }
procedure BreitKette(X: LongInt);
begin
  case X of
    0..63: Write('a');
    64..127: Write('b');
    128..191: Write('c');
    192..256: Write('d');
  else
    Write('.');
  end;
end;

procedure Riesig(X: LongInt);
begin
  case X of
    0..100000: Write('a');
    100001: Write('b');
    100002: Write('c');
    100003: Write('d');
  else
    Write('.');
  end;
end;

procedure Alles(X: QWord);
begin
  case X of
    7: Write('7');
    0..18446744073709551615: Write('a');
    1: Write('b');
    2: Write('c');
  else
    Write('.');
  end;
end;

procedure AllesMitVorzeichen(X: Int64);
begin
  case X of
    7: Write('7');
    Low(Int64)..High(Int64): Write('a');
    1: Write('b');
    2: Write('c');
  else
    Write('.');
  end;
end;

function Spanne4096(X: LongInt): LongInt;
var
  Gross: LongInt;
begin
  Gross := 0;
  case X of
    0..15, 512..527, 1024..1039, 1536..1551, 2048..2063, 2560..2575, 3072..3087, 3584..3599: Gross := 1;
    64..79, 576..591, 1088..1103, 1600..1615, 2112..2127, 2624..2639, 3136..3151, 3648..3663: Gross := 2;
    128..143, 640..655, 1152..1167, 1664..1679, 2176..2191, 2688..2703, 3200..3215, 3712..3727: Gross := 3;
    192..207, 704..719, 1216..1231, 1728..1743, 2240..2255, 2752..2767, 3264..3279, 3776..3791: Gross := 4;
    256..271, 768..783, 1280..1295, 1792..1807, 2304..2319, 2816..2831, 3328..3343, 3840..3855: Gross := 5;
    320..335, 832..847, 1344..1359, 1856..1871, 2368..2383, 2880..2895, 3392..3407, 3904..3919: Gross := 6;
    384..399, 896..911, 1408..1423, 1920..1935, 2432..2447, 2944..2959, 3456..3471, 3968..3983: Gross := 7;
    448..463, 960..975, 1472..1487, 1984..1999, 2496..2511, 3008..3023, 3520..3535, 4032..4047: Gross := 8;
    4095: Gross := 99;
  end;
  Spanne4096 := Gross;
end;

function Spanne4097(X: LongInt): LongInt;
var
  Gross: LongInt;
begin
  Gross := 0;
  case X of
    0..15, 512..527, 1024..1039, 1536..1551, 2048..2063, 2560..2575, 3072..3087, 3584..3599: Gross := 1;
    64..79, 576..591, 1088..1103, 1600..1615, 2112..2127, 2624..2639, 3136..3151, 3648..3663: Gross := 2;
    128..143, 640..655, 1152..1167, 1664..1679, 2176..2191, 2688..2703, 3200..3215, 3712..3727: Gross := 3;
    192..207, 704..719, 1216..1231, 1728..1743, 2240..2255, 2752..2767, 3264..3279, 3776..3791: Gross := 4;
    256..271, 768..783, 1280..1295, 1792..1807, 2304..2319, 2816..2831, 3328..3343, 3840..3855: Gross := 5;
    320..335, 832..847, 1344..1359, 1856..1871, 2368..2383, 2880..2895, 3392..3407, 3904..3919: Gross := 6;
    384..399, 896..911, 1408..1423, 1920..1935, 2432..2447, 2944..2959, 3456..3471, 3968..3983: Gross := 7;
    448..463, 960..975, 1472..1487, 1984..1999, 2496..2511, 3008..3023, 3520..3535, 4032..4047: Gross := 8;
    4096: Gross := 99;
  end;
  Spanne4097 := Gross;
end;

begin
  for I := -2 to 5 do DreiMarken(I);
  WriteLn;
  for I := -2 to 32 do DreiBereiche(I);
  WriteLn;
  for I := -2 to 5 do VierMarken(I);
  WriteLn;
  for I := -2 to 52 do VierBereiche(I);
  WriteLn;
  for I := -2 to 18 do Dicht(I);
  WriteLn;
  for I := -2 to 18 do Verstreut(I);
  WriteLn;
  for I := -1 to 4 do
  begin
    BreitTabelle(I * 64 - 1); BreitTabelle(I * 64);
    BreitKette(I * 64 - 1); BreitKette(I * 64);
  end;
  BreitKette(257); BreitTabelle(-2147483647);
  WriteLn;
  Riesig(-1); Riesig(0); Riesig(50000); Riesig(100000); Riesig(100001);
  Riesig(100002); Riesig(100003); Riesig(100004);
  WriteLn;
  Q := 18446744073709551615;
  Alles(0); Alles(1); Alles(7); Alles(Q);
  AllesMitVorzeichen(0); AllesMitVorzeichen(1); AllesMitVorzeichen(7);
  AllesMitVorzeichen(Low(Int64)); AllesMitVorzeichen(High(Int64));
  WriteLn;
  S := 0;
  for I := -100 to 4200 do
    S := S + Spanne4096(I) * ((I and 15) + 1);
  WriteLn(S, ' ', Spanne4096(4094), ' ', Spanne4096(4095), ' ', Spanne4096(4096));
  S := 0;
  for I := -100 to 4200 do
    S := S + Spanne4097(I) * ((I and 15) + 1);
  WriteLn(S, ' ', Spanne4097(4095), ' ', Spanne4097(4096), ' ', Spanne4097(4097));
end.
