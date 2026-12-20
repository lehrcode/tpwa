program LangNamen;
{ Nur Windows (Etappe 59): ein Dateiname mit 200 Zeichen ausserhalb von
  ASCII (400 Byte UTF-8, unter Windows erlaubt, unter Linux nicht). Er
  liegt in einem eigenen Verzeichnis unter TEMP (NTFS; das Verzeichnis
  des Tests kann unter WSL auf ext4 liegen) und wird mit CreateFileW
  angelegt (mit FILE_FLAG_DELETE_ON_CLOSE, Assign geht nur bis 255 Byte).
  WinDos.FindFirst liefert ihn vollstaendig, Dos.FindFirst ueberspringt
  ihn und findet nur die kurze Datei daneben. }
uses Windows, Dos, WinDos, Strings;
const
  FILE_FLAG_DELETE_ON_CLOSE = $04000000;
  FILE_SHARE_DELETE = $00000004;
var
  T: array[0..fsPathName] of Char;
  W: array[0..200] of WideChar;
  H: THandle;
  I: Integer;
  R: TSearchRec;
  D: SearchRec;
  F: Text;
  Gleich: Boolean;
begin
  StrCopy(T, GetEnvVar('TEMP'));
  StrCat(T, '\tpwa-langnamen');
  CreateDir(T);
  SetCurDir(T);
  WriteLn('SetCurDir: ', DosError);
  for I := 0 to 199 do
    W[I] := #$E4;   { ä }
  W[200] := #0;
  H := CreateFileW(W, GENERIC_WRITE, FILE_SHARE_READ or FILE_SHARE_WRITE or FILE_SHARE_DELETE, nil,
    CREATE_ALWAYS, FILE_ATTRIBUTE_NORMAL or FILE_FLAG_DELETE_ON_CLOSE, 0);
  WriteLn('CreateFileW: ', H <> INVALID_HANDLE_VALUE);
  Assign(F, 'kurz.txt');
  Rewrite(F);
  Close(F);
  WinDos.FindFirst('*', faAnyFile, R);
  while WinDos.DosError = 0 do
  begin
    if StrLen(R.Name) > 255 then
    begin
      Gleich := True;
      for I := 0 to 199 do
        if (R.Name[2 * I] <> #$C3) or (R.Name[2 * I + 1] <> #$A4) then
          Gleich := False;
      WriteLn('WinDos: ', StrLen(R.Name), ' Byte, ', Gleich)
    end
    else
      WriteLn('WinDos: ', R.Name);
    WinDos.FindNext(R)
  end;
  Dos.FindFirst('*', AnyFile, D);
  while Dos.DosError = 0 do
  begin
    WriteLn('Dos: ', D.Name);
    Dos.FindNext(D)
  end;
  CloseHandle(H);
  Erase(F);
  SetCurDir('..');
  RemoveDir('tpwa-langnamen');
  WriteLn('RemoveDir: ', DosError)
end.
