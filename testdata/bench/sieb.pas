program sieb;
{ Laufzeitmessung (Etappe 33): Sieb des Eratosthenes }
const
  N = 2000000;
var
  Prim: array[0..N] of Boolean;
  I, J, Runde, Anzahl: Integer;
begin
  for Runde := 1 to 20 do
  begin
    for I := 0 to N do
      Prim[I] := True;
    Prim[0] := False;
    Prim[1] := False;
    I := 2;
    while I * I <= N do
    begin
      if Prim[I] then
      begin
        J := I * I;
        while J <= N do
        begin
          Prim[J] := False;
          J := J + I
        end
      end;
      I := I + 1
    end
  end;
  Anzahl := 0;
  for I := 0 to N do
    if Prim[I] then
      Anzahl := Anzahl + 1;
  WriteLn(Anzahl)
end.
