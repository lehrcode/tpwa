program RueckrufStelle;
{ Nur Windows (Etappe 33): Nach SendMessageW (Rückruf in die
  Fensterprozedur, die eigene Stellen vormerkt) gilt wieder die Stelle des
  Aufrufers: Ein Fehler in einer Laufzeitroutine derselben Anweisung
  meldet die Zeile im Hauptprogramm. }
uses Windows;

var
  Null: Real;
  R: LRESULT;

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
begin
  WindowProc := 0;
  if Msg = WM_USER then
  begin
    WriteLn('in WindowProc');
    WindowProc := 1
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
  WC.hInstance := GetModuleHandleW(nil);
  WC.lpszClassName := 'TPWAStelle';
  RegisterClassW(WC);
  Wnd := CreateWindowExW(0, 'TPWAStelle', '', 0, 0, 0, 10, 10, 0, 0, WC.hInstance, nil);
  R := SendMessageW(Wnd, WM_USER, 0, 0) + Trunc(Ln(Null));
  WriteLn('nicht erreicht ', R)
end.
