program Umgebung;
{ Nur Windows (Etappe 25): Strings an eine ...W-Funktion der Windows-API mit
  StringToWideChar und zurueck mit WideCharToString; GetEnv sieht die
  Variable. }
uses Dos;

function SetEnvironmentVariableW(Name, Value: PWideChar): LongInt; stdcall;
  external 'kernel32' name 'SetEnvironmentVariableW';
function GetEnvironmentVariableW(Name, Buf: PWideChar; Size: LongInt): LongInt; stdcall;
  external 'kernel32' name 'GetEnvironmentVariableW';

var
  Name, Value, Buf: array[0..99] of WideChar;
  N: LongInt;
begin
  StringToWideChar('TPWA_TEST', Name, 100);
  StringToWideChar('Grüße € 😀', Value, 100);
  WriteLn(SetEnvironmentVariableW(Name, Value) <> 0);
  N := GetEnvironmentVariableW(Name, Buf, 100);
  WriteLn(N, ' ', WideCharToString(Buf));
  WriteLn(GetEnv('TPWA_TEST'), ' ', Length(GetEnv('TPWA_TEST')))
end.
