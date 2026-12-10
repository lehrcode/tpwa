program Tasten;
{ ReadKey liest Tastendruecke aus KEYBOARD_IN (Etappe 44). Ein Byte ist
  eine Taste; $7F wird #8, $00 wird #0 und dann #3 wie in TP. Zeichen mit
  mehreren UTF-8-Bytes kommen Byte fuer Byte; ungueltige Bytes und Zeichen
  ab U+10000 ergeben U+FFFD (EF BF BD), das Dateiende #26. }
uses Crt;
var
  I: Integer;
begin
  for I := 1 to 33 do
    Write(Ord(ReadKey), ' ');
  WriteLn
end.
