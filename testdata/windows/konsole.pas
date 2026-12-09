program Konsole;
{ Nur Windows (Etappe 38): Ausgabe in eine Konsole über WriteConsoleW. Der
  Test schreibt in einen eigenen, unsichtbaren Bildschirmpuffer der Konsole
  (über SetStdHandle als Output), auch mit einer UTF-8-Folge, die auf zwei
  Write-Aufrufe verteilt ist, und mit mehr als 1020 Byte am Stück, und
  liest die Zeichen danach wieder aus. Die Codepage der Konsole ist dabei
  850: Mit WriteFile kaemen die Umlaute falsch an. }
uses Windows;

const
  STD_OUTPUT_HANDLE = DWORD(-11);
  CONSOLE_TEXTMODE_BUFFER = 1;

function GetStdHandle(Kind: DWORD): THandle; stdcall; external 'kernel32.dll' name 'GetStdHandle';
function SetStdHandle(Kind: DWORD; H: THandle): BOOL; stdcall; external 'kernel32.dll' name 'SetStdHandle';
function AllocConsole: BOOL; stdcall; external 'kernel32.dll' name 'AllocConsole';
function CreateConsoleScreenBuffer(Access, Share: DWORD; Security: Pointer; Flags: DWORD;
  Data: Pointer): THandle; stdcall; external 'kernel32.dll' name 'CreateConsoleScreenBuffer';
function GetConsoleOutputCP: UINT; stdcall; external 'kernel32.dll' name 'GetConsoleOutputCP';
function SetConsoleOutputCP(CP: UINT): BOOL; stdcall; external 'kernel32.dll' name 'SetConsoleOutputCP';
function ReadConsoleOutputCharacterW(H: THandle; Buf: PWideChar; Len: DWORD; Coord: DWORD;
  var Read: DWORD): BOOL; stdcall; external 'kernel32.dll' name 'ReadConsoleOutputCharacterW';

var
  Alt, Puffer: THandle;
  AltCP: UINT;
  Zeichen: array[0..1023] of WideChar;
  Gelesen: DWORD;
  I, Ae: Integer;
  S: string;
  TextPuffer: array[0..4095] of Char;

function NeuerPuffer: THandle;
begin
  NeuerPuffer := CreateConsoleScreenBuffer($C0000000, 3, nil, CONSOLE_TEXTMODE_BUFFER, nil)
end;

begin
  Puffer := NeuerPuffer;
  if Puffer = THandle(-1) then
  begin
    AllocConsole;
    Puffer := NeuerPuffer
  end;
  if Puffer = THandle(-1) then
  begin
    WriteLn('keine Konsole');
    Halt(1)
  end;
  { grosser Textpuffer: der letzte Flush schreibt mehr als 1020 Byte }
  SetTextBuf(Output, TextPuffer);
  Alt := GetStdHandle(STD_OUTPUT_HANDLE);
  AltCP := GetConsoleOutputCP;
  SetConsoleOutputCP(850);
  SetStdHandle(STD_OUTPUT_HANDLE, Puffer);
  Write('Gr', #$C3);
  Flush(Output);
  Write(#$BC, 'ße ', #$E2, #$9C);
  Flush(Output);
  Write(#$93, ' x');
  S := '';
  for I := 1 to 127 do
    S := S + 'ä';
  for I := 1 to 4 do
    Write(S);
  Write('!');
  Flush(Output);
  SetStdHandle(STD_OUTPUT_HANDLE, Alt);
  SetConsoleOutputCP(AltCP);
  if not ReadConsoleOutputCharacterW(Puffer, @Zeichen[0], 1024, 0, Gelesen) then
  begin
    WriteLn('ReadConsoleOutputCharacterW fehlgeschlagen');
    Halt(1)
  end;
  WriteLn('gelesen: ', Gelesen);
  Ae := 0;
  for I := 9 to 516 do
    if Zeichen[I] = WideChar($E4) then
      Inc(Ae);
  WriteLn('ä: ', Ae);
  WriteLn('danach: ', Zeichen[517], ' ', Zeichen[518] = ' ');
  Zeichen[9] := WideChar(0);
  WriteLn('Anfang: ', WideCharToString(@Zeichen[0]))
end.
