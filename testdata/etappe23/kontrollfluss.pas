program Kontrollfluss;
{ Etappe 23: Teilmenge des win32-Codegenerators – Ganzzahlen in 8, 16 und
  32 Bit, Vergleiche, div/mod, Schieben, case, while, repeat, goto,
  Rekursion, verschachtelte Routinen mit Static Link, var-Parameter.
  Zahlen werden ziffernweise ausgegeben (WriteLn mit Zahlen braucht Int64,
  Etappe 24). }
label 10, 20;
var
  B: Byte;
  W: Word;
  S: ShortInt;
  I, J, K: LongInt;

procedure Zahl(N: LongInt);
begin
  if N < 0 then
  begin
    Write('-');
    N := -N
  end;
  if N >= 10 then
    Zahl(N div 10);
  Write(Chr(Ord('0') + N mod 10))
end;

procedure Zeile(const Text: string; N: LongInt);
begin
  Write(Text, ' ');
  Zahl(N);
  WriteLn
end;

function Fakultaet(N: LongInt): LongInt;
begin
  if N <= 1 then
    Fakultaet := 1
  else
    Fakultaet := N * Fakultaet(N - 1)
end;

procedure Tausche(var A, B: LongInt);
var
  T: LongInt;
begin
  T := A;
  A := B;
  B := T
end;

function Summe(N: LongInt): LongInt;
var
  Gesamt: LongInt;

  procedure Addiere(X: LongInt);
  begin
    Gesamt := Gesamt + X * N   { Zugriff auf Variable und Parameter der äußeren Routine }
  end;

var
  I: LongInt;
begin
  Gesamt := 0;
  for I := 1 to 4 do
    Addiere(I);
  Summe := Gesamt
end;

begin
  B := 250;
  B := B + 10;
  Zeile('Byte', B);
  W := 65535;
  W := W + 2;
  Zeile('Word', W);
  S := 127;
  S := S + 1;
  Zeile('ShortInt', S);
  Zeile('div', -17 div 5);
  Zeile('mod', -17 mod 5);
  Zeile('shl', 3 shl 4);
  Zeile('shr', -16 shr 28);
  Zeile('and', $F0 and $3C);
  Zeile('xor', $F0 xor $3C);
  Zeile('not', not 0);
  Zeile('Fakultaet', Fakultaet(10));
  I := 1;
  J := 2;
  Tausche(I, J);
  Zeile('Tausch', I * 10 + J);
  Zeile('Summe', Summe(3));
  for I := 1 to 3 do
    case I of
      1: WriteLn('eins');
      2, 3: WriteLn('zwei oder drei')
    end;
  K := 0;
  while K < 5 do
    K := K + 2;
  Zeile('while', K);
  repeat
    K := K - 3
  until K < 0;
  Zeile('repeat', K);
  I := 0;
10:
  I := I + 1;
  if I < 3 then
    goto 10;
  goto 20;
  WriteLn('nie');
20:
  Zeile('goto', I);
  if (I = 3) and not (J = 0) or (K > 100) then
    WriteLn('Bedingung')
end.
