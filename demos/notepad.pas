program Notepad;
{$APPTYPE GUI}
{ TPWA-Notepad: ein Text-Editor nach dem Vorbild des alten notepad.exe,
  nur fuer das Ziel win32 (Etappen 25-28):

    pascal build -target win32 demos/notepad.pas
    demos\notepad.exe [datei]

  Aufbau wie das alte Notepad: ein Fenster mit Menue und einem
  mehrzeiligen EDIT-Steuerelement, das den ganzen Clientbereich fuellt.
  Datei oeffnen/speichern ueber GetOpenFileNameW/GetSaveFileNameW
  (comdlg32.dll), Datei-I/O ueber CreateFileW/ReadFile/WriteFile
  (kernel32.dll), Text UTF-8 <-> UTF-16 ueber MultiByteToWideChar/
  WideCharToMultiByte (die Strings von TPWA sind auf 255 Byte begrenzt,
  deshalb Puffer im Heap). Die Fensterprozedur ist ein stdcall-Rueckruf,
  Texte an die ...W-Funktionen sind PWideChar-Literale bzw. Puffer. Die
  Windows-API kommt aus der Unit Windows (Etappe 28); nur die
  Standarddialoge aus comdlg32.dll deklariert das Programm selbst.
  Ab Windows Vista meldet sich das Programm ueber SetProcessDPIAware als
  DPI-bewusst (dynamisch geladen, die Funktion fehlt vor Vista) und
  skaliert Schrift und Fenstergroesse nach den DPI des Bildschirms. }

uses Windows;


type
  { OPENFILENAMEW (comdlg32), 88 Byte; Word-Felder richten sich natuerlich aus }
  TOpenFileName = record
    StructSize: DWORD;
    Owner: HWND;
    Instance: HINST;
    Filter, CustomFilter: PWideChar;
    MaxCustomFilter, FilterIndex: DWORD;
    FileName: PWideChar;
    MaxFileName: DWORD;
    FileTitle: PWideChar;
    MaxFileTitle: DWORD;
    InitialDir, Title: PWideChar;
    Flags: DWORD;
    FileOffset, FileExtension: Word;
    DefExt: PWideChar;
    CustData: LPARAM;
    Hook, TemplateName, Reserved: Pointer;
    Reserved2, FlagsEx: DWORD;
  end;
  { CHOOSEFONTW (comdlg32), 60 Byte }
  TChooseFont = record
    StructSize: DWORD;
    Owner: HWND;
    DC: HDC;
    LogFont: PLogFontW;
    PointSize, Flags, Colors: DWORD;
    CustData: LPARAM;
    Hook, TemplateName: Pointer;
    Instance: HINST;
    Style: PWideChar;
    FontType: Word;
    SizeMin, SizeMax: LongInt;
  end;

const
  { Menuebefehle und Steuerelement }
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
  { Datei- und Schrift-Dialog (comdlg32) }
  OFN_HIDEREADONLY = $0004;
  OFN_OVERWRITEPROMPT = $0002;
  OFN_PATHMUSTEXIST = $0800;
  OFN_FILEMUSTEXIST = $1000;
  CF_SCREENFONTS = $0001;
  CF_INITTOLOGFONTSTRUCT = $0040;

  TextFilter: PWideChar = 'Textdateien (*.txt)'#0'*.txt'#0'Alle Dateien (*.*)'#0'*.*'#0;

{ comdlg32.dll }
function GetOpenFileNameW(var OFN: TOpenFileName): BOOL; stdcall; external 'comdlg32' name 'GetOpenFileNameW';
function GetSaveFileNameW(var OFN: TOpenFileName): BOOL; stdcall; external 'comdlg32' name 'GetSaveFileNameW';
function ChooseFontW(var CF: TChooseFont): BOOL; stdcall; external 'comdlg32' name 'ChooseFontW';

var
  MainWnd, EditWnd: HWND;
  HInstance: HINST;
  Font: HFONT;
  Menu, FileMenu, EditMenu, FormatMenu, HelpMenu: HMENU;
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
    if not GetSaveFileNameW(OFN) then
      Exit
  end
  else
  begin
    OFN.Flags := OFN_HIDEREADONLY or OFN_PATHMUSTEXIST or OFN_FILEMUSTEXIST;
    if not GetOpenFileNameW(OFN) then
      Exit
  end;
  ChooseFileName := True
end;

{ Datei WideName als UTF-8 lesen und in das EDIT-Feld laden }
function ReadFileIntoEdit: Boolean;
var
  H: THandle;
  Done: DWORD;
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
  if (Size > 0) and not ReadFile(H, Buf, Size, Done, nil) then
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
  H: THandle;
  Done, BNeed: DWORD;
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
  if (BNeed > 0) and not WriteFile(H, Buf, BNeed, Done, nil) then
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
  InvalidateRect(EditWnd, nil, True);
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
  LF: TLogFontW;
  NewFont: HFONT;
begin
  GetObjectW(Font, SizeOf(LF), @LF);
  FillChar(CF, SizeOf(CF), 0);
  CF.StructSize := SizeOf(CF);
  CF.Owner := MainWnd;
  CF.LogFont := @LF;
  CF.Flags := CF_SCREENFONTS or CF_INITTOLOGFONTSTRUCT;
  if not ChooseFontW(CF) then
    Exit;
  NewFont := CreateFontIndirectW(LF);
  if NewFont = 0 then
    Exit;
  SendMessageW(EditWnd, WM_SETFONT, NewFont, 1);
  DeleteObject(Font);
  Font := NewFont
end;

{ Menueeintraege beim Oeffnen des Menues grau/aktiv schalten }
procedure UpdateMenuState(Popup: HMENU);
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
  if HiWord(Sel) > LoWord(Sel) then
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
  if IsClipboardFormatAvailable(CF_TEXT) then
    EnableMenuItem(EditMenu, ID_EDIT_PASTE, MF_BYCOMMAND or MF_ENABLED)
  else
    EnableMenuItem(EditMenu, ID_EDIT_PASTE, MF_BYCOMMAND or MF_GRAYED)
end;

{ ab Windows Vista: DPI-bewusst, damit Windows die Fenster nicht unscharf
  hochskaliert. SetProcessDPIAware gibt es erst ab Vista, deshalb ueber
  LoadLibraryW und GetProcAddress statt als external (wie die Laufzeit es
  fuer MessageBoxW tut). Vor dem ersten Fenster aufrufen. }
type
  TSetProcessDPIAware = function(): BOOL; stdcall;

procedure MakeDpiAware;
var
  User32: HMODULE;
  SetAware: TSetProcessDPIAware;
begin
  if Lo(GetVersion) < 6 then
    Exit;                                     { vor Vista: nichts zu tun }
  User32 := LoadLibraryW('user32.dll');
  if User32 = 0 then
    Exit;
  SetAware := TSetProcessDPIAware(GetProcAddress(User32, 'SetProcessDPIAware'));
  if Assigned(SetAware) then
    SetAware();
  FreeLibrary(User32)
end;

var
  DpiX, DpiY: LongInt;                        { Bildpunkte je Zoll, 96 = 100 % }

{ DPI des Bildschirms lesen (nach MakeDpiAware, sonst meldet Windows 96) }
procedure ReadDpi;
var
  DC: HDC;
begin
  DC := GetDC(0);
  DpiX := GetDeviceCaps(DC, LOGPIXELSX);
  DpiY := GetDeviceCaps(DC, LOGPIXELSY);
  ReleaseDC(0, DC);
  if DpiX <= 0 then
    DpiX := 96;
  if DpiY <= 0 then
    DpiY := 96
end;

{ Pixelwerte fuer 96 DPI auf die tatsaechlichen DPI umrechnen }
function ScaleX(V: LongInt): LongInt;
begin
  ScaleX := MulDiv(V, DpiX, 96)
end;

function ScaleY(V: LongInt): LongInt;
begin
  ScaleY := MulDiv(V, DpiY, 96)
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

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
begin
  WindowProc := 0;
  case Msg of
    WM_CREATE:
      begin
        EditWnd := CreateWindowExW(WS_EX_CLIENTEDGE, 'Edit', nil,
          WS_CHILD or WS_VISIBLE or WS_VSCROLL or WS_HSCROLL or
          ES_MULTILINE or ES_AUTOVSCROLL or ES_AUTOHSCROLL or ES_WANTRETURN or ES_NOHIDESEL,
          0, 0, 0, 0, Wnd, EDIT_ID, HInstance, nil);
        SendMessageW(EditWnd, WM_SETFONT, Font, 1)
      end;
    WM_SIZE:
      if EditWnd <> 0 then
        MoveWindow(EditWnd, 0, 0, LoWord(LParam), HiWord(LParam), True);
    WM_SETFOCUS:
      if EditWnd <> 0 then
        SetFocus(EditWnd);
    WM_INITMENUPOPUP:
      UpdateMenuState(WParam);
    WM_COMMAND:
      if LParam = EditWnd then
      begin
        if HiWord(WParam) = EN_CHANGE then
        begin
          Modified := True;
          UpdateTitle
        end
      end
      else
        case LoWord(WParam) of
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
  WC: TWndClassW;
  Msg: TMsg;
  ClassName, Title: array[0..31] of WideChar;
begin
  MakeDpiAware;
  ReadDpi;
  HInstance := GetModuleHandleW(nil);
  Font := CreateFontW(ScaleY(-12), 0, 0, 0, FW_NORMAL, 0, 0, 0, DEFAULT_CHARSET,
    0, 0, 0, 0, 'Consolas');
  FillChar(WC, SizeOf(WC), 0);
  WC.lpfnWndProc := WindowProc;
  WC.hInstance := HInstance;
  WC.hIcon := LoadIconW(0, MakeIntResourceW(IDI_APPLICATION));
  WC.hCursor := LoadCursorW(0, MakeIntResourceW(IDC_ARROW));
  WC.hbrBackground := COLOR_WINDOW + 1;
  WC.lpszClassName := StringToWideChar('TPWA-Notepad', ClassName, 32);
  if RegisterClassW(WC) = 0 then
    Halt(1);
  MainWnd := CreateWindowExW(0, ClassName, StringToWideChar('TPWA-Notepad', Title, 32),
    WS_OVERLAPPEDWINDOW, CW_USEDEFAULT, CW_USEDEFAULT, ScaleX(640), ScaleY(480), 0, 0, HInstance, nil);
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
    if (Msg.message = WM_KEYDOWN) and ((GetKeyState(VK_CONTROL) and $8000) <> 0) and
      ((Msg.hwnd = MainWnd) or (Msg.hwnd = EditWnd)) then
    begin
      case Msg.wParam of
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
