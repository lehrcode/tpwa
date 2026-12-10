program Schwarzweiss;
{ In BW40, BW80 und Mono schreibt Crt keine Farbsequenzen (ESC[...m);
  TextAttr aendert sich trotzdem. Cursor-Sequenzen bleiben. }
uses Crt;
begin
  TextColor(Red);
  Write('rot');
  TextMode(BW80);
  TextColor(Yellow);
  TextBackground(Blue);
  HighVideo;
  LowVideo;
  TextColor(Green + Blink);
  WriteLn('ohne Farbe ', TextAttr);
  NormVideo;
  WriteLn('normal ', TextAttr);
  GotoXY(3, 2);
  ClrEol;
  TextMode(Mono);
  TextColor(White);
  WriteLn('mono ', TextAttr);
  TextMode(BW40);
  TextColor(Cyan);
  WriteLn('bw40 ', TextAttr);
  TextMode(CO80);
  TextColor(LightRed);
  WriteLn('wieder Farbe ', TextAttr);
  NormVideo
end.
