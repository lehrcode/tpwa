{ Unit Crt von TPWA.

  Bildschirmsteuerung ueber ANSI-Sequenzen, ohne Schatten-Bildschirm und
  ohne Cursor-Verfolgung: Die Ausgabe geht als Text an das Terminal, Umbruch
  und Rollen uebernimmt das Terminal (PLAN.md). GotoXY setzt den Cursor per
  ANSI; nicht enthalten sind WhereX, WhereY, Window und KeyPressed. Delay wartet
  ueber poll_oneoff, ReadKey liest eine Zeile. TextMode setzt nur die Groesse
  des Terminals (ESC[8;Zeilen;Spaltent); in BW40, BW80 und Mono sowie mit
  der Umgebungsvariablen NO_COLOR gibt es keine Farbsequenzen (Etappe 43). }
unit Crt;

interface

const
  { Farben (CGA) }
  Black = 0;
  Blue = 1;
  Green = 2;
  Cyan = 3;
  Red = 4;
  Magenta = 5;
  Brown = 6;
  LightGray = 7;
  DarkGray = 8;
  LightBlue = 9;
  LightGreen = 10;
  LightCyan = 11;
  LightRed = 12;
  LightMagenta = 13;
  Yellow = 14;
  White = 15;
  Blink = 128;

  { Textmodi fuer TextMode und LastMode }
  BW40 = 0;       { 40x25 ohne Farbe }
  CO40 = 1;       { 40x25 mit Farbe }
  BW80 = 2;       { 80x25 ohne Farbe }
  CO80 = 3;       { 80x25 mit Farbe }
  Mono = 7;       { 80x25 ohne Farbe }
  Font8x8 = 256;  { dazu addiert: 50 statt 25 Zeilen }
  C40 = CO40;
  C80 = CO80;

var
  TextAttr: Byte;      { Bits 0..3 Vordergrund, 4..6 Hintergrund, 7 Blinken }
  CheckBreak: Boolean; { ohne Wirkung, wie DirectVideo und CheckSnow }
  CheckEOF: Boolean;
  DirectVideo: Boolean;
  CheckSnow: Boolean;
  LastMode: Word;      { zuletzt mit TextMode gesetzter Modus, am Anfang CO80 }

procedure TextMode(Mode: Integer);
procedure ClrScr;
procedure ClrEol;
procedure InsLine;
procedure DelLine;
procedure GotoXY(X, Y: Byte);
procedure TextColor(Color: Byte);
procedure TextBackground(Color: Byte);
procedure HighVideo;
procedure LowVideo;
procedure NormVideo;
procedure Sound(Hz: Word);
procedure NoSound;
procedure Delay(MS: Word);
function ReadKey: Char;

implementation

const
  Esc = #27;
  NormAttr = LightGray;
  { CGA-Reihenfolge (Blau = 1, Rot = 4) auf ANSI-Reihenfolge (Rot = 1, Blau = 4) }
  AnsiColor: array[0..7] of Byte = (0, 4, 2, 6, 1, 5, 3, 7);

var
  NoColorEnv: Boolean; { NO_COLOR gesetzt und nicht leer }
  ColorOn: Boolean;    { Farbsequenzen erlaubt: Modus mit Farbe, kein NO_COLOR }

{ Schreibt TextAttr als ANSI-Attribute: 30..37 bzw. 90..97 fuer den
  Vordergrund (8..15 hell), 40..47 fuer den Hintergrund, 5 fuer Blinken. }
procedure ApplyAttr;
var
  Fore: Integer;
begin
  if not ColorOn then
    Exit;
  Fore := TextAttr and 15;
  if Fore >= 8 then
    Write(Esc, '[0;', 90 + AnsiColor[Fore - 8])
  else
    Write(Esc, '[0;', 30 + AnsiColor[Fore]);
  Write(';', 40 + AnsiColor[(TextAttr shr 4) and 7]);
  if TextAttr and Blink <> 0 then
    Write(';5');
  Write('m')
end;

procedure ClrScr;
begin
  Write(Esc, '[2J', Esc, '[H')
end;

{ Setzt die Groesse des Terminals mit ESC[8;Zeilen;Spaltent (xterm), dann
  wie der Moduswechsel im BIOS: Attribute zurueck und Bildschirm loeschen.
  Ob das Terminal die Groesse wirklich aendert, erfaehrt das Programm nicht.
  TP-ANNAHME: Andere Werte von Lo(Mode) als BW40, CO40, BW80, CO80 und Mono
  gelten wie CO80; Font8x8 ergibt immer 50 Zeilen, auch mit 40 Spalten und
  mit Mono. }
procedure TextMode(Mode: Integer);
var
  Cols, Rows: Integer;
  Color: Boolean;
begin
  case Mode and $FF of
    BW40: begin Cols := 40; Color := False end;
    CO40: begin Cols := 40; Color := True end;
    BW80, Mono: begin Cols := 80; Color := False end;
  else
    Cols := 80;
    Color := True
  end;
  if Mode and Font8x8 <> 0 then
    Rows := 50
  else
    Rows := 25;
  Write(Esc, '[8;', Rows, ';', Cols, 't');
  if ColorOn then
    Write(Esc, '[0m');
  TextAttr := NormAttr;
  ColorOn := Color and not NoColorEnv;
  LastMode := Word(Mode);
  ClrScr
end;

procedure ClrEol;
begin
  Write(Esc, '[K')
end;

procedure InsLine;
begin
  Write(Esc, '[L')
end;

procedure DelLine;
begin
  Write(Esc, '[M')
end;

{ Setzt den Cursor auf Spalte X, Zeile Y (ab 1,1 links oben im sichtbaren
  Bereich des Terminals).
  TP-ANNAHME: Ohne Window gilt der ganze Bildschirm; Werte kleiner als 1
  lassen den Cursor wie in TP stehen, eine Obergrenze (TP: 80x25) wird nicht
  geprueft, weil das Terminal groesser sein kann. }
procedure GotoXY(X, Y: Byte);
begin
  if (X >= 1) and (Y >= 1) then
    Write(Esc, '[', Y, ';', X, 'H')
end;

{ Farben 16..31 blinken wie in TP 3.0; Blink (128) ebenso. }
procedure TextColor(Color: Byte);
begin
  TextAttr := (TextAttr and $70) or (Color and 15);
  if (Color and $F0) <> 0 then
    TextAttr := TextAttr or Blink;
  ApplyAttr
end;

procedure TextBackground(Color: Byte);
begin
  TextAttr := (TextAttr and $8F) or ((Color and 7) shl 4);
  ApplyAttr
end;

procedure HighVideo;
begin
  TextAttr := TextAttr or 8;
  ApplyAttr
end;

procedure LowVideo;
begin
  TextAttr := TextAttr and $F7;
  ApplyAttr
end;

procedure NormVideo;
begin
  TextAttr := NormAttr;
  if ColorOn then
    Write(Esc, '[0m')
end;

{ Wartet MS Millisekunden; die Ausgabe wird vorher geleert. }
procedure Delay(MS: Word);
begin
  Flush(Output);
  _Sleep(MS)
end;

{ Zeilenmodus: wartet, bis eine Zeile mit Enter abgeschlossen ist, liefert
  deren erstes Zeichen und verwirft den Rest samt Enter, damit ein folgendes
  ReadLn eine neue Zeile liest. Eine leere Zeile ergibt #13, das Dateiende
  #26. Sondertasten gibt es nicht. }
function ReadKey: Char;
var
  C: Char;
begin
  Read(C);
  if C = #10 then
    C := #13
  else if C <> #26 then
    ReadLn;
  ReadKey := C
end;

procedure Sound(Hz: Word);
begin
end;

procedure NoSound;
begin
end;

begin
  TextAttr := NormAttr;
  CheckBreak := True;
  CheckEOF := False;
  DirectVideo := True;
  CheckSnow := False;
  LastMode := CO80;
  NoColorEnv := _GetEnv('NO_COLOR') <> '';
  ColorOn := not NoColorEnv
end.
