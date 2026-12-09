program Fenster;
{$APPTYPE GUI}
{$ICON tpwa}
{$MANIFEST tpwa}
{ Ein Fenster mit Fensterprozedur unter win32 und win64 (TPWA, Etappen
  26-28, 38):
    pascal build -o fenster.exe demos/fenster.pas
    pascal build -target win64 -o fenster64.exe demos/fenster.pas
  Die Windows-API kommt aus der Unit Windows, Texte gehen als
  PWideChar-Literale an die ...W-Funktionen, die Fensterprozedur ist ein
  stdcall-Rueckruf. Symbol und Manifest (DPI, Steuerelemente) kommen als
  Ressourcen aus tpwa.ico und tpwa.manifest (Etappe 30). }

uses Windows;

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
var
  PS: TPaintStruct;
  R: TRect;
begin
  WindowProc := 0;
  case Msg of
    WM_PAINT:
      begin
        BeginPaint(Wnd, PS);
        GetClientRect(Wnd, R);
        DrawTextW(PS.hdc, 'Hallo aus Turbo Pascal – grüße Windows!', -1, R,
          DT_CENTER or DT_VCENTER or DT_SINGLELINE);
        EndPaint(Wnd, PS)
      end;
    WM_LBUTTONDOWN:
      MessageBoxW(Wnd, 'Linke Maustaste gedrückt.', 'TPWA', MB_OK or MB_ICONINFORMATION);
    WM_DESTROY:
      PostQuitMessage(0);
  else
    WindowProc := DefWindowProcW(Wnd, Msg, WParam, LParam)
  end
end;

var
  WC: TWndClassW;
  Msg: TMsg;
  Wnd: HWND;
begin
  FillChar(WC, SizeOf(WC), 0);
  WC.style := CS_HREDRAW or CS_VREDRAW;
  WC.lpfnWndProc := WindowProc;
  WC.hInstance := HInstance;
  WC.hIcon := LoadIconW(HInstance, 'MAINICON');
  WC.hCursor := LoadCursorW(0, MakeIntResourceW(IDC_ARROW));
  WC.hbrBackground := COLOR_WINDOW + 1;
  WC.lpszClassName := 'TPWAFenster';
  if RegisterClassW(WC) = 0 then
    Halt(1);
  Wnd := CreateWindowExW(0, 'TPWAFenster', 'TPWA', WS_OVERLAPPEDWINDOW,
    CW_USEDEFAULT, CW_USEDEFAULT, 400, 150, 0, 0, WC.hInstance, nil);
  if Wnd = 0 then
    Halt(2);
  ShowWindow(Wnd, SW_SHOWNORMAL);
  UpdateWindow(Wnd);
  while GetMessageW(Msg, 0, 0, 0) > 0 do
  begin
    TranslateMessage(Msg);
    DispatchMessageW(Msg)
  end
end.
