program ForKonst;
{ for-Schleifen mit konstanten und variablen Grenzen (Etappe 33: Konstanten
  ohne Hilfsvariable, erster Vergleich zur Übersetzungszeit) }
var
  I, N, S: Integer;
  B: Byte;
  W: LongWord;
  L: Int64;
  C: Char;

begin
  S := 0;
  for I := 1 to 10 do
    S := S + I;
  WriteLn('1..10: ', S);
  S := 0;
  for I := 10 downto 1 do
    S := S * 2 + I;
  WriteLn('10 downto 1: ', S);
  S := 0;
  for I := 5 to 4 do
    S := S + 1;
  WriteLn('leer: ', S, ' ', I);
  for I := 1 to 1 do
    WriteLn('genau einmal ', I);
  N := 3;
  S := 0;
  for I := 1 to N do
  begin
    N := 10; { die Grenze ist schon ausgewertet, wie TP }
    S := S + I
  end;
  WriteLn('Grenze geändert: ', S, ' ', N);
  N := 2;
  for I := N to 4 do
    Write(I, ' ');
  WriteLn;
  I := 3;
  S := 0;
  for I := 1 to I + 2 do { Grenze sieht das alte I }
    S := S + 1;
  WriteLn('alte Grenze: ', S);
  S := 0;
  for B := 250 to 255 do
    S := S + 1;
  WriteLn('Byte bis 255: ', S, ' ', B);
  S := 0;
  for W := 4294967290 to 4294967295 do
    S := S + 1;
  WriteLn('LongWord bis High: ', S);
  S := 0;
  for L := -2 to 2 do
    S := S + Integer(L);
  WriteLn('Int64: ', S);
  for C := 'a' to 'e' do
    Write(C);
  WriteLn;
  for I := -3 downto -5 do
    Write(I, ' ');
  WriteLn;
  for I := MaxInt - 1 to MaxInt do
    Write(I, ' ');
  WriteLn
end.
