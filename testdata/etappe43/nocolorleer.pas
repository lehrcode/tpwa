program LeeresNoColor;
{ NO_COLOR ist leer: Farben wie gewohnt. }
uses Crt;
begin
  TextColor(Yellow);
  WriteLn('gelb');
  TextMode(CO40);
  TextColor(Red);
  WriteLn('rot');
  NormVideo
end.
