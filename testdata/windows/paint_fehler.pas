program PaintFehler;
{ Nur Windows (Etappe 39): Division durch 0 in WM_PAINT. Die Nachricht
  kommt ueber einen Rueckruf aus dem Kernel (RedrawWindow mit
  RDW_UPDATENOW); 64-Bit-Windows 7 verschluckt Ausnahmen dort ohne
  Weiteres, der Vectored Exception Handler meldet sie vorher als Runtime
  error 200 an der Stelle. Das Fenster liegt ausserhalb des Bildschirms,
  RDW_INTERNALPAINT erzwingt WM_PAINT trotzdem. }
uses Windows;

const
  RDW_INTERNALPAINT = $0002;
  RDW_UPDATENOW = $0100;

function RedrawWindow(Wnd: HWND; Update: PRect; Rgn: THandle; Flags: UINT): BOOL; stdcall;
  external 'user32.dll' name 'RedrawWindow';

var
  Null: LongInt;

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
var
  PS: TPaintStruct;
begin
  WindowProc := 0;
  if Msg = WM_PAINT then
  begin
    BeginPaint(Wnd, PS);
    WriteLn('WM_PAINT');
    WriteLn(100 div Null);
    EndPaint(Wnd, PS)
  end
  else
    WindowProc := DefWindowProcW(Wnd, Msg, WParam, LParam)
end;

var
  WC: TWndClassW;
  Wnd: HWND;
begin
  Null := 0;
  FillChar(WC, SizeOf(WC), 0);
  WC.lpfnWndProc := WindowProc;
  WC.hInstance := HInstance;
  WC.lpszClassName := 'TPWAPaintFehler';
  RegisterClassW(WC);
  Wnd := CreateWindowExW(WS_EX_TOOLWINDOW, 'TPWAPaintFehler', '', WS_POPUP, -10000, -10000, 50, 50,
    0, 0, HInstance, nil);
  ShowWindow(Wnd, SW_SHOWNOACTIVATE);
  WriteLn('vor RedrawWindow');
  RedrawWindow(Wnd, nil, 0, RDW_INTERNALPAINT or RDW_UPDATENOW);
  WriteLn('nicht erreicht')
end.
