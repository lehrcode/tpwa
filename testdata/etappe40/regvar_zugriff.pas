program RegvarZugriff;
{ Etappe 40: Variablen, die nicht ins Register duerfen, neben solchen, die
  es duerfen: Zugriff aus einer verschachtelten Routine, var-Parameter,
  Adresse mit @, with auf einen Record, goto aus Schleifen. }
type
  TPunkt = record
    X, Y: Integer
  end;

procedure Erhoehe(var N: Integer; D: Integer);
begin
  N := N + D
end;

procedure Aussen;
var
  Zaehler, I, S: Integer;

  procedure Innen;
  begin
    Zaehler := Zaehler + 10
  end;

begin
  Zaehler := 0;
  S := 0;
  for I := 1 to 5 do
  begin
    Innen;
    S := S + I
  end;
  WriteLn('Aussen: ', Zaehler, ' ', S)
end;

procedure VarUndAdresse;
var
  A, B, I: Integer;
  P: ^Integer;
begin
  A := 1;
  B := 0;
  P := @B;
  for I := 1 to 10 do
  begin
    Erhoehe(A, I);
    P^ := P^ + A
  end;
  WriteLn('Var: ', A, ' ', B)
end;

procedure MitWith;
var
  P: TPunkt;
  I: Integer;
begin
  P.X := 0;
  P.Y := 0;
  for I := 1 to 4 do
    with P do
    begin
      X := X + I;
      Y := Y + X
    end;
  WriteLn('With: ', P.X, ' ', P.Y)
end;

procedure Springe;
label 1, 2;
var
  I, J, S: Integer;
begin
  S := 0;
  for I := 1 to 10 do
    for J := 1 to 10 do
    begin
      S := S + I * J;
      if S > 500 then
        goto 1
    end;
  1:
  WriteLn('Goto: ', I, ' ', J, ' ', S);
  I := 0;
  2:
  I := I + 3;
  if I < 20 then
    goto 2;
  WriteLn('Goto: ', I)
end;

begin
  Aussen;
  VarUndAdresse;
  MitWith;
  Springe
end.
