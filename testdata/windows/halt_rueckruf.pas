program HaltRueckruf;
{ Nur Windows (Etappe 39): Halt in einer Fensterprozedur waehrend
  SendMessageW beendet das Programm wie im Hauptprogramm: Exit-Prozeduren
  laufen, ExitCode und Exit-Code des Prozesses sind 5. }
uses Windows;

procedure Ende;
begin
  WriteLn('Exit-Prozedur, ExitCode ', ExitCode, ', ErrorAddr nil: ', ErrorAddr = nil)
end;

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
begin
  WindowProc := 0;
  if Msg = WM_USER then
  begin
    WriteLn('Halt im Rueckruf');
    Halt(5)
  end
  else
    WindowProc := DefWindowProcW(Wnd, Msg, WParam, LParam)
end;

var
  WC: TWndClassW;
  Wnd: HWND;
begin
  ExitProc := @Ende;
  FillChar(WC, SizeOf(WC), 0);
  WC.lpfnWndProc := WindowProc;
  WC.hInstance := HInstance;
  WC.lpszClassName := 'TPWAHalt';
  RegisterClassW(WC);
  Wnd := CreateWindowExW(0, 'TPWAHalt', '', 0, 0, 0, 10, 10, 0, 0, HInstance, nil);
  SendMessageW(Wnd, WM_USER, 0, 0);
  WriteLn('nicht erreicht')
end.
