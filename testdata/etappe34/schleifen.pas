program Schleifen;
{ Etappe 34: rotierte Schleifen – while, repeat, for/downto mit Break und
  Continue, leere Schleifen, Bedingungen, die eine Stelle brauchen }
var
  I, J, N, S: LongInt;
  A: array[1..10] of LongInt;
  P: ^LongInt;

function Zaehle(Bis: LongInt): LongInt;
var
  K: LongInt;
begin
  K := 0;
  while K < Bis do
    K := K + 1;
  Zaehle := K
end;

begin
  { while mit Rumpf }
  S := 0;
  I := 0;
  while I < 10 do
  begin
    S := S + I;
    I := I + 1
  end;
  WriteLn('while: ', S);

  { while, der nie läuft }
  I := 5;
  while I < 0 do
    I := I + 1;
  WriteLn('while leer: ', I);

  { repeat }
  S := 1;
  repeat
    S := S * 2
  until S > 1000;
  WriteLn('repeat: ', S);

  { for aufwärts mit Continue und Break }
  S := 0;
  for I := 1 to 100 do
  begin
    if I mod 3 = 0 then
      Continue;
    if I > 20 then
      Break;
    S := S + I
  end;
  WriteLn('for/Continue/Break: ', S, ' bei I = ', I);

  { downto }
  S := 0;
  for I := 10 downto 1 do
    S := S * 10 + I mod 10;
  WriteLn('downto: ', S);

  { for, der nie läuft, und leerer Rumpf }
  N := 0;
  for I := 1 to N do
    WriteLn('nie');
  for I := 1 to 1000 do ;
  WriteLn('leer: ', Zaehle(17), ' ', Zaehle(0));

  { verschachtelt mit Break in der inneren Schleife }
  S := 0;
  for I := 1 to 10 do
    for J := 1 to 10 do
    begin
      if J > I then
        Break;
      S := S + 1
    end;
  WriteLn('verschachtelt: ', S);

  { Bedingung mit Feldzugriff (braucht eine Stelle) }
  for I := 1 to 10 do
    A[I] := 11 - I;
  I := 1;
  while A[I] > 3 do
    I := I + 1;
  WriteLn('Feld: ', I);

  { Bedingung über einen Zeiger, zuletzt nil }
  New(P);
  P^ := 3;
  S := 0;
  while P^ > 0 do
  begin
    S := S + P^;
    P^ := P^ - 1;
    if P^ = 0 then
      P := nil
  end
end.
