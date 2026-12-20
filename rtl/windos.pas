{ Unit WinDos von TPWA (docs/etappen.md, Etappen 58 und 59).

  Das Gegenstueck zur Unit Dos mit nullterminierten Strings (PChar) statt
  string, wie in TP 7.0, und die Unit fuer lange Pfade: Pfade bis 4095
  Bytes (UTF-8), Namen bis 765 Bytes (255 UTF-16-Einheiten unter
  Windows). Die Routinen verhalten sich wie die der Unit Dos (Attribute,
  Ortszeit, Pfade relativ zur Wurzel unter wasip1, "\" gilt als "/") und
  gehen ueber dieselben Routinen der Laufzeit (_FindFirstP, _FExpandP
  usw.); WinDos.DosError ist eine eigene Variable, die jede Routine setzt.
  Nach SetCurDir in ein Verzeichnis mit langem Pfad gelten relative Namen
  in Assign, Reset, Erase, Rename, ChDir usw. dort.

  Abweichungen von TP 7.0: fsPathName und fsDirectory sind 4095,
  fsFileName und fsExtension 765 (Bytes, UTF-8) statt 79, 67, 8 und 4;
  die Routinen schreiben nie mehr als die jeweilige Laenge und #0; passt
  ein Ergebnis nicht, ist es leer und DosError 3. FileSplit nimmt die
  Endung wie Dos.FSplit ab dem letzten Punkt im Namen (TP: ab dem
  ersten). Wie in der Unit Dos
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

  { Laengen der Puffer fuer Pfade (Bytes ohne #0, Etappe 59) }
  fsPathName = 4095;
  fsDirectory = 4095;
  fsFileName = 765;
  fsExtension = 765;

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

type
  PPointer = ^Pointer;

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

{ Eintrag R der Suche nach F; Fill traegt den Zeiger auf den Suchzustand }
procedure Found(var R: _TFound; var F: TSearchRec);
begin
  if DosError <> 0 then
    Exit;
  F.Attr := R.Attr;
  F.Time := _PackNs(R.MTime);
  F.Size := R.Size;
  StrCopy(F.Name, R.Name)
end;

procedure FindFirst(Path: PChar; Attr: Word; var F: TSearchRec);
var
  R: _TFound;
begin
  DosError := _FindFirstP(Path, StrLen(Path), Attr, fsFileName, PPointer(@F.Fill)^, R);
  Found(R, F)
end;

procedure FindNext(var F: TSearchRec);
var
  R: _TFound;
begin
  DosError := _FindNextP(PPointer(@F.Fill)^, R);
  Found(R, F)
end;

{ --------------------------------------------------------- Pfade }

{ FileSearch und FileExpand: passt das Ergebnis nicht in fsPathName
  Bytes, ist es leer und DosError 3; sonst bleibt DosError (wie in TP).
  Ein Dest von nil bleibt nil. }
function FileSearch(Dest, Name, List: PChar): PChar;
var
  B: _TPathBuf;
begin
  if _FSearchP(Name, StrLen(Name), List, StrLen(List), B, fsPathName) <> 0 then
    DosError := 3;
  if Dest <> nil then
    StrCopy(Dest, B);
  FileSearch := Dest
end;

function FileExpand(Dest, Name: PChar): PChar;
var
  B: _TPathBuf;
begin
  if _FExpandP(Name, StrLen(Name), B, fsPathName) <> 0 then
    DosError := 3;
  if Dest <> nil then
    StrCopy(Dest, B);
  FileExpand := Dest
end;

{ Zerlegt Path wie Dos.FSplit; Dir, Name und Ext duerfen nil sein (der
  Teil wird dann nicht gespeichert). Ergebnis: fcDirectory, fcFileName,
  fcExtension fuer jeden nicht leeren Teil, fcWildcards, wenn Name oder
  Endung "*" oder "?" enthalten (wie TP 7.0). Passt ein Teil nicht in die
  Laenge seiner Konstante (fsDirectory, fsFileName, fsExtension), sind
  alle Teile leer, das Ergebnis 0 und DosError 3. }
function FileSplit(Path, Dir, Name, Ext: PChar): Word;
var
  L, D, N, E, I: Integer;
  R: Word;

  procedure Put(Dest: PChar; From, Count: Integer);
  begin
    if Dest = nil then
      Exit;
    Move(Path[From], Dest^, Count);
    Dest[Count] := #0
  end;

begin
  L := StrLen(Path);
  _FSplitP(Path, L, D, N);
  E := L - D - N;
  if (D > fsDirectory) or (N > fsFileName) or (E > fsExtension) then
  begin
    DosError := 3;
    Put(Dir, 0, 0);
    Put(Name, 0, 0);
    Put(Ext, 0, 0);
    FileSplit := 0;
    Exit
  end;
  R := 0;
  if D > 0 then
    R := R or fcDirectory;
  if N > 0 then
    R := R or fcFileName;
  if E > 0 then
    R := R or fcExtension;
  for I := D to L - 1 do
    if (Path[I] = '*') or (Path[I] = '?') then
      R := R or fcWildcards;
  Put(Dir, 0, D);
  Put(Name, D, N);
  Put(Ext, D + N, E);
  FileSplit := R
end;

{ ---------------------------------------------------- Verzeichnisse }

{ TP-ANNAHME: Ein Laufwerk, das es nicht gibt, meldet TP mit DosError 15;
  ausser unter Windows gibt es keine Laufwerke, Drive gilt dort nicht. }
function GetCurDir(Dir: PChar; Drive: Byte): PChar;
var
  B: _TPathBuf;
begin
  DosError := _GetDirP(Drive, B, fsDirectory);
  if Dir <> nil then
    StrCopy(Dir, B);
  GetCurDir := Dir
end;

{ Die Verzeichnisroutinen melden Fehler in DosError statt als
  Laufzeitfehler (wie in TP); ein offener Fehler in IOResult stoert sie
  nicht. }
procedure SetCurDir(Dir: PChar);
begin
  DosError := _ChDirP(Dir, StrLen(Dir))
end;

procedure CreateDir(Dir: PChar);
begin
  DosError := _MkDirP(Dir, StrLen(Dir))
end;

procedure RemoveDir(Dir: PChar);
begin
  DosError := _RmDirP(Dir, StrLen(Dir))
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
  if Dest <> nil then
    StrPCopy(Dest, S);
  GetArgStr := Dest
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
