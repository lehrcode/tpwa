{ Etappe 30: Das Programm liest seine eigenen Ressourcen aus .res, ICON und
  MANIFEST. Unter wasip1 sind die Direktiven ohne Wirkung (Test in
  win32_test.go: TestResourcesWASI). }
program Ressourcen;

{$R ..\etappe30\test.res}
{$R ../etappe30/test2}
{$ICON ../etappe30/test.ico}
{$MANIFEST ../etappe30/test}

{$IFDEF MSWINDOWS}
uses Windows, Strings;

function LadeString(Id: UINT): string;
var
  Puffer: array[0..255] of WideChar;
begin
  if LoadStringW(HInstance, Id, @Puffer[0], 256) > 0 then
    LadeString := WideCharToString(@Puffer[0])
  else
    LadeString := '(fehlt)'
end;

procedure ZeigeRessource(Name, Typ: PWideChar; const Titel: string);
var
  R: HRSRC;
  P: PChar;
  N: DWORD;
  I: Integer;
begin
  R := FindResourceW(HInstance, Name, Typ);
  if R = 0 then
  begin
    WriteLn(Titel, ': nicht gefunden');
    Exit
  end;
  N := SizeofResource(HInstance, R);
  P := PChar(LockResource(LoadResource(HInstance, R)));
  Write(Titel, ': ', N, ' Byte:');
  for I := 0 to Integer(N) - 1 do
    if I < 12 then
      Write(' ', Ord(P[I]));
  WriteLn
end;

var
  R: HRSRC;
  P: PChar;
  S: string;
  I: Integer;
begin
  WriteLn('String 1: ', LadeString(1));
  WriteLn('String 2: ', LadeString(2));
  WriteLn('String 3: ', LadeString(3));
  R := FindResourceW(HInstance, 'GRUSS', 'TEXT');
  P := PChar(LockResource(LoadResource(HInstance, R)));
  WriteLn('TEXT GRUSS: ', StrPas(P));
  ZeigeRessource(MakeIntResourceW(300), MakeIntResourceW(RT_RCDATA), 'RCDATA 300');
  ZeigeRessource('zahlen', MakeIntResourceW(RT_RCDATA), 'RCDATA ZAHLEN');
  ZeigeRessource(MakeIntResourceW(301), MakeIntResourceW(RT_RCDATA), 'RCDATA 301');
  WriteLn('MAINICON: ', LoadIconW(HInstance, 'MAINICON') <> 0);
  WriteLn('16x16: ', LoadImageW(HInstance, 'MAINICON', IMAGE_ICON, 16, 16, LR_DEFAULTCOLOR) <> 0);
  WriteLn('48x48: ', LoadImageW(HInstance, 'MAINICON', IMAGE_ICON, 48, 48, LR_DEFAULTCOLOR) <> 0);
  WriteLn('Gruppe: ', FindResourceW(HInstance, 'MAINICON', MakeIntResourceW(RT_GROUP_ICON)) <> 0);
  for I := 1 to 4 do
    WriteLn('RT_ICON ', I, ': ', FindResourceW(HInstance, MakeIntResourceW(I), MakeIntResourceW(RT_ICON)) <> 0);
  R := FindResourceW(HInstance, MakeIntResourceW(1), MakeIntResourceW(RT_MANIFEST));
  P := PChar(LockResource(LoadResource(HInstance, R)));
  S := '';
  for I := 0 to 37 do
    S := S + P[I];
  WriteLn('Manifest: ', S);
  WriteLn('HInstance: ', HInstance = GetModuleHandleW(nil))
end.
{$ELSE}
begin
  WriteLn('keine Ressourcen unter wasip1')
end.
{$ENDIF}
