program RueckrufNeun;
{ Nur Windows (Etappe 38): Rückruf mit neun Argumenten. CopyFileExW ruft
  die Fortschrittsroutine mit vier 64-Bit-Werten (LARGE_INTEGER), zwei
  DWORD, zwei Handles und einem Zeiger auf; unter win64 kommen die
  Argumente ab dem fünften über den Stapel. }
uses Windows;

function CopyFileExW(Src, Dst: PWideChar; Progress, Data, Cancel: Pointer; Flags: DWORD): BOOL; stdcall;
  external 'kernel32.dll' name 'CopyFileExW';
function DeleteFileW(Name: PWideChar): BOOL; stdcall; external 'kernel32.dll' name 'DeleteFileW';

var
  Aufrufe, ErsterGrund, LetzterGrund, Strom: DWORD;
  Gesamt, Kopiert, StromGroesse, StromKopiert: Int64;
  DatenOk, HandlesOk: Boolean;

function Fortschritt(Total, Transferred, StreamSize, StreamTransferred: Int64;
  StreamNumber, Reason: DWORD; SrcFile, DstFile: THandle; Data: Pointer): DWORD; stdcall;
begin
  Inc(Aufrufe);
  if Aufrufe = 1 then
    ErsterGrund := Reason;
  LetzterGrund := Reason;
  Gesamt := Total;
  Kopiert := Transferred;
  StromGroesse := StreamSize;
  StromKopiert := StreamTransferred;
  Strom := StreamNumber;
  DatenOk := Data = Pointer($12345678);
  HandlesOk := (SrcFile <> 0) and (DstFile <> 0) and (SrcFile <> DstFile);
  Fortschritt := 0   { PROGRESS_CONTINUE }
end;

var
  F: file of Byte;
  B: Byte;
  I: Integer;
begin
  Assign(F, 'quelle.tmp');
  Rewrite(F);
  for I := 1 to 3000 do
  begin
    B := I mod 256;
    Write(F, B)
  end;
  Close(F);
  WriteLn('kopiert: ', CopyFileExW('quelle.tmp', 'ziel.tmp', @Fortschritt, Pointer($12345678), nil, 0));
  WriteLn('Aufrufe > 0: ', Aufrufe > 0);
  WriteLn('erster Grund: ', ErsterGrund, ', letzter: ', LetzterGrund);
  WriteLn('gesamt ', Gesamt, ', kopiert ', Kopiert);
  WriteLn('Strom ', Strom, ': ', StromGroesse, ', kopiert ', StromKopiert);
  WriteLn('Daten: ', DatenOk, ', Handles: ', HandlesOk);
  Assign(F, 'ziel.tmp');
  Reset(F);
  WriteLn('Größe der Kopie: ', FileSize(F));
  Close(F);
  DeleteFileW('quelle.tmp');
  DeleteFileW('ziel.tmp')
end.
