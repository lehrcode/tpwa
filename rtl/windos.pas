{ Unit WinDos von TPWA (docs/etappen.md, Etappe 58).

  Das Gegenstueck zur Unit Dos mit nullterminierten Strings (PChar) statt
  string, wie in TP 7.0. Die Routinen rufen die der Unit Dos auf und
  verhalten sich wie diese (Attribute, Ortszeit, Pfade relativ zur Wurzel
  unter wasip1, "\" gilt als "/"); WinDos.DosError ist eine eigene
  Variable, die jede Routine aus Dos.DosError bzw. IOResult setzt.

  Abweichungen von TP 7.0: fsPathName, fsDirectory, fsFileName und
  fsExtension sind je 255 (Bytes, UTF-8) statt 79, 67, 8 und 4, und
  TSearchRec.Name hat 256 Zeichen; die Routinen schreiben nie mehr als
  die jeweilige Laenge und #0. FileSplit nimmt die Endung wie Dos.FSplit
  ab dem letzten Punkt im Namen (TP: ab dem ersten). Wie in der Unit Dos
  fehlen SetDate, SetTime, SetFAttr, SetFTime, GetCBreak, SetCBreak,
  GetVerify, SetVerify, Intr, MsDos, GetIntVec, SetIntVec, der Typ
  TRegisters und die Konstanten fCarry ... fOverflow. TFileRec und TTextRec
  sind die Laufzeit-Records wie FileRec und TextRec der Unit Dos. }
unit WinDos;

interface

const
  { Dateiattribute }
  faReadOnly = $01;
  faHidden = $02;
  faSysFile = $04;
  faVolumeID = $08;
  faDirectory = $10;
  faArchive = $20;
  faAnyFile = $3F;

  { Dateimodi in TFileRec.Mode und TTextRec.Mode }
  fmClosed = _fmClosed;
  fmInput = _fmInput;
  fmOutput = _fmOutput;
  fmInOut = _fmInOut;

  { Laengen der Puffer fuer Pfade (ohne #0) }
  fsPathName = 255;
  fsDirectory = 255;
  fsFileName = 255;
  fsExtension = 255;

  { Ergebnis von FileSplit }
  fcExtension = $0001;
  fcFileName = $0002;
  fcDirectory = $0004;
  fcWildcards = $0008;

type
  { Die Laufzeit-Records der Dateien wie FileRec und TextRec in Dos }
  TTextBuf = _TTextBuf;
  PTextBuf = ^TTextBuf;
  TFileRec = _TFileRec;
  TTextRec = _TTextRec;

  TDateTime = record
    Year, Month, Day, Hour, Min, Sec: Word
  end;

  TSearchRec = record
    Fill: array[1..21] of Byte;   { intern: Zeiger auf den Suchzustand }
    Attr: Byte;
    Time: LongInt;
    Size: LongInt;
    Name: array[0..fsFileName] of Char
  end;

var
  DosError: Integer;   { wie Dos.DosError: 0, 2, 3, 5, 18 ... }

procedure GetDate(var Year, Month, Day, DayOfWeek: Word);
procedure GetTime(var Hour, Minute, Second, Sec100: Word);
function DosVersion: Word;
function DiskFree(Drive: Byte): Int64;
function DiskSize(Drive: Byte): Int64;
procedure GetFAttr(var F; var Attr: Word);
procedure GetFTime(var F; var Time: LongInt);
procedure FindFirst(Path: PChar; Attr: Word; var F: TSearchRec);
procedure FindNext(var F: TSearchRec);
procedure UnpackTime(P: LongInt; var T: TDateTime);
procedure PackTime(var T: TDateTime; var P: LongInt);
function FileSearch(Dest, Name, List: PChar): PChar;
function FileExpand(Dest, Name: PChar): PChar;
function FileSplit(Path, Dir, Name, Ext: PChar): Word;
function GetCurDir(Dir: PChar; Drive: Byte): PChar;
procedure SetCurDir(Dir: PChar);
procedure CreateDir(Dir: PChar);
procedure RemoveDir(Dir: PChar);
function GetArgCount: Integer;
function GetArgStr(Dest: PChar; Index: Integer; MaxLen: Word): PChar;
function GetEnvVar(VarName: PChar): PChar;

implementation

uses Dos, Strings;

var
  EnvBlock: PChar;   { Kopie der Umgebung fuer GetEnvVar: NAME=WERT#0 ... #0 }

{ --------------------------------------------------- Datum und Zeit }

procedure GetDate(var Year, Month, Day, DayOfWeek: Word);
begin
  Dos.GetDate(Year, Month, Day, DayOfWeek)
end;

procedure GetTime(var Hour, Minute, Second, Sec100: Word);
begin
  Dos.GetTime(Hour, Minute, Second, Sec100)
end;

procedure UnpackTime(P: LongInt; var T: TDateTime);
begin
  Dos.UnpackTime(P, Dos.DateTime(T))
end;

procedure PackTime(var T: TDateTime; var P: LongInt);
begin
  Dos.PackTime(Dos.DateTime(T), P)
end;

{ -------------------------------------------------------- Sonstiges }

function DosVersion: Word;
begin
  DosVersion := Dos.DosVersion
end;

function DiskFree(Drive: Byte): Int64;
begin
  DiskFree := Dos.DiskFree(Drive)
end;

function DiskSize(Drive: Byte): Int64;
begin
  DiskSize := Dos.DiskSize(Drive)
end;

{ ------------------------------------------------- Attribute, Suche }

procedure GetFAttr(var F; var Attr: Word);
begin
  Dos.GetFAttr(F, Attr);
  DosError := Dos.DosError
end;

procedure GetFTime(var F; var Time: LongInt);
begin
  Dos.GetFTime(F, Time);
  DosError := Dos.DosError
end;

{ Ergebnis einer Suche der Unit Dos nach F; Fill traegt den Suchzustand }
procedure FromSearch(var S: Dos.SearchRec; var F: TSearchRec);
begin
  Move(S.Fill, F.Fill, SizeOf(F.Fill));
  DosError := Dos.DosError;
  if DosError <> 0 then
    Exit;
  F.Attr := S.Attr;
  F.Time := S.Time;
  F.Size := S.Size;
  StrPCopy(F.Name, S.Name)
end;

procedure FindFirst(Path: PChar; Attr: Word; var F: TSearchRec);
var
  S: Dos.SearchRec;
begin
  Dos.FindFirst(StrPas(Path), Attr, S);
  FromSearch(S, F)
end;

procedure FindNext(var F: TSearchRec);
var
  S: Dos.SearchRec;
begin
  Move(F.Fill, S.Fill, SizeOf(S.Fill));
  Dos.FindNext(S);
  FromSearch(S, F)
end;

{ --------------------------------------------------------- Pfade }

{ Schreibt S nach Dest (hoechstens fsPathName Bytes und #0); nil bleibt nil }
function Store(Dest: PChar; const S: string): PChar;
begin
  if Dest <> nil then
    StrPCopy(Dest, S);
  Store := Dest
end;

function FileSearch(Dest, Name, List: PChar): PChar;
begin
  FileSearch := Store(Dest, Dos.FSearch(StrPas(Name), StrPas(List)))
end;

function FileExpand(Dest, Name: PChar): PChar;
begin
  FileExpand := Store(Dest, Dos.FExpand(StrPas(Name)))
end;

{ Zerlegt Path wie Dos.FSplit; Dir, Name und Ext duerfen nil sein (der
  Teil wird dann nicht gespeichert). Ergebnis: fcDirectory, fcFileName,
  fcExtension fuer jeden nicht leeren Teil, fcWildcards, wenn Name oder
  Endung "*" oder "?" enthalten (wie TP 7.0). }
function FileSplit(Path, Dir, Name, Ext: PChar): Word;
var
  D: DirStr;
  N: NameStr;
  E: ExtStr;
  R: Word;
begin
  Dos.FSplit(StrPas(Path), D, N, E);
  R := 0;
  if D <> '' then
    R := R or fcDirectory;
  if N <> '' then
    R := R or fcFileName;
  if E <> '' then
    R := R or fcExtension;
  if (Pos('*', N) > 0) or (Pos('?', N) > 0) or (Pos('*', E) > 0) or (Pos('?', E) > 0) then
    R := R or fcWildcards;
  Store(Dir, D);
  Store(Name, N);
  Store(Ext, E);
  FileSplit := R
end;

{ ---------------------------------------------------- Verzeichnisse }

{ TP-ANNAHME: Ein Laufwerk, das es nicht gibt, meldet TP mit DosError 15;
  ausser unter Windows gibt es keine Laufwerke, Drive gilt dort nicht. }
function GetCurDir(Dir: PChar; Drive: Byte): PChar;
var
  S: string;
begin
  GetDir(Drive, S);
  DosError := 0;
  GetCurDir := Store(Dir, S)
end;

{ Die Verzeichnisroutinen melden Fehler in DosError statt als
  Laufzeitfehler (wie in TP). }
procedure SetCurDir(Dir: PChar);
begin
  {$I-}
  ChDir(StrPas(Dir));
  {$I+}
  DosError := IOResult
end;

procedure CreateDir(Dir: PChar);
begin
  {$I-}
  MkDir(StrPas(Dir));
  {$I+}
  DosError := IOResult
end;

procedure RemoveDir(Dir: PChar);
begin
  {$I-}
  RmDir(StrPas(Dir));
  {$I+}
  DosError := IOResult
end;

{ ------------------------------------------------------ Umgebung }

function GetArgCount: Integer;
begin
  GetArgCount := ParamCount
end;

{ Argument Index (0 = das Programm) mit hoechstens MaxLen Bytes nach Dest;
  ausserhalb von 0..GetArgCount ein leerer String (wie TP 7.0). }
function GetArgStr(Dest: PChar; Index: Integer; MaxLen: Word): PChar;
var
  S: string;
begin
  S := '';
  if (Index >= 0) and (Index <= ParamCount) then
    S := ParamStr(Index);
  if Length(S) > MaxLen then
    S := Copy(S, 1, MaxLen);
  GetArgStr := Store(Dest, S)
end;

{ Legt beim ersten Aufruf eine Kopie aller Variablen als NAME=WERT#0 ...
  #0 auf dem Heap an; sie bleibt bis zum Programmende (wie der
  Umgebungsblock in TP). }
procedure LoadEnv;
var
  I, Size: Integer;
  P: PChar;
begin
  Size := 1;
  for I := 1 to EnvCount do
    Size := Size + Length(EnvStr(I)) + 1;
  GetMem(EnvBlock, Size);
  P := EnvBlock;
  for I := 1 to EnvCount do
  begin
    StrPCopy(P, EnvStr(I));
    P := StrEnd(P) + 1
  end;
  P^ := #0
end;

{ Zeiger auf den Wert der Variablen VarName in der Kopie der Umgebung,
  nil, wenn es sie nicht gibt. Suche wie Dos.GetEnv: zuerst der exakte
  Name, dann ohne Ruecksicht auf Gross-/Kleinschreibung (TP-ANNAHME wie
  in env.inc). }
function GetEnvVar(VarName: PChar): PChar;
var
  P, Eq, Found: PChar;
  L: Cardinal;
begin
  if EnvBlock = nil then
    LoadEnv;
  Found := nil;
  L := StrLen(VarName);
  P := EnvBlock;
  while (L > 0) and (P^ <> #0) do
  begin
    Eq := StrScan(P, '=');
    if (Eq <> nil) and (Cardinal(Eq - P) = L) then
    begin
      if StrLComp(P, VarName, L) = 0 then
      begin
        GetEnvVar := Eq + 1;
        Exit
      end;
      if (Found = nil) and (StrLIComp(P, VarName, L) = 0) then
        Found := Eq + 1
    end;
    P := StrEnd(P) + 1
  end;
  GetEnvVar := Found
end;

begin
  DosError := 0;
  EnvBlock := nil
end.
