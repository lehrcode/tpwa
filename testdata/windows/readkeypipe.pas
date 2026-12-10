program TastenAusPipe;
{ Ohne KEYBOARD_IN und ohne Konsole liest ReadKey unter Windows dieselbe
  Eingabe wie ReadLn: ReadKey das naechste Byte, ReadLn den Rest der Zeile;
  KeyPressed meldet Daten oder das Ende der Pipe (Etappe 44). }
uses Crt;
var
  C: Char;
  S: string;
begin
  C := ReadKey;
  WriteLn('Taste: ', C);
  ReadLn(S);
  WriteLn('Zeile: ', S);
  WriteLn('KeyPressed: ', KeyPressed);
  C := ReadKey;
  WriteLn('Taste: ', C, ' ', KeyPressed);
  C := ReadKey;
  WriteLn('Taste: ', C);
  WriteLn('Umlaut: ', Ord(ReadKey), ' ', Ord(ReadKey));
  WriteLn('Zeilenende: ', Ord(ReadKey));
  WriteLn('KeyPressed am Ende: ', KeyPressed);
  WriteLn('Ende: ', Ord(ReadKey), ' ', Ord(ReadKey))
end.
