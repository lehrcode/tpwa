program Notepad;
{$APPTYPE GUI}
{ TPWA-Notepad: ein Text-Editor nach dem Vorbild des alten notepad.exe,
  nur fuer das Ziel win32 (Etappe 25-27):

    pascal build -target win32 demos/notepad.pas
    demos\notepad.exe [datei]

  Aufbau wie das alte Notepad: ein Fenster mit Menue und einem
  mehrzeiligen EDIT-Steuerelement, das den ganzen Clientbereich fuellt.
  Datei oeffnen/speichern ueber GetOpenFileNameW/GetSaveFileNameW
  (comdlg32.dll), Datei-I/O ueber CreateFileW/ReadFile/WriteFile
  (kernel32.dll), Text UTF-8 <-> UTF-16 ueber MultiByteToWideChar/
  WideCharToMultiByte (die Strings von TPWA sind auf 255 Byte begrenzt,
  deshalb Puffer im Heap). Die Fensterprozedur ist ein stdcall-Rueckruf,
  Texte an die ...W-Funktionen sind PWideChar-Literale bzw. Puffer. }

type
  TWndProc = function(Wnd, Msg, WParam, LParam: LongInt): LongInt; stdcall;
  TWndClass = record
    Style: LongInt;
    WndProc: TWndProc;
    ClsExtra, WndExtra: LongInt;
    Instance, Icon, Cursor, Background: LongInt;
    MenuName, ClassName: PWideChar;
  end;
  TMsg = record
    Wnd, Message, WParam, LParam, Time, X, Y: LongInt;
  end;
  { OPENFILENAMEW (comdlg32), 88 Byte; Word-Felder richten sich natuerlich aus }
  TOpenFileName = record
    StructSize, Owner, Instance: LongWord;
    Filter, CustomFilter: PWideChar;
    MaxCustomFilter, FilterIndex: LongWord;
    FileName: PWideChar;
    MaxFileName: LongWord;
    FileTitle: PWideChar;
    MaxFileTitle: LongWord;
    InitialDir, Title: PWideChar;
    Flags: LongWord;
    FileOffset, FileExtension: Word;
    DefExt: PWideChar;
    CustData: LongInt;
    Hook, TemplateName, Reserved: Pointer;
    Reserved2, FlagsEx: LongWord;
  end;
  { LOGFONTW (gdi32), 92 Byte }
  TLogFont = record
    Height, Width, Escapement, Orientation, Weight: LongInt;
    Italic, Underline, StrikeOut, CharSet: Byte;
    OutPrecision, ClipPrecision, Quality, PitchAndFamily: Byte;
    FaceName: array[0..31] of WideChar;
  end;
  { CHOOSEFONTW (comdlg32), 60 Byte }
  TChooseFont = record
    StructSize, Owner, DC: LongWord;
    LogFont: ^TLogFont;
    PointSize, Flags, Colors, CustData: LongWord;
    Hook, TemplateName: Pointer;
    Instance: LongWord;
    Style: PWideChar;
    FontType: Word;
    SizeMin, SizeMax: LongInt;
  end;

const
  { Fensterstile und -meldungen }
  WS_OVERLAPPEDWINDOW = $00CF0000;
  WS_CHILD = $40000000;
  WS_VISIBLE = $10000000;
  WS_VSCROLL = $00200000;
  WS_HSCROLL = $00100000;
  WS_EX_CLIENTEDGE = $00000200;
  ES_MULTILINE = $0004;
  ES_AUTOVSCROLL = $0040;
  ES_AUTOHSCROLL = $0080;
  ES_WANTRETURN = $1000;
  ES_NOHIDESEL = $0100;
  WM_CREATE = $0001;
  WM_DESTROY = $0002;
  WM_SIZE = $0005;
  WM_SETFOCUS = $0007;
  WM_CLOSE = $0010;
  WM_SETFONT = $0030;
  WM_KEYDOWN = $0100;
  WM_COMMAND = $0111;
  WM_INITMENUPOPUP = $0117;
  EN_CHANGE = $0300;
  WM_GETTEXT = $000D;
  WM_SETTEXT = $000C;
  WM_GETTEXTLENGTH = $000E;
  EM_GETSEL = $00B0;
  EM_SETSEL = $00B1;
  EM_GETMODIFY = $00B8;
  EM_SETMODIFY = $00B9;
  EM_CANUNDO = $00C6;
  WM_CUT = $0300;
  WM_COPY = $0301;
  WM_PASTE = $0302;
  WM_CLEAR = $0303;
  WM_UNDO = $0304;
  GWL_STYLE = -16;
  SWP_NOSIZE = $0001;
  SWP_NOMOVE = $0002;
  SWP_NOZORDER = $0004;
  SWP_FRAMECHANGED = $0020;
  CW_USEDEFAULT = LongInt($80000000);
  SW_SHOWNORMAL = 1;
  IDC_ARROW = 32512;
  IDI_APPLICATION = 32512;
  COLOR_WINDOW = 5;
  VK_CONTROL = $11;
  { Menue }
  MF_STRING = $0000;
  MF_POPUP = $0010;
  MF_SEPARATOR = $0800;
  MF_ENABLED = $0000;
  MF_GRAYED = $0001;
  MF_CHECKED = $0008;
  MF_UNCHECKED = $0000;
  MF_BYCOMMAND = $0000;
  ID_FILE_NEW = 1001;
  ID_FILE_OPEN = 1002;
  ID_FILE_SAVE = 1003;
  ID_FILE_SAVEAS = 1004;
  ID_FILE_EXIT = 1005;
  ID_EDIT_UNDO = 1011;
  ID_EDIT_CUT = 1012;
  ID_EDIT_COPY = 1013;
  ID_EDIT_PASTE = 1014;
  ID_EDIT_DELETE = 1015;
  ID_EDIT_SELECTALL = 1016;
  ID_FORMAT_WRAP = 1021;
  ID_FORMAT_FONT = 1022;
  ID_HELP_ABOUT = 1031;
  EDIT_ID = 100;
  { Datei-Dialogs und Datei-I/O }
  OFN_HIDEREADONLY = $0004;
  OFN_OVERWRITEPROMPT = $0002;
  OFN_PATHMUSTEXIST = $0800;
  OFN_FILEMUSTEXIST = $1000;
  GENERIC_READ = $80000000;
  GENERIC_WRITE = $40000000;
  FILE_SHARE_READ = 1;
  CREATE_ALWAYS = 2;
  OPEN_EXISTING = 3;
  FILE_ATTRIBUTE_NORMAL = $80;
  INVALID_HANDLE_VALUE = $FFFFFFFF;
  CP_UTF8 = 65001;
  { Meldungsboxen }
  MB_OK = $0000;
  MB_YESNOCANCEL = $0003;
  MB_ICONWARNING = $0030;
  MB_ICONINFORMATION = $0040;
  IDYES = 6;
  IDNO = 7;
  IDCANCEL = 2;
  CF_TEXT = 1;
  { Schrift-Dialog }
  CF_SCREENFONTS = $0001;
  CF_INITTOLOGFONTSTRUCT = $0040;
  FW_NORMAL = 400;
  DEFAULT_CHARSET = 1;

  TextFilter: PWideChar = 'Textdateien (*.txt)'#0'*.txt'#0'Alle Dateien (*.*)'#0'*.*'#0;

{ user32.dll }
function RegisterClassW(var WC: TWndClass): Word; external 'user32' name 'RegisterClassW';
function CreateWindowExW(ExStyle: LongInt; ClassName, Title: PWideChar; Style, X, Y, W, H,
  Parent, Menu, Instance, Param: LongInt): LongInt; external 'user32' name 'CreateWindowExW';
function ShowWindow(Wnd, Cmd: LongInt): LongInt; external 'user32' name 'ShowWindow';
function UpdateWindow(Wnd: LongInt): LongInt; external 'user32' name 'UpdateWindow';
function GetMessageW(var Msg: TMsg; Wnd, First, Last: LongInt): LongInt; external 'user32' name 'GetMessageW';
function TranslateMessage(var Msg: TMsg): LongInt; external 'user32' name 'TranslateMessage';
function DispatchMessageW(var Msg: TMsg): LongInt; external 'user32' name 'DispatchMessageW';
function DefWindowProcW(Wnd, Msg, WParam, LParam: LongInt): LongInt; external 'user32' name 'DefWindowProcW';
procedure PostQuitMessage(Code: LongInt); external 'user32' name 'PostQuitMessage';
procedure DestroyWindow(Wnd: LongInt); external 'user32' name 'DestroyWindow';
function LoadCursorW(Instance, Name: LongInt): LongInt; external 'user32' name 'LoadCursorW';
function LoadIconW(Instance, Name: LongInt): LongInt; external 'user32' name 'LoadIconW';
function MessageBoxW(Wnd: LongInt; Text, Caption: PWideChar; Flags: LongWord): LongInt;
  external 'user32' name 'MessageBoxW';
function SendMessageW(Wnd, Msg, WParam, LParam: LongInt): LongInt; external 'user32' name 'SendMessageW';
function SetWindowTextW(Wnd: LongInt; Text: PWideChar): LongInt; external 'user32' name 'SetWindowTextW';
function SetFocus(Wnd: LongInt): LongInt; external 'user32' name 'SetFocus';
function MoveWindow(Wnd, X, Y, W, H: LongInt; Repaint: LongInt): LongInt; external 'user32' name 'MoveWindow';
function SetWindowPos(Wnd, After, X, Y, CX, CY, Flags: LongInt): LongInt; external 'user32' name 'SetWindowPos';
function GetWindowLongW(Wnd, Index: LongInt): LongInt; external 'user32' name 'GetWindowLongW';
function SetWindowLongW(Wnd, Index, NewLong: LongInt): LongInt; external 'user32' name 'SetWindowLongW';
function InvalidateRect(Wnd: LongInt; Rect: Pointer; Erase: LongInt): LongInt; external 'user32' name 'InvalidateRect';
function GetKeyState(Key: LongInt): Integer; external 'user32' name 'GetKeyState';
function IsClipboardFormatAvailable(Format: LongWord): LongInt; external 'user32' name 'IsClipboardFormatAvailable';
function CreateMenu: LongInt; external 'user32' name 'CreateMenu';
function CreatePopupMenu: LongInt; external 'user32' name 'CreatePopupMenu';
function AppendMenuW(Menu: LongInt; Flags: LongWord; IdNewItem: LongInt; Item: PWideChar): LongInt;
  external 'user32' name 'AppendMenuW';
function SetMenu(Wnd, Menu: LongInt): LongInt; external 'user32' name 'SetMenu';
function DrawMenuBar(Wnd: LongInt): LongInt; external 'user32' name 'DrawMenuBar';
function EnableMenuItem(Menu: LongInt; Id, Flags: LongWord): LongInt; external 'user32' name 'EnableMenuItem';
function CheckMenuItem(Menu: LongInt; Id, Flags: LongWord): LongInt; external 'user32' name 'CheckMenuItem';

{ gdi32.dll }
function CreateFontW(Height, Width, Escapement, Orientation, Weight: LongInt;
  Italic, Underline, StrikeOut, CharSet, OutPrecision, ClipPrecision, Quality, PitchAndFamily: Byte;
  FaceName: PWideChar): LongInt; external 'gdi32' name 'CreateFontW';
function CreateFontIndirectW(var LogFont: TLogFont): LongInt; external 'gdi32' name 'CreateFontIndirectW';
function DeleteObject(Obj: LongInt): LongInt; external 'gdi32' name 'DeleteObject';
function GetObjectW(Obj, Size: LongInt; Buf: Pointer): LongInt; external 'gdi32' name 'GetObjectW';

{ kernel32.dll }
function GetModuleHandleW(Name: PWideChar): LongInt; external 'kernel32' name 'GetModuleHandleW';
function CreateFileW(Name: PWideChar; Access, Share: LongWord; Security: Pointer;
  Disposition, Flags: LongWord; Template: LongWord): LongWord; external 'kernel32' name 'CreateFileW';
function ReadFile(Handle: LongWord; Buf: Pointer; Len: LongWord; var Done: LongWord;
  Overlapped: Pointer): LongWord; external 'kernel32' name 'ReadFile';
function WriteFile(Handle: LongWord; Buf: Pointer; Len: LongWord; var Done: LongWord;
  Overlapped: Pointer): LongWord; external 'kernel32' name 'WriteFile';
function GetFileSize(Handle: LongWord; High: Pointer): LongWord; external 'kernel32' name 'GetFileSize';
function CloseHandle(Handle: LongWord): LongWord; external 'kernel32' name 'CloseHandle';
function MultiByteToWideChar(CodePage, Flags: LongWord; MB: PChar; MBBytes: LongInt;
  W: PWideChar; WSize: LongInt): LongInt; external 'kernel32' name 'MultiByteToWideChar';
function WideCharToMultiByte(CodePage, Flags: LongWord; W: PWideChar; WChars: LongInt;
  MB: PChar; MBBytes: LongInt; DefaultChar: PChar; UsedDefault: Pointer): LongInt;
  external 'kernel32' name 'WideCharToMultiByte';

{ comdlg32.dll }
function GetOpenFileNameW(var OFN: TOpenFileName): LongInt; external 'comdlg32' name 'GetOpenFileNameW';
function GetSaveFileNameW(var OFN: TOpenFileName): LongInt; external 'comdlg32' name 'GetSaveFileNameW';
function ChooseFontW(var CF: TChooseFont): LongInt; external 'comdlg32' name 'ChooseFontW';

var
  MainWnd, EditWnd, HInstance, Font: LongInt;
  Menu, FileMenu, EditMenu, FormatMenu, HelpMenu: LongInt;
  FileName: string;                          { UTF-8, nur fuer die Titelleiste }
  WideName: array[0..259] of WideChar;       { aktueller Dateiname als UTF-16 }
  TitleBuf: array[0..319] of WideChar;
  MsgBuf: array[0..399] of WideChar;
  Modified, WordWrap: Boolean;

procedure UpdateTitle;
var
  S: string;
begin
  if Modified then
    S := '*'
  else
    S := '';
  if FileName = '' then
    S := S + 'unbenannt'
  else
    S := S + FileName;
  S := S + ' - TPWA-Notepad';
  SetWindowTextW(MainWnd, StringToWideChar(S, TitleBuf, 320))
end;

procedure ShowError(const Text: string);
begin
  MessageBoxW(MainWnd, StringToWideChar(Text, MsgBuf, 400), 'TPWA-Notepad', MB_OK or MB_ICONWARNING)
end;

{ Oeffnen-/Speichern-Dialog; bei True wird WideName uebernommen }
function ChooseFileName(Save: Boolean; Title: PWideChar): Boolean;
var
  OFN: TOpenFileName;
begin
  ChooseFileName := False;
  WideName[0] := WideChar(0);
  FillChar(OFN, SizeOf(OFN), 0);
  OFN.StructSize := SizeOf(OFN);
  OFN.Owner := MainWnd;
  OFN.Instance := HInstance;
  OFN.Filter := TextFilter;
  OFN.FileName := WideName;
  OFN.MaxFileName := 260;
  OFN.Title := Title;
  OFN.DefExt := 'txt';
  if Save then
  begin
    OFN.Flags := OFN_HIDEREADONLY or OFN_OVERWRITEPROMPT;
    if GetSaveFileNameW(OFN) = 0 then
      Exit
  end
  else
  begin
    OFN.Flags := OFN_HIDEREADONLY or OFN_PATHMUSTEXIST or OFN_FILEMUSTEXIST;
    if GetOpenFileNameW(OFN) = 0 then
      Exit
  end;
  ChooseFileName := True
end;

{ Datei WideName als UTF-8 lesen und in das EDIT-Feld laden }
function ReadFileIntoEdit: Boolean;
var
  H, Done: LongWord;
  Size, Need: LongInt;
  Buf, WBuf: Pointer;
begin
  ReadFileIntoEdit := False;
  H := CreateFileW(WideName, GENERIC_READ, FILE_SHARE_READ, nil, OPEN_EXISTING, FILE_ATTRIBUTE_NORMAL, 0);
  if H = INVALID_HANDLE_VALUE then
  begin
    ShowError('Die Datei kann nicht geoeffnet werden.');
    Exit
  end;
  Size := LongInt(GetFileSize(H, nil));
  GetMem(Buf, Size + 1);
  Done := 0;
  if (Size > 0) and (ReadFile(H, Buf, Size, Done, nil) = 0) then
  begin
    CloseHandle(H);
    FreeMem(Buf, Size + 1);
    ShowError('Die Datei kann nicht gelesen werden.');
    Exit
  end;
  CloseHandle(H);
  PChar(Buf)[Size] := #0;
  Need := MultiByteToWideChar(CP_UTF8, 0, PChar(Buf), Size, nil, 0);
  GetMem(WBuf, (Need + 1) * 2);
  MultiByteToWideChar(CP_UTF8, 0, PChar(Buf), Size, PWideChar(WBuf), Need);
  PWideChar(WBuf)[Need] := WideChar(0);
  FreeMem(Buf, Size + 1);
  SendMessageW(EditWnd, WM_SETTEXT, 0, LongInt(WBuf));
  FreeMem(WBuf, (Need + 1) * 2);
  SendMessageW(EditWnd, EM_SETMODIFY, 0, 0);
  Modified := False;
  ReadFileIntoEdit := True
end;

{ Text aus dem EDIT-Feld als UTF-8 nach WideName schreiben; Zeilenenden
  werden wie bei notepad.exe auf CRLF normalisiert }
function WriteEditToFile: Boolean;
var
  H, Done, BNeed: LongWord;
  Len, I, J, Extra, BufSize: LongInt;
  Buf, Buf2, WBuf: Pointer;
begin
  WriteEditToFile := False;
  Len := SendMessageW(EditWnd, WM_GETTEXTLENGTH, 0, 0);
  GetMem(WBuf, (Len + 1) * 2);
  SendMessageW(EditWnd, WM_GETTEXT, Len + 1, LongInt(WBuf));
  PWideChar(WBuf)[Len] := WideChar(0);
  BNeed := LongWord(WideCharToMultiByte(CP_UTF8, 0, PWideChar(WBuf), Len, nil, 0, nil, nil));
  GetMem(Buf, BNeed + 1);
  BufSize := BNeed + 1;
  WideCharToMultiByte(CP_UTF8, 0, PWideChar(WBuf), Len, PChar(Buf), LongInt(BNeed), nil, nil);
  FreeMem(WBuf, (Len + 1) * 2);
  { einsame LF zu CRLF ergaenzen }
  Extra := 0;
  for I := 0 to BNeed - 1 do
    if (PChar(Buf)[I] = #10) and ((I = 0) or (PChar(Buf)[I - 1] <> #13)) then
      Inc(Extra);
  if Extra > 0 then
  begin
    GetMem(Buf2, BNeed + Extra);
    J := 0;
    for I := 0 to BNeed - 1 do
    begin
      if (PChar(Buf)[I] = #10) and ((I = 0) or (PChar(Buf)[I - 1] <> #13)) then
      begin
        PChar(Buf2)[J] := #13;
        Inc(J)
      end;
      PChar(Buf2)[J] := PChar(Buf)[I];
      Inc(J)
    end;
    FreeMem(Buf, BufSize);
    Buf := Buf2;
    BufSize := BNeed + Extra;
    BNeed := BNeed + Extra
  end;
  H := CreateFileW(WideName, GENERIC_WRITE, 0, nil, CREATE_ALWAYS, FILE_ATTRIBUTE_NORMAL, 0);
  if H = INVALID_HANDLE_VALUE then
  begin
    FreeMem(Buf, BufSize);
    ShowError('Die Datei kann nicht gespeichert werden.');
    Exit
  end;
  Done := 0;
  if (BNeed > 0) and (WriteFile(H, Buf, BNeed, Done, nil) = 0) then
  begin
    CloseHandle(H);
    FreeMem(Buf, BufSize);
    ShowError('Die Datei kann nicht geschrieben werden.');
    Exit
  end;
  CloseHandle(H);
  FreeMem(Buf, BufSize);
  SendMessageW(EditWnd, EM_SETMODIFY, 0, 0);
  Modified := False;
  WriteEditToFile := True
end;

function CmdSaveAs: Boolean;
begin
  CmdSaveAs := False;
  if not ChooseFileName(True, 'Speichern unter') then
    Exit;
  if not WriteEditToFile then
    Exit;
  FileName := WideCharToString(WideName);
  UpdateTitle;
  CmdSaveAs := True
end;

{ Speichern unter dem aktuellen Namen bzw. unter neuem Namen }
function SaveCurrent: Boolean;
var
  Ok: Boolean;
begin
  if FileName = '' then
    Ok := CmdSaveAs
  else
  begin
    Ok := WriteEditToFile;
    if Ok then
      UpdateTitle
  end;
  SaveCurrent := Ok
end;

{ Vor dem Verwerfen von Aenderungen nachfragen; das Edit-Flag EM_GETMODIFY
  ist die zuverlaessige Quelle (EN_CHANGE feuert nicht bei jedem WM_SETTEXT) }
function ConfirmSave: Boolean;
var
  R: LongInt;
  S: string;
begin
  ConfirmSave := True;
  if not Modified and (SendMessageW(EditWnd, EM_GETMODIFY, 0, 0) = 0) then
    Exit;
  if FileName = '' then
    S := 'unbenannt'
  else
    S := FileName;
  S := 'Soll die Datei "' + S + '" gespeichert werden?';
  R := MessageBoxW(MainWnd, StringToWideChar(S, MsgBuf, 400), 'TPWA-Notepad',
    MB_YESNOCANCEL or MB_ICONWARNING);
  case R of
    IDYES: ConfirmSave := SaveCurrent;
    IDNO: ConfirmSave := True
  else
    ConfirmSave := False
  end
end;

procedure CmdNew;
begin
  if not ConfirmSave then
    Exit;
  SendMessageW(EditWnd, WM_CLEAR, 0, 0);
  SendMessageW(EditWnd, EM_SETMODIFY, 0, 0);
  Modified := False;
  FileName := '';
  UpdateTitle
end;

procedure CmdOpen;
begin
  if not ConfirmSave then
    Exit;
  if not ChooseFileName(False, 'Datei oeffnen') then
    Exit;
  if ReadFileIntoEdit then
  begin
    FileName := WideCharToString(WideName);
    UpdateTitle
  end
end;

procedure CmdSave;
begin
  SaveCurrent
end;

procedure CmdExit;
begin
  SendMessageW(MainWnd, WM_CLOSE, 0, 0)
end;

{ Zeilenumbruch im EDIT-Feld umschalten: ohne WS_HSCROLL bricht es um }
procedure ToggleWrap;
var
  Style, Flags: LongInt;
begin
  WordWrap := not WordWrap;
  Style := GetWindowLongW(EditWnd, GWL_STYLE);
  if WordWrap then
    Style := Style and not WS_HSCROLL
  else
    Style := Style or WS_HSCROLL;
  SetWindowLongW(EditWnd, GWL_STYLE, Style);
  SetWindowPos(EditWnd, 0, 0, 0, 0, 0, SWP_NOMOVE or SWP_NOSIZE or SWP_NOZORDER or SWP_FRAMECHANGED);
  InvalidateRect(EditWnd, nil, 1);
  if WordWrap then
    Flags := MF_BYCOMMAND or MF_CHECKED
  else
    Flags := MF_BYCOMMAND or MF_UNCHECKED;
  CheckMenuItem(FormatMenu, ID_FORMAT_WRAP, Flags)
end;

{ Schriftart ueber ChooseFontW aendern }
procedure ChooseEditorFont;
var
  CF: TChooseFont;
  LF: TLogFont;
  NewFont: LongInt;
begin
  GetObjectW(Font, SizeOf(LF), @LF);
  FillChar(CF, SizeOf(CF), 0);
  CF.StructSize := SizeOf(CF);
  CF.Owner := MainWnd;
  CF.LogFont := @LF;
  CF.Flags := CF_SCREENFONTS or CF_INITTOLOGFONTSTRUCT;
  if ChooseFontW(CF) = 0 then
    Exit;
  NewFont := CreateFontIndirectW(LF);
  if NewFont = 0 then
    Exit;
  SendMessageW(EditWnd, WM_SETFONT, NewFont, 1);
  DeleteObject(Font);
  Font := NewFont
end;

{ Menueeintraege beim Oeffnen des Menues grau/aktiv schalten }
procedure UpdateMenuState(Popup: LongInt);
var
  Sel: LongInt;
begin
  if Popup <> EditMenu then
    Exit;
  if SendMessageW(EditWnd, EM_CANUNDO, 0, 0) <> 0 then
    EnableMenuItem(EditMenu, ID_EDIT_UNDO, MF_BYCOMMAND or MF_ENABLED)
  else
    EnableMenuItem(EditMenu, ID_EDIT_UNDO, MF_BYCOMMAND or MF_GRAYED);
  Sel := SendMessageW(EditWnd, EM_GETSEL, 0, 0);
  if ((Sel shr 16) and $FFFF) > (Sel and $FFFF) then
  begin
    EnableMenuItem(EditMenu, ID_EDIT_CUT, MF_BYCOMMAND or MF_ENABLED);
    EnableMenuItem(EditMenu, ID_EDIT_COPY, MF_BYCOMMAND or MF_ENABLED);
    EnableMenuItem(EditMenu, ID_EDIT_DELETE, MF_BYCOMMAND or MF_ENABLED)
  end
  else
  begin
    EnableMenuItem(EditMenu, ID_EDIT_CUT, MF_BYCOMMAND or MF_GRAYED);
    EnableMenuItem(EditMenu, ID_EDIT_COPY, MF_BYCOMMAND or MF_GRAYED);
    EnableMenuItem(EditMenu, ID_EDIT_DELETE, MF_BYCOMMAND or MF_GRAYED)
  end;
  if IsClipboardFormatAvailable(CF_TEXT) <> 0 then
    EnableMenuItem(EditMenu, ID_EDIT_PASTE, MF_BYCOMMAND or MF_ENABLED)
  else
    EnableMenuItem(EditMenu, ID_EDIT_PASTE, MF_BYCOMMAND or MF_GRAYED)
end;

procedure BuildMenu;
begin
  Menu := CreateMenu;
  FileMenu := CreatePopupMenu;
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_NEW, '&Neu'#9'Strg+N');
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_OPEN, '&Oeffnen ...'#9'Strg+O');
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_SAVE, '&Speichern'#9'Strg+S');
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_SAVEAS, 'Speichern &unter ...');
  AppendMenuW(FileMenu, MF_SEPARATOR, 0, nil);
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_EXIT, '&Beenden'#9'Alt+F4');
  AppendMenuW(Menu, MF_POPUP, FileMenu, '&Datei');
  EditMenu := CreatePopupMenu;
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_UNDO, '&Rueckgaengig'#9'Strg+Z');
  AppendMenuW(EditMenu, MF_SEPARATOR, 0, nil);
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_CUT, 'Aussch&neiden'#9'Strg+X');
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_COPY, '&Kopieren'#9'Strg+C');
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_PASTE, '&Einfuegen'#9'Strg+V');
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_DELETE, '&Loeschen'#9'Entf');
  AppendMenuW(EditMenu, MF_SEPARATOR, 0, nil);
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_SELECTALL, '&Alles auswaehlen'#9'Strg+A');
  AppendMenuW(Menu, MF_POPUP, EditMenu, '&Bearbeiten');
  FormatMenu := CreatePopupMenu;
  AppendMenuW(FormatMenu, MF_STRING, ID_FORMAT_WRAP, '&Zeilenumbruch');
  AppendMenuW(FormatMenu, MF_STRING, ID_FORMAT_FONT, 'Schrift&art ...');
  AppendMenuW(Menu, MF_POPUP, FormatMenu, 'F&ormat');
  HelpMenu := CreatePopupMenu;
  AppendMenuW(HelpMenu, MF_STRING, ID_HELP_ABOUT, '&Info ueber TPWA-Notepad');
  AppendMenuW(Menu, MF_POPUP, HelpMenu, '&Hilfe');
  SetMenu(MainWnd, Menu);
  DrawMenuBar(MainWnd)
end;

function WindowProc(Wnd, Msg, WParam, LParam: LongInt): LongInt; stdcall;
begin
  WindowProc := 0;
  case Msg of
    WM_CREATE:
      begin
        EditWnd := CreateWindowExW(WS_EX_CLIENTEDGE, 'Edit', nil,
          WS_CHILD or WS_VISIBLE or WS_VSCROLL or WS_HSCROLL or
          ES_MULTILINE or ES_AUTOVSCROLL or ES_AUTOHSCROLL or ES_WANTRETURN or ES_NOHIDESEL,
          0, 0, 0, 0, Wnd, EDIT_ID, HInstance, 0);
        SendMessageW(EditWnd, WM_SETFONT, Font, 1)
      end;
    WM_SIZE:
      if EditWnd <> 0 then
        MoveWindow(EditWnd, 0, 0, LParam and $FFFF, (LParam shr 16) and $FFFF, 1);
    WM_SETFOCUS:
      if EditWnd <> 0 then
        SetFocus(EditWnd);
    WM_INITMENUPOPUP:
      UpdateMenuState(WParam);
    WM_COMMAND:
      if LParam = EditWnd then
      begin
        if ((WParam shr 16) and $FFFF) = EN_CHANGE then
        begin
          Modified := True;
          UpdateTitle
        end
      end
      else
        case WParam and $FFFF of
          ID_FILE_NEW: CmdNew;
          ID_FILE_OPEN: CmdOpen;
          ID_FILE_SAVE: CmdSave;
          ID_FILE_SAVEAS: CmdSaveAs;
          ID_FILE_EXIT: CmdExit;
          ID_EDIT_UNDO: SendMessageW(EditWnd, WM_UNDO, 0, 0);
          ID_EDIT_CUT: SendMessageW(EditWnd, WM_CUT, 0, 0);
          ID_EDIT_COPY: SendMessageW(EditWnd, WM_COPY, 0, 0);
          ID_EDIT_PASTE: SendMessageW(EditWnd, WM_PASTE, 0, 0);
          ID_EDIT_DELETE: SendMessageW(EditWnd, WM_CLEAR, 0, 0);
          ID_EDIT_SELECTALL: SendMessageW(EditWnd, EM_SETSEL, 0, -1);
          ID_FORMAT_WRAP: ToggleWrap;
          ID_FORMAT_FONT: ChooseEditorFont;
          ID_HELP_ABOUT:
            MessageBoxW(MainWnd,
              'TPWA-Notepad'#13#10#13#10'Text-Editor in Turbo Pascal,'#13#10
              + 'uebersetzt mit TPWA fuer das Ziel win32.',
              'Info ueber TPWA-Notepad', MB_OK or MB_ICONINFORMATION)
        end;
    WM_CLOSE:
      if ConfirmSave then
        DestroyWindow(Wnd);
    WM_DESTROY:
      PostQuitMessage(0)
  else
    WindowProc := DefWindowProcW(Wnd, Msg, WParam, LParam)
  end
end;

var
  WC: TWndClass;
  Msg: TMsg;
  ClassName, Title: array[0..31] of WideChar;
begin
  HInstance := GetModuleHandleW(nil);
  Font := CreateFontW(-12, 0, 0, 0, FW_NORMAL, 0, 0, 0, DEFAULT_CHARSET,
    0, 0, 0, 0, 'Consolas');
  FillChar(WC, SizeOf(WC), 0);
  WC.WndProc := WindowProc;
  WC.Instance := HInstance;
  WC.Icon := LoadIconW(0, IDI_APPLICATION);
  WC.Cursor := LoadCursorW(0, IDC_ARROW);
  WC.Background := COLOR_WINDOW + 1;
  WC.ClassName := StringToWideChar('TPWA-Notepad', ClassName, 32);
  if RegisterClassW(WC) = 0 then
    Halt(1);
  MainWnd := CreateWindowExW(0, ClassName, StringToWideChar('TPWA-Notepad', Title, 32),
    WS_OVERLAPPEDWINDOW, CW_USEDEFAULT, CW_USEDEFAULT, 640, 480, 0, 0, HInstance, 0);
  if MainWnd = 0 then
    Halt(2);
  BuildMenu;
  WordWrap := False;
  Modified := False;
  FileName := '';
  UpdateTitle;
  ShowWindow(MainWnd, SW_SHOWNORMAL);
  UpdateWindow(MainWnd);
  { Datei aus der Kommandozeile oeffnen, wie notepad.exe }
  if ParamCount >= 1 then
  begin
    StringToWideChar(ParamStr(1), WideName, 260);
    if ReadFileIntoEdit then
    begin
      FileName := WideCharToString(WideName);
      UpdateTitle
    end
  end;
  { Meldeschleife; Strg+Taste wie die Menuebefehle behandeln }
  while GetMessageW(Msg, 0, 0, 0) > 0 do
  begin
    if (Msg.Message = WM_KEYDOWN) and ((GetKeyState(VK_CONTROL) and $8000) <> 0) and
      ((Msg.Wnd = MainWnd) or (Msg.Wnd = EditWnd)) then
    begin
      case Msg.WParam of
        Ord('N'): CmdNew;
        Ord('O'): CmdOpen;
        Ord('S'): CmdSave;
        Ord('Z'): SendMessageW(EditWnd, WM_UNDO, 0, 0);
        Ord('X'): SendMessageW(EditWnd, WM_CUT, 0, 0);
        Ord('C'): SendMessageW(EditWnd, WM_COPY, 0, 0);
        Ord('V'): SendMessageW(EditWnd, WM_PASTE, 0, 0);
        Ord('A'): SendMessageW(EditWnd, EM_SETSEL, 0, -1)
      else
        begin
          TranslateMessage(Msg);
          DispatchMessageW(Msg)
        end
      end
    end
    else
    begin
      TranslateMessage(Msg);
      DispatchMessageW(Msg)
    end
  end
end.
