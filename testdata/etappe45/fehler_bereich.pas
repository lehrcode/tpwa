program FehlerBereich;
{$R+}
{ Etappe 45: Bereichspruefung in einem Zweig der Sprungtabelle }
var
  I: Integer;
  B: Byte;
  A: array[1..3] of Integer;

procedure Zweig(X: Integer);
begin
  case X of
    0: B := X;
    1: A[X] := X;
    2: A[X] := B;
    3: B := X + 252;
    4: A[X] := X;
    5: B := 300 - X;
  end;
  WriteLn(X, ' ', B);
end;

begin
  for I := 0 to 5 do
    Zweig(I);
end.
