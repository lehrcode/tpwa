program RueckrufRegister;
{ Nur Windows (Etappe 34): Rückruf über EnumWindows in einer Schleife mit
  Registervariablen. Der Rückruf benutzt selbst Registervariablen (ebx,
  esi, edi) und muss sie für Windows erhalten; die Zähler des
  Hauptprogramms überstehen den Rückruf. }
uses Windows;

var
  Aufrufe, Summe: LongInt;

function Zaehle(Wnd: HWND; LParam: LPARAM): BOOL; stdcall;
var
  I, J, S: LongInt;
begin
  S := 0;
  for I := 1 to 10 do
    for J := 1 to I do
      S := S + J;
  Summe := Summe + S + LParam;
  Inc(Aufrufe);
  Zaehle := False { nur ein Fenster }
end;

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
begin
  WindowProc := DefWindowProcW(Wnd, Msg, WParam, LParam)
end;

var
  WC: TWndClassW;
  Wnd: HWND;
  I, K, Pruef: LongInt;
begin
  FillChar(WC, SizeOf(WC), 0);
  WC.lpfnWndProc := WindowProc;
  WC.hInstance := GetModuleHandleW(nil);
  WC.lpszClassName := 'TPWARegister';
  RegisterClassW(WC);
  Wnd := CreateWindowExW(0, 'TPWARegister', '', 0, 0, 0, 10, 10, 0, 0, WC.hInstance, nil);
  Pruef := 0;
  K := 7;
  for I := 1 to 3 do
  begin
    EnumWindows(Zaehle, I);
    Pruef := Pruef + I * K;
    K := K + 1
  end;
  DestroyWindow(Wnd);
  WriteLn('Aufrufe: ', Aufrufe);
  WriteLn('Summe: ', Summe);
  WriteLn('Pruef: ', Pruef, ' K: ', K, ' I: ', I)
end.
