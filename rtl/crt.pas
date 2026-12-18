{ Unit Crt von TPWA.

  Bildschirmsteuerung ueber ANSI-Sequenzen, ohne Schatten-Bildschirm und
  ohne Cursor-Verfolgung: Die Ausgabe geht als Text an das Terminal, Umbruch
  und Rollen uebernimmt das Terminal (PLAN.md). GotoXY setzt den Cursor per
  ANSI; nicht enthalten sind WhereX, WhereY und Window. Delay wartet
  ueber poll_oneoff. ReadKey und KeyPressed lesen einzelne Tasten aus der
  Datei in KEYBOARD_IN, unter Windows ohne KEYBOARD_IN aus der Konsole bzw.
  aus stdin (Etappe 44), unter Linux aus dem Terminal (Etappe 56). TextMode setzt nur die Groesse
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

procedure TextMode(Mode: Word);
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
function KeyPressed: Boolean;
{ ReadKey, wenn das Ergebnis ein WideChar wird (der Compiler setzt es ein):
  ein ganzes UTF-8-Zeichen statt eines Bytes (Etappe 44) }
function _ReadKeyW: WideChar;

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
procedure TextMode(Mode: Word);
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
  LastMode := Mode;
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

{ ---------------------------------------------------- Tastatur (Etappe 44)

  Eine Taste ist ein Zeichen (Codepoint) oder #0 mit einem Scancode wie in
  TP. Woher die Tasten kommen:
    KbdFile     Datei aus KEYBOARD_IN: Bytes wie von einem Terminal im
                Raw-Mode, eine Taste je Byte bzw. UTF-8-Zeichen
    KbdConsole  (Windows ohne KEYBOARD_IN) Tastenereignisse der Konsole
    KbdInput    (Windows ohne KEYBOARD_IN und ohne Konsole) die Bytes von
                stdin ueber Input, derselbe Strom wie ReadLn
    KbdTerm     (Linux ohne KEYBOARD_IN, stdin ist ein Terminal) die Bytes
                von stdin im Raw-Mode, Escape-Folgen als Sondertasten
                (Etappe 56)
  ReadKey gibt die UTF-8-Bytes einer Taste nacheinander aus (OutBuf),
  _ReadKeyW den Codepoint. KeyPressed merkt sich eine gelesene Taste in
  NextCP/NextScan, ohne sie zu verbrauchen. }

{$IFDEF MSWINDOWS}
type
  { INPUT_RECORD mit KEY_EVENT_RECORD (20 Byte) }
  TInputRecord = record
    EventType: Word;
    Pad: Word;
    KeyDown: LongInt;
    RepeatCount: Word;
    VirtualKey: Word;
    ScanCode: Word;
    UnicodeChar: Word;
    ControlState: LongWord
  end;

function GetStdHandle(Kind: LongInt): Integer; external 'kernel32.dll' name 'GetStdHandle';
function GetConsoleMode(Handle: Integer; Mode: Cardinal): LongInt; external 'kernel32.dll' name 'GetConsoleMode';
function ReadFile(Handle: Integer; Buf: Cardinal; Len: LongWord; Done, Overlapped: Cardinal): LongInt; external 'kernel32.dll' name 'ReadFile';
function GetFileType(Handle: Integer): LongInt; external 'kernel32.dll' name 'GetFileType';
function PeekNamedPipe(Handle: Integer; Buf: Cardinal; Size: LongWord; Done, Avail, Left: Cardinal): LongInt;
  external 'kernel32.dll' name 'PeekNamedPipe';
function PeekConsoleInputW(Handle: Integer; Buf: Cardinal; Len: LongWord; Done: Cardinal): LongInt;
  external 'kernel32.dll' name 'PeekConsoleInputW';
function ReadConsoleInputW(Handle: Integer; Buf: Cardinal; Len: LongWord; Done: Cardinal): LongInt;
  external 'kernel32.dll' name 'ReadConsoleInputW';
{$ELSE}
type
  TIoVec = record
    Buf, Len: Cardinal
  end;

{$IFDEF GNULINUX}
const
  {$I linux/sysnr.inc}

{ Linux (Etappe 55): dieselben Grundfunktionen aus der WASI-Schicht der
  System-Unit (rtl/linux/wasi.inc) }
function KbdFdRead(Fd: LongInt; Iovs, IovsLen, NRead: Cardinal): LongInt;
begin
  KbdFdRead := _FdRead(Fd, Iovs, IovsLen, NRead)
end;

function KbdSetFlags(Fd: LongInt; Flags: LongInt): LongInt;
begin
  KbdSetFlags := _FdFdstatSetFlags(Fd, Flags)
end;
{$ELSE}
function KbdFdRead(Fd: LongInt; Iovs, IovsLen, NRead: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'fd_read';
function KbdSetFlags(Fd: LongInt; Flags: LongInt): LongInt; external 'wasi_snapshot_preview1' name 'fd_fdstat_set_flags';
{$ENDIF}
{$ENDIF}

const
  KbdNone = 0;
  KbdFile = 1;
  KbdConsole = 2;
  KbdInput = 3;
  KbdTerm = 4;
  NoData = -1;     { noch keine Taste (nur ohne Warten) }
  EndOfData = -2;  { Ende der Tastendruecke }

var
  KbdKind: Byte;
  KbdF: file;
  KbdHandle: Integer;
  KbdBlocking: Boolean;  { Datei steht auf blockierend }
  KbdPollable: Boolean;  { Datei laesst sich auf nicht blockierend schalten }
  KbdBack: Integer;      { zurueckgelegtes Byte, -1 = keins }
  HasNext: Boolean;      { von KeyPressed gelesene Taste }
  NextCP: Word;
  NextScan: Byte;
  RepCount: Integer;     { Wiederholungen der letzten Konsolentaste }
  RepCP: Word;
  RepScan: Byte;
  OutBuf: array[1..4] of Char;  { noch auszugebende Bytes einer Taste }
  OutPos, OutLen: Integer;
  OutScan: Boolean;      { OutBuf haelt den Scancode nach #0 }

{ Oeffnet beim ersten Bedarf die Quelle der Tasten. Ohne KEYBOARD_IN gibt es
  unter wasip1 keine Tastatur: Runtime error 1 wie Exec; eine Datei, die
  sich nicht oeffnen laesst, ergibt den Fehler des Oeffnens (2, 3, 5). }
procedure OpenKbd;
var
  Path: string;
  E: Integer;
  Old: Byte;
{$IFDEF MSWINDOWS}
  M: LongWord;
{$ENDIF}
begin
  if KbdKind <> KbdNone then
    Exit;
  Path := _GetEnv('KEYBOARD_IN');
  if Path <> '' then
  begin
    Assign(KbdF, Path);
    Old := FileMode;
    FileMode := 0;
    {$I-}
    Reset(KbdF, 1);
    {$I+}
    FileMode := Old;
    E := IOResult;
    if E <> 0 then
      RunError(E);
    KbdHandle := _TFileRec(KbdF).Handle;
    KbdKind := KbdFile;
    Exit
  end;
{$IFDEF MSWINDOWS}
  KbdHandle := GetStdHandle(-10);
  if GetConsoleMode(KbdHandle, Cardinal(@M)) <> 0 then
    KbdKind := KbdConsole
  else
    KbdKind := KbdInput
{$ELSE}
{$IFDEF GNULINUX}
  if _LxTermRaw then
  begin
    KbdHandle := 0;
    KbdKind := KbdTerm;
    Exit
  end;
{$ENDIF}
  RunError(1)
{$ENDIF}
end;

{$IFDEF GNULINUX}
{ True, wenn ohne Warten ein Byte von stdin bereitsteht (ppoll mit 0 ms) }
function TermReady: Boolean;
var
  Fd: array[0..1] of LongInt;   { struct pollfd: fd, events/revents }
  T: array[0..1] of Int64;      { struct timespec: 0 }
begin
  if KbdBack >= 0 then
  begin
    TermReady := True;
    Exit
  end;
  Fd[0] := 0;
  Fd[1] := 1;   { POLLIN }
  T[0] := 0;
  T[1] := 0;
  TermReady := _Syscall(NrPpoll, Cardinal(@Fd), 1, Cardinal(@T), 0, 8) > 0
end;

{$ENDIF}

{ Ein Byte der Tasten: 0..255, NoData (Block = False, nichts da) oder
  EndOfData. }
function KbdByte(Block: Boolean): Integer;
var
  B: Byte;
{$IFDEF MSWINDOWS}
  Done, Avail: LongWord;
  C: Char;
{$ELSE}
  IoV: TIoVec;
  N: Cardinal;
  E: LongInt;
  Flags: LongInt;
{$IFDEF GNULINUX}
  R: Integer;
{$ENDIF}
{$ENDIF}
begin
  if KbdBack >= 0 then
  begin
    KbdByte := KbdBack;
    KbdBack := -1;
    Exit
  end;
{$IFDEF MSWINDOWS}
  if KbdKind = KbdInput then
  begin
    { derselbe Strom wie ReadLn; ein GUI-Programm hat kein stdin }
    if (KbdHandle = 0) or (KbdHandle = -1) then
    begin
      KbdByte := EndOfData;
      Exit
    end;
    if not Block and (_TTextRec(Input).BufPos >= _TTextRec(Input).BufEnd) and
      (GetFileType(KbdHandle) = 3) and
      (PeekNamedPipe(KbdHandle, 0, 0, 0, Cardinal(@Avail), 0) <> 0) and (Avail = 0) then
    begin
      KbdByte := NoData;
      Exit
    end;
    if Eof(Input) then
      KbdByte := EndOfData
    else
    begin
      Read(Input, C);
      KbdByte := Ord(C)
    end;
    Exit
  end;
  { Datei aus KEYBOARD_IN: eine Pipe ohne Daten ist noch nicht bereit,
    eine geschlossene Pipe oder eine Datei immer }
  if not Block and (GetFileType(KbdHandle) = 3) and
    (PeekNamedPipe(KbdHandle, 0, 0, 0, Cardinal(@Avail), 0) <> 0) and (Avail = 0) then
  begin
    KbdByte := NoData;
    Exit
  end;
  if (ReadFile(KbdHandle, Cardinal(@B), 1, Cardinal(@Done), 0) = 0) or (Done = 0) then
    KbdByte := EndOfData
  else
    KbdByte := B
{$ELSE}
{$IFDEF GNULINUX}
  if KbdKind = KbdTerm then
  begin
    { Raw-Mode erneut, falls ReadLn ihn verlassen hat }
    if _LxTermRaw then;
    if not Block and not TermReady then
    begin
      KbdByte := NoData;
      Exit
    end;
    repeat
      R := _Syscall(NrRead, 0, Cardinal(@B), 1)
    until R <> -4;   { EINTR }
    if R = 1 then
      KbdByte := B
    else
      KbdByte := EndOfData;
    Exit
  end;
{$ENDIF}
  { Nicht blockierend ueber fd_fdstat_set_flags (poll_oneoff prueft in
    wazero nur stdin); laesst sich die Datei nicht umschalten, gilt sie
    als immer bereit. }
  if not KbdPollable then
    Block := True;
  if KbdBlocking <> Block then
  begin
    if Block then
      Flags := 0
    else
      Flags := 4;  { FDFLAGS_NONBLOCK }
    if KbdSetFlags(KbdHandle, Flags) = 0 then
      KbdBlocking := Block
    else if not Block then
    begin
      KbdPollable := False;
      Block := True
    end
  end;
  IoV.Buf := Cardinal(@B);
  IoV.Len := 1;
  E := KbdFdRead(KbdHandle, Cardinal(@IoV), 1, Cardinal(@N));
  if E = 6 then        { EAGAIN }
    KbdByte := NoData
  else if (E <> 0) or (N = 0) then
    KbdByte := EndOfData
  else
    KbdByte := B
{$ENDIF}
end;

{ Eine Taste aus den Bytes: $7F (Ruecktaste) wird #8, $00 wird #0 mit
  Scancode 3 wie in TP; ein UTF-8-Zeichen wird ganz gelesen. Ungueltige
  Bytes und Zeichen ab U+10000 ergeben U+FFFD, das Ende #26. }
function ByteKey(Block: Boolean; var CP: Word; var Scan: Byte): Boolean;
var
  B, C, N, I: Integer;
  V: LongInt;
  Ok: Boolean;
begin
  B := KbdByte(Block);
  ByteKey := B <> NoData;
  Scan := 0;
  if B = NoData then
    Exit;
  if B = EndOfData then
    CP := 26
  else if B = $7F then
    CP := 8
  else if B = 0 then
  begin
    CP := 0;
    Scan := 3
  end
  else if B < $80 then
    CP := B
  else
  begin
    V := 0;
    if (B >= $C2) and (B <= $DF) then
    begin
      N := 1;
      V := B and $1F
    end
    else if (B >= $E0) and (B <= $EF) then
    begin
      N := 2;
      V := B and $0F
    end
    else if (B >= $F0) and (B <= $F4) then
    begin
      N := 3;
      V := B and $07
    end
    else
      N := 0;
    Ok := N > 0;
    I := 0;
    while Ok and (I < N) do
    begin
      C := KbdByte(True);
      if (C >= 0) and (C and $C0 = $80) then
      begin
        V := (V shl 6) or (C and $3F);
        Inc(I)
      end
      else
      begin
        if C >= 0 then
          KbdBack := C;  { gehoert schon zur naechsten Taste }
        Ok := False
      end
    end;
    if not Ok or (V > $FFFF) or ((N = 2) and (V < $800)) or
      ((V >= $D800) and (V <= $DFFF)) then
      CP := $FFFD
    else
      CP := V
  end
end;

{ Scancode einer Sondertaste wie TP (BIOS, INT 16h Funktion 10h fuer F11,
  F12 und die erweiterten Codes mit Strg und Alt), 0 = keine. }
function SpecialScan(S: Integer; Shift, Ctrl, Alt: Boolean): Byte;
const
  CtrlNav: array[71..83] of Byte = (119, 141, 132, 0, 115, 0, 116, 0, 117, 145, 118, 146, 147);
  AltNav: array[71..83] of Byte = (151, 152, 153, 0, 155, 0, 157, 0, 159, 160, 161, 162, 163);
begin
  SpecialScan := 0;
  case S of
    59..68:  { F1..F10 }
      if Alt then
        SpecialScan := S + 45
      else if Ctrl then
        SpecialScan := S + 35
      else if Shift then
        SpecialScan := S + 25
      else
        SpecialScan := S;
    87, 88:  { F11, F12 }
      if Alt then
        SpecialScan := S + 52
      else if Ctrl then
        SpecialScan := S + 50
      else if Shift then
        SpecialScan := S + 48
      else
        SpecialScan := S + 46;
    71..73, 75, 77, 79..83:  { Pos1, Pfeile, Bild, Ende, Einfg, Entf }
      if Ctrl then
        SpecialScan := CtrlNav[S]
      else if Alt then
        SpecialScan := AltNav[S]
      else
        SpecialScan := S;
    16..25, 30..38, 44..50:  { Alt+Buchstabe }
      if Alt then
        SpecialScan := S;
    2..13:  { Alt+1 .. Alt+= }
      if Alt then
        SpecialScan := S + 118
  end
end;

{$IFDEF GNULINUX}
{ Terminal unter Linux (Etappe 56): Tasten kommen als Bytes im Raw-Mode,
  Sondertasten als Escape-Folgen (xterm, VT220, Linux-Konsole). }

{ Scancode der Taste Ch fuer Alt+Ch (Lage auf der Tastatur), 0 = keine }
function AltScan(Ch: Integer): Byte;
const
  Letters: array['a'..'z'] of Byte = (30, 48, 46, 32, 18, 33, 34, 35, 23, 36,
    37, 38, 50, 49, 24, 25, 16, 19, 31, 20, 22, 47, 17, 45, 21, 44);
begin
  AltScan := 0;
  if (Ch >= Ord('A')) and (Ch <= Ord('Z')) then
    Ch := Ch + 32;
  if (Ch >= Ord('a')) and (Ch <= Ord('z')) then
    AltScan := Letters[Chr(Ch)]
  else if (Ch >= Ord('1')) and (Ch <= Ord('9')) then
    AltScan := Ch - Ord('1') + 2
  else if Ch = Ord('0') then
    AltScan := 11
  else if Ch = Ord('-') then
    AltScan := 12
  else if Ch = Ord('=') then
    AltScan := 13
end;

{ Rest einer Escape-Folge nach ESC (die naechsten Bytes stehen bereit):
  Scancode wie an der Konsole unter Windows; False fuer eine unbekannte
  Folge. ESC mit einem Zeichen ohne Scancode liefert Esc, das Zeichen kommt
  als naechste Taste. }
function EscKey(var CP: Word; var Scan: Byte): Boolean;
var
  B, P1, P2, N, S: Integer;
  M: Integer;
begin
  EscKey := False;
  CP := 0;
  Scan := 0;
  B := KbdByte(True);
  if B < 0 then
    Exit;
  S := 0;
  M := 0;
  if B = Ord('[') then
  begin
    P1 := 0;
    P2 := 0;
    N := 0;
    B := KbdByte(True);
    if B = Ord('[') then
    begin
      { Linux-Konsole: ESC [ [ A .. E = F1 .. F5 }
      B := KbdByte(True);
      if (B >= Ord('A')) and (B <= Ord('E')) then
        S := 59 + B - Ord('A')
    end
    else
    begin
      while (B >= 0) and ((B < $40) or (B > $7E)) do
      begin
        if (B >= Ord('0')) and (B <= Ord('9')) then
        begin
          if N = 0 then
            P1 := P1 * 10 + B - Ord('0')
          else
            P2 := P2 * 10 + B - Ord('0')
        end
        else if B = Ord(';') then
          Inc(N);
        B := KbdByte(True)
      end;
      if P2 > 1 then
        M := P2 - 1;   { 1 Shift, 2 Alt, 4 Strg }
      case B of
        Ord('A'): S := 72;
        Ord('B'): S := 80;
        Ord('C'): S := 77;
        Ord('D'): S := 75;
        Ord('H'): S := 71;
        Ord('F'): S := 79;
        Ord('P')..Ord('S'): S := 59 + B - Ord('P');
        Ord('Z'):
          begin
            Scan := 15;   { Shift+Tab }
            EscKey := True;
            Exit
          end;
        Ord('~'):
          case P1 of
            1, 7: S := 71;
            2: S := 82;
            3: S := 83;
            4, 8: S := 79;
            5: S := 73;
            6: S := 81;
            11..15: S := 59 + P1 - 11;
            17..21: S := 64 + P1 - 17;
            23, 24: S := 87 + P1 - 23
          end
      end
    end
  end
  else if B = Ord('O') then
  begin
    B := KbdByte(True);
    case B of
      Ord('A'): S := 72;
      Ord('B'): S := 80;
      Ord('C'): S := 77;
      Ord('D'): S := 75;
      Ord('H'): S := 71;
      Ord('F'): S := 79;
      Ord('P')..Ord('S'): S := 59 + B - Ord('P')
    end
  end
  else
  begin
    { Alt+Taste }
    S := AltScan(B);
    if S = 0 then
    begin
      KbdBack := B;
      CP := 27;
      EscKey := True;
      Exit
    end;
    M := 2
  end;
  if S = 0 then
    Exit;
  Scan := SpecialScan(S, M and 1 <> 0, M and 4 <> 0, M and 2 <> 0);
  EscKey := Scan <> 0
end;

{ Eine Taste vom Terminal: Escape-Folgen werden zu Sondertasten,
  unbekannte verworfen; ESC allein ist Esc. }
function TermKey(Block: Boolean; var CP: Word; var Scan: Byte): Boolean;
var
  Got: Boolean;
begin
  repeat
    Got := ByteKey(Block, CP, Scan);
    TermKey := Got;
    if not Got or (CP <> 27) or (Scan <> 0) or not TermReady then
      Exit;
    if EscKey(CP, Scan) then
      Exit;
    TermKey := False;
    if not Block and not TermReady then
      Exit
  until False
end;
{$ENDIF}

{$IFDEF MSWINDOWS}
{ Uebersetzt ein Konsolenereignis in eine Taste; False fuer alles, was
  keine Taste ist (Loslassen, Umschalttasten allein, Maus, Fokus ...). }
function ConsoleKey(const R: TInputRecord; var CP: Word; var Scan: Byte): Boolean;
var
  Shift, Ctrl, Alt: Boolean;
  U: Word;
begin
  ConsoleKey := False;
  CP := 0;
  Scan := 0;
  if R.EventType <> 1 then  { KEY_EVENT }
    Exit;
  U := R.UnicodeChar;
  if R.KeyDown = 0 then
  begin
    { Alt+Ziffernblock: das Zeichen kommt beim Loslassen von Alt }
    if (R.VirtualKey = $12) and (U <> 0) then
    begin
      CP := U;
      if (U >= $D800) and (U <= $DFFF) then
        CP := $FFFD;
      ConsoleKey := True
    end;
    Exit
  end;
  case R.VirtualKey of
    $10, $11, $12, $14, $5B, $5C, $5D, $90, $91:
      Exit  { Shift, Strg, Alt, Feststell-, Windows-, Menue-, Num-, Rollen-Taste }
  end;
  Shift := R.ControlState and $10 <> 0;
  Ctrl := R.ControlState and $0C <> 0;
  Alt := R.ControlState and $03 <> 0;
  if R.VirtualKey = 9 then  { Tab }
  begin
    if Ctrl and not Alt then
      Scan := 148
    else if Shift and not Alt then
      Scan := 15
    else if not Alt then
      CP := 9;
    ConsoleKey := (Scan <> 0) or (CP <> 0);
    Exit
  end;
  if (U <> 0) and not (Alt and not Ctrl) then
  begin
    CP := U;
    if (U >= $D800) and (U <= $DFFF) then
      CP := $FFFD;
    ConsoleKey := True;
    Exit
  end;
  if Ctrl and not Alt and (R.VirtualKey = $32) then  { Strg+2 = Strg+@ }
    Scan := 3
  else
    Scan := SpecialScan(R.ScanCode, Shift, Ctrl, Alt);
  ConsoleKey := Scan <> 0
end;

{ Eine Taste aus der Konsole; ohne Warten bleiben Ereignisse, die eine Taste
  sind, im Puffer der Konsole (PeekConsoleInputW), alle anderen werden
  verworfen, damit sie sich nicht stauen. }
function ConKey(Block: Boolean; var CP: Word; var Scan: Byte): Boolean;
var
  R: TInputRecord;
  N: LongWord;
begin
  ConKey := False;
  repeat
    if not Block then
    begin
      if (PeekConsoleInputW(KbdHandle, Cardinal(@R), 1, Cardinal(@N)) = 0) or (N = 0) then
        Exit;
      if ConsoleKey(R, CP, Scan) then
      begin
        ConKey := True;
        Exit
      end
    end;
    if (ReadConsoleInputW(KbdHandle, Cardinal(@R), 1, Cardinal(@N)) = 0) or (N = 0) then
    begin
      CP := 26;
      Scan := 0;
      ConKey := True;
      Exit
    end;
    if Block and ConsoleKey(R, CP, Scan) then
    begin
      if (R.KeyDown <> 0) and (R.RepeatCount > 1) then
      begin
        RepCount := R.RepeatCount - 1;
        RepCP := CP;
        RepScan := Scan
      end;
      ConKey := True;
      Exit
    end
  until False
end;
{$ENDIF}

{ Naechste Taste; ohne Warten (Block = False) False, wenn keine da ist. }
function FetchKey(Block: Boolean; var CP: Word; var Scan: Byte): Boolean;
begin
  if RepCount > 0 then
  begin
    CP := RepCP;
    Scan := RepScan;
    if Block then
      Dec(RepCount);
    FetchKey := True;
    Exit
  end;
{$IFDEF MSWINDOWS}
  if KbdKind = KbdConsole then
  begin
    FetchKey := ConKey(Block, CP, Scan);
    Exit
  end;
{$ENDIF}
{$IFDEF GNULINUX}
  if KbdKind = KbdTerm then
  begin
    FetchKey := TermKey(Block, CP, Scan);
    Exit
  end;
{$ENDIF}
  FetchKey := ByteKey(Block, CP, Scan)
end;

{ Naechste Taste, wartet; zuerst die von KeyPressed gemerkte. }
procedure TakeKey(var CP: Word; var Scan: Byte);
begin
  if HasNext then
  begin
    CP := NextCP;
    Scan := NextScan;
    HasNext := False
  end
  else if not FetchKey(True, CP, Scan) then
    CP := 26
end;

{ Liefert die naechste Taste als Byte: ein Zeichen mit mehreren UTF-8-Bytes
  Byte fuer Byte, eine Sondertaste als #0 und beim naechsten Aufruf ihren
  Scancode (wie TP). Die Ausgabe wird vorher geschrieben. }
function ReadKey: Char;
var
  CP: Word;
  Scan: Byte;
begin
  Flush(Output);
  OpenKbd;
  if OutPos <= OutLen then
  begin
    ReadKey := OutBuf[OutPos];
    Inc(OutPos);
    Exit
  end;
  TakeKey(CP, Scan);
  OutScan := False;
  OutPos := 2;
  if Scan <> 0 then
  begin
    OutBuf[1] := #0;
    OutBuf[2] := Chr(Scan);
    OutLen := 2;
    OutScan := True
  end
  else if CP < $80 then
  begin
    OutBuf[1] := Chr(CP);
    OutLen := 1
  end
  else if CP < $800 then
  begin
    OutBuf[1] := Chr($C0 or (CP shr 6));
    OutBuf[2] := Chr($80 or (CP and $3F));
    OutLen := 2
  end
  else
  begin
    OutBuf[1] := Chr($E0 or (CP shr 12));
    OutBuf[2] := Chr($80 or ((CP shr 6) and $3F));
    OutBuf[3] := Chr($80 or (CP and $3F));
    OutLen := 3
  end;
  ReadKey := OutBuf[1]
end;

{ Die naechste Taste als ganzes Zeichen. TP-ANNAHME: Stehen von einem
  Zeichen noch Bytes aus (ReadKey mit Char davor), werden sie verworfen;
  nur der Scancode nach #0 kommt noch. }
function _ReadKeyW: WideChar;
var
  CP: Word;
  Scan: Byte;
begin
  Flush(Output);
  OpenKbd;
  if OutPos <= OutLen then
  begin
    if OutScan then
    begin
      _ReadKeyW := WideChar(Ord(OutBuf[OutPos]));
      OutPos := OutLen + 1;
      Exit
    end;
    OutPos := OutLen + 1
  end;
  TakeKey(CP, Scan);
  if Scan <> 0 then
  begin
    OutBuf[1] := Chr(Scan);
    OutPos := 1;
    OutLen := 1;
    OutScan := True;
    _ReadKeyW := #0
  end
  else
    _ReadKeyW := WideChar(CP)
end;

{ True, wenn eine Taste bereitsteht (am Ende der Tastendruecke immer);
  verbraucht sie nicht. Die Ausgabe wird vorher geschrieben. }
function KeyPressed: Boolean;
begin
  Flush(Output);
  OpenKbd;
  if (OutPos <= OutLen) or HasNext then
  begin
    KeyPressed := True;
    Exit
  end;
{$IFDEF MSWINDOWS}
  if KbdKind = KbdConsole then
  begin
    { die Taste bleibt im Puffer der Konsole }
    KeyPressed := FetchKey(False, NextCP, NextScan);
    Exit
  end;
{$ENDIF}
  HasNext := FetchKey(False, NextCP, NextScan);
  KeyPressed := HasNext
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
  KbdKind := KbdNone;
  KbdBlocking := True;
  KbdPollable := True;
  KbdBack := -1;
  HasNext := False;
  RepCount := 0;
  OutPos := 1;
  OutLen := 0;
  OutScan := False;
  NoColorEnv := _GetEnv('NO_COLOR') <> '';
  ColorOn := not NoColorEnv
end.
