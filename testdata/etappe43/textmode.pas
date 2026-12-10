program Textmodi;
{ TextMode setzt die Groesse des Terminals mit ESC[8;Zeilen;Spaltent,
  setzt die Attribute zurueck und loescht den Bildschirm. LastMode ist der
  zuletzt gesetzte Modus, am Anfang immer CO80. }
uses Crt;
var
  OrigMode: Word;

procedure Modus(M: Integer);
begin
  TextMode(M);
  WriteLn(' LastMode=', LastMode, ' TextAttr=', TextAttr)
end;

begin
  WriteLn(BW40, ' ', CO40, ' ', BW80, ' ', CO80, ' ', Mono, ' ', Font8x8,
    ' ', C40, ' ', C80);
  WriteLn('LastMode=', LastMode);
  OrigMode := LastMode;
  Modus(CO40);
  Modus(BW80);
  Modus(BW40 + Font8x8);
  Modus(CO80 + Font8x8);
  Modus(Mono);
  Modus(Mono + Font8x8);
  Modus(C40);
  Modus(C80);
  Modus(5);
  TextColor(Yellow);
  Write('gelb');
  Modus(OrigMode);
  WriteLn('Ende')
end.
