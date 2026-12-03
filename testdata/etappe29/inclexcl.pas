program InclExcl;
{ Include und Exclude (TP 7, Etappe 29) }
type
  TFarbe = (Rot, Gruen, Blau);
  TFarben = set of TFarbe;
  TRec = record
    M: set of Char;
  end;
var
  F: TFarben;
  Z: set of Byte;
  R: TRec;
  A: array[1..2] of TFarben;
  I: Integer;

procedure Dazu(var S: TFarben; X: TFarbe);
begin
  Include(S, X)
end;

procedure Zeige(S: TFarben);
var
  X: TFarbe;
begin
  for X := Rot to Blau do
    Write(X in S, ' ');
  WriteLn
end;

begin
  F := [];
  Include(F, Gruen);
  Include(F, Gruen);
  Dazu(F, Blau);
  Zeige(F);
  Exclude(F, Gruen);
  Exclude(F, Rot);
  Zeige(F);
  Z := [];
  for I := 0 to 255 do
    if I mod 51 = 0 then
      Include(Z, I);
  I := 300;
  Include(Z, I);           { außerhalb 0..255: keine Wirkung }
  I := -1;
  Include(Z, I);
  for I := 0 to 255 do
    if I in Z then
      Write(I, ' ');
  WriteLn;
  Exclude(Z, 255);
  WriteLn(255 in Z, ' ', 204 in Z);
  R.M := ['a'];
  Include(R.M, 'z');
  WriteLn('z' in R.M, ' ', 'a' in R.M, ' ', 'b' in R.M);
  A[2] := [];
  Include(A[2], Rot);
  Zeige(A[2])
end.
