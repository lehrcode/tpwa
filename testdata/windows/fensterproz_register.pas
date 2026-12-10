program FensterprozRegister;
{ Nur Windows (Etappe 40): Fensterprozedur mit Registervariablen (Schleife
  mit Ganzzahl- und Double-Zaehlern), aufgerufen ueber SendMessageW aus
  einer Schleife des Hauptprogramms, deren Zaehler ebenfalls in Registern
  liegen. Windows muss die gesicherten Register beider Seiten erhalten. }
uses Windows;

var
  Summe: Int64;
  Anteil: Double;

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
var
  I, S: Integer;
  D: Double;
begin
  if Msg = WM_USER then
  begin
    S := 0;
    D := 0;
    for I := 1 to Integer(WParam) do
    begin
      S := S + I;
      D := D + I / 2
    end;
    Summe := Summe + S;
    Anteil := Anteil + D;
    WindowProc := S
  end
  else
    WindowProc := DefWindowProcW(Wnd, Msg, WParam, LParam)
end;

var
  WC: TWndClassW;
  Wnd: HWND;
  I, K, R: Integer;
  X: Double;
begin
  FillChar(WC, SizeOf(WC), 0);
  WC.lpfnWndProc := WindowProc;
  WC.hInstance := GetModuleHandleW(nil);
  WC.lpszClassName := 'TPWAFensterReg';
  RegisterClassW(WC);
  Wnd := CreateWindowExW(0, 'TPWAFensterReg', '', 0, 0, 0, 10, 10, 0, 0, WC.hInstance, nil);
  K := 0;
  X := 0.5;
  for I := 1 to 20 do
  begin
    R := SendMessageW(Wnd, WM_USER, I, 0);
    K := K + R * I;
    X := X * 1.5 + R
  end;
  DestroyWindow(Wnd);
  WriteLn('Summe: ', Summe, ' Anteil: ', Anteil:0:1);
  WriteLn('K: ', K, ' X: ', X:0:3)
end.
