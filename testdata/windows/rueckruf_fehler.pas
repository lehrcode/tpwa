program RueckrufFehler;
{ Nur Windows (Etappe 33): Laufzeitfehler in einer Fensterprozedur während
  SendMessageW meldet die Stelle in der Fensterprozedur. }
uses Windows;

var
  Null: Real;

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
begin
  WindowProc := 0;
  if Msg = WM_USER then
    WriteLn(Ln(Null))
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
  WC.hInstance := GetModuleHandleW(nil);
  WC.lpszClassName := 'TPWARueckruf';
  RegisterClassW(WC);
  Wnd := CreateWindowExW(0, 'TPWARueckruf', '', 0, 0, 0, 10, 10, 0, 0, WC.hInstance, nil);
  WriteLn('vor SendMessageW');
  SendMessageW(Wnd, WM_USER, 0, 0);
  WriteLn('nicht erreicht')
end.
