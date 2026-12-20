program Notepad;
{$APPTYPE GUI}
{$ICON tpwa}
{$MANIFEST tpwa}
{ TPWA-Notepad: ein Text-Editor nach dem Vorbild des alten notepad.exe,
  fuer die Ziele win32 und win64 aus demselben Quelltext (Etappen 25-28,
  38):

    pascal build -o notepad.exe demos/notepad.pas
    pascal build -target win64 -o notepad64.exe demos/notepad.pas
    notepad.exe [datei]

  Aufbau wie das alte Notepad: ein Fenster mit Menue und einem
  mehrzeiligen EDIT-Steuerelement, das den ganzen Clientbereich fuellt.
  Datei oeffnen/speichern, Schriftart und Suchen/Ersetzen ueber die
  Standarddialoge der Unit CommDlg (Etappe 61; Suchen und Ersetzen sind
  nicht-modal: die Meldeschleife gibt ihre Nachrichten mit
  IsDialogMessageW weiter, Ergebnisse kommen als Nachricht FINDMSGSTRINGW),
  Datei-I/O ueber CreateFileW/ReadFile/WriteFile (kernel32.dll), Text
  UTF-8 <-> UTF-16 ueber MultiByteToWideChar/WideCharToMultiByte (die
  Strings von TPWA sind auf 255 Byte begrenzt, deshalb Puffer im Heap).
  Die Fensterprozedur ist ein stdcall-Rueckruf, Texte an die ...W-Funktionen
  sind PWideChar-Literale bzw. Puffer. Die Windows-API kommt aus den Units
  Windows (Etappe 28) und CommDlg; das Programm deklariert keine Routinen
  oder Strukturen der API selbst.
  Symbol (tpwa.ico) und Manifest (tpwa.manifest) kommen als Ressourcen in
  die .exe (Etappe 30): Das Manifest meldet das Programm als DPI-bewusst
  und waehlt die Steuerelemente im Stil der Windows-Version; das Programm
  skaliert Schrift und Fenstergroesse nach den DPI des Bildschirms. }

uses Windows, CommDlg;

const
  { Menuebefehle und Steuerelement }
  ID_FILE_NEW = 1001;
  ID_FILE_OPEN = 1002;
  ID_FILE_SAVE = 1003;
  ID_FILE_SAVEAS = 1004;
  ID_FILE_EXIT = 1005;
  ID_EDIT_UNDO = 1011;
  ID_EDIT_CUT = 1012;
  ID_EDIT_COPY = 1013;
  ID_EDIT_PASTE = 1014;
  ID_EDIT_DELETE = 1015;
  ID_EDIT_SELECTALL = 1016;
  ID_EDIT_FIND = 1017;
  ID_EDIT_FINDNEXT = 1018;
  ID_EDIT_REPLACE = 1019;
  ID_FORMAT_WRAP = 1021;
  ID_FORMAT_FONT = 1022;
  ID_HELP_ABOUT = 1031;
  EDIT_ID = 100;

  TextFilter: PWideChar = 'Textdateien (*.txt)'#0'*.txt'#0'Alle Dateien (*.*)'#0'*.*'#0;

var
  MainWnd, EditWnd: HWND;
  Font: HFONT;
  Menu, FileMenu, EditMenu, FormatMenu, HelpMenu: HMENU;
  FileName: string;                          { UTF-8, nur fuer die Titelleiste }
  WideName: array[0..259] of WideChar;       { aktueller Dateiname als UTF-16 }
  TitleBuf: array[0..319] of WideChar;
  MsgBuf: array[0..399] of WideChar;
  Modified, WordWrap: Boolean;
  { Suchen und Ersetzen: FR muss leben, solange der Dialog offen ist }
  FindMsg: UINT;                             { Nachricht FINDMSGSTRINGW }
  FindDlg: HWND;                             { offener Dialog oder 0 }
  Replacing: Boolean;                        { FindDlg ist der Ersetzen-Dialog }
  FR: TFindReplaceW;
  FindWhat, ReplaceWith: array[0..127] of WideChar;

procedure UpdateTitle;
var
  S: string;
begin
  if Modified then
    S := '*'
  else
    S := '';
  if FileName = '' then
    S := S + 'unbenannt'
  else
    S := S + FileName;
  S := S + ' - TPWA-Notepad';
  SetWindowTextW(MainWnd, StringToWideChar(S, TitleBuf, 320))
end;

procedure ShowError(const Text: string);
begin
  MessageBoxW(MainWnd, StringToWideChar(Text, MsgBuf, 400), 'TPWA-Notepad', MB_OK or MB_ICONWARNING)
end;

{ Oeffnen-/Speichern-Dialog; bei True wird WideName uebernommen }
function ChooseFileName(Save: Boolean; Title: PWideChar): Boolean;
var
  OFN: TOpenFileNameW;
begin
  ChooseFileName := False;
  WideName[0] := WideChar(0);
  FillChar(OFN, SizeOf(OFN), 0);
  OFN.lStructSize := SizeOf(OFN);
  OFN.hwndOwner := MainWnd;
  OFN.hInstance := HInstance;
  OFN.lpstrFilter := TextFilter;
  OFN.lpstrFile := WideName;
  OFN.nMaxFile := 260;
  OFN.lpstrTitle := Title;
  OFN.lpstrDefExt := 'txt';
  if Save then
  begin
    OFN.Flags := OFN_HIDEREADONLY or OFN_OVERWRITEPROMPT;
    if not GetSaveFileNameW(OFN) then
      Exit
  end
  else
  begin
    OFN.Flags := OFN_HIDEREADONLY or OFN_PATHMUSTEXIST or OFN_FILEMUSTEXIST;
    if not GetOpenFileNameW(OFN) then
      Exit
  end;
  ChooseFileName := True
end;

{ Datei WideName als UTF-8 lesen und in das EDIT-Feld laden }
function ReadFileIntoEdit: Boolean;
var
  H: THandle;
  Done: DWORD;
  Size, Need: LongInt;
  Buf, WBuf: Pointer;
begin
  ReadFileIntoEdit := False;
  H := CreateFileW(WideName, GENERIC_READ, FILE_SHARE_READ, nil, OPEN_EXISTING, FILE_ATTRIBUTE_NORMAL, 0);
  if H = INVALID_HANDLE_VALUE then
  begin
    ShowError('Die Datei kann nicht geoeffnet werden.');
    Exit
  end;
  Size := LongInt(GetFileSize(H, nil));
  GetMem(Buf, Size + 1);
  Done := 0;
  if (Size > 0) and not ReadFile(H, Buf, Size, Done, nil) then
  begin
    CloseHandle(H);
    FreeMem(Buf, Size + 1);
    ShowError('Die Datei kann nicht gelesen werden.');
    Exit
  end;
  CloseHandle(H);
  PChar(Buf)[Size] := #0;
  Need := MultiByteToWideChar(CP_UTF8, 0, PChar(Buf), Size, nil, 0);
  GetMem(WBuf, (Need + 1) * 2);
  MultiByteToWideChar(CP_UTF8, 0, PChar(Buf), Size, PWideChar(WBuf), Need);
  PWideChar(WBuf)[Need] := WideChar(0);
  FreeMem(Buf, Size + 1);
  SendMessageW(EditWnd, WM_SETTEXT, 0, LPARAM(WBuf));
  FreeMem(WBuf, (Need + 1) * 2);
  SendMessageW(EditWnd, EM_SETMODIFY, 0, 0);
  Modified := False;
  ReadFileIntoEdit := True
end;

{ Text aus dem EDIT-Feld als UTF-8 nach WideName schreiben; Zeilenenden
  werden wie bei notepad.exe auf CRLF normalisiert }
function WriteEditToFile: Boolean;
var
  H: THandle;
  Done, BNeed: DWORD;
  Len, I, J, Extra, BufSize: LongInt;
  Buf, Buf2, WBuf: Pointer;
begin
  WriteEditToFile := False;
  Len := SendMessageW(EditWnd, WM_GETTEXTLENGTH, 0, 0);
  GetMem(WBuf, (Len + 1) * 2);
  SendMessageW(EditWnd, WM_GETTEXT, Len + 1, LPARAM(WBuf));
  PWideChar(WBuf)[Len] := WideChar(0);
  BNeed := LongWord(WideCharToMultiByte(CP_UTF8, 0, PWideChar(WBuf), Len, nil, 0, nil, nil));
  GetMem(Buf, BNeed + 1);
  BufSize := BNeed + 1;
  WideCharToMultiByte(CP_UTF8, 0, PWideChar(WBuf), Len, PChar(Buf), LongInt(BNeed), nil, nil);
  FreeMem(WBuf, (Len + 1) * 2);
  { einsame LF zu CRLF ergaenzen }
  Extra := 0;
  for I := 0 to BNeed - 1 do
    if (PChar(Buf)[I] = #10) and ((I = 0) or (PChar(Buf)[I - 1] <> #13)) then
      Inc(Extra);
  if Extra > 0 then
  begin
    GetMem(Buf2, BNeed + Extra);
    J := 0;
    for I := 0 to BNeed - 1 do
    begin
      if (PChar(Buf)[I] = #10) and ((I = 0) or (PChar(Buf)[I - 1] <> #13)) then
      begin
        PChar(Buf2)[J] := #13;
        Inc(J)
      end;
      PChar(Buf2)[J] := PChar(Buf)[I];
      Inc(J)
    end;
    FreeMem(Buf, BufSize);
    Buf := Buf2;
    BufSize := BNeed + Extra;
    BNeed := BNeed + Extra
  end;
  H := CreateFileW(WideName, GENERIC_WRITE, 0, nil, CREATE_ALWAYS, FILE_ATTRIBUTE_NORMAL, 0);
  if H = INVALID_HANDLE_VALUE then
  begin
    FreeMem(Buf, BufSize);
    ShowError('Die Datei kann nicht gespeichert werden.');
    Exit
  end;
  Done := 0;
  if (BNeed > 0) and not WriteFile(H, Buf, BNeed, Done, nil) then
  begin
    CloseHandle(H);
    FreeMem(Buf, BufSize);
    ShowError('Die Datei kann nicht geschrieben werden.');
    Exit
  end;
  CloseHandle(H);
  FreeMem(Buf, BufSize);
  SendMessageW(EditWnd, EM_SETMODIFY, 0, 0);
  Modified := False;
  WriteEditToFile := True
end;

function CmdSaveAs: Boolean;
begin
  CmdSaveAs := False;
  if not ChooseFileName(True, 'Speichern unter') then
    Exit;
  if not WriteEditToFile then
    Exit;
  FileName := WideCharToString(WideName);
  UpdateTitle;
  CmdSaveAs := True
end;

{ Speichern unter dem aktuellen Namen bzw. unter neuem Namen }
function SaveCurrent: Boolean;
var
  Ok: Boolean;
begin
  if FileName = '' then
    Ok := CmdSaveAs
  else
  begin
    Ok := WriteEditToFile;
    if Ok then
      UpdateTitle
  end;
  SaveCurrent := Ok
end;

{ Vor dem Verwerfen von Aenderungen nachfragen; das Edit-Flag EM_GETMODIFY
  ist die zuverlaessige Quelle (EN_CHANGE feuert nicht bei jedem WM_SETTEXT) }
function ConfirmSave: Boolean;
var
  R: LongInt;
  S: string;
begin
  ConfirmSave := True;
  if not Modified and (SendMessageW(EditWnd, EM_GETMODIFY, 0, 0) = 0) then
    Exit;
  if FileName = '' then
    S := 'unbenannt'
  else
    S := FileName;
  S := 'Soll die Datei "' + S + '" gespeichert werden?';
  R := MessageBoxW(MainWnd, StringToWideChar(S, MsgBuf, 400), 'TPWA-Notepad',
    MB_YESNOCANCEL or MB_ICONWARNING);
  case R of
    IDYES: ConfirmSave := SaveCurrent;
    IDNO: ConfirmSave := True
  else
    ConfirmSave := False
  end
end;

procedure CmdNew;
begin
  if not ConfirmSave then
    Exit;
  SendMessageW(EditWnd, WM_CLEAR, 0, 0);
  SendMessageW(EditWnd, EM_SETMODIFY, 0, 0);
  Modified := False;
  FileName := '';
  UpdateTitle
end;

procedure CmdOpen;
begin
  if not ConfirmSave then
    Exit;
  if not ChooseFileName(False, 'Datei oeffnen') then
    Exit;
  if ReadFileIntoEdit then
  begin
    FileName := WideCharToString(WideName);
    UpdateTitle
  end
end;

procedure CmdSave;
begin
  SaveCurrent
end;

procedure CmdExit;
begin
  SendMessageW(MainWnd, WM_CLOSE, 0, 0)
end;

{ Zeilenumbruch im EDIT-Feld umschalten: ohne WS_HSCROLL bricht es um }
procedure ToggleWrap;
var
  Style, Flags: LongInt;
begin
  WordWrap := not WordWrap;
  Style := GetWindowLongW(EditWnd, GWL_STYLE);
  if WordWrap then
    Style := Style and not WS_HSCROLL
  else
    Style := Style or WS_HSCROLL;
  SetWindowLongW(EditWnd, GWL_STYLE, Style);
  SetWindowPos(EditWnd, 0, 0, 0, 0, 0, SWP_NOMOVE or SWP_NOSIZE or SWP_NOZORDER or SWP_FRAMECHANGED);
  InvalidateRect(EditWnd, nil, True);
  if WordWrap then
    Flags := MF_BYCOMMAND or MF_CHECKED
  else
    Flags := MF_BYCOMMAND or MF_UNCHECKED;
  CheckMenuItem(FormatMenu, ID_FORMAT_WRAP, Flags)
end;

{ Schriftart ueber ChooseFontW aendern }
procedure ChooseEditorFont;
var
  CF: TChooseFontW;
  LF: TLogFontW;
  NewFont: HFONT;
begin
  GetObjectW(Font, SizeOf(LF), @LF);
  FillChar(CF, SizeOf(CF), 0);
  CF.lStructSize := SizeOf(CF);
  CF.hwndOwner := MainWnd;
  CF.lpLogFont := @LF;
  CF.Flags := CF_SCREENFONTS or CF_INITTOLOGFONTSTRUCT;
  if not ChooseFontW(CF) then
    Exit;
  NewFont := CreateFontIndirectW(LF);
  if NewFont = 0 then
    Exit;
  SendMessageW(EditWnd, WM_SETFONT, NewFont, 1);
  DeleteObject(Font);
  Font := NewFont
end;

{ ---------------------------------------------------- Suchen/Ersetzen }

{ Grossbuchstabe fuer den Vergleich ohne Gross-/Kleinschreibung (ASCII und
  Latin-1, genug fuer die Demo) }
function UpCaseW(C: WideChar): WideChar;
var
  N: Word;
begin
  N := Ord(C);
  if (N >= Ord('a')) and (N <= Ord('z')) or (N >= $E0) and (N <= $FE) and (N <> $F7) then
    N := N - 32;
  UpCaseW := WideChar(N)
end;

function SameW(A, B: WideChar; MatchCase: Boolean): Boolean;
begin
  if MatchCase then
    SameW := A = B
  else
    SameW := UpCaseW(A) = UpCaseW(B)
end;

function WideLen(P: PWideChar): LongInt;
var
  N: LongInt;
begin
  N := 0;
  while P[N] <> WideChar(0) do
    Inc(N);
  WideLen := N
end;

{ Text des EDIT-Felds als UTF-16 im Heap (Len + 1 Zeichen mit #0) }
function GetEditText(var Len: LongInt): PWideChar;
var
  P: PWideChar;
begin
  Len := SendMessageW(EditWnd, WM_GETTEXTLENGTH, 0, 0);
  GetMem(P, (Len + 1) * 2);
  SendMessageW(EditWnd, WM_GETTEXT, Len + 1, LPARAM(P));
  P[Len] := WideChar(0);
  GetEditText := P
end;

{ Steht FindWhat im Text an der Stelle At? }
function MatchAt(Text: PWideChar; Len, At, N: LongInt; MatchCase: Boolean): Boolean;
var
  J: LongInt;
begin
  MatchAt := False;
  if (At < 0) or (At + N > Len) then
    Exit;
  J := 0;
  while (J < N) and SameW(Text[At + J], FindWhat[J], MatchCase) do
    Inc(J);
  MatchAt := J = N
end;

{ FindWhat ab der Auswahl suchen (Down: hinter ihr, sonst davor) und
  markieren; Quiet: ohne Meldung, wenn nichts mehr kommt }
function FindNext(Down, Quiet: Boolean): Boolean;
var
  Text: PWideChar;
  Len, N, I: LongInt;
  SelStart, SelEnd: DWORD;
  MatchCase, Hit: Boolean;
  Owner: HWND;
begin
  FindNext := False;
  N := WideLen(FindWhat);
  if N = 0 then
    Exit;
  MatchCase := (FR.Flags and FR_MATCHCASE) <> 0;
  Text := GetEditText(Len);
  SelStart := 0;
  SelEnd := 0;
  SendMessageW(EditWnd, EM_GETSEL, WPARAM(@SelStart), LPARAM(@SelEnd));
  if Down then
    I := SelEnd
  else
  begin
    I := LongInt(SelStart) - 1;
    if I > Len - N then
      I := Len - N
  end;
  Hit := False;
  while not Hit and (I >= 0) and (I <= Len - N) do
    if MatchAt(Text, Len, I, N, MatchCase) then
      Hit := True
    else if Down then
      Inc(I)
    else
      Dec(I);
  FreeMem(Text, (Len + 1) * 2);
  if Hit then
  begin
    SendMessageW(EditWnd, EM_SETSEL, I, I + N);
    SendMessageW(EditWnd, EM_SCROLLCARET, 0, 0);
    FindNext := True
  end
  else if not Quiet then
  begin
    Owner := FindDlg;
    if Owner = 0 then
      Owner := MainWnd;
    StringToWideChar('"' + WideCharToString(FindWhat) + '" wurde nicht gefunden.', MsgBuf, 400);
    MessageBoxW(Owner, MsgBuf, 'TPWA-Notepad', MB_OK or MB_ICONINFORMATION)
  end
end;

{ Ist die Auswahl genau FindWhat? }
function SelectionMatches: Boolean;
var
  Text: PWideChar;
  Len: LongInt;
  SelStart, SelEnd: DWORD;
begin
  SelStart := 0;
  SelEnd := 0;
  SendMessageW(EditWnd, EM_GETSEL, WPARAM(@SelStart), LPARAM(@SelEnd));
  Text := GetEditText(Len);
  SelectionMatches := (LongInt(SelEnd - SelStart) = WideLen(FindWhat)) and
    MatchAt(Text, Len, SelStart, WideLen(FindWhat), (FR.Flags and FR_MATCHCASE) <> 0);
  FreeMem(Text, (Len + 1) * 2)
end;

{ Ersetzen: die passende Auswahl ersetzen, dann weitersuchen }
procedure ReplaceOnce;
begin
  if SelectionMatches then
    SendMessageW(EditWnd, EM_REPLACESEL, 1, LPARAM(@ReplaceWith));
  FindNext(True, False)
end;

{ Alle ersetzen: vom Anfang an; die Suche geht hinter dem Eingesetzten
  weiter, also auch dann zu Ende, wenn der Ersatz den Suchtext enthaelt }
procedure ReplaceAll;
var
  Count: LongInt;
  S: string;
begin
  Count := 0;
  SendMessageW(EditWnd, EM_SETSEL, 0, 0);
  while FindNext(True, True) do
  begin
    SendMessageW(EditWnd, EM_REPLACESEL, 1, LPARAM(@ReplaceWith));
    Inc(Count)
  end;
  Str(Count, S);
  StringToWideChar(S + ' Stelle(n) ersetzt.', MsgBuf, 400);
  MessageBoxW(FindDlg, MsgBuf, 'TPWA-Notepad', MB_OK or MB_ICONINFORMATION)
end;

{ Suchen- bzw. Ersetzen-Dialog oeffnen; ein offener bekommt den Fokus }
procedure ShowFindDialog(Replace: Boolean);
var
  Keep: DWORD;
begin
  if FindDlg <> 0 then
  begin
    SetFocus(FindDlg);
    Exit
  end;
  Keep := FR.Flags and (FR_MATCHCASE or FR_DOWN);
  FillChar(FR, SizeOf(FR), 0);
  FR.lStructSize := SizeOf(FR);
  FR.hwndOwner := MainWnd;
  FR.Flags := Keep or FR_HIDEWHOLEWORD;
  FR.lpstrFindWhat := FindWhat;
  FR.wFindWhatLen := SizeOf(FindWhat);
  FR.lpstrReplaceWith := ReplaceWith;
  FR.wReplaceWithLen := SizeOf(ReplaceWith);
  Replacing := Replace;
  if Replace then
    FindDlg := ReplaceTextW(FR)
  else
    FindDlg := FindTextW(FR)
end;

{ F3: weitersuchen, ohne Suchtext den Dialog oeffnen }
procedure CmdFindNext;
begin
  if FindWhat[0] = WideChar(0) then
    ShowFindDialog(False)
  else
    FindNext(Replacing or ((FR.Flags and FR_DOWN) <> 0), False)
end;

{ Nachricht FINDMSGSTRINGW vom Suchen- bzw. Ersetzen-Dialog }
procedure HandleFindMsg;
begin
  if (FR.Flags and FR_DIALOGTERM) <> 0 then
    FindDlg := 0
  else if (FR.Flags and FR_REPLACEALL) <> 0 then
    ReplaceAll
  else if (FR.Flags and FR_REPLACE) <> 0 then
    ReplaceOnce
  else if (FR.Flags and FR_FINDNEXT) <> 0 then
    FindNext(Replacing or ((FR.Flags and FR_DOWN) <> 0), False)
end;

{ Menueeintraege beim Oeffnen des Menues grau/aktiv schalten }
procedure UpdateMenuState(Popup: HMENU);
var
  Sel: LongInt;
begin
  if Popup <> EditMenu then
    Exit;
  if SendMessageW(EditWnd, EM_CANUNDO, 0, 0) <> 0 then
    EnableMenuItem(EditMenu, ID_EDIT_UNDO, MF_BYCOMMAND or MF_ENABLED)
  else
    EnableMenuItem(EditMenu, ID_EDIT_UNDO, MF_BYCOMMAND or MF_GRAYED);
  Sel := SendMessageW(EditWnd, EM_GETSEL, 0, 0);
  if HiWord(Sel) > LoWord(Sel) then
  begin
    EnableMenuItem(EditMenu, ID_EDIT_CUT, MF_BYCOMMAND or MF_ENABLED);
    EnableMenuItem(EditMenu, ID_EDIT_COPY, MF_BYCOMMAND or MF_ENABLED);
    EnableMenuItem(EditMenu, ID_EDIT_DELETE, MF_BYCOMMAND or MF_ENABLED)
  end
  else
  begin
    EnableMenuItem(EditMenu, ID_EDIT_CUT, MF_BYCOMMAND or MF_GRAYED);
    EnableMenuItem(EditMenu, ID_EDIT_COPY, MF_BYCOMMAND or MF_GRAYED);
    EnableMenuItem(EditMenu, ID_EDIT_DELETE, MF_BYCOMMAND or MF_GRAYED)
  end;
  if IsClipboardFormatAvailable(CF_TEXT) then
    EnableMenuItem(EditMenu, ID_EDIT_PASTE, MF_BYCOMMAND or MF_ENABLED)
  else
    EnableMenuItem(EditMenu, ID_EDIT_PASTE, MF_BYCOMMAND or MF_GRAYED)
end;

var
  DpiX, DpiY: LongInt;                        { Bildpunkte je Zoll, 96 = 100 % }

{ DPI des Bildschirms lesen (ohne dpiAware im Manifest meldet Windows 96) }
procedure ReadDpi;
var
  DC: HDC;
begin
  DC := GetDC(0);
  DpiX := GetDeviceCaps(DC, LOGPIXELSX);
  DpiY := GetDeviceCaps(DC, LOGPIXELSY);
  ReleaseDC(0, DC);
  if DpiX <= 0 then
    DpiX := 96;
  if DpiY <= 0 then
    DpiY := 96
end;

{ Pixelwerte fuer 96 DPI auf die tatsaechlichen DPI umrechnen }
function ScaleX(V: LongInt): LongInt;
begin
  ScaleX := MulDiv(V, DpiX, 96)
end;

function ScaleY(V: LongInt): LongInt;
begin
  ScaleY := MulDiv(V, DpiY, 96)
end;

procedure BuildMenu;
begin
  Menu := CreateMenu;
  FileMenu := CreatePopupMenu;
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_NEW, '&Neu'#9'Strg+N');
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_OPEN, '&Oeffnen ...'#9'Strg+O');
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_SAVE, '&Speichern'#9'Strg+S');
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_SAVEAS, 'Speichern &unter ...');
  AppendMenuW(FileMenu, MF_SEPARATOR, 0, nil);
  AppendMenuW(FileMenu, MF_STRING, ID_FILE_EXIT, '&Beenden'#9'Alt+F4');
  AppendMenuW(Menu, MF_POPUP, FileMenu, '&Datei');
  EditMenu := CreatePopupMenu;
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_UNDO, '&Rueckgaengig'#9'Strg+Z');
  AppendMenuW(EditMenu, MF_SEPARATOR, 0, nil);
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_CUT, 'Aussch&neiden'#9'Strg+X');
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_COPY, '&Kopieren'#9'Strg+C');
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_PASTE, '&Einfuegen'#9'Strg+V');
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_DELETE, '&Loeschen'#9'Entf');
  AppendMenuW(EditMenu, MF_SEPARATOR, 0, nil);
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_SELECTALL, '&Alles auswaehlen'#9'Strg+A');
  AppendMenuW(EditMenu, MF_SEPARATOR, 0, nil);
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_FIND, '&Suchen ...'#9'Strg+F');
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_FINDNEXT, '&Weitersuchen'#9'F3');
  AppendMenuW(EditMenu, MF_STRING, ID_EDIT_REPLACE, 'E&rsetzen ...'#9'Strg+H');
  AppendMenuW(Menu, MF_POPUP, EditMenu, '&Bearbeiten');
  FormatMenu := CreatePopupMenu;
  AppendMenuW(FormatMenu, MF_STRING, ID_FORMAT_WRAP, '&Zeilenumbruch');
  AppendMenuW(FormatMenu, MF_STRING, ID_FORMAT_FONT, 'Schrift&art ...');
  AppendMenuW(Menu, MF_POPUP, FormatMenu, 'F&ormat');
  HelpMenu := CreatePopupMenu;
  AppendMenuW(HelpMenu, MF_STRING, ID_HELP_ABOUT, '&Info ueber TPWA-Notepad');
  AppendMenuW(Menu, MF_POPUP, HelpMenu, '&Hilfe');
  SetMenu(MainWnd, Menu);
  DrawMenuBar(MainWnd)
end;

function WindowProc(Wnd: HWND; Msg: UINT; WParam: WPARAM; LParam: LPARAM): LRESULT; stdcall;
begin
  WindowProc := 0;
  if (Msg = FindMsg) and (FindMsg <> 0) then
  begin
    HandleFindMsg;
    Exit
  end;
  case Msg of
    WM_CREATE:
      begin
        EditWnd := CreateWindowExW(WS_EX_CLIENTEDGE, 'Edit', nil,
          WS_CHILD or WS_VISIBLE or WS_VSCROLL or WS_HSCROLL or
          ES_MULTILINE or ES_AUTOVSCROLL or ES_AUTOHSCROLL or ES_WANTRETURN or ES_NOHIDESEL,
          0, 0, 0, 0, Wnd, EDIT_ID, HInstance, nil);
        SendMessageW(EditWnd, WM_SETFONT, Font, 1)
      end;
    WM_SIZE:
      if EditWnd <> 0 then
        MoveWindow(EditWnd, 0, 0, LoWord(LParam), HiWord(LParam), True);
    WM_SETFOCUS:
      if EditWnd <> 0 then
        SetFocus(EditWnd);
    WM_INITMENUPOPUP:
      UpdateMenuState(WParam);
    WM_COMMAND:
      if LParam = EditWnd then
      begin
        if HiWord(WParam) = EN_CHANGE then
        begin
          Modified := True;
          UpdateTitle
        end
      end
      else
        case LoWord(WParam) of
          ID_FILE_NEW: CmdNew;
          ID_FILE_OPEN: CmdOpen;
          ID_FILE_SAVE: CmdSave;
          ID_FILE_SAVEAS: CmdSaveAs;
          ID_FILE_EXIT: CmdExit;
          ID_EDIT_UNDO: SendMessageW(EditWnd, WM_UNDO, 0, 0);
          ID_EDIT_CUT: SendMessageW(EditWnd, WM_CUT, 0, 0);
          ID_EDIT_COPY: SendMessageW(EditWnd, WM_COPY, 0, 0);
          ID_EDIT_PASTE: SendMessageW(EditWnd, WM_PASTE, 0, 0);
          ID_EDIT_DELETE: SendMessageW(EditWnd, WM_CLEAR, 0, 0);
          ID_EDIT_SELECTALL: SendMessageW(EditWnd, EM_SETSEL, 0, -1);
          ID_EDIT_FIND: ShowFindDialog(False);
          ID_EDIT_FINDNEXT: CmdFindNext;
          ID_EDIT_REPLACE: ShowFindDialog(True);
          ID_FORMAT_WRAP: ToggleWrap;
          ID_FORMAT_FONT: ChooseEditorFont;
          ID_HELP_ABOUT:
            MessageBoxW(MainWnd,
              'TPWA-Notepad'#13#10#13#10'Text-Editor in Turbo Pascal,'#13#10
              + 'uebersetzt mit TPWA fuer das Ziel '
              {$IFDEF WIN64} + 'win64.' {$ELSE} + 'win32.' {$ENDIF},
              'Info ueber TPWA-Notepad', MB_OK or MB_ICONINFORMATION)
        end;
    WM_CLOSE:
      if ConfirmSave then
        DestroyWindow(Wnd);
    WM_DESTROY:
      PostQuitMessage(0)
  else
    WindowProc := DefWindowProcW(Wnd, Msg, WParam, LParam)
  end
end;

var
  WC: TWndClassW;
  Msg: TMsg;
  ClassName, Title: array[0..31] of WideChar;
begin
  FindMsg := RegisterWindowMessageW(FINDMSGSTRINGW);
  FR.Flags := FR_DOWN;
  ReadDpi;
  Font := CreateFontW(ScaleY(-12), 0, 0, 0, FW_NORMAL, 0, 0, 0, DEFAULT_CHARSET,
    0, 0, 0, 0, 'Consolas');
  FillChar(WC, SizeOf(WC), 0);
  WC.lpfnWndProc := WindowProc;
  WC.hInstance := HInstance;
  WC.hIcon := LoadIconW(HInstance, 'MAINICON');
  WC.hCursor := LoadCursorW(0, MakeIntResourceW(IDC_ARROW));
  WC.hbrBackground := COLOR_WINDOW + 1;
  WC.lpszClassName := StringToWideChar('TPWA-Notepad', ClassName, 32);
  if RegisterClassW(WC) = 0 then
    Halt(1);
  MainWnd := CreateWindowExW(0, ClassName, StringToWideChar('TPWA-Notepad', Title, 32),
    WS_OVERLAPPEDWINDOW, CW_USEDEFAULT, CW_USEDEFAULT, ScaleX(640), ScaleY(480), 0, 0, HInstance, nil);
  if MainWnd = 0 then
    Halt(2);
  BuildMenu;
  WordWrap := False;
  Modified := False;
  FileName := '';
  UpdateTitle;
  ShowWindow(MainWnd, SW_SHOWNORMAL);
  UpdateWindow(MainWnd);
  { Datei aus der Kommandozeile oeffnen, wie notepad.exe }
  if ParamCount >= 1 then
  begin
    StringToWideChar(ParamStr(1), WideName, 260);
    if ReadFileIntoEdit then
    begin
      FileName := WideCharToString(WideName);
      UpdateTitle
    end
  end;
  { Meldeschleife; Nachrichten des Suchen-Dialogs gehen an ihn, Strg+Taste
    und F3 wie die Menuebefehle }
  while GetMessageW(Msg, 0, 0, 0) > 0 do
  begin
    if (FindDlg <> 0) and IsDialogMessageW(FindDlg, Msg) then
      Continue;
    if (Msg.message = WM_KEYDOWN) and (Msg.wParam = VK_F3) and
      ((Msg.hwnd = MainWnd) or (Msg.hwnd = EditWnd)) then
      CmdFindNext
    else if (Msg.message = WM_KEYDOWN) and ((GetKeyState(VK_CONTROL) and $8000) <> 0) and
      ((Msg.hwnd = MainWnd) or (Msg.hwnd = EditWnd)) then
    begin
      case Msg.wParam of
        Ord('N'): CmdNew;
        Ord('O'): CmdOpen;
        Ord('S'): CmdSave;
        Ord('Z'): SendMessageW(EditWnd, WM_UNDO, 0, 0);
        Ord('X'): SendMessageW(EditWnd, WM_CUT, 0, 0);
        Ord('C'): SendMessageW(EditWnd, WM_COPY, 0, 0);
        Ord('V'): SendMessageW(EditWnd, WM_PASTE, 0, 0);
        Ord('A'): SendMessageW(EditWnd, EM_SETSEL, 0, -1);
        Ord('F'): ShowFindDialog(False);
        Ord('H'): ShowFindDialog(True)
      else
        begin
          TranslateMessage(Msg);
          DispatchMessageW(Msg)
        end
      end
    end
    else
    begin
      TranslateMessage(Msg);
      DispatchMessageW(Msg)
    end
  end
end.
