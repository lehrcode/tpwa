program strings;
{ Laufzeitmessung (Etappe 33): Verkettung von Strings }
var
  S, T: string;
  I, Runde, Summe: Integer;
begin
  Summe := 0;
  for Runde := 1 to 200000 do
  begin
    S := '';
    for I := 1 to 20 do
    begin
      Str(I, T);
      S := S + T + ','
    end;
    Summe := Summe + Length(S) + Pos('17', S)
  end;
  WriteLn(Summe)
end.
