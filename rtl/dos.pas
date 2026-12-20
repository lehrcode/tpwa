{ Unit Dos von TPWA (docs/etappen.md, Etappen 7 und 15).

  Datum und Uhrzeit kommen aus der Uhr des Ziels (System._Clock) und gelten
  in Ortszeit: Den Versatz zu UTC liest die Unit beim Start aus der
  Umgebungsvariable UTC_OFFSET_MIN (Minuten oestlich von UTC; pascal
  run setzt sie). Fehlt sie, gilt UTC. Der Versatz bleibt
  fuer den ganzen Lauf gleich.

  Dateiattribute: Nur Directory und Hidden (Name beginnt mit einem Punkt)
  haben eine Wirkung; ReadOnly, SysFile, VolumeID und Archive werden nie
  gemeldet und beim Suchen ignoriert. Pfade sind wie in der System-Unit
  relativ zum aktuellen Verzeichnis innerhalb der Wurzel; "\" gilt als "/".
  PathStr usw. und SearchRec.Name haben 255 Bytes statt der TP-Laengen. }
unit Dos;

interface

const
  { Dateiattribute }
  ReadOnly = $01;
  Hidden = $02;
  SysFile = $04;
  VolumeID = $08;
  Directory = $10;
  Archive = $20;
  AnyFile = $3F;

  { Dateimodi in FileRec.Mode und TextRec.Mode }
  fmClosed = _fmClosed;
  fmInput = _fmInput;
  fmOutput = _fmOutput;
  fmInOut = _fmInOut;

type
  { Die Laufzeit-Records der Dateien (Etappe 22a), fuer TextRec(F).Mode und
    aehnliche Zugriffe. Anders als in TP ist Name ein string, und es gibt
    keine Zeiger auf Treiberroutinen (OpenFunc usw.) und kein UserData. }
  TextBuf = _TTextBuf;
  FileRec = _TFileRec;
  TextRec = _TTextRec;

  PathStr = string;
  DirStr = string;
  NameStr = string;
  ExtStr = string;

  DateTime = record
    Year, Month, Day, Hour, Min, Sec: Word
  end;

  SearchRec = record
    Fill: array[1..21] of Byte;   { intern: Zeiger auf den Suchzustand }
    Attr: Byte;
    Time: LongInt;
    Size: LongInt;
    Name: string
  end;

var
  DosError: Integer;   { 0, 2 Datei fehlt, 3 Pfad fehlt, 6 nicht geoeffnet, 18 keine weiteren Dateien }

procedure GetDate(var Year, Month, Day, DayOfWeek: Word);
procedure GetTime(var Hour, Minute, Second, Sec100: Word);
procedure GetFAttr(var F; var Attr: Word);
procedure GetFTime(var F; var Time: LongInt);
procedure FindFirst(Path: PathStr; Attr: Word; var S: SearchRec);
procedure FindNext(var S: SearchRec);
function FExpand(Path: PathStr): PathStr;
procedure FSplit(Path: PathStr; var Dir: DirStr; var Name: NameStr; var Ext: ExtStr);
function FSearch(Path: PathStr; DirList: string): PathStr;
function GetEnv(EnvVar: string): string;
function EnvCount: Integer;
function EnvStr(Index: Integer): string;
function DosVersion: Word;
function DiskFree(Drive: Byte): Int64;
function DiskSize(Drive: Byte): Int64;
procedure Exec(Path: PathStr; CmdLine: string);
function DosExitCode: LongInt;
procedure SwapVectors;
procedure PackTime(var T: DateTime; var P: LongInt);
procedure UnpackTime(P: LongInt; var T: DateTime);
{ intern fuer WinDos: Dateizeit (Nanosekunden UTC) als gepackte DOS-Zeit
  in Ortszeit }
function _PackNs(Ns: Real): LongInt;

implementation

var
  OffsetMin: LongInt;   { Versatz der Ortszeit zu UTC in Minuten }
  ChildCode: LongInt;   { Exit-Code des letzten Programms aus Exec }

{$IFDEF MSWINDOWS}
{ Windows-API fuer Exec und DosVersion (Etappe 42). Die Signaturen passen an
  der Grenze zu denen in system.pas und windows.pas (sonst Error 910). }
type
  TStartupInfoW = record
    cb: LongWord;
    lpReserved, lpDesktop, lpTitle: Cardinal;
    dwX, dwY, dwXSize, dwYSize, dwXCountChars, dwYCountChars,
      dwFillAttribute, dwFlags: LongWord;
    wShowWindow, cbReserved2: Word;
    lpReserved2, hStdInput, hStdOutput, hStdError: Cardinal
  end;
  TProcessInformation = record
    hProcess, hThread: Cardinal;
    dwProcessId, dwThreadId: LongWord
  end;
  TOSVersionInfoW = record
    dwOSVersionInfoSize, dwMajorVersion, dwMinorVersion, dwBuildNumber,
      dwPlatformId: LongWord;
    szCSDVersion: array[0..127] of WideChar
  end;
  TRtlGetVersion = function(var Info: TOSVersionInfoW): LongInt; stdcall;

function CreateProcessW(App, Cmd: PWideChar; ProcAttr, ThreadAttr: Cardinal;
  Inherit: LongBool; Flags: LongWord; Env, Dir: Cardinal; var Startup: TStartupInfoW;
  var Info: TProcessInformation): LongBool; stdcall; external 'kernel32.dll' name 'CreateProcessW';
function WaitForSingleObject(Handle: Cardinal; MS: LongWord): LongWord; stdcall;
  external 'kernel32.dll' name 'WaitForSingleObject';
function GetExitCodeProcess(Process: Cardinal; var Code: LongWord): LongBool; stdcall;
  external 'kernel32.dll' name 'GetExitCodeProcess';
function CloseHandle(Handle: Cardinal): LongBool; stdcall; external 'kernel32.dll' name 'CloseHandle';
function GetLastError: LongInt; stdcall; external 'kernel32.dll' name 'GetLastError';
function GetModuleHandleW(Name: PWideChar): Cardinal; stdcall; external 'kernel32.dll' name 'GetModuleHandleW';
function GetProcAddress(Module: Cardinal; Name: PChar): Cardinal; stdcall;
  external 'kernel32.dll' name 'GetProcAddress';
function GetVersion: LongWord; stdcall; external 'kernel32.dll' name 'GetVersion';
function GetDiskFreeSpaceExW(Dir: PWideChar; var Avail, Total, Free: QWord): LongBool; stdcall;
  external 'kernel32.dll' name 'GetDiskFreeSpaceExW';
function SetErrorMode(Mode: LongWord): LongWord; stdcall; external 'kernel32.dll' name 'SetErrorMode';
{$ENDIF}
{$IFDEF GNULINUX} {$I linux/dos.inc} {$ENDIF}

{ ----------------------------------------------------------- Zeit }

{ Ortszeit in Nanosekunden aus UTC-Nanosekunden: unter Linux mit dem
  Abstand zu diesem Zeitpunkt (rtl/linux/tz.inc), sonst mit dem festen beim
  Start }
function Local(Ns: Real): Real;
{$IFDEF GNULINUX}
var
  S: Real;
  Hi: LongInt;
{$ENDIF}
begin
{$IFDEF GNULINUX}
  { je Zeitpunkt mit Sommerzeit (Etappe 56); die Sekunden in zwei Teilen,
    weil Trunc unter linux32 nur 32 Bit liefert (Zeiten nach 2038) }
  S := Int(Ns / 1E9);
  Hi := Trunc(Int(S / 65536));
  Local := Ns + _TzOffsetAt(Int64(Hi) * 65536 + Trunc(S - Hi * 65536.0)) * 60E9
{$ELSE}
  Local := Ns + OffsetMin * 60E9
{$ENDIF}
end;

{ Tage und Hundertstelsekunden des Tages seit dem 1. 1. 1970. Ns hat als
  Real nur eine Genauigkeit von etwa 256 ns (53 Bit bei rund 1,8e18); der
  Bruchteil der Sekunde bekommt deshalb 1 µs Toleranz nach oben, damit z. B.
  0,25 s nicht als 0,2499999 s zu 24 Hundertsteln wird. }
procedure SplitTime(Ns: Real; var Days, Hundredths: LongInt);
var
  Secs: Real;
  H: LongInt;
begin
  Secs := Int(Ns / 1E9);
  Days := Trunc(Int(Secs / 86400));
  if Secs < Days * 86400.0 then   { vor 1970: abrunden }
    Dec(Days);
  H := Trunc((Ns - Secs * 1E9 + 1000) / 1E7);
  if H < 0 then
    H := 0
  else if H > 99 then
    H := 99;
  Hundredths := Trunc((Secs - Days * 86400.0) * 100) + H
end;

{ Datum zu einem Tag seit dem 1. 1. 1970, nach H. Hinnant, "civil_from_days" }
procedure CivilFromDays(Days: LongInt; var Year, Month, Day, DayOfWeek: Word);
var
  Z, Era, Doe, Yoe, Doy, Mp, Y, M: LongInt;
begin
  DayOfWeek := ((Days mod 7) + 11) mod 7;   { 1. 1. 1970 war ein Donnerstag; 0 = Sonntag }
  Z := Days + 719468;
  if Z >= 0 then
    Era := Z div 146097
  else
    Era := (Z - 146096) div 146097;
  Doe := Z - Era * 146097;
  Yoe := (Doe - Doe div 1460 + Doe div 36524 - Doe div 146096) div 365;
  Y := Yoe + Era * 400;
  Doy := Doe - (365 * Yoe + Yoe div 4 - Yoe div 100);
  Mp := (5 * Doy + 2) div 153;
  Day := Doy - (153 * Mp + 2) div 5 + 1;
  if Mp < 10 then
    M := Mp + 3
  else
    M := Mp - 9;
  if M <= 2 then
    Inc(Y);
  Year := Y;
  Month := M
end;

procedure GetDate(var Year, Month, Day, DayOfWeek: Word);
var
  Days, H: LongInt;
begin
  SplitTime(Local(_Clock(0)), Days, H);
  CivilFromDays(Days, Year, Month, Day, DayOfWeek)
end;

{ Uhrzeit aus den Hundertstelsekunden des Tages }
procedure ClockTime(H: LongInt; var Hour, Minute, Second, Sec100: Word);
begin
  Hour := H div 360000;
  Minute := H div 6000 mod 60;
  Second := H div 100 mod 60;
  Sec100 := H mod 100
end;

procedure GetTime(var Hour, Minute, Second, Sec100: Word);
var
  Days, H: LongInt;
begin
  SplitTime(Local(_Clock(0)), Days, H);
  ClockTime(H, Hour, Minute, Second, Sec100)
end;

procedure PackTime(var T: DateTime; var P: LongInt);
begin
  P := (LongInt(T.Year - 1980) shl 25) or (LongInt(T.Month) shl 21) or (LongInt(T.Day) shl 16) or
    (LongInt(T.Hour) shl 11) or (LongInt(T.Min) shl 5) or (LongInt(T.Sec) shr 1)
end;

procedure UnpackTime(P: LongInt; var T: DateTime);
begin
  T.Year := ((P shr 25) and $7F) + 1980;
  T.Month := (P shr 21) and $0F;
  T.Day := (P shr 16) and $1F;
  T.Hour := (P shr 11) and $1F;
  T.Min := (P shr 5) and $3F;
  T.Sec := (P and $1F) * 2
end;

{ Dateizeit (UTC-Nanosekunden) als gepackte DOS-Zeit in Ortszeit.
  TP-ANNAHME: Zeiten vor 1980 bzw. nach 2107 werden auf die Grenzen des
  DOS-Formats gesetzt. }
function _PackNs(Ns: Real): LongInt;
var
  Days, H: LongInt;
  T: DateTime;
  W: Word;
  P: LongInt;
begin
  SplitTime(Local(Ns), Days, H);
  CivilFromDays(Days, T.Year, T.Month, T.Day, W);
  ClockTime(H, T.Hour, T.Min, T.Sec, W);
  if T.Year < 1980 then
  begin
    T.Year := 1980; T.Month := 1; T.Day := 1;
    T.Hour := 0; T.Min := 0; T.Sec := 0
  end
  else if T.Year > 2107 then
  begin
    T.Year := 2107; T.Month := 12; T.Day := 31;
    T.Hour := 23; T.Min := 59; T.Sec := 58
  end;
  PackTime(T, P);
  _PackNs := P
end;

{ ------------------------------------------------------ Umgebung }

function EnvCount: Integer;
begin
  EnvCount := _EnvCount
end;

function EnvStr(Index: Integer): string;
begin
  EnvStr := _EnvStr(Index)
end;

{ Suche wie _GetEnv in system.pas: zuerst der exakte Name, dann ohne
  Ruecksicht auf Gross-/Kleinschreibung. }
function GetEnv(EnvVar: string): string;
begin
  GetEnv := _GetEnv(EnvVar)
end;

{ Lo = Haupt-, Hi = Nebenversion. Unter wasip1 fest 5.0, unter Linux die
  Version des Kernels (uname), unter Windows die
  Version von Windows ueber RtlGetVersion (ntdll.dll), das anders als
  GetVersion nicht vom Manifest abhaengt (ohne passendes Manifest meldet
  GetVersion ab Windows 8 immer 6.2); fehlt es, gilt GetVersion. Windows 7
  ist 6.1, Windows 10 und 11 sind 10.0. }
function DosVersion: Word;
{$IFDEF MSWINDOWS}
var
  Name: array[0..15] of WideChar;
  F: TRtlGetVersion;
  Info: TOSVersionInfoW;
  V: LongWord;
begin
  F := TRtlGetVersion(Ptr(0, GetProcAddress(GetModuleHandleW(StringToWideChar('ntdll.dll', Name, 16)),
    'RtlGetVersion')));
  if @F <> nil then
  begin
    FillChar(Info, SizeOf(Info), 0);
    Info.dwOSVersionInfoSize := SizeOf(Info);
    if F(Info) = 0 then
    begin
      DosVersion := (Info.dwMajorVersion and $FF) or ((Info.dwMinorVersion and $FF) shl 8);
      Exit
    end
  end;
  V := GetVersion;
  DosVersion := V and $FFFF
end;
{$ELSE}
begin
{$IFDEF GNULINUX}
  DosVersion := LxDosVersion
{$ELSE}
  DosVersion := 5
{$ENDIF}
end;
{$ENDIF}

{ ---------------------------------------------------------- Laufwerke }

{ Freier Platz (Total = False) bzw. Groesse (True) des Laufwerks Drive
  (0 = aktuelles, 1 = A, 2 = B, 3 = C …) in Byte, -1 wie in TP, wenn es das
  Laufwerk nicht gibt. TP-ANNAHME: frei ist, was dem Programm zur Verfuegung
  steht (bei Kontingenten weniger als insgesamt frei, wie DiskFree in
  Delphi). SetErrorMode unterdrueckt die Rueckfrage von Windows bei einem
  Laufwerk ohne Datentraeger. Unter wasip1 gibt es keine Laufwerke: -1;
  unter Linux nur Laufwerk 0 (statfs auf das aktuelle Verzeichnis). }
function DiskSpace(Drive: Byte; Total: Boolean): Int64;
{$IFDEF MSWINDOWS}
var
  Root: array[0..3] of WideChar;
  P: PWideChar;
  Avail, Size, Free: QWord;
  Mode: LongWord;
  Ok: Boolean;
begin
  DiskSpace := -1;
  if Drive > 26 then
    Exit;
  P := nil;
  if Drive > 0 then
  begin
    Root[0] := WideChar(Ord('A') + Drive - 1);
    Root[1] := ':';
    Root[2] := '\';
    Root[3] := #0;
    P := Root
  end;
  Mode := SetErrorMode(1);   { SEM_FAILCRITICALERRORS }
  Ok := GetDiskFreeSpaceExW(P, Avail, Size, Free);
  SetErrorMode(Mode);
  if Ok then
    if Total then
      DiskSpace := Int64(Size)
    else
      DiskSpace := Int64(Avail)
end;
{$ELSE}
begin
{$IFDEF GNULINUX}
  DiskSpace := LxDiskSpace(Drive, Total)
{$ELSE}
  DiskSpace := -1
{$ENDIF}
end;
{$ENDIF}

function DiskFree(Drive: Byte): Int64;
begin
  DiskFree := DiskSpace(Drive, False)
end;

function DiskSize(Drive: Byte): Int64;
begin
  DiskSize := DiskSpace(Drive, True)
end;

{ ---------------------------------------------------------- Programme }

{ TP-ANNAHME: Wie TP wird Path nicht ueber PATH gesucht und braucht die
  Endung; ein relativer Pfad gilt ab dem aktuellen Verzeichnis. Das Kind
  bekommt die Kommandozeile '"Path" CmdLine', erbt Handles, Umgebung und
  Verzeichnis und schreibt also in dieselbe Konsole bzw. Umleitung.
  DosError ist die Fehlernummer von Windows (deren kleine Nummern sind die
  von DOS: 2 Datei, 3 Pfad, 5 Zugriff, 8 Speicher); kein Programm
  (ERROR_BAD_EXE_FORMAT 193, ERROR_EXE_MACHINE_TYPE_MISMATCH 216) ist wie in
  TP 11. Unter Linux fork/execve/wait4 (LxExec), die Kommandozeile wird
  wie unter Windows in Argumente zerlegt. Unter wasip1 gibt es keine
  Prozesse: Runtime error 1 (Invalid function number), wie os/exec in Go. }
procedure Exec(Path: PathStr; CmdLine: string);
{$IFDEF MSWINDOWS}
var
  App: array[0..259] of WideChar;
  Cmd: array[0..779] of WideChar;
  N: Integer;
  Startup: TStartupInfoW;
  Info: TProcessInformation;
  Code: LongWord;

  procedure Add(const S: string);
  begin
    StringToWideChar(S, @Cmd[N], High(Cmd) + 1 - N);
    while Cmd[N] <> #0 do
      Inc(N)
  end;

begin
  ChildCode := 0;
  StringToWideChar(Path, App, High(App) + 1);
  N := 0;
  Add('"');
  Add(Path);
  Add('" ');
  Add(CmdLine);
  FillChar(Startup, SizeOf(Startup), 0);
  Startup.cb := SizeOf(Startup);
  FillChar(Info, SizeOf(Info), 0);
  if not CreateProcessW(App, Cmd, 0, 0, True, 0, 0, 0, Startup, Info) then
  begin
    DosError := GetLastError;
    if (DosError = 193) or (DosError = 216) then
      DosError := 11;
    Exit
  end;
  DosError := 0;
  WaitForSingleObject(Info.hProcess, $FFFFFFFF);
  Code := 0;
  if GetExitCodeProcess(Info.hProcess, Code) then
    ChildCode := LongInt(Code);
  CloseHandle(Info.hThread);
  CloseHandle(Info.hProcess)
end;
{$ELSE}
begin
{$IFDEF GNULINUX}
  LxExec(Path, CmdLine)
{$ELSE}
  RunError(1)
{$ENDIF}
end;
{$ENDIF}

{ Exit-Code des letzten Programms aus Exec mit allen 32 Bit (TP: Word mit
  dem Grund des Endes im oberen Byte, den es unter Windows nicht gibt;
  unter Linux $100 nach einem Ende durch SIGINT) }
function DosExitCode: LongInt;
begin
  DosExitCode := ChildCode
end;

{ In TP tauschte SwapVectors die Interruptvektoren vor und nach Exec; hier
  ohne Wirkung, damit solche Programme sich uebersetzen lassen. }
procedure SwapVectors;
begin
end;

{ --------------------------------------------------------- Pfade }

type
  PPointer = ^Pointer;

{ String aus einem Puffer mit #0 (hoechstens 255 Bytes) }
function ZStr(var B): string;
var
  P: PChar;
  N: Integer;
begin
  P := @B;
  N := 0;
  while (N < 255) and (P[N] <> #0) do
    Inc(N);
  Move(P^, Result[1], N);
  Result[0] := Chr(N)
end;

{ Passt das Ergebnis nicht in 255 Bytes, ist es leer und DosError 3
  (Etappe 59; TP setzt hier kein DosError). }
function FExpand(Path: PathStr): PathStr;
var
  B: array[0..255] of Char;
begin
  if _FExpandP(@Path[1], Length(Path), @B, 255) <> 0 then
    DosError := 3;
  FExpand := ZStr(B)
end;

procedure FSplit(Path: PathStr; var Dir: DirStr; var Name: NameStr; var Ext: ExtStr);
var
  D, N: Integer;
begin
  _FSplitP(@Path[1], Length(Path), D, N);
  Dir := Copy(Path, 1, D);
  Name := Copy(Path, D + 1, N);
  Ext := Copy(Path, D + N + 1, 255)
end;

{ wie FExpand: ein Ergebnis ueber 255 Bytes ist leer mit DosError 3 }
function FSearch(Path: PathStr; DirList: string): PathStr;
var
  B: array[0..255] of Char;
begin
  if _FSearchP(@Path[1], Length(Path), @DirList[1], Length(DirList), @B, 255) <> 0 then
    DosError := 3;
  FSearch := ZStr(B)
end;

{ ------------------------------------------------- Attribute, Zeit }

procedure GetFAttr(var F; var Attr: Word);
var
  N: string;
begin
  N := _FileName(F);
  DosError := _FileAttrP(@N[1], Length(N), Attr)
end;

procedure GetFTime(var F; var Time: LongInt);
var
  Kind, Size: LongInt;
  M: Real;
begin
  DosError := _FileStatF(F, Kind, Size, M);
  if DosError = 0 then
    Time := _PackNs(M)
end;

{ ------------------------------------------------------ Suchen }

{ Die Suche selbst steht in der Laufzeit (_FindFirstP, Etappe 59); Fill
  traegt den Zeiger auf ihren Zustand. Eintraege mit Namen ueber 255 Bytes
  UTF-8 (unter Windows moeglich) ueberspringt Dos; WinDos zeigt sie. }
procedure Found(var F: _TFound; var S: SearchRec);
begin
  if DosError <> 0 then
    Exit;
  S.Attr := F.Attr;
  S.Time := _PackNs(F.MTime);
  S.Size := F.Size;
  S.Name := ZStr(F.Name)
end;

procedure FindNext(var S: SearchRec);
var
  F: _TFound;
begin
  DosError := _FindNextP(PPointer(@S.Fill)^, F);
  Found(F, S)
end;

procedure FindFirst(Path: PathStr; Attr: Word; var S: SearchRec);
var
  F: _TFound;
begin
  DosError := _FindFirstP(@Path[1], Length(Path), Attr, 255, PPointer(@S.Fill)^, F);
  Found(F, S)
end;

var
  Code: Integer;

begin
  DosError := 0;
  ChildCode := 0;
{$IFDEF MSWINDOWS}
  OffsetMin := _TzOffsetMin
{$ELSE}
  Val(GetEnv('UTC_OFFSET_MIN'), OffsetMin, Code);
  if Code <> 0 then
    OffsetMin := 0
{$ENDIF}
end.
