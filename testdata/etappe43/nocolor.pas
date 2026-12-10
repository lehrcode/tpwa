program OhneFarbe;
{ NO_COLOR ist gesetzt und nicht leer: nie Farbsequenzen, auch nicht nach
  TextMode(CO80). Groesse und Cursor-Sequenzen bleiben. }
uses Crt;
begin
  TextColor(Yellow);
  TextBackground(Blue);
  WriteLn('ohne Farbe ', TextAttr);
  TextMode(CO80);
  TextColor(LightGreen);
  HighVideo;
  LowVideo;
  WriteLn('immer noch ', TextAttr);
  NormVideo;
  GotoXY(1, 3);
  WriteLn('LastMode=', LastMode)
end.
