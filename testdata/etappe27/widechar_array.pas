program WideCharArray;
{ WideChar-Arrays mit String-Anfangswert (Etappe 27): Länge in
  UTF-16-Elementen genau gleich. }
const
  Hallo: array[0..4] of WideChar = 'Hallo';
  Emoji: array[0..2] of WideChar = 'a😀';
var
  Feld: array[0..5] of WideChar = 'Grüße'#0;
  Liste: array[0..2] of WideChar = ('x', 'y', #0);
  P: PWideChar;
begin
  WriteLn(Ord(Hallo[0]), ' ', Ord(Hallo[4]), ' ', Ord(Emoji[1]), ' ', Ord(Emoji[2]));
  WriteLn(Feld, ' ', Liste);
  P := Feld;
  WriteLn(P + 2);
  Feld[0] := 'g';
  WriteLn(Feld:7)
end.
