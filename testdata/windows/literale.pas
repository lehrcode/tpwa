program Literale;
{ Nur Windows (Etappe 27): PWideChar-Literale direkt an ...W-Funktionen,
  LongWord-Flags ab $80000000 ohne Umweg. }
uses Dos, WideStrUtils;

const
  GENERIC_READ = $80000000;
  GENERIC_WRITE = $40000000;
  CREATE_ALWAYS = 2;
  OPEN_EXISTING = 3;
  INVALID_HANDLE_VALUE = $FFFFFFFF;

function SetEnvironmentVariableW(Name, Value: PWideChar): LongWord; stdcall;
  external 'kernel32' name 'SetEnvironmentVariableW';
function GetEnvironmentVariableW(Name, Buf: PWideChar; Size: LongWord): LongWord; stdcall;
  external 'kernel32' name 'GetEnvironmentVariableW';
function CreateFileW(Name: PWideChar; Access, Share: LongWord; Security: Pointer;
  Disposition, Flags: LongWord; Template: LongWord): LongWord; stdcall;
  external 'kernel32' name 'CreateFileW';
function WriteFile(Handle: LongWord; Buf: Pointer; Len: LongWord; var Done: LongWord;
  Overlapped: Pointer): LongWord; stdcall; external 'kernel32' name 'WriteFile';
function CloseHandle(Handle: LongWord): LongWord; stdcall; external 'kernel32' name 'CloseHandle';
function GetFileAttributesW(Name: PWideChar): LongWord; stdcall; external 'kernel32' name 'GetFileAttributesW';

var
  Buf: array[0..99] of WideChar;
  H, N, Done: LongWord;
  Daten: array[0..2] of Char = 'abc';
  F: file of Byte;
begin
  WriteLn(SetEnvironmentVariableW('TPWA_LITERAL', 'Grüße 😀') <> 0);
  N := GetEnvironmentVariableW('TPWA_LITERAL', Buf, 100);
  WriteLn(N, ' ', Buf, ' ', GetEnv('TPWA_LITERAL'));
  H := CreateFileW('datei.bin', GENERIC_READ or GENERIC_WRITE, 0, nil, CREATE_ALWAYS, $80, 0);
  WriteLn(H <> INVALID_HANDLE_VALUE, ' ', GENERIC_READ or GENERIC_WRITE, ' ', LongWord(GENERIC_READ or GENERIC_WRITE));
  WriteLn(WriteFile(H, @Daten, 3, Done, nil) <> 0, ' ', Done);
  CloseHandle(H);
  H := CreateFileW('fehlt.bin', GENERIC_READ, 0, nil, OPEN_EXISTING, $80, 0);
  WriteLn(H = INVALID_HANDLE_VALUE, ' ', H, ' ', GetFileAttributesW('fehlt.bin') = $FFFFFFFF);
  Assign(F, 'datei.bin');
  Reset(F);
  WriteLn(FileSize(F));
  Close(F)
end.
