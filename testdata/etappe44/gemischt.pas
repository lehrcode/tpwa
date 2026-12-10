program Gemischt;
{ ReadKey liest aus KEYBOARD_IN, ReadLn aus stdin; KeyPressed meldet eine
  Taste ohne sie zu verbrauchen, am Dateiende immer True (Etappe 44). }
uses Crt;
var
  C: Char;
  Name: string;
  N: Integer;
begin
  Write('Wahl? ');
  C := ReadKey;
  WriteLn(C);
  Write('Name? ');
  ReadLn(Name);
  WriteLn('Hallo ', Name);
  WriteLn('KeyPressed: ', KeyPressed, ' ', KeyPressed);
  N := 0;
  repeat
    C := ReadKey;
    Inc(N);
    Write(Ord(C), ' ')
  until C = #26;
  WriteLn;
  WriteLn(N, ' Tasten, KeyPressed am Ende: ', KeyPressed);
  WriteLn(Ord(ReadKey))
end.
