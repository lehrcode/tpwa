program RegVar;
{ Etappe 34: Registervariablen unter win32 – Zähler in Routinen und im
  Hauptprogramm, Rekursion, verschachtelte Routinen, var-Argumente, @,
  globale Variablen in Exit-Prozeduren, mehr als drei Kandidaten,
  Move/FillChar bei belegten Registern }
type
  PLongInt = ^LongInt;

var
  I, J, K, Summe: LongInt;
  Gesehen: LongInt; { liest die Exit-Prozedur }
  AlteExit: Pointer;
  Feld: array[1..100] of LongInt;
  Puffer, Ziel: array[1..64] of Byte;

procedure Ende;
begin
  ExitProc := AlteExit;
  WriteLn('Exit sieht Gesehen = ', Gesehen)
end;

function Quersumme(N: LongInt): LongInt;
var
  S: LongInt;
begin
  S := 0;
  while N > 0 do
  begin
    S := S + N mod 10;
    N := N div 10
  end;
  Quersumme := S
end;

{ Rekursion: die Register des Aufrufers bleiben erhalten }
function Fak(N: LongInt): LongInt;
var
  I, R: LongInt;
begin
  R := 1;
  for I := 2 to N do
    R := R * I;
  if N > 1 then
    R := R + Fak(N - 1) - Fak(N - 1);
  Fak := R
end;

{ verschachtelte Routine liest und ändert die Variable des Äußeren }
function Aussen(N: LongInt): LongInt;
var
  Zaehler, I: LongInt;

  procedure Erhoehe;
  begin
    Zaehler := Zaehler + 1
  end;

begin
  Zaehler := 0;
  for I := 1 to N do
    Erhoehe;
  Aussen := Zaehler
end;

procedure Verdopple(var X: LongInt);
begin
  X := X * 2
end;

{ var-Argument und @ auf lokale Zähler }
function MitAdresse: LongInt;
var
  A, B, I: LongInt;
  P: PLongInt;
begin
  A := 1;
  B := 0;
  for I := 1 to 5 do
  begin
    Verdopple(A);
    B := B + I
  end;
  P := @B;
  for I := 1 to 3 do
    P^ := P^ + 100;
  MitAdresse := A + B
end;

{ mehr als drei Kandidaten: alle Ergebnisse müssen stimmen }
function Viele(N: LongInt): LongInt;
var
  A, B, C, D, E, I: LongInt;
begin
  A := 0; B := 0; C := 0; D := 0; E := 0;
  for I := 1 to N do
  begin
    A := A + 1;
    B := B + 2;
    C := C + A;
    D := D + B;
    E := E + C + D
  end;
  Viele := A + B + C + D + E
end;

{ Move und FillChar, während esi/edi Variablen halten }
function Kopiere(N: LongInt): LongInt;
var
  I, J, S: LongInt;
begin
  S := 0;
  for I := 1 to N do
  begin
    FillChar(Puffer, SizeOf(Puffer), I);
    Move(Puffer, Ziel, 32);
    for J := 1 to 64 do
      S := S + Ziel[J]
  end;
  Kopiere := S
end;

{ Werteparameter im Register, wird verändert }
function Abwaerts(N: LongInt): LongInt;
var
  S: LongInt;
begin
  S := 0;
  while N > 0 do
  begin
    S := S + N;
    Dec(N)
  end;
  Abwaerts := S + N
end;

begin
  AlteExit := ExitProc;
  ExitProc := @Ende;
  Summe := 0;
  for I := 1 to 100 do
    Feld[I] := I * I;
  for I := 1 to 100 do
    for J := I to 100 do
      if (Feld[I] + Feld[J]) mod 7 = 0 then
        Inc(Summe);
  WriteLn('Paare: ', Summe);
  K := 0;
  for I := 1 to 1000 do
    K := K + Quersumme(I);
  WriteLn('Quersummen: ', K);
  WriteLn('Fak(10) = ', Fak(10));
  WriteLn('Aussen(7) = ', Aussen(7));
  WriteLn('MitAdresse = ', MitAdresse);
  WriteLn('Viele(10) = ', Viele(10));
  WriteLn('Kopiere(5) = ', Kopiere(5));
  WriteLn('Abwaerts(10) = ', Abwaerts(10));
  for I := 1 to 10 do
    Gesehen := Gesehen + I;
  WriteLn('I = ', I, ' J = ', J)
end.
