program Fenster;
{$APPTYPE GUI}
{ Ein Fenster mit Fensterprozedur unter win32 (TPWA, Etappe 26):
    pascal build -target win32 fenster.pas
  Die Windows-API kommt ueber external mit stdcall, Texte gehen als
  PWideChar an die ...W-Funktionen, die Fensterprozedur ist ein Rueckruf. }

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
  TPaint = record
    DC, Erase: LongInt;
    Rect: array[0..3] of LongInt;
    Rest: array[0..39] of Byte;
  end;

const
  WM_DESTROY = $0002;
  WM_PAINT = $000F;
  WS_OVERLAPPEDWINDOW = $00CF0000;
  CW_USEDEFAULT = LongInt($80000000);
  SW_SHOWNORMAL = 1;
  IDC_ARROW = 32512;
  COLOR_WINDOW = 5;

function GetModuleHandleW(Name: PWideChar): LongInt; external 'kernel32' name 'GetModuleHandleW';
function RegisterClassW(var WC: TWndClass): Word; external 'user32' name 'RegisterClassW';
function CreateWindowExW(ExStyle: LongInt; ClassName, Title: PWideChar; Style, X, Y, W, H,
  Parent, Menu, Instance, Param: LongInt): LongInt; external 'user32' name 'CreateWindowExW';
function ShowWindow(Wnd, Cmd: LongInt): LongInt; external 'user32' name 'ShowWindow';
function GetMessageW(var Msg: TMsg; Wnd, First, Last: LongInt): LongInt; external 'user32' name 'GetMessageW';
function TranslateMessage(var Msg: TMsg): LongInt; external 'user32' name 'TranslateMessage';
function DispatchMessageW(var Msg: TMsg): LongInt; external 'user32' name 'DispatchMessageW';
function DefWindowProcW(Wnd, Msg, WParam, LParam: LongInt): LongInt; external 'user32' name 'DefWindowProcW';
procedure PostQuitMessage(Code: LongInt); external 'user32' name 'PostQuitMessage';
function LoadCursorW(Instance, Name: LongInt): LongInt; external 'user32' name 'LoadCursorW';
function BeginPaint(Wnd: LongInt; var PS: TPaint): LongInt; external 'user32' name 'BeginPaint';
function EndPaint(Wnd: LongInt; var PS: TPaint): LongInt; external 'user32' name 'EndPaint';
function TextOutW(DC, X, Y: LongInt; Text: PWideChar; Len: LongInt): LongInt; external 'gdi32' name 'TextOutW';

var
  Buf: array[0..255] of WideChar;

{ Text als UTF-16 in Buf; liefert die Zahl der Elemente }
function W(const S: string): LongInt;
var
  N: LongInt;
begin
  StringToWideChar(S, Buf, 256);
  N := 0;
  while Ord(Buf[N]) <> 0 do
    Inc(N);
  W := N
end;

function WindowProc(Wnd, Msg, WParam, LParam: LongInt): LongInt; stdcall;
var
  PS: TPaint;
  N: LongInt;
begin
  WindowProc := 0;
  case Msg of
    WM_PAINT:
      begin
        BeginPaint(Wnd, PS);
        N := W('Hallo aus Turbo Pascal – grüße Windows!');
        TextOutW(PS.DC, 20, 20, Buf, N);
        EndPaint(Wnd, PS)
      end;
    WM_DESTROY:
      PostQuitMessage(0);
  else
    WindowProc := DefWindowProcW(Wnd, Msg, WParam, LParam)
  end
end;

var
  WC: TWndClass;
  Msg: TMsg;
  Wnd: LongInt;
  ClassName, Title: array[0..31] of WideChar;
begin
  FillChar(WC, SizeOf(WC), 0);
  WC.WndProc := WindowProc;
  WC.Instance := GetModuleHandleW(nil);
  WC.Cursor := LoadCursorW(0, IDC_ARROW);
  WC.Background := COLOR_WINDOW + 1;
  WC.ClassName := StringToWideChar('TPWAFenster', ClassName, 32);
  if RegisterClassW(WC) = 0 then
    Halt(1);
  Wnd := CreateWindowExW(0, ClassName, StringToWideChar('TPWA', Title, 32), WS_OVERLAPPEDWINDOW,
    CW_USEDEFAULT, CW_USEDEFAULT, 400, 150, 0, 0, WC.Instance, 0);
  if Wnd = 0 then
    Halt(2);
  ShowWindow(Wnd, SW_SHOWNORMAL);
  while GetMessageW(Msg, 0, 0, 0) > 0 do
  begin
    TranslateMessage(Msg);
    DispatchMessageW(Msg)
  end
end.
