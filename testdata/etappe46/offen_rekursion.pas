program OffenRekursion;
{ viele Kopien übereinander bis zum Stapelüberlauf }
var
  Feld: array[1..5000] of LongInt;
  Tiefe: LongInt;

procedure Rek(A, B: array of LongInt);
begin
  Inc(Tiefe);
  A[High(A)] := Tiefe;
  if Tiefe < 20 then
    Rek(A, B)
  else if Tiefe = 20 then
    WriteLn(A[High(A)], ' ', B[0]);
  if A[High(A)] <> Tiefe then
    Dec(Tiefe);
  if Tiefe = 1 then
  begin
    WriteLn('zurück');
    Tiefe := 100
  end;
  if Tiefe >= 100 then
    Rek(A, B)
end;

begin
  Feld[1] := 7;
  Rek(Feld, Feld)
end.
