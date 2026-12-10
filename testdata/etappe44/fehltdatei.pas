program FehltDatei;
{ KEYBOARD_IN nennt eine Datei, die es nicht gibt: Runtime error 2
  (Etappe 44). }
uses Crt;
begin
  WriteLn('vor ReadKey');
  WriteLn(Ord(ReadKey))
end.
