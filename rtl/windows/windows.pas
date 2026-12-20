{ Unit Windows von TPWA (PLAN.md, Etappe 28): die wichtigsten Deklarationen
  der Windows-API fuer Fenster und Nachrichten (user32.dll), dazu Schriften
  (gdi32.dll), Dateien und die Umwandlung UTF-8 <-> UTF-16 (kernel32.dll).
  Nur bei den Zielen win32 und win64 (Etappe 38) vorhanden. Feldnamen wie in Delphi; nur die
  ...W-Funktionen (Strings als PWideChar, UTF-16). BOOL ist LongBool
  (Etappe 29; jeder Wert ungleich 0 ist True), GetMessageW liefert aber
  LongInt (-1 = Fehler). Typen an der Grenze (Etappe 35) mit den Namen des
  Windows-SDK: zeigergross UINT_PTR, ULONG_PTR, SIZE_T (Cardinal) und
  INT_PTR, LONG_PTR (Integer); Handles und WPARAM sind UINT_PTR, LPARAM und
  LRESULT LONG_PTR; DWORD und UINT bleiben LongWord, C-int ist LongInt. }
unit Windows;

interface

type
  DWORD = LongWord;
  UINT = LongWord;
  UINT_PTR = Cardinal;
  ULONG_PTR = Cardinal;
  SIZE_T = Cardinal;
  INT_PTR = Integer;
  LONG_PTR = Integer;
  BOOL = LongBool;
  WPARAM = UINT_PTR;
  LPARAM = LONG_PTR;
  LRESULT = LONG_PTR;
  ATOM = Word;
  THandle = UINT_PTR;
  HWND = UINT_PTR;
  HINST = UINT_PTR;
  HMODULE = UINT_PTR;
  HICON = UINT_PTR;
  HCURSOR = UINT_PTR;
  HBRUSH = UINT_PTR;
  HMENU = UINT_PTR;
  HDC = UINT_PTR;
  HFONT = UINT_PTR;
  HGDIOBJ = UINT_PTR;
  HRSRC = UINT_PTR;
  HGLOBAL = UINT_PTR;
  COLORREF = DWORD;

  PPoint = ^TPoint;
  TPoint = record
    X, Y: LongInt;
  end;

  PRect = ^TRect;
  TRect = record
    Left, Top, Right, Bottom: LongInt;
  end;

  PMsg = ^TMsg;
  TMsg = record
    hwnd: HWND;
    message: UINT;
    wParam: WPARAM;
    lParam: LPARAM;
    time: DWORD;
    pt: TPoint;
  end;

  TWndProc = function(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
  TTimerProc = procedure(Wnd: HWND; Msg: UINT; IDEvent: UINT; Time: DWORD); stdcall;
  TEnumWindowsProc = function(Wnd: HWND; LParam: LPARAM): BOOL; stdcall;

  TWndClassW = record
    style: UINT;
    lpfnWndProc: TWndProc;
    cbClsExtra, cbWndExtra: LongInt;
    hInstance: HINST;
    hIcon: HICON;
    hCursor: HCURSOR;
    hbrBackground: HBRUSH;
    lpszMenuName, lpszClassName: PWideChar;
  end;

  TWndClassExW = record
    cbSize: UINT;
    style: UINT;
    lpfnWndProc: TWndProc;
    cbClsExtra, cbWndExtra: LongInt;
    hInstance: HINST;
    hIcon: HICON;
    hCursor: HCURSOR;
    hbrBackground: HBRUSH;
    lpszMenuName, lpszClassName: PWideChar;
    hIconSm: HICON;
  end;

  PCreateStructW = ^TCreateStructW;
  TCreateStructW = record
    lpCreateParams: Pointer;
    hInstance: HINST;
    hMenu: HMENU;
    hwndParent: HWND;
    cy, cx, y, x: LongInt;
    style: LongInt;
    lpszName, lpszClass: PWideChar;
    dwExStyle: DWORD;
  end;

  TPaintStruct = record
    hdc: HDC;
    fErase: BOOL;
    rcPaint: TRect;
    fRestore, fIncUpdate: BOOL;
    rgbReserved: array[0..31] of Byte;
  end;

  { LOGFONTW, 92 Byte }
  PLogFontW = ^TLogFontW;
  TLogFontW = record
    lfHeight, lfWidth, lfEscapement, lfOrientation, lfWeight: LongInt;
    lfItalic, lfUnderline, lfStrikeOut, lfCharSet: Byte;
    lfOutPrecision, lfClipPrecision, lfQuality, lfPitchAndFamily: Byte;
    lfFaceName: array[0..31] of WideChar;
  end;

const
  { Nachrichten }
  WM_NULL = $0000;
  WM_CREATE = $0001;
  WM_DESTROY = $0002;
  WM_MOVE = $0003;
  WM_SIZE = $0005;
  WM_ACTIVATE = $0006;
  WM_SETFOCUS = $0007;
  WM_KILLFOCUS = $0008;
  WM_ENABLE = $000A;
  WM_SETTEXT = $000C;
  WM_GETTEXT = $000D;
  WM_GETTEXTLENGTH = $000E;
  WM_PAINT = $000F;
  WM_CLOSE = $0010;
  WM_QUIT = $0012;
  WM_ERASEBKGND = $0014;
  WM_SHOWWINDOW = $0018;
  WM_SETFONT = $0030;
  WM_GETFONT = $0031;
  WM_NCCREATE = $0081;
  WM_KEYDOWN = $0100;
  WM_KEYUP = $0101;
  WM_CHAR = $0102;
  WM_SYSKEYDOWN = $0104;
  WM_SYSKEYUP = $0105;
  WM_INITDIALOG = $0110;
  WM_COMMAND = $0111;
  WM_SYSCOMMAND = $0112;
  WM_TIMER = $0113;
  WM_HSCROLL = $0114;
  WM_VSCROLL = $0115;
  WM_INITMENU = $0116;
  WM_INITMENUPOPUP = $0117;
  WM_MOUSEMOVE = $0200;
  WM_LBUTTONDOWN = $0201;
  WM_LBUTTONUP = $0202;
  WM_LBUTTONDBLCLK = $0203;
  WM_RBUTTONDOWN = $0204;
  WM_RBUTTONUP = $0205;
  WM_MBUTTONDOWN = $0207;
  WM_MBUTTONUP = $0208;
  WM_MOUSEWHEEL = $020A;
  WM_CUT = $0300;
  WM_COPY = $0301;
  WM_PASTE = $0302;
  WM_CLEAR = $0303;
  WM_UNDO = $0304;
  WM_USER = $0400;

  { Fensterstile }
  WS_OVERLAPPED = $00000000;
  WS_POPUP = $80000000;
  WS_CHILD = $40000000;
  WS_MINIMIZE = $20000000;
  WS_VISIBLE = $10000000;
  WS_DISABLED = $08000000;
  WS_CLIPSIBLINGS = $04000000;
  WS_CLIPCHILDREN = $02000000;
  WS_MAXIMIZE = $01000000;
  WS_CAPTION = $00C00000;
  WS_BORDER = $00800000;
  WS_DLGFRAME = $00400000;
  WS_VSCROLL = $00200000;
  WS_HSCROLL = $00100000;
  WS_SYSMENU = $00080000;
  WS_THICKFRAME = $00040000;
  WS_GROUP = $00020000;
  WS_TABSTOP = $00010000;
  WS_MINIMIZEBOX = $00020000;
  WS_MAXIMIZEBOX = $00010000;
  WS_OVERLAPPEDWINDOW = $00CF0000;
  WS_POPUPWINDOW = $80880000;
  WS_EX_DLGMODALFRAME = $00000001;
  WS_EX_TOPMOST = $00000008;
  WS_EX_TOOLWINDOW = $00000080;
  WS_EX_WINDOWEDGE = $00000100;
  WS_EX_CLIENTEDGE = $00000200;
  WS_EX_APPWINDOW = $00040000;

  { Klassenstile, Position, Anzeige }
  CS_VREDRAW = $0001;
  CS_HREDRAW = $0002;
  CS_DBLCLKS = $0008;
  CS_OWNDC = $0020;
  CW_USEDEFAULT = $80000000;
  SW_HIDE = 0;
  SW_SHOWNORMAL = 1;
  SW_NORMAL = 1;
  SW_SHOWMINIMIZED = 2;
  SW_SHOWMAXIMIZED = 3;
  SW_MAXIMIZE = 3;
  SW_SHOWNOACTIVATE = 4;
  SW_SHOW = 5;
  SW_MINIMIZE = 6;
  SW_RESTORE = 9;
  SW_SHOWDEFAULT = 10;
  SWP_NOSIZE = $0001;
  SWP_NOMOVE = $0002;
  SWP_NOZORDER = $0004;
  SWP_NOACTIVATE = $0010;
  SWP_FRAMECHANGED = $0020;
  SWP_SHOWWINDOW = $0040;

  { Meldungsboxen }
  MB_OK = $0000;
  MB_OKCANCEL = $0001;
  MB_ABORTRETRYIGNORE = $0002;
  MB_YESNOCANCEL = $0003;
  MB_YESNO = $0004;
  MB_RETRYCANCEL = $0005;
  MB_ICONHAND = $0010;
  MB_ICONERROR = $0010;
  MB_ICONSTOP = $0010;
  MB_ICONQUESTION = $0020;
  MB_ICONEXCLAMATION = $0030;
  MB_ICONWARNING = $0030;
  MB_ICONASTERISK = $0040;
  MB_ICONINFORMATION = $0040;
  MB_DEFBUTTON2 = $0100;
  MB_TOPMOST = $00040000;
  IDOK = 1;
  IDCANCEL = 2;
  IDABORT = 3;
  IDRETRY = 4;
  IDIGNORE = 5;
  IDYES = 6;
  IDNO = 7;

  { Ressourcen-Nummern (mit MakeIntResourceW an LoadCursorW/LoadIconW) }
  IDC_ARROW = 32512;
  IDC_IBEAM = 32513;
  IDC_WAIT = 32514;
  IDC_CROSS = 32515;
  IDC_HAND = 32649;
  IDI_APPLICATION = 32512;
  IDI_ERROR = 32513;
  IDI_QUESTION = 32514;
  IDI_WARNING = 32515;
  IDI_INFORMATION = 32516;

  { Ressourcentypen (mit MakeIntResourceW an FindResourceW, Etappe 30) }
  RT_CURSOR = 1;
  RT_BITMAP = 2;
  RT_ICON = 3;
  RT_MENU = 4;
  RT_DIALOG = 5;
  RT_STRING = 6;
  RT_FONTDIR = 7;
  RT_FONT = 8;
  RT_ACCELERATOR = 9;
  RT_RCDATA = 10;
  RT_MESSAGETABLE = 11;
  RT_GROUP_CURSOR = 12;
  RT_GROUP_ICON = 14;
  RT_VERSION = 16;
  RT_HTML = 23;
  RT_MANIFEST = 24;

  { LoadImageW }
  IMAGE_BITMAP = 0;
  IMAGE_ICON = 1;
  IMAGE_CURSOR = 2;
  LR_DEFAULTCOLOR = $0000;
  LR_LOADFROMFILE = $0010;
  LR_DEFAULTSIZE = $0040;
  LR_SHARED = $8000;

  { Systemfarben (COLOR_x + 1 als hbrBackground) }
  COLOR_BACKGROUND = 1;
  COLOR_WINDOW = 5;
  COLOR_WINDOWTEXT = 8;
  COLOR_HIGHLIGHT = 13;
  COLOR_BTNFACE = 15;
  COLOR_3DFACE = 15;
  COLOR_GRAYTEXT = 17;

  { DrawTextW }
  DT_TOP = $0000;
  DT_LEFT = $0000;
  DT_CENTER = $0001;
  DT_RIGHT = $0002;
  DT_VCENTER = $0004;
  DT_BOTTOM = $0008;
  DT_WORDBREAK = $0010;
  DT_SINGLELINE = $0020;
  DT_EXPANDTABS = $0040;
  DT_NOCLIP = $0100;
  DT_CALCRECT = $0400;
  DT_NOPREFIX = $0800;

  { PeekMessageW, GetWindowLongW, GetSystemMetrics }
  PM_NOREMOVE = $0000;
  PM_REMOVE = $0001;
  GWL_WNDPROC = -4;
  GWL_ID = -12;
  GWL_STYLE = -16;
  GWL_EXSTYLE = -20;
  GWL_USERDATA = -21;
  SM_CXSCREEN = 0;
  SM_CYSCREEN = 1;
  SM_CXICON = 11;
  SM_CYICON = 12;
  SM_CXSMICON = 49;
  SM_CYSMICON = 50;

  { Tasten }
  VK_BACK = $08;
  VK_TAB = $09;
  VK_RETURN = $0D;
  VK_SHIFT = $10;
  VK_CONTROL = $11;
  VK_MENU = $12;
  VK_ESCAPE = $1B;
  VK_SPACE = $20;
  VK_PRIOR = $21;
  VK_NEXT = $22;
  VK_END = $23;
  VK_HOME = $24;
  VK_LEFT = $25;
  VK_UP = $26;
  VK_RIGHT = $27;
  VK_DOWN = $28;
  VK_INSERT = $2D;
  VK_DELETE = $2E;
  VK_F1 = $70;
  VK_F2 = $71;
  VK_F3 = $72;
  VK_F4 = $73;
  VK_F5 = $74;
  VK_F6 = $75;
  VK_F7 = $76;
  VK_F8 = $77;
  VK_F9 = $78;
  VK_F10 = $79;
  VK_F11 = $7A;
  VK_F12 = $7B;

  { Edit-Steuerelement }
  ES_LEFT = $0000;
  ES_CENTER = $0001;
  ES_RIGHT = $0002;
  ES_MULTILINE = $0004;
  ES_UPPERCASE = $0008;
  ES_LOWERCASE = $0010;
  ES_PASSWORD = $0020;
  ES_AUTOVSCROLL = $0040;
  ES_AUTOHSCROLL = $0080;
  ES_NOHIDESEL = $0100;
  ES_READONLY = $0800;
  ES_WANTRETURN = $1000;
  ES_NUMBER = $2000;
  EM_GETSEL = $00B0;
  EM_SETSEL = $00B1;
  EM_GETRECT = $00B2;
  EM_SCROLLCARET = $00B7;
  EM_GETMODIFY = $00B8;
  EM_SETMODIFY = $00B9;
  EM_GETLINECOUNT = $00BA;
  EM_REPLACESEL = $00C2;
  EM_LIMITTEXT = $00C5;
  EM_SETLIMITTEXT = $00C5;
  EM_CANUNDO = $00C6;
  EM_UNDO = $00C7;
  EM_EMPTYUNDOBUFFER = $00CD;
  EM_SETREADONLY = $00CF;
  EN_SETFOCUS = $0100;
  EN_KILLFOCUS = $0200;
  EN_CHANGE = $0300;
  EN_UPDATE = $0400;
  EN_MAXTEXT = $0501;

  { Menues }
  MF_STRING = $0000;
  MF_ENABLED = $0000;
  MF_UNCHECKED = $0000;
  MF_BYCOMMAND = $0000;
  MF_GRAYED = $0001;
  MF_DISABLED = $0002;
  MF_BITMAP = $0004;
  MF_CHECKED = $0008;
  MF_POPUP = $0010;
  MF_BYPOSITION = $0400;
  MF_SEPARATOR = $0800;

  { Zwischenablage }
  CF_TEXT = 1;
  CF_UNICODETEXT = 13;

  { Schriften }
  FW_DONTCARE = 0;
  FW_THIN = 100;
  FW_LIGHT = 300;
  FW_NORMAL = 400;
  FW_MEDIUM = 500;
  FW_BOLD = 700;
  ANSI_CHARSET = 0;
  DEFAULT_CHARSET = 1;
  OUT_DEFAULT_PRECIS = 0;
  CLIP_DEFAULT_PRECIS = 0;
  DEFAULT_QUALITY = 0;
  FIXED_PITCH = 1;
  VARIABLE_PITCH = 2;
  FF_SWISS = $20;
  FF_MODERN = $30;

  { Dateien }
  GENERIC_READ = $80000000;
  GENERIC_WRITE = $40000000;
  FILE_SHARE_READ = $00000001;
  FILE_SHARE_WRITE = $00000002;
  CREATE_NEW = 1;
  CREATE_ALWAYS = 2;
  OPEN_EXISTING = 3;
  OPEN_ALWAYS = 4;
  TRUNCATE_EXISTING = 5;
  FILE_ATTRIBUTE_NORMAL = $00000080;
  INVALID_HANDLE_VALUE = THandle(-1);   { zeigergross: $FFFFFFFF bzw. $FFFFFFFFFFFFFFFF }

  { GetDeviceCaps }
  HORZRES = 8;
  VERTRES = 10;
  LOGPIXELSX = 88;
  LOGPIXELSY = 90;

  { Codeseiten }
  CP_ACP = 0;
  CP_UTF8 = 65001;

{ ------------------------------------------------------------ user32.dll }

{ Fensterklassen und Fenster }
function RegisterClassW(const WndClass: TWndClassW): ATOM; stdcall;
  external 'user32.dll' name 'RegisterClassW';
function RegisterClassExW(const WndClass: TWndClassExW): ATOM; stdcall;
  external 'user32.dll' name 'RegisterClassExW';
function UnregisterClassW(ClassName: PWideChar; Instance: HINST): BOOL; stdcall;
  external 'user32.dll' name 'UnregisterClassW';
function CreateWindowExW(ExStyle: DWORD; ClassName, WindowName: PWideChar; Style: DWORD;
  X, Y, Width, Height: LongInt; Parent: HWND; Menu: HMENU; Instance: HINST; Param: Pointer): HWND; stdcall;
  external 'user32.dll' name 'CreateWindowExW';
function DestroyWindow(Wnd: HWND): BOOL; stdcall; external 'user32.dll' name 'DestroyWindow';
function IsWindow(Wnd: HWND): BOOL; stdcall; external 'user32.dll' name 'IsWindow';
function IsWindowVisible(Wnd: HWND): BOOL; stdcall; external 'user32.dll' name 'IsWindowVisible';
function EnumWindows(EnumFunc: TEnumWindowsProc; LParam: LPARAM): BOOL; stdcall;
  external 'user32.dll' name 'EnumWindows';
function ShowWindow(Wnd: HWND; CmdShow: LongInt): BOOL; stdcall; external 'user32.dll' name 'ShowWindow';
function UpdateWindow(Wnd: HWND): BOOL; stdcall; external 'user32.dll' name 'UpdateWindow';
function MoveWindow(Wnd: HWND; X, Y, Width, Height: LongInt; Repaint: BOOL): BOOL; stdcall;
  external 'user32.dll' name 'MoveWindow';
function SetWindowPos(Wnd, InsertAfter: HWND; X, Y, CX, CY: LongInt; Flags: UINT): BOOL; stdcall;
  external 'user32.dll' name 'SetWindowPos';
function GetClientRect(Wnd: HWND; var Rect: TRect): BOOL; stdcall; external 'user32.dll' name 'GetClientRect';
function GetWindowRect(Wnd: HWND; var Rect: TRect): BOOL; stdcall; external 'user32.dll' name 'GetWindowRect';
function InvalidateRect(Wnd: HWND; Rect: PRect; Erase: BOOL): BOOL; stdcall;
  external 'user32.dll' name 'InvalidateRect';
function SetWindowTextW(Wnd: HWND; Text: PWideChar): BOOL; stdcall; external 'user32.dll' name 'SetWindowTextW';
function GetWindowTextW(Wnd: HWND; Text: PWideChar; MaxCount: LongInt): LongInt; stdcall;
  external 'user32.dll' name 'GetWindowTextW';
function GetWindowTextLengthW(Wnd: HWND): LongInt; stdcall; external 'user32.dll' name 'GetWindowTextLengthW';
function EnableWindow(Wnd: HWND; Enable: BOOL): BOOL; stdcall; external 'user32.dll' name 'EnableWindow';
function SetFocus(Wnd: HWND): HWND; stdcall; external 'user32.dll' name 'SetFocus';
function GetParent(Wnd: HWND): HWND; stdcall; external 'user32.dll' name 'GetParent';
function GetDlgItem(Dlg: HWND; IDDlgItem: LongInt): HWND; stdcall; external 'user32.dll' name 'GetDlgItem';
function GetWindowLongW(Wnd: HWND; Index: LongInt): LongInt; stdcall; external 'user32.dll' name 'GetWindowLongW';
function SetWindowLongW(Wnd: HWND; Index: LongInt; NewLong: LongInt): LongInt; stdcall;
  external 'user32.dll' name 'SetWindowLongW';
{ zeigergrosse Werte (Etappe 35); die ...Ptr...-Namen gibt es in der
  32-Bit-user32.dll nicht, dort sind es GetWindowLongW/SetWindowLongW }
{$IFDEF CPU32}
function GetWindowLongPtrW(Wnd: HWND; Index: LongInt): LONG_PTR; stdcall; external 'user32.dll' name 'GetWindowLongW';
function SetWindowLongPtrW(Wnd: HWND; Index: LongInt; NewLong: LONG_PTR): LONG_PTR; stdcall;
  external 'user32.dll' name 'SetWindowLongW';
{$ELSE}
function GetWindowLongPtrW(Wnd: HWND; Index: LongInt): LONG_PTR; stdcall; external 'user32.dll' name 'GetWindowLongPtrW';
function SetWindowLongPtrW(Wnd: HWND; Index: LongInt; NewLong: LONG_PTR): LONG_PTR; stdcall;
  external 'user32.dll' name 'SetWindowLongPtrW';
{$ENDIF}

{ Nachrichten }
{ GetMessageW liefert LongInt statt BOOL: -1 bedeutet Fehler }
function GetMessageW(var Msg: TMsg; Wnd: HWND; FilterMin, FilterMax: UINT): LongInt; stdcall;
  external 'user32.dll' name 'GetMessageW';
function PeekMessageW(var Msg: TMsg; Wnd: HWND; FilterMin, FilterMax, RemoveMsg: UINT): BOOL; stdcall;
  external 'user32.dll' name 'PeekMessageW';
function TranslateMessage(const Msg: TMsg): BOOL; stdcall; external 'user32.dll' name 'TranslateMessage';
function DispatchMessageW(const Msg: TMsg): LRESULT; stdcall; external 'user32.dll' name 'DispatchMessageW';
function IsDialogMessageW(Dlg: HWND; var Msg: TMsg): BOOL; stdcall; external 'user32.dll' name 'IsDialogMessageW';
function RegisterWindowMessageW(Name: PWideChar): UINT; stdcall;
  external 'user32.dll' name 'RegisterWindowMessageW';
function PostMessageW(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): BOOL; stdcall;
  external 'user32.dll' name 'PostMessageW';
function SendMessageW(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
  external 'user32.dll' name 'SendMessageW';
procedure PostQuitMessage(ExitCode: LongInt); stdcall; external 'user32.dll' name 'PostQuitMessage';
function DefWindowProcW(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
  external 'user32.dll' name 'DefWindowProcW';

{ Zeichnen bei WM_PAINT }
function BeginPaint(Wnd: HWND; var Paint: TPaintStruct): HDC; stdcall; external 'user32.dll' name 'BeginPaint';
function EndPaint(Wnd: HWND; const Paint: TPaintStruct): BOOL; stdcall; external 'user32.dll' name 'EndPaint';
function DrawTextW(DC: HDC; Text: PWideChar; Count: LongInt; var Rect: TRect; Format: UINT): LongInt; stdcall;
  external 'user32.dll' name 'DrawTextW';
function FillRect(DC: HDC; const Rect: TRect; Brush: HBRUSH): LongInt; stdcall; external 'user32.dll' name 'FillRect';
function GetSysColorBrush(Index: LongInt): HBRUSH; stdcall; external 'user32.dll' name 'GetSysColorBrush';
function GetDC(Wnd: HWND): HDC; stdcall; external 'user32.dll' name 'GetDC';
function ReleaseDC(Wnd: HWND; DC: HDC): LongInt; stdcall; external 'user32.dll' name 'ReleaseDC';

{ Sonstiges }
function MessageBoxW(Wnd: HWND; Text, Caption: PWideChar; Typ: UINT): LongInt; stdcall;
  external 'user32.dll' name 'MessageBoxW';
function MessageBeep(Typ: UINT): BOOL; stdcall; external 'user32.dll' name 'MessageBeep';
function LoadCursorW(Instance: HINST; CursorName: PWideChar): HCURSOR; stdcall;
  external 'user32.dll' name 'LoadCursorW';
function LoadIconW(Instance: HINST; IconName: PWideChar): HICON; stdcall; external 'user32.dll' name 'LoadIconW';
function LoadImageW(Instance: HINST; Name: PWideChar; Typ: UINT; CX, CY: LongInt; Flags: UINT): THandle; stdcall;
  external 'user32.dll' name 'LoadImageW';
function DestroyIcon(Icon: HICON): BOOL; stdcall; external 'user32.dll' name 'DestroyIcon';
function LoadStringW(Instance: HINST; ID: UINT; Buffer: PWideChar; BufferMax: LongInt): LongInt; stdcall;
  external 'user32.dll' name 'LoadStringW';
function SetTimer(Wnd: HWND; IDEvent, Elapse: UINT; TimerFunc: TTimerProc): UINT; stdcall;
  external 'user32.dll' name 'SetTimer';
function KillTimer(Wnd: HWND; IDEvent: UINT): BOOL; stdcall; external 'user32.dll' name 'KillTimer';
function GetSystemMetrics(Index: LongInt): LongInt; stdcall; external 'user32.dll' name 'GetSystemMetrics';
function GetKeyState(VirtKey: LongInt): SmallInt; stdcall; external 'user32.dll' name 'GetKeyState';

{ Menues und Zwischenablage }
function CreateMenu: HMENU; stdcall; external 'user32.dll' name 'CreateMenu';
function CreatePopupMenu: HMENU; stdcall; external 'user32.dll' name 'CreatePopupMenu';
function AppendMenuW(Menu: HMENU; Flags: UINT; IDNewItem: UINT; NewItem: PWideChar): BOOL; stdcall;
  external 'user32.dll' name 'AppendMenuW';
function SetMenu(Wnd: HWND; Menu: HMENU): BOOL; stdcall; external 'user32.dll' name 'SetMenu';
function DrawMenuBar(Wnd: HWND): BOOL; stdcall; external 'user32.dll' name 'DrawMenuBar';
function EnableMenuItem(Menu: HMENU; IDEnableItem, Enable: UINT): BOOL; stdcall;
  external 'user32.dll' name 'EnableMenuItem';
function CheckMenuItem(Menu: HMENU; IDCheckItem, Check: UINT): DWORD; stdcall;
  external 'user32.dll' name 'CheckMenuItem';
function IsClipboardFormatAvailable(Format: UINT): BOOL; stdcall;
  external 'user32.dll' name 'IsClipboardFormatAvailable';

{ ------------------------------------------------------------- gdi32.dll }

function CreateFontW(Height, Width, Escapement, Orientation, Weight: LongInt;
  Italic, Underline, StrikeOut, CharSet, OutputPrecision, ClipPrecision, Quality, PitchAndFamily: DWORD;
  FaceName: PWideChar): HFONT; stdcall; external 'gdi32.dll' name 'CreateFontW';
function CreateFontIndirectW(const LogFont: TLogFontW): HFONT; stdcall;
  external 'gdi32.dll' name 'CreateFontIndirectW';
function DeleteObject(Obj: HGDIOBJ): BOOL; stdcall; external 'gdi32.dll' name 'DeleteObject';
function GetObjectW(Obj: HGDIOBJ; Count: LongInt; Buffer: Pointer): LongInt; stdcall;
  external 'gdi32.dll' name 'GetObjectW';
function GetDeviceCaps(DC: HDC; Index: LongInt): LongInt; stdcall; external 'gdi32.dll' name 'GetDeviceCaps';

{ ---------------------------------------------------------- kernel32.dll }

function GetModuleHandleW(ModuleName: PWideChar): HMODULE; stdcall; external 'kernel32.dll' name 'GetModuleHandleW';
{ Version: Lo(GetVersion) ist die Hauptversion (6 = Vista und neuer; ohne
  Manifest meldet Windows 8 und neuer 6.2) }
function FindResourceW(Module: HMODULE; Name, Typ: PWideChar): HRSRC; stdcall;
  external 'kernel32.dll' name 'FindResourceW';
function LoadResource(Module: HMODULE; ResInfo: HRSRC): HGLOBAL; stdcall; external 'kernel32.dll' name 'LoadResource';
function LockResource(ResData: HGLOBAL): Pointer; stdcall; external 'kernel32.dll' name 'LockResource';
function SizeofResource(Module: HMODULE; ResInfo: HRSRC): DWORD; stdcall;
  external 'kernel32.dll' name 'SizeofResource';
function GetVersion: DWORD; stdcall; external 'kernel32.dll' name 'GetVersion';
function LoadLibraryW(LibFileName: PWideChar): HMODULE; stdcall; external 'kernel32.dll' name 'LoadLibraryW';
function FreeLibrary(LibModule: HMODULE): BOOL; stdcall; external 'kernel32.dll' name 'FreeLibrary';
function GetProcAddress(Module: HMODULE; ProcName: PChar): Pointer; stdcall;
  external 'kernel32.dll' name 'GetProcAddress';
function MulDiv(Number, Numerator, Denominator: LongInt): LongInt; stdcall; external 'kernel32.dll' name 'MulDiv';
function CreateFileW(FileName: PWideChar; DesiredAccess, ShareMode: DWORD; SecurityAttributes: Pointer;
  CreationDisposition, FlagsAndAttributes: DWORD; TemplateFile: THandle): THandle; stdcall;
  external 'kernel32.dll' name 'CreateFileW';
function ReadFile(FileHandle: THandle; Buffer: Pointer; ToRead: DWORD; var Read: DWORD;
  Overlapped: Pointer): BOOL; stdcall; external 'kernel32.dll' name 'ReadFile';
function WriteFile(FileHandle: THandle; Buffer: Pointer; ToWrite: DWORD; var Written: DWORD;
  Overlapped: Pointer): BOOL; stdcall; external 'kernel32.dll' name 'WriteFile';
function GetFileSize(FileHandle: THandle; FileSizeHigh: Pointer): DWORD; stdcall;
  external 'kernel32.dll' name 'GetFileSize';
function CloseHandle(Handle: THandle): BOOL; stdcall; external 'kernel32.dll' name 'CloseHandle';
function MultiByteToWideChar(CodePage: UINT; Flags: DWORD; MultiByteStr: PChar; MultiByte: LongInt;
  WideCharStr: PWideChar; WideChars: LongInt): LongInt; stdcall; external 'kernel32.dll' name 'MultiByteToWideChar';
function WideCharToMultiByte(CodePage: UINT; Flags: DWORD; WideCharStr: PWideChar; WideChars: LongInt;
  MultiByteStr: PChar; MultiByte: LongInt; DefaultChar: PChar; UsedDefaultChar: Pointer): LongInt; stdcall;
  external 'kernel32.dll' name 'WideCharToMultiByte';

{ ------------------------------------------------------- Hilfsroutinen }

{ untere bzw. obere 16 Bit, zusammengesetzt (wie Delphi) }
function LoWord(L: DWORD): Word;
function HiWord(L: DWORD): Word;
function MakeLong(A, B: Word): LongInt;
{ Ressourcen-Nummer als Name fuer LoadCursorW, LoadIconW usw. }
function MakeIntResourceW(Id: Word): PWideChar;

implementation

function LoWord(L: DWORD): Word;
begin
  LoWord := L and $FFFF
end;

function HiWord(L: DWORD): Word;
begin
  HiWord := L shr 16
end;

function MakeLong(A, B: Word): LongInt;
begin
  MakeLong := A or (LongInt(B) shl 16)
end;

function MakeIntResourceW(Id: Word): PWideChar;
begin
  MakeIntResourceW := PWideChar(Ptr(0, Id))
end;

end.
