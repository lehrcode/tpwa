program LongBoolApi;
{ Nur Windows (Etappe 29): BOOL = LongBool in der Unit Windows, ein Rückruf
  mit LongBool-Ergebnis (EnumWindows) und ein Boolean-Ergebnis einer
  C-Funktion, von dem nur das unterste Byte zählt (abs aus msvcrt). }
uses Windows;

function AbsBool(X: LongInt): Boolean; cdecl; external 'msvcrt' name 'abs';

var
  Eigenes: HWND;
  Gefunden: Boolean;

function Suche(Wnd: HWND; LParam: LPARAM): BOOL; stdcall;
begin
  if Wnd = Eigenes then
  begin
    Gefunden := True;
    Suche := False            { aufhören }
  end
  else
    Suche := True
end;

var
  WC: TWndClassW;
begin
  FillChar(WC, SizeOf(WC), 0);
  WC.lpfnWndProc := DefWindowProcW;
  WC.hInstance := GetModuleHandleW(nil);
  WC.lpszClassName := 'TPWABool';
  RegisterClassW(WC);
  Eigenes := CreateWindowExW(0, 'TPWABool', 'unsichtbar', WS_OVERLAPPEDWINDOW,
    0, 0, 100, 100, 0, 0, WC.hInstance, nil);
  if IsWindow(Eigenes) and not IsWindowVisible(Eigenes) then
    WriteLn('Fenster da, unsichtbar');
  Gefunden := False;
  WriteLn(EnumWindows(Suche, 0), ' ', Gefunden);
  if DestroyWindow(Eigenes) then
    WriteLn('zerstört ', IsWindow(Eigenes));
  WriteLn(AbsBool(256), ' ', AbsBool(-257), ' ', AbsBool(2), ' ', AbsBool(0))
end.
