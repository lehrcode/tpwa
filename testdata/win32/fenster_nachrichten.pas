program FensterNachrichten;
{ Nur win32 (Etappe 28): Unit Windows ohne Bedienung – ein unsichtbares
  Fenster, Nachrichten über SendMessageW, PostMessageW und einen Timer,
  abgeholt mit PeekMessageW und GetMessageW. Leere Klammern wie in Delphi. }
uses Windows;

const
  WM_ZAEHLE = WM_USER + 1;
  WM_ENDE = WM_USER + 2;

var
  Ticks: Integer;
  Wnd: HWND;

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
begin
  WindowProc := 0;
  case Msg of
    WM_CREATE:
      WriteLn('WM_CREATE ', PCreateStructW(Ptr(0, LParam))^.lpszName);
    WM_ZAEHLE:
      begin
        WriteLn('WM_ZAEHLE ', WParam, ' ', LParam, ' ', LoWord(WParam), ' ', HiWord(WParam));
        WindowProc := WParam + 1
      end;
    WM_TIMER:
      begin
        Inc(Ticks);
        if Ticks = 3 then
        begin
          KillTimer(Wnd, WParam);
          WriteLn('WM_TIMER 3x, Timer ', WParam);
          PostMessageW(Wnd, WM_ENDE, 0, 0)
        end
      end;
    WM_ENDE:
      DestroyWindow(Wnd);
    WM_DESTROY:
      begin
        WriteLn('WM_DESTROY');
        PostQuitMessage(7)
      end
  else
    WindowProc := DefWindowProcW(Wnd, Msg, WParam, LParam)
  end
end;

function Instanz(): HINST;
begin
  Instanz := GetModuleHandleW(nil)
end;

var
  WC: TWndClassW;
  Msg: TMsg;
  Buf: array[0..63] of WideChar;
  N: Integer;
  R: LRESULT;
begin
  FillChar(WC, SizeOf(WC), 0);
  WC.lpfnWndProc := WindowProc;
  WC.hInstance := Instanz();
  WC.lpszClassName := 'TPWATest';
  WriteLn(RegisterClassW(WC) <> 0);
  Wnd := CreateWindowExW(0, 'TPWATest', 'Größe 😀', WS_OVERLAPPEDWINDOW,
    CW_USEDEFAULT, CW_USEDEFAULT, 200, 100, 0, 0, WC.hInstance, nil);
  WriteLn(Wnd <> 0);
  R := SendMessageW(Wnd, WM_ZAEHLE, MakeLong(5, 6), -1);
  WriteLn('Ergebnis ', R);
  N := GetWindowTextW(Wnd, Buf, 64);
  WriteLn(N, ' ', Buf, ' ', GetWindowTextLengthW(Wnd));
  WriteLn(SetWindowTextW(Wnd, 'neu') <> 0);
  GetWindowTextW(Wnd, Buf, 64);
  WriteLn(Buf);
  PostMessageW(Wnd, WM_ZAEHLE, 1, 2);
  while PeekMessageW(Msg, 0, 0, 0, PM_REMOVE) <> 0 do
  begin
    TranslateMessage(Msg);
    DispatchMessageW(Msg)
  end;
  Ticks := 0;
  WriteLn(SetTimer(Wnd, 42, 10, nil));
  while GetMessageW(Msg, 0, 0, 0) > 0 do
  begin
    TranslateMessage(Msg);
    DispatchMessageW(Msg)
  end;
  WriteLn('WM_QUIT ', Msg.wParam, ' ', Msg.message = WM_QUIT);
  WriteLn(UnregisterClassW('TPWATest', WC.hInstance) <> 0)
end.
