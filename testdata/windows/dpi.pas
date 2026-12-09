program Dpi;
{ Nur Windows: SetProcessDPIAware dynamisch über LoadLibraryW und
  GetProcAddress (erst ab Windows Vista vorhanden), DPI über GetDeviceCaps,
  Umrechnen mit MulDiv – wie in demos/notepad.pas. }
uses Windows;

type
  TSetProcessDPIAware = function(): BOOL; stdcall;

var
  User32: HMODULE;
  SetAware: TSetProcessDPIAware;
  DC: HDC;
  DpiY: LongInt;
begin
  WriteLn('Vista oder neuer: ', Lo(GetVersion) >= 6);
  User32 := LoadLibraryW('user32.dll');
  SetAware := TSetProcessDPIAware(GetProcAddress(User32, 'SetProcessDPIAware'));
  WriteLn(User32 <> 0, ' ', Assigned(SetAware));
  if Assigned(SetAware) then
    WriteLn('SetProcessDPIAware: ', SetAware());
  WriteLn(Assigned(GetProcAddress(User32, 'GibtEsNicht')), ' ', FreeLibrary(User32));
  DC := GetDC(0);
  DpiY := GetDeviceCaps(DC, LOGPIXELSY);
  WriteLn(DC <> 0, ' ', DpiY >= 96, ' ', ReleaseDC(0, DC));
  WriteLn(MulDiv(-12, 96, 96), ' ', MulDiv(-12, 144, 96), ' ', MulDiv(640, 120, 96), ' ', MulDiv(10, 3, 4))
end.
