program AusgabeFehler;
{ Etappe 40: WriteLn in einer Schleife mit $I+ (Pruefung von IOResult nach
  jeder Ausgabe, seltene Bloecke ans Ende); die Ausgabe in eine
  geschlossene Datei meldet Laufzeitfehler 103 an der richtigen Zeile. }
{$I+}
var
  F: Text;
  I, S: Integer;
begin
  S := 0;
  for I := 1 to 5 do
  begin
    S := S + I;
    WriteLn('I = ', I, ', S = ', S)
  end;
  Assign(F, 'ausgabe.txt');
  Rewrite(F);
  WriteLn(F, 'Zeile');
  Close(F);
  for I := 1 to 3 do
    WriteLn(F, I)
end.
