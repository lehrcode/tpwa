program TasteUndZeile;
{ ReadKey liest seit Etappe 44 einzelne Tastendruecke aus KEYBOARD_IN,
  ReadLn weiter Zeilen aus stdin (Menue mit ReadKey, danach Eingaben mit
  ReadLn). Am Ende der Tastendruecke liefert ReadKey #26. }
uses Crt;
var
  C: Char;
  Name: string;
  Menge: Integer;
begin
  C := ReadKey;                 { Taste "1" }
  WriteLn('Wahl: ', C);
  ReadLn(Name);                 { Zeile "Hammer" }
  ReadLn(Menge);                { Zeile "10" }
  WriteLn(Name, ' ', Menge);
  C := ReadKey;                 { Taste "a" }
  WriteLn('Taste: ', C);
  C := ReadKey;                 { Enter }
  WriteLn('Enter: ', Ord(C));
  ReadLn(Name);                 { Zeile "weiter" }
  WriteLn(Name);
  C := ReadKey;                 { keine Tasten mehr }
  WriteLn('Ende: ', Ord(C))
end.
