program OffenRegister;
{ Der Aufrufer hält seine Variablen in Registern, der Aufgerufene legt eine
  Kopie auf den Stack: nach der Rückkehr und in einer Exit-Prozedur nach
  einem Laufzeitfehler stimmen alle Werte }
var
  Feld: array[0..2999] of LongInt;
  Alt: Pointer;
  Letzte: LongInt;

function Summe(A: array of LongInt; D: LongInt): LongInt;
var
  I, S: LongInt;
begin
  S := 0;
  for I := 0 to High(A) do
  begin
    A[I] := A[I] div D;
    S := S + A[I]
  end;
  Letzte := S;
  Summe := S
end;

procedure Rechne(N, Nenner: LongInt);
var
  I, A, B, C, D, E, F: LongInt;
  X, Y, Z, U, V: Double;
begin
  A := 1; B := 2; C := 3; D := 4; E := 5; F := 6;
  X := 1; Y := 2; Z := 3; U := 4; V := 5;
  for I := 1 to N do
  begin
    A := A + Summe(Feld, Nenner + N - I);
    B := B + A; C := C xor B; D := D + C; E := E - D; F := F + E;
    X := X + 0.5; Y := Y + X; Z := Z + Y; U := U + Z; V := V + Summe(Feld[I], 1);
  end;
  WriteLn(A, ' ', B, ' ', C, ' ', D, ' ', E, ' ', F);
  WriteLn(X: 0: 1, ' ', Y: 0: 1, ' ', Z: 0: 1, ' ', U: 0: 1, ' ', V: 0: 1)
end;

procedure Ende;
begin
  ExitProc := Alt;
  WriteLn('Ende: ', Letzte);
  Rechne(4, 1)
end;

var
  K: LongInt;
begin
  for K := 0 to 2999 do
    Feld[K] := K mod 7;
  Alt := ExitProc;
  ExitProc := @Ende;
  Rechne(5, 1);
  Rechne(3, 0)
end.
