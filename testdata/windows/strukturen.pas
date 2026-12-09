program Strukturen;
{ Nur Windows (Etappe 38): Größen und Feldversätze der Strukturen der Unit
  Windows wie im Windows-SDK; Zeiger und Handles richten sich unter win64
  auf 8 Byte aus. Erwartet: win32 in strukturen.out, win64 in
  strukturen.win64.out (Werte aus den SDK-Headern). Dazu
  INVALID_HANDLE_VALUE in der Breite eines Handles. }
uses Windows;

var
  M: TMsg;
  W: TWndClassW;
  X: TWndClassExW;
  C: TCreateStructW;
  P: TPaintStruct;
  H: THandle;

procedure Zeige(const Name: string; Groesse: Cardinal);
begin
  WriteLn(Name, ': ', Groesse)
end;

begin
  Zeige('TPoint', SizeOf(TPoint));
  Zeige('TRect', SizeOf(TRect));
  Zeige('TMsg', SizeOf(TMsg));
  Zeige('  wParam', Ofs(M.wParam) - Ofs(M));
  Zeige('  lParam', Ofs(M.lParam) - Ofs(M));
  Zeige('  time', Ofs(M.time) - Ofs(M));
  Zeige('  pt', Ofs(M.pt) - Ofs(M));
  Zeige('TWndClassW', SizeOf(TWndClassW));
  Zeige('  hInstance', Ofs(W.hInstance) - Ofs(W));
  Zeige('  lpszClassName', Ofs(W.lpszClassName) - Ofs(W));
  Zeige('TWndClassExW', SizeOf(TWndClassExW));
  Zeige('  lpfnWndProc', Ofs(X.lpfnWndProc) - Ofs(X));
  Zeige('  hInstance', Ofs(X.hInstance) - Ofs(X));
  Zeige('  hIconSm', Ofs(X.hIconSm) - Ofs(X));
  Zeige('TCreateStructW', SizeOf(TCreateStructW));
  Zeige('  cy', Ofs(C.cy) - Ofs(C));
  Zeige('  style', Ofs(C.style) - Ofs(C));
  Zeige('  dwExStyle', Ofs(C.dwExStyle) - Ofs(C));
  Zeige('TPaintStruct', SizeOf(TPaintStruct));
  Zeige('  fErase', Ofs(P.fErase) - Ofs(P));
  Zeige('  rgbReserved', Ofs(P.rgbReserved) - Ofs(P));
  Zeige('TLogFontW', SizeOf(TLogFontW));
  { INVALID_HANDLE_VALUE ist zeigergross }
  H := CreateFileW('gibt-es-nicht.xyz', GENERIC_READ, 0, nil, OPEN_EXISTING, 0, 0);
  WriteLn('INVALID_HANDLE_VALUE: ', H = INVALID_HANDLE_VALUE, ' ', H = THandle(-1))
end.
