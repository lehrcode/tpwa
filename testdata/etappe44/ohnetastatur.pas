program OhneTastatur;
{ Ohne KEYBOARD_IN gibt es unter wasip1 keine Tastatur: Runtime error 1
  wie bei Exec (Etappe 44). Programme mit Crt ohne ReadKey laufen. }
uses Crt;
begin
  TextColor(Yellow);
  NormVideo;
  WriteLn('vor ReadKey');
  if ReadKey = 'x' then
    WriteLn('nie')
end.
