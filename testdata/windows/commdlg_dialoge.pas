program CommDlgDialoge;
{ Nur Windows (Etappe 61): jeder Standarddialog der Unit CommDlg mit einer
  Hook-Prozedur, die bei WM_INITDIALOG sofort IDCANCEL schickt. Erwartet:
  Rueckgabe False bzw. 0, CommDlgExtendedError = 0 und genau ein Aufruf der
  Hook-Prozedur; mit falschem lStructSize kommt CDERR_STRUCTSIZE, ohne
  dass ein Dialog erscheint. Druck- und Seitendialog brauchen einen
  Drucker: Ohne ihn ist PDERR_NODEVICES bzw. PDERR_NODEFAULTPRN ebenso
  richtig (die Groesse wurde dann angenommen). Suchen und Ersetzen sind
  nicht-modal und melden das Ende ueber die Nachricht FINDMSGSTRINGW an
  ein unsichtbares Fenster. }
uses Windows, CommDlg;

var
  Hooks: Integer;
  Owner: HWND;
  FindMsg: UINT;
  Fertig, Beendet: Boolean;
  FR: TFindReplaceW;
  FindBuf, ReplBuf: array[0..79] of WideChar;

{ Hook der modalen Dialoge (ausser dem Datei-Dialog): Wnd ist der Dialog }
function Hook(Wnd: HWND; Msg: UINT; WP: WPARAM; LP: LPARAM): UINT_PTR; stdcall;
begin
  Hook := 0;
  if Msg = WM_INITDIALOG then
  begin
    Inc(Hooks);
    PostMessageW(Wnd, WM_COMMAND, IDCANCEL, 0);
    Hook := 1
  end
end;

{ Hook des Datei-Dialogs im Explorer-Stil: Wnd ist ein Kind des Dialogs }
function OFNHook(Wnd: HWND; Msg: UINT; WP: WPARAM; LP: LPARAM): UINT_PTR; stdcall;
begin
  OFNHook := 0;
  if Msg = WM_INITDIALOG then
  begin
    Inc(Hooks);
    PostMessageW(GetParent(Wnd), WM_COMMAND, IDCANCEL, 0)
  end
end;

procedure Ergebnis(const Name: string; Ok: Boolean; Drucker: Boolean);
var
  E: DWORD;
begin
  E := CommDlgExtendedError;
  if Drucker and not Ok and ((E = PDERR_NODEVICES) or (E = PDERR_NODEFAULTPRN)) and (Hooks = 0) then
    WriteLn(Name, ': FALSE, Fehler 0, Hooks 1')     { ohne Drucker: wie abgebrochen }
  else
    WriteLn(Name, ': ', Ok, ', Fehler ', E, ', Hooks ', Hooks)
end;

procedure Falsch(const Name: string; Ok: Boolean);
var
  E: DWORD;
begin
  E := CommDlgExtendedError;
  WriteLn(Name, ' falsche Groesse: ', Ok, ', ', E = CDERR_STRUCTSIZE, ', Hooks ', Hooks)
end;

function OwnerProc(Wnd: HWND; Msg: UINT; WP: WPARAM; LP: LPARAM): LRESULT; stdcall;
begin
  OwnerProc := 0;
  if (Msg = FindMsg) and (FindMsg <> 0) then
  begin
    if PFindReplaceW(Ptr(0, LP)) = @FR then
      if (FR.Flags and FR_DIALOGTERM) <> 0 then
      begin
        Beendet := True;
        Fertig := True
      end
  end
  else if Msg = WM_TIMER then
  begin
    WriteLn('Zeitueberschreitung');
    Fertig := True
  end
  else
    OwnerProc := DefWindowProcW(Wnd, Msg, WP, LP)
end;

procedure Datei(Speichern: Boolean; Groesse: DWORD);
var
  O: TOpenFileNameW;
  Name: array[0..259] of WideChar;
  Ok: Boolean;
begin
  FillChar(O, SizeOf(O), 0);
  Name[0] := WideChar(0);
  O.lStructSize := Groesse;
  O.lpstrFilter := 'Text'#0'*.txt'#0;
  O.lpstrFile := Name;
  O.nMaxFile := 260;
  O.Flags := OFN_EXPLORER or OFN_ENABLEHOOK or OFN_HIDEREADONLY;
  O.lpfnHook := OFNHook;
  Hooks := 0;
  if Speichern then
    Ok := GetSaveFileNameW(O)
  else
    Ok := GetOpenFileNameW(O);
  if Groesse <> SizeOf(O) then
    Falsch('GetOpenFileNameW', Ok)
  else if Speichern then
    Ergebnis('GetSaveFileNameW', Ok, False)
  else
    Ergebnis('GetOpenFileNameW', Ok, False)
end;

procedure Farbe(Groesse: DWORD);
var
  C: TChooseColorW;
  Eigene: array[0..15] of COLORREF;
  Ok: Boolean;
begin
  FillChar(C, SizeOf(C), 0);
  FillChar(Eigene, SizeOf(Eigene), $FF);
  C.lStructSize := Groesse;
  C.rgbResult := $0000FF;
  C.lpCustColors := @Eigene;
  C.Flags := CC_RGBINIT or CC_ENABLEHOOK;
  C.lpfnHook := Hook;
  Hooks := 0;
  Ok := ChooseColorW(C);
  if Groesse <> SizeOf(C) then
    Falsch('ChooseColorW', Ok)
  else
    Ergebnis('ChooseColorW', Ok, False)
end;

procedure Schrift(Groesse: DWORD);
var
  F: TChooseFontW;
  LF: TLogFontW;
  Ok: Boolean;
begin
  FillChar(F, SizeOf(F), 0);
  FillChar(LF, SizeOf(LF), 0);
  LF.lfHeight := -12;
  F.lStructSize := Groesse;
  F.lpLogFont := @LF;
  F.Flags := CF_SCREENFONTS or CF_INITTOLOGFONTSTRUCT or CF_ENABLEHOOK;
  F.lpfnHook := Hook;
  Hooks := 0;
  Ok := ChooseFontW(F);
  if Groesse <> SizeOf(F) then
    Falsch('ChooseFontW', Ok)
  else
    Ergebnis('ChooseFontW', Ok, False)
end;

procedure Drucken(Groesse: DWORD);
var
  P: TPrintDlgW;
  Ok: Boolean;
begin
  FillChar(P, SizeOf(P), 0);
  P.lStructSize := Groesse;
  P.Flags := PD_ENABLEPRINTHOOK or PD_NOWARNING;
  P.nCopies := 1;
  P.lpfnPrintHook := Hook;
  Hooks := 0;
  Ok := PrintDlgW(P);
  if Groesse <> SizeOf(P) then
    Falsch('PrintDlgW', Ok)
  else
    Ergebnis('PrintDlgW', Ok, True)
end;

procedure Seite(Groesse: DWORD);
var
  S: TPageSetupDlgW;
  Ok: Boolean;
begin
  FillChar(S, SizeOf(S), 0);
  S.lStructSize := Groesse;
  S.Flags := PSD_ENABLEPAGESETUPHOOK or PSD_NOWARNING;
  S.lpfnPageSetupHook := Hook;
  Hooks := 0;
  Ok := PageSetupDlgW(S);
  if Groesse <> SizeOf(S) then
    Falsch('PageSetupDlgW', Ok)
  else
    Ergebnis('PageSetupDlgW', Ok, True)
end;

procedure Suchen(Ersetzen: Boolean; Groesse: DWORD);
var
  Dlg: HWND;
  Msg: TMsg;
begin
  FillChar(FR, SizeOf(FR), 0);
  StringToWideChar('Wort', FindBuf, 80);
  StringToWideChar('Ersatz', ReplBuf, 80);
  FR.lStructSize := Groesse;
  FR.hwndOwner := Owner;
  FR.Flags := FR_DOWN or FR_ENABLEHOOK;
  FR.lpstrFindWhat := FindBuf;
  FR.wFindWhatLen := SizeOf(FindBuf);
  FR.lpstrReplaceWith := ReplBuf;
  FR.wReplaceWithLen := SizeOf(ReplBuf);
  FR.lpfnHook := Hook;
  Hooks := 0;
  if Ersetzen then
    Dlg := ReplaceTextW(FR)
  else
    Dlg := FindTextW(FR);
  if Groesse <> SizeOf(FR) then
  begin
    if Ersetzen then
      Falsch('ReplaceTextW', Dlg <> 0)
    else
      Falsch('FindTextW', Dlg <> 0);
    Exit
  end;
  Fertig := Dlg = 0;
  Beendet := False;
  SetTimer(Owner, 1, 10000, nil);
  while not Fertig and (GetMessageW(Msg, 0, 0, 0) > 0) do
    if (Dlg = 0) or not IsDialogMessageW(Dlg, Msg) then
    begin
      TranslateMessage(Msg);
      DispatchMessageW(Msg)
    end;
  KillTimer(Owner, 1);
  if Ersetzen then
    Write('ReplaceTextW')
  else
    Write('FindTextW');
  WriteLn(': Dialog ', Dlg <> 0, ', Ende ', Beendet, ', Fehler ', CommDlgExtendedError, ', Hooks ', Hooks,
    ', Fenster ', IsWindow(Dlg))
end;

var
  WC: TWndClassW;
  Kurz: array[0..63] of WideChar;
  N: SmallInt;
begin
  FindMsg := RegisterWindowMessageW(FINDMSGSTRINGW);
  WriteLn('FINDMSGSTRINGW registriert: ', FindMsg >= $C000);
  FillChar(WC, SizeOf(WC), 0);
  WC.lpfnWndProc := OwnerProc;
  WC.hInstance := HInstance;
  WC.lpszClassName := 'CommDlgTest';
  RegisterClassW(WC);
  Owner := CreateWindowExW(0, 'CommDlgTest', 'CommDlg', WS_OVERLAPPEDWINDOW, 0, 0, 100, 100, 0, 0, HInstance, nil);

  Datei(False, SizeOf(TOpenFileNameW));
  Datei(True, SizeOf(TOpenFileNameW));
  Datei(False, SizeOf(TOpenFileNameW) - 2);
  Farbe(SizeOf(TChooseColorW));
  Farbe(SizeOf(TChooseColorW) - 2);
  Schrift(SizeOf(TChooseFontW));
  Schrift(SizeOf(TChooseFontW) - 2);
  Drucken(SizeOf(TPrintDlgW));
  Drucken(SizeOf(TPrintDlgW) - 2);
  Seite(SizeOf(TPageSetupDlgW));
  Seite(SizeOf(TPageSetupDlgW) - 2);
  Suchen(False, SizeOf(TFindReplaceW));
  Suchen(True, SizeOf(TFindReplaceW));
  Suchen(False, SizeOf(TFindReplaceW) - 2);

  { GetFileTitleW: die Endung haengt an der Einstellung des Explorers }
  N := GetFileTitleW('C:\Ordner\Datei.txt', Kurz, 64);
  WriteLn('GetFileTitleW: ', N, ' ', Copy(WideCharToString(Kurz), 1, 5));
  DestroyWindow(Owner)
end.
