{ System-Unit von TPWA.

  Sie wird implizit vor jedem Programm uebersetzt. Routinen, deren Name mit
  einem Unterstrich beginnt, ruft der Compiler fuer Sprachmittel und
  Standardroutinen auf; Anwenderprogramme benutzen sie nicht direkt.

  Intrinsics des Compilers:
    _HeapBase       erste Adresse hinter dem Schatten-Stack
    _MemSize        Speichergroesse in Seiten zu 64 KB
    _MemGrow(n)     memory.grow, liefert -1 bei Fehlschlag
    _RunError(n)    Laufzeitfehler n an der Stelle des Aufrufers (auch RunError)
    _GetPos, _SetPos(p)  vorgemerkte Quelltextstelle (heap.inc)
  Die "unterste Schicht" (Konsole, Eingabe, Uhr, Argumente, Warten)
  sowie Dateien und Verzeichnisse laufen ueber WASI-Aufrufe.

  Laufzeitroutinen setzen die vorgemerkte Quelltextstelle nicht; Fehler darin
  nennen die Anweisung des Anwenderprogramms. }
unit System; {$IFDEF MSWINDOWS} {$DEFINE NATIVE} {$ENDIF} {$IFDEF GNULINUX} {$DEFINE NATIVE} {$ENDIF}

interface

type
  { Nullterminierter String wie in TP 7 (Etappe 19): Literale, null-basierte
    Char-Arrays, P[I] und Zeigerarithmetik; Routinen in der Unit Strings. }
  PChar = ^Char;

  { Nullterminierter UTF-16-String fuer die Windows-API (Etappe 25):
    erweiterte Syntax wie PChar (P[I], P +- N, P - Q in Elementen,
    null-basierte WideChar-Arrays); Umwandlung mit StringToWideChar und
    WideCharToString. }
  PWideChar = ^WideChar;

  { Laufzeit-Records der Dateien; die Unit Dos stellt sie als FileRec und
    TextRec bereit (Etappe 22a). Handle, Mode und Name liegen in beiden an
    denselben Offsets. Die Groessen muessen zu types.FileRecSize und
    types.TextRecSize im Compiler passen. }
  _TTextBuf = array[0..255] of Char;
  _PTextBuf = ^_TTextBuf;
  _TFileRec = record
    Handle: Integer;   { Dateideskriptor bzw. Windows-Handle }
    Mode: LongInt;     { _fmClosed, _fmInput, _fmOutput, _fmInOut }
    Access: Integer;   { 0 nur lesen, 1 nur schreiben, 2 beides (FileMode) }
    RecSize: Cardinal;  { Satzgroesse typisierter und untypisierter Dateien }
    Name: string
  end;
  _TTextRec = record
    Handle: Integer;
    Mode: LongInt;
    BufPos: Cardinal;   { naechstes Zeichen im Puffer }
    BufEnd: Cardinal;   { Ende der gelesenen Zeichen }
    Name: string;
    BufSize: Cardinal;  { Groesse des Puffers (SetTextBuf) }
    BufPtr: _PTextBuf; { Puffer: Buffer oder der von SetTextBuf }
    Buffer: _TTextBuf
  end;

const
  { Dateimodi wie in TP (in der Unit Dos als fmClosed usw.) }
  _fmClosed = $D7B0;
  _fmInput = $D7B1;
  _fmOutput = $D7B2;
  _fmInOut = $D7B3;

var
  Input, Output: Text;
  RandSeed: LongInt;
  FileMode: Byte;
  ExitCode: LongInt;
  { Exit-Prozeduren (TP 4.0): Am Programmende, nach Halt und nach einem
    Laufzeitfehler ruft die Laufzeit ExitProc, bis es nil bleibt; vor jedem
    Aufruf wird ExitProc nil. ErrorAddr ist nach einem Laufzeitfehler nicht
    nil (die Zeilennummer); eine Exit-Prozedur, die es auf nil setzt,
    unterdrueckt die Meldung. }
  ExitProc: Pointer;
  ErrorAddr: Pointer; HeapError: Pointer; { bei vollem Heap (rtl/heap.inc) }
{$IFDEF MSWINDOWS}
  { Handle des Programms wie in Delphi (Etappe 30), beim Start mit
    GetModuleHandleW(nil) gesetzt; etwa fuer LoadIconW(HInstance, 'MAINICON') }
  HInstance: Cardinal;
{$ENDIF}

{ Uhr in Nanosekunden: Id 0 = Echtzeit seit 1. 1. 1970 (UTC), 1 = monoton. }
function _Clock(Id: LongInt): Real;

{ Wartet MS Millisekunden ueber poll_oneoff (Delay der Unit Crt). }
procedure _Sleep(MS: LongInt);

{ UTF-8-Hilfsfunktionen (docs/etappen.md, Etappe 14). "Zeichen" heisst Unicode-
  Codepoint; ungueltige Bytefolgen zaehlen nach der Unicode-Empfehlung
  (maximal subpart) je Abschnitt als ein Zeichen #$FFFD, ebenso Zeichen ab
  U+10000. Indizes sind wie bei Copy 1-basiert. }
function UTF8Length(const S: string): Integer;
function UTF8Next(const S: string; var Index: Integer): WideChar;
function UTF8Index(const S: string; CharIndex: Integer): Integer;
function UTF8Copy(const S: string; Index, Count: Integer): string;

{ Wie in Delphi (Etappe 25): Source (UTF-8) als UTF-16 nach Dest mit #0,
  hoechstens DestSize Elemente samt #0, Zeichen ab U+10000 als
  Surrogatpaar; liefert Dest. WideCharToString liest UTF-16 bis #0 und
  liefert UTF-8 (Surrogatpaare zusammengesetzt, einzelne als U+FFFD, nach
  255 Bytes abgeschnitten). }
function StringToWideChar(const Source: string; Dest: PWideChar; DestSize: Cardinal): PWideChar;
function WideCharToString(Source: PWideChar): string;

{ Fuer die Unit Dos (Etappe 15). Kind ist eine der Arten _KindOther,
  _KindFile, _KindDir; Ergebnisse sind DOS-Fehlernummern (0, 2, 3, 6). MTime
  in Nanosekunden UTC. }
const
  _KindOther = 0;
  _KindFile = 1;
  _KindDir = 2;

{ Position des letzten Pfadtrenners ("/" oder "") in P, 0 ohne Trenner }
function _LastSep(const P: string): Integer;
function _EnvCount: Integer;
function _EnvStr(I: LongInt): string; function _GetEnv(const Name: string): string;
function _FullPath(Name: string): string;
function _FileName(var F): string;
function _FileStatF(var F; var Kind, Size: LongInt; var MTime: Real): Integer;
{ Lange Pfade fuer Dos und WinDos (Etappe 59): _PathMax, _TFound,
  _FExpandP, _FindFirstP, _ChDirP usw. in rtl/pathintf.inc; _FullPath,
  ChDir, GetDir usw. mit string sind Huellen darum }
{$I pathintf.inc}
{ Abstand der Ortszeit von UTC in Minuten; nur unter win32
  (GetTimeZoneInformation, Etappe 25), unter wasip1 liest die Unit Dos
  UTC_OFFSET_MIN }
function _TzOffsetMin: LongInt; {$IFDEF GNULINUX} {$I linux/intf.inc} {$ENDIF}

implementation

var
  { Obergrenze des Heaps in Byte (heapmax aus $M) und Heap, den das Programm
    beim Start mindestens braucht (heapmin, Etappe 32). Der Compiler traegt
    _HeapMax, _HeapMin und _HasHeapMax = True im Datensegment ein. }
  _HasHeapMax: Boolean = False;
  _HeapMax: Cardinal = 0;
  _HeapMin: Cardinal = 0;

{ ------------------------------------------------------------ Importe

  Die Laufzeit erreicht den Host ueber external-Routinen (Etappe 17).
  Ergebnisse der WASI-Aufrufe sind Fehlernummern (errno, 0 = Erfolg). }

{$IFDEF MSWINDOWS}
{ Ziel win32 (Etappen 23 und 25): Windows-API aus kernel32.dll (ab Windows
  2000), Strings an der Grenze als UTF-16. }
function GetStdHandle(Kind: LongInt): Integer; external 'kernel32.dll' name 'GetStdHandle';
function WriteFile(Handle: Integer; Buf: Cardinal; Len: LongWord; Done, Overlapped: Cardinal): LongInt; external 'kernel32.dll' name 'WriteFile';
function ReadFile(Handle: Integer; Buf: Cardinal; Len: LongWord; Done, Overlapped: Cardinal): LongInt; external 'kernel32.dll' name 'ReadFile';
function VirtualAlloc(Addr, Size: Cardinal; AllocType, Protect: LongInt): Cardinal; external 'kernel32.dll' name 'VirtualAlloc';
procedure WinSleep(MS: LongInt); external 'kernel32.dll' name 'Sleep';
function GetLastError: LongInt; external 'kernel32.dll' name 'GetLastError';
procedure _ProcExit(Code: LongInt); external 'kernel32.dll' name 'ExitProcess';
function CreateFileW(Name: Cardinal; Access, Share: LongInt; Security: Cardinal; Disposition, Flags: LongInt; Template: Cardinal): Integer;
  external 'kernel32.dll' name 'CreateFileW';
function CloseHandle(Handle: Integer): LongInt; external 'kernel32.dll' name 'CloseHandle';
function SetFilePointer(Handle: Integer; Distance: LongInt; DistanceHigh: Cardinal; Method: LongInt): LongInt;
  external 'kernel32.dll' name 'SetFilePointer';
function SetEndOfFile(Handle: Integer): LongInt; external 'kernel32.dll' name 'SetEndOfFile';
function GetFileSize(Handle: Integer; SizeHigh: Cardinal): LongInt; external 'kernel32.dll' name 'GetFileSize';
function GetFileInformationByHandle(Handle: Integer; Info: Cardinal): LongInt;
  external 'kernel32.dll' name 'GetFileInformationByHandle';
function GetFileAttributesExW(Name: Cardinal; Level: LongInt; Info: Cardinal): LongInt; external 'kernel32.dll' name 'GetFileAttributesExW';
function FindFirstFileW(Name, Data: Cardinal): Integer; external 'kernel32.dll' name 'FindFirstFileW';
function FindNextFileW(Handle: Integer; Data: Cardinal): LongInt; external 'kernel32.dll' name 'FindNextFileW';
function FindClose(Handle: Integer): LongInt; external 'kernel32.dll' name 'FindClose';
function DeleteFileW(Name: Cardinal): LongInt; external 'kernel32.dll' name 'DeleteFileW';
function MoveFileExW(Old, New: Cardinal; Flags: LongInt): LongInt; external 'kernel32.dll' name 'MoveFileExW';
function CreateDirectoryW(Name, Security: Cardinal): LongInt; external 'kernel32.dll' name 'CreateDirectoryW';
function RemoveDirectoryW(Name: Cardinal): LongInt; external 'kernel32.dll' name 'RemoveDirectoryW';
function SetCurrentDirectoryW(Name: Cardinal): LongInt; external 'kernel32.dll' name 'SetCurrentDirectoryW';
function GetCurrentDirectoryW(Len: LongInt; Buf: Cardinal): LongInt; external 'kernel32.dll' name 'GetCurrentDirectoryW';
function GetFullPathNameW(Name: Cardinal; Len: LongInt; Buf, FilePart: Cardinal): LongInt; external 'kernel32.dll' name 'GetFullPathNameW';
function GetCommandLineW: Cardinal; external 'kernel32.dll' name 'GetCommandLineW';
function GetEnvironmentStringsW: Cardinal; external 'kernel32.dll' name 'GetEnvironmentStringsW';
function FreeEnvironmentStringsW(Block: Cardinal): LongInt; external 'kernel32.dll' name 'FreeEnvironmentStringsW';
procedure GetSystemTimeAsFileTime(Time: Cardinal); external 'kernel32.dll' name 'GetSystemTimeAsFileTime';
function GetTickCount: LongInt; external 'kernel32.dll' name 'GetTickCount';
function GetTimeZoneInformation(Info: Cardinal): LongInt; external 'kernel32.dll' name 'GetTimeZoneInformation';
function MultiByteToWideChar(CodePage, Flags: LongInt; Src: Cardinal; SrcLen: LongInt; Dst: Cardinal; DstLen: LongInt): LongInt;
  external 'kernel32.dll' name 'MultiByteToWideChar';
function WideCharToMultiByte(CodePage, Flags: LongInt; Src: Cardinal; SrcLen: LongInt; Dst: Cardinal; DstLen: LongInt; DefChar, UsedDef: Cardinal): LongInt;
  external 'kernel32.dll' name 'WideCharToMultiByte';
function GetModuleHandleW(Name: Cardinal): Cardinal; external 'kernel32.dll' name 'GetModuleHandleW';
function GetModuleFileNameW(Module, Buf: Cardinal; Len: LongInt): LongInt; external 'kernel32.dll' name 'GetModuleFileNameW';
function SetConsoleOutputCP(CodePage: LongInt): LongInt; external 'kernel32.dll' name 'SetConsoleOutputCP';
function SetConsoleCP(CodePage: LongInt): LongInt; external 'kernel32.dll' name 'SetConsoleCP';
function GetConsoleMode(Handle: Integer; Mode: Cardinal): LongInt; external 'kernel32.dll' name 'GetConsoleMode';
function SetConsoleMode(Handle: Integer; Mode: LongInt): LongInt; external 'kernel32.dll' name 'SetConsoleMode'; {$ENDIF} {$IFDEF GNULINUX} {$I linux/wasi.inc} {$ENDIF} {$IFDEF NATIVE}

const
{$IFDEF CPU64}
  HeapReserve = $100000000;  { 4 GB Adressraum fuer den Heap ohne heapmax }
  MaxHeapAddr = $7FFFFFFF0000;
{$ELSE}
  HeapReserve = $10000000;   { 256 MB Adressraum fuer den Heap ohne heapmax }
  MaxHeapAddr = $FFFF0000;
{$ENDIF}
  MEM_COMMIT = $1000;
  MEM_RESERVE = $2000;
  PAGE_NOACCESS = 1;
  PAGE_READWRITE = 4;

var
  HeapRes: Cardinal;      { reservierter Bereich (beim Start angelegt, HeapInit) }
  HeapResSize: Cardinal;  { seine Groesse (Vielfaches von 64 KB) }
  HeapCommit: Cardinal;   { davon bereitgestellt (Vielfaches von 64 KB) }

{ Heap ueber VirtualAlloc; die Namen ueberdecken die Intrinsics von wasip1. }
function _HeapBase: Cardinal;
begin
  _HeapBase := HeapRes
end;

{ Groesse auf 64 KB aufgerundet, hoechstens bis MaxHeapAddr (ohne Ueberlauf) }
function RoundPages(Size: Cardinal): Cardinal;
begin
  if Size > MaxHeapAddr then
    Size := MaxHeapAddr;
  RoundPages := (Size + 65535) and not Cardinal(65535)
end;

{ Reserviert beim Start den Adressraum des Heaps (Etappe 32): heapmax auf
  64 KB aufgerundet (ohne heapmax HeapReserve). Scheitert die Reserve, wird
  die Groesse halbiert, aber nicht unter heapmin (mindestens 64 KB). False,
  wenn nicht einmal das gelingt. }
function HeapReserveInit: Boolean;
var
  Size, Min: Cardinal;
begin
  Size := HeapReserve;
  if _HasHeapMax then
    Size := RoundPages(_HeapMax);
  Min := RoundPages(_HeapMin);
  if Min = 0 then
    Min := 65536;   { VirtualAlloc braucht mindestens eine Seite }
  if Size < Min then
    Size := Min;
  repeat
    HeapRes := VirtualAlloc(0, Size, MEM_RESERVE, PAGE_NOACCESS);
    if HeapRes <> 0 then
    begin
      HeapResSize := Size;
      HeapReserveInit := True;
      Exit
    end;
    if Size = Min then
    begin
      HeapReserveInit := False;
      Exit
    end;
    Size := (Size div 2) and not Cardinal(65535);
    if Size < Min then
      Size := Min
  until False
end;

function _MemSize: Cardinal;
begin
  _MemSize := (_HeapBase + HeapCommit) div 65536
end;

function _MemGrow(N: Cardinal): Integer;
begin
  _MemGrow := -1;
  if N > (HeapResSize - HeapCommit) div 65536 then
    Exit;
  if VirtualAlloc(_HeapBase + HeapCommit, N * 65536, MEM_COMMIT, PAGE_READWRITE) = 0 then
    Exit;
  _MemGrow := (_HeapBase + HeapCommit) div 65536;
  HeapCommit := HeapCommit + N * 65536
end;

{$ELSE}
function _FdWrite(Fd: LongInt; Iovs, IovsLen, NWritten: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'fd_write';
function _FdRead(Fd: LongInt; Iovs, IovsLen, NRead: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'fd_read';
function _FdClose(Fd: LongInt): LongInt; external 'wasi_snapshot_preview1' name 'fd_close';
function _FdSeek(Fd: LongInt; Offset: Int64; Whence: LongInt; NewOffset: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'fd_seek';
function _FdFilestatGet(Fd: LongInt; Buf: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'fd_filestat_get';
function _FdFilestatSetSize(Fd: LongInt; Size: Int64): LongInt; external 'wasi_snapshot_preview1' name 'fd_filestat_set_size';
function _PathOpen(Fd, DirFlags: LongInt; Path, PathLen: Cardinal; OFlags: LongInt; RightsBase, RightsInheriting: Int64;
  FdFlags: LongInt; FdPtr: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'path_open';
function _PathUnlinkFile(Fd: LongInt; Path, PathLen: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'path_unlink_file';
function _PathRename(Fd: LongInt; OldPath, OldLen: Cardinal; NewFd: LongInt; NewPath, NewLen: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'path_rename';
function _PathCreateDirectory(Fd: LongInt; Path, PathLen: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'path_create_directory';
function _PathRemoveDirectory(Fd: LongInt; Path, PathLen: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'path_remove_directory';
function _PathFilestatGet(Fd, Flags: LongInt; Path, PathLen, Buf: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'path_filestat_get';
function _ArgsSizesGet(Count, BufSize: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'args_sizes_get';
function _ArgsGet(Argv, ArgvBuf: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'args_get';
function _EnvironSizesGet(Count, BufSize: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'environ_sizes_get';
function _EnvironGet(Environ, EnvironBuf: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'environ_get';
function _ClockTimeGet(Id: LongInt; Precision: Int64; Time: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'clock_time_get';
function _PollOneoff(InPtr, OutPtr, NSubs, NEvents: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'poll_oneoff';
function _FdReaddir(Fd: LongInt; Buf, BufLen: Cardinal; Cookie: Int64; BufUsed: Cardinal): LongInt; external 'wasi_snapshot_preview1' name 'fd_readdir';
procedure _ProcExit(Code: LongInt); external 'wasi_snapshot_preview1' name 'proc_exit';
{$ENDIF}


type
  PLongInt = ^LongInt;
  PCardinal = ^Cardinal;
  PFreeBlock = ^TFreeBlock;
  TFreeBlock = record
    Next: PFreeBlock;
    Size: Cardinal
  end;
  TSetBytes = array[0..31] of Byte;

  TFileRec = _TFileRec;
  TTextRec = _TTextRec;

const
{$IFDEF CPU64}
  HeapTop = $7FFFFFFF0000;
{$ELSE}
  { hoechste Adresse des Heaps (vorzeichenlos, eine Seite unter 4 GB) }
  HeapTop = $FFFF0000;
{$ENDIF}
  PageSize = 65536;
  MinBlockSize = SizeOf(TFreeBlock); { 8 Byte bei 32 Bit, 16 Byte bei 64 Bit }

  _FileRecSize = SizeOf(TFileRec);
  _TextRecSize = SizeOf(TTextRec);

  fmClosed = _fmClosed;
  fmInput = _fmInput;
  fmOutput = _fmOutput;
  fmInOut = _fmInOut;
  RootFd = 3;  { erstes vorgeoeffnetes Verzeichnis (der Runner bindet es ein) }

  { Abstand der argv- bzw. environ-Zeiger im Speicher }
  ArgStride = SizeOf(Pointer);
  EnvStride = SizeOf(Pointer);

  { WASI-Rechte: fd_read, fd_seek, fd_tell, fd_filestat_get; zum Schreiben
    zusaetzlich fd_datasync, fd_sync, fd_write, fd_filestat_set_size }
  RightsRead = $200026;
  RightsWrite = $600077;
  RightsWriteOnly = $600075;   { RightsWrite ohne fd_read }

var
  InOutRes: Integer;     { Fehler der letzten E/A, bis IOResult }
  CurDir: _TPathBuf; CurLen: Integer;   { aktuelles Verzeichnis (rtl/pathcore.inc) }
  IoVec: record
    Buf, Len: Cardinal
  end;
  IoCount: Cardinal;
  ArgCount: LongInt;
  ArgPtrs, ArgBuf: Cardinal;
  EnvN: LongInt;
  EnvPtrs: Cardinal;
  HeapPtr: Cardinal;      { erste Adresse oberhalb aller vergebenen Bloecke }
  HeapEnd: Cardinal;      { Ende des vorhandenen Speichers }
  HeapLimit: Cardinal;    { Obergrenze: HeapTop, unter win32 das Ende der Reserve, mit heapmax enger }
  FreeList: PFreeBlock;  { freie Bloecke unterhalb von HeapPtr, nach Adresse sortiert }

{ ------------------------------------------------------------------ Heap }

{ Bloecke haben keinen Kopf: Wie in TP gibt der Aufrufer bei der Freigabe die
  Groesse an. Groessen werden auf MinBlockSize (8 Byte bei 32 Bit, 16 Byte
  bei 64 Bit) aufgerundet; ein freier Block traegt Nachfolger und Groesse in
  seinen ersten MinBlockSize Byte. }

function _RoundAlign(Size: Cardinal): Cardinal;
var
  Mask: Cardinal;
begin
  if Size = 0 then
    Size := 1;
  Mask := MinBlockSize - 1;
  _RoundAlign := (Size + Mask) and not Mask
end;

{ leer; nach memory.grow hat der Host nichts mehr zu tun }
procedure MemGrown; forward;

function _GetMem(Size: Cardinal): Pointer;
var
  Prev, Cur, Rest: PFreeBlock;
  Need, Avail: Cardinal;
begin
  _GetMem := nil;
  if Size > HeapTop then
    Exit;
  Size := _RoundAlign(Size);
  { first fit in der Freiliste }
  Prev := nil;
  Cur := FreeList;
  while Cur <> nil do
  begin
    if Cur^.Size >= Size then
    begin
      if Cur^.Size - Size >= MinBlockSize then
      begin
        Rest := PFreeBlock(Cardinal(Cur) + Size);
        Rest^.Next := Cur^.Next;
        Rest^.Size := Cur^.Size - Size
      end
      else
        Rest := Cur^.Next;
      if Prev = nil then
        FreeList := Rest
      else
        Prev^.Next := Rest;
      _GetMem := Cur;
      Exit
    end;
    Prev := Cur;
    Cur := Cur^.Next
  end;
  { sonst oben anfuegen, bei Bedarf Speicher nachfordern (ueberlaufsicher) }
  if Size > HeapLimit - HeapPtr then
    Exit;
  Avail := HeapEnd - HeapPtr;
  if Size > Avail then
  begin
    Need := (Size - Avail + PageSize - 1) div PageSize;
    if _MemGrow(Need) < 0 then
      Exit;
    MemGrown;
    HeapEnd := HeapEnd + Need * PageSize
  end;
  _GetMem := Pointer(HeapPtr);
  HeapPtr := HeapPtr + Size
end;

procedure _FreeMem(P: Pointer; Size: Cardinal);
var
  B, Prev, Cur: PFreeBlock;
  A: Cardinal;
begin
  A := Cardinal(P); if Size = 0 then Exit; { kein Block, siehe _NewMem }
  { Nur Bloecke des Heaps duerfen zurueck (Runtime error 204 wie TP, Etappe 19):
    nicht unter dem Heap-Anfang (Literale, globale und lokale Variablen) und
    nicht ab HeapPtr. }
  if (A < _HeapBase) or (A >= HeapPtr) then
    _RunError(204);
  Size := _RoundAlign(Size);
  B := PFreeBlock(P);
  B^.Size := Size;
  { sortiert einfuegen }
  Prev := nil;
  Cur := FreeList;
  while (Cur <> nil) and (Cardinal(Cur) < A) do
  begin
    Prev := Cur;
    Cur := Cur^.Next
  end;
  B^.Next := Cur;
  if Prev = nil then
    FreeList := B
  else
    Prev^.Next := B;
  { mit dem Nachfolger verschmelzen }
  if (Cur <> nil) and (A + B^.Size = Cardinal(Cur)) then
  begin
    B^.Size := B^.Size + Cur^.Size;
    B^.Next := Cur^.Next
  end;
  { mit dem Vorgaenger verschmelzen }
  if (Prev <> nil) and (Cardinal(Prev) + Prev^.Size = A) then
  begin
    Prev^.Size := Prev^.Size + B^.Size;
    Prev^.Next := B^.Next;
    B := Prev
  end;
  { ein Block am oberen Ende geht an HeapPtr zurueck }
  if Cardinal(B) + B^.Size = HeapPtr then
  begin
    HeapPtr := Cardinal(B);
    if FreeList = B then
      FreeList := nil
    else
    begin
      Cur := FreeList;
      while Cur^.Next <> B do
        Cur := Cur^.Next;
      Cur^.Next := nil
    end
  end
end;

procedure _Mark(var P: Pointer);
begin
  P := Pointer(HeapPtr)
end;

procedure _Release(P: Pointer);
var
  Prev, Cur: PFreeBlock;
begin
  { TP-ANNAHME: Release verwirft auch freie Bloecke oberhalb von P. }
  HeapPtr := Cardinal(P);
  Prev := nil;
  Cur := FreeList;
  while (Cur <> nil) and (Cardinal(Cur) < HeapPtr) do
  begin
    Prev := Cur;
    Cur := Cur^.Next
  end;
  if Prev = nil then
    FreeList := nil
  else
    Prev^.Next := nil
end; {$I heap.inc}

function _MemAvail: Cardinal;
var
  Cur: PFreeBlock;
  Sum: Cardinal;
begin
  Sum := HeapLimit - HeapPtr;
  Cur := FreeList;
  while Cur <> nil do
  begin
    Sum := Sum + Cur^.Size;
    Cur := Cur^.Next
  end;
  _MemAvail := Sum
end;

function _MaxAvail: Cardinal;
var
  Cur: PFreeBlock;
  Max: Cardinal;
begin
  Max := HeapLimit - HeapPtr;
  Cur := FreeList;
  while Cur <> nil do
  begin
    if Cur^.Size > Max then
      Max := Cur^.Size;
    Cur := Cur^.Next
  end;
  _MaxAvail := Max
end;

{ --------------------------------------------------------------- Strings }

{ Zuweisung mit Kuerzung auf die deklarierte Laenge Max. }
procedure _StrAssign(var Dst: string; const Src: string; Max: LongInt);
var
  N: Integer;
begin
  N := Length(Src);
  if N > Max then
    N := Max;
  if N > 0 then
    Move(Src[1], Dst[1], N);
  Dst[0] := Chr(N)
end;

{ Dst := A + B, gekuerzt auf 255 Zeichen. Dst ist nie A oder B. }
procedure _StrConcat(var Dst: string; const A, B: string);
var
  LA, LB: Integer;
begin
  LA := Length(A);
  LB := Length(B);
  if LA + LB > 255 then
    LB := 255 - LA;
  if LA > 0 then
    Move(A[1], Dst[1], LA);
  if LB > 0 then
    Move(B[1], Dst[LA + 1], LB);
  Dst[0] := Chr(LA + LB)
end;

{ Vergleich nach Bytes: -1, 0 oder 1. }
function _StrCmp(const A, B: string): LongInt;
var
  I, N: Integer;
begin
  N := Length(A);
  if Length(B) < N then
    N := Length(B);
  for I := 1 to N do
    if A[I] <> B[I] then
    begin
      if A[I] < B[I] then
        _StrCmp := -1
      else
        _StrCmp := 1;
      Exit
    end;
  if Length(A) < Length(B) then
    _StrCmp := -1
  else if Length(A) > Length(B) then
    _StrCmp := 1
  else
    _StrCmp := 0
end;

function _StrCopy(const S: string; Index, Count: LongInt): string;
var
  L: Integer;
begin
  L := Length(S);
  { TP-ANNAHME: Ein Index unter 1 zaehlt wie 1. }
  if Index < 1 then
    Index := 1;
  if (Index > L) or (Count <= 0) then
    Count := 0
  else if Count > L - Index + 1 then
    Count := L - Index + 1;
  if Count > 0 then
    Move(S[Index], Result[1], Count);
  Result[0] := Chr(Count)
end;

function _StrPos(const Sub, S: string): Integer;
var
  I, J, LSub: Integer;
  Equal: Boolean;
begin
  _StrPos := 0;
  LSub := Length(Sub);
  if LSub = 0 then
    Exit;
  for I := 1 to Length(S) - LSub + 1 do
  begin
    Equal := True;
    J := 1;
    while Equal and (J <= LSub) do
      if S[I + J - 1] <> Sub[J] then
        Equal := False
      else
        Inc(J);
    if Equal then
    begin
      _StrPos := I;
      Exit
    end
  end
end;

procedure _StrDelete(var S: string; Index, Count: LongInt);
var
  L: Integer;
begin
  L := Length(S);
  { TP-ANNAHME: Ein Index ausserhalb von 1..Length(S) loescht nichts. }
  if (Index < 1) or (Index > L) or (Count <= 0) then
    Exit;
  if Count > L - Index + 1 then
    Count := L - Index + 1;
  Move(S[Index + Count], S[Index], L - Index - Count + 1);
  S[0] := Chr(L - Count)
end;

{ Fuegt Src vor Position Index in S ein; S hat die deklarierte Laenge Max. }
procedure _StrInsert(const Src: string; var S: string; Index, Max: LongInt);
var
  L, LSrc, Tail: Integer;
begin
  L := Length(S);
  LSrc := Length(Src);
  if LSrc = 0 then
    Exit;
  if Index < 1 then
    Index := 1;
  if Index > L then
    Index := L + 1;
  if Index > Max then
    Exit;
  Tail := L - Index + 1;
  if Index - 1 + LSrc > Max then
    LSrc := Max - Index + 1;
  if Index - 1 + LSrc + Tail > Max then
    Tail := Max - Index + 1 - LSrc;
  if Tail > 0 then
    Move(S[Index], S[Index + LSrc], Tail);
  Move(Src[1], S[Index], LSrc);
  S[0] := Chr(Index - 1 + LSrc + Tail)
end;

{ ---------------------------------------------------------------- Mengen }

procedure _SetRange(var S: TSetBytes; Lo, Hi: LongInt);
var
  I: Integer;
begin
  if Lo < 0 then
    Lo := 0;
  if Hi > 255 then
    Hi := 255;
  for I := Lo to Hi do
    S[I shr 3] := S[I shr 3] or (1 shl (I and 7))
end;

{ -------------------------------------------------------------- Zeichen }

function _UpCase(C: Char): Char;
begin
  if (C >= 'a') and (C <= 'z') then
    _UpCase := Chr(Ord(C) - 32)
  else
    _UpCase := C
end;

{ ------------------------------------------------------- Zahl in Text }

{ Ganzzahl als Text, fuer alle Ganzzahltypen (LongInt wird erweitert). }
function _IntStr(V: Int64; Width: LongInt): string;
var
  D: LongInt;
  Neg: Boolean;
begin
  Result := '';
  if V = 0 then
    Result := '0';
  Neg := V < 0;
  while V <> 0 do
  begin
    D := V mod 10;     { negativ bei negativem V; so passt auch Low(Int64) }
    if D < 0 then
      D := -D;
    Result := Chr(48 + D) + Result;
    V := V div 10
  end;
  if Neg then
    Result := '-' + Result;
  while Length(Result) < Width do
    Result := ' ' + Result
end;

{ Liefert die ersten 17 signifikanten Dezimalziffern von V > 0 und den
  Exponenten mit V = 0.Ziffern * 10^Exp10; fuer V = 0 ist Digits leer. }
procedure RealDigits(V: Real; var Digits: string; var Exp10: LongInt);
var
  M: Real;
  E, I, D: LongInt;
begin
  Digits := '';
  Exp10 := 0;
  if V = 0 then
    Exit;
  M := V;
  E := 0;
  while M >= 1E16 do
  begin
    M := M / 1E16;
    E := E + 16
  end;
  while M >= 10 do
  begin
    M := M / 10;
    Inc(E)
  end;
  while M < 1E-15 do
  begin
    M := M * 1E16;
    E := E - 16
  end;
  while M < 1 do
  begin
    M := M * 10;
    Dec(E)
  end;
  for I := 1 to 17 do
  begin
    D := Trunc(M);
    if D > 9 then
      D := 9;
    Digits := Digits + Chr(48 + D);
    M := (M - D) * 10
  end;
  Exp10 := E + 1
end;

{ Behaelt Keep Ziffern und rundet halbe Werte von null weg (wie TP). }
procedure RoundDigits(var Digits: string; Keep: LongInt; var Exp10: LongInt);
var
  I: LongInt;
  Up: Boolean;
begin
  if Keep < 0 then
  begin
    Digits := '';
    Exit
  end;
  if Keep >= Length(Digits) then
    Exit;
  Up := Digits[Keep + 1] >= '5';
  Digits[0] := Chr(Keep);
  if Up then
  begin
    I := Keep;
    while (I >= 1) and (Digits[I] = '9') do
    begin
      Digits[I] := '0';
      Dec(I)
    end;
    if I < 1 then
    begin
      Digits := '1' + Digits;
      Inc(Exp10)
    end
    else
      Digits[I] := Succ(Digits[I])
  end
end;

{ Formatiert wie Write/Str: mit Prec >= 0 als Festkommazahl, sonst in
  Exponentialschreibweise (Breite 17, wenn Width < 0), rechtsbuendig. }
function _RealStr(V: Real; Width, Prec: LongInt): string;
var
  Neg: Boolean;
  Digits, Frac, T: string;
  Exp10, N, X, I, W: LongInt;
begin
  if V <> V then
    Result := 'NaN'
  else if (V <> 0) and (V * 0 <> 0) then
  begin
    if V > 0 then
      Result := '+Inf'
    else
      Result := '-Inf'
  end
  else
  begin
    Neg := V < 0;
    if Neg then
      V := -V;
    RealDigits(V, Digits, Exp10);
    if Prec >= 0 then
    begin
      RoundDigits(Digits, Exp10 + Prec, Exp10);
      while (Length(Digits) < Exp10 + Prec) and (Length(Digits) < 255) do
        Digits := Digits + '0';
      if Exp10 > 0 then
      begin
        Result := Copy(Digits, 1, Exp10);
        Frac := Copy(Digits, Exp10 + 1, Prec)
      end
      else
      begin
        Result := '0';
        Frac := '';
        for I := 1 to -Exp10 do
          Frac := Frac + '0';
        Frac := Copy(Frac + Digits, 1, Prec)
      end;
      while Length(Frac) < Prec do
        Frac := Frac + '0';
      if Prec > 0 then
        Result := Result + '.' + Frac;
      if Neg then
        for I := 1 to Length(Digits) do
          if Digits[I] <> '0' then
          begin
            Result := '-' + Result;
            Break
          end
    end
    else
    begin
      W := Width;
      if W < 0 then
        W := 17;
      N := W - 7;
      if N < 1 then
        N := 1;
      if Digits = '' then
      begin
        Digits := '0';
        Exp10 := 1
      end;
      RoundDigits(Digits, N + 1, Exp10);
      while Length(Digits) < N + 1 do
        Digits := Digits + '0';
      X := Exp10 - 1;
      if Neg then
        Result := '-'
      else
        Result := ' ';
      Result := Result + Digits[1] + '.' + Copy(Digits, 2, N) + 'E';
      if X < 0 then
      begin
        Result := Result + '-';
        X := -X
      end
      else
        Result := Result + '+';
      T := _IntStr(X, 2);
      if T[1] = ' ' then
        T[1] := '0';
      Result := Result + T
    end
  end;
  while Length(Result) < Width do
    Result := ' ' + Result
end;

{ ------------------------------------------------------- Text in Zahl }

function Digit(C: Char): LongInt;
begin
  case C of
    '0'..'9': Digit := Ord(C) - Ord('0');
    'A'..'F': Digit := Ord(C) - Ord('A') + 10;
    'a'..'f': Digit := Ord(C) - Ord('a') + 10;
  else
    Digit := -1
  end
end;

{ Val fuer Ganzzahlen: dezimal oder $hex, Code = Position des ersten
  ungueltigen Zeichens oder 0. }
{ Ueberspringt fuehrende Leerzeichen und ein Vorzeichen; liefert den Index
  dahinter und in Neg, ob es "-" war (Val). }
function SkipSign(const S: string; var Neg: Boolean): Integer;
var
  I: Integer;
begin
  I := 1;
  while (I <= Length(S)) and (S[I] = ' ') do
    Inc(I);
  Neg := False;
  if (I <= Length(S)) and ((S[I] = '-') or (S[I] = '+')) then
  begin
    Neg := S[I] = '-';
    Inc(I)
  end;
  SkipSign := I
end;

{ Liest eine Ganzzahl fuer Val: [Leerzeichen] [Vorzeichen] [$] Ziffern. Das
  Ergebnis ist der Betrag; MaxPos und MaxNeg begrenzen ihn fuer positive und
  negative Zahlen. Hexadezimal zaehlen nur die Ziffern ohne fuehrende Nullen,
  hoechstens HexDigits ($FFFFFFFF = -1 bei LongInt), und MaxNeg = 0 verbietet
  negative Werte. Code ist bei einem ungueltigen Zeichen dessen Position. Bei
  Ueberlauf ist es wie in TP 7 (Etappe 49) die Position der Ziffer, wenn schon
  das Zehnfache des bisherigen Werts zu gross ist oder es eine Hexziffer zu
  viel ist, und die Position dahinter, wenn erst das Ergebnis mit dieser
  Ziffer nicht passt. }
function ValMagnitude(const S: string; var Code: Integer; var Neg: Boolean;
  MaxPos, MaxNeg: QWord; HexDigits: LongInt): QWord;
var
  I, N, D, Base, Digits: LongInt;
  V, Limit, Limit10: QWord;
begin
  ValMagnitude := 0;
  Code := 0;
  N := Length(S);
  I := SkipSign(S, Neg);
  Base := 10;
  if (I <= N) and (S[I] = '$') then
  begin
    Base := 16;
    Inc(I)
  end;
  if I > N then
  begin
    Code := I;
    Exit
  end;
  Limit := MaxPos;
  if Neg then
    Limit := MaxNeg;
  Limit10 := Limit div 10;
  V := 0;
  Digits := 0;
  while I <= N do
  begin
    D := Digit(S[I]);
    if (D < 0) or (D >= Base) then
    begin
      Code := I;
      Exit
    end;
    if Base = 16 then
    begin
      if (V <> 0) or (D <> 0) then
        Inc(Digits);
      if Digits > HexDigits then
        Code := I
      else if (Digits > 0) and (Limit = 0) then
        Code := I + 1;
      V := (V shl 4) or QWord(D)
    end
    else if V > Limit10 then
      Code := I
    else
    begin
      V := V * 10;
      if QWord(D) > Limit - V then
        Code := I + 1;
      V := V + QWord(D)
    end;
    if Code <> 0 then
      Exit;
    Inc(I)
  end;
  ValMagnitude := V
end;

{ Val fuer Int64: dezimal im Bereich von Int64, hexadezimal bis 16 Ziffern
  ($FFFFFFFFFFFFFFFF = -1). }
function _ValInt64(const S: string; var Code: Integer): Int64;
var
  V: Int64;
  Neg: Boolean;
begin
  V := Int64(ValMagnitude(S, Code, Neg, $7FFFFFFFFFFFFFFF, $8000000000000000, 16));
  if Neg then
    V := -V;
  _ValInt64 := V
end;

{ Val fuer LongInt und kleinere Typen: dezimal im Bereich von LongInt,
  hexadezimal bis 8 Ziffern ($FFFFFFFF = -1). }
function _ValInt(const S: string; var Code: Integer): LongInt;
var
  V: LongInt;
  Neg: Boolean;
begin
  V := LongInt(ValMagnitude(S, Code, Neg, MaxLongInt, 2147483648, 8));
  if Neg then
    V := -V;
  _ValInt := V
end;

{ Val fuer LongWord (Etappe 27): 0..4294967295, auch hexadezimal.
  TP-ANNAHME: Ein negativer Wert ist ein Ueberlauf. }
function _ValLongWord(const S: string; var Code: Integer): LongInt;
var
  Neg: Boolean;
begin
  _ValLongWord := LongInt(ValMagnitude(S, Code, Neg, 4294967295, 0, 8))
end;

function Pow10(N: LongInt): Real;
var
  R: Real;
begin
  R := 1;
  while N >= 16 do
  begin
    R := R * 1E16;
    N := N - 16
  end;
  while N > 0 do
  begin
    R := R * 10;
    Dec(N)
  end;
  Pow10 := R
end;

{ Val fuer Real: [Vorzeichen] Ziffern [. Ziffern] [E [Vorzeichen] Ziffern].
  Wie in TP duerfen die Ziffern vor und hinter dem Punkt fehlen, auch beide
  ('.5', '5.', '.' = 0; Etappe 49). }
function _ValReal(const S: string; var Code: Integer): Real;
var
  I, N, Scale, E, D: LongInt;
  M: Real;
  Neg, ENeg: Boolean;
begin
  _ValReal := 0;
  Code := 0;
  N := Length(S);
  I := SkipSign(S, Neg);
  if (I > N) or ((S[I] < '0') or (S[I] > '9')) and (S[I] <> '.') then
  begin
    Code := I;
    Exit
  end;
  M := 0;
  Scale := 0;
  while (I <= N) and (S[I] >= '0') and (S[I] <= '9') do
  begin
    M := M * 10 + (Ord(S[I]) - Ord('0'));
    Inc(I)
  end;
  if (I <= N) and (S[I] = '.') then
  begin
    Inc(I);
    while (I <= N) and (S[I] >= '0') and (S[I] <= '9') do
    begin
      M := M * 10 + (Ord(S[I]) - Ord('0'));
      Dec(Scale);
      Inc(I)
    end
  end;
  if (I <= N) and ((S[I] = 'E') or (S[I] = 'e')) then
  begin
    Inc(I);
    ENeg := False;
    if (I <= N) and ((S[I] = '-') or (S[I] = '+')) then
    begin
      ENeg := S[I] = '-';
      Inc(I)
    end;
    if (I > N) or (S[I] < '0') or (S[I] > '9') then
    begin
      Code := I;
      Exit
    end;
    E := 0;
    while (I <= N) and (S[I] >= '0') and (S[I] <= '9') do
    begin
      D := Ord(S[I]) - Ord('0');
      if E < 10000 then
        E := E * 10 + D;
      Inc(I)
    end;
    if ENeg then
      E := -E;
    Scale := Scale + E
  end;
  if I <= N then
  begin
    Code := I;
    Exit
  end;
  if Scale > 0 then
    M := M * Pow10(Scale)
  else if Scale < 0 then
  begin
    while Scale < -22 do
    begin
      M := M / 1E22;
      Scale := Scale + 22
    end;
    M := M / Pow10(-Scale)
  end;
  if Neg then
    M := -M;
  _ValReal := M
end;

{ ======================================================= unterste Schicht
  Konsole, Eingabe, Uhr, Argumente und Warten ueber WASI bzw. unter win32
  ueber die Windows-API (Etappe 25). Ergebnisse
  sind WASI-Fehlernummern (0 = Erfolg); Pfade sind schon aufgeloest. }

{ u64 aus zwei LongInt als Real }
function U64(Lo, Hi: LongInt): Real;
var
  L: Real;
begin
  L := Lo;
  if L < 0 then
    L := L + 4294967296.0;
  U64 := Hi * 4294967296.0 + L
end; {$I pathcore.inc}

{$IFDEF MSWINDOWS}
{ Handle 0 bis 2 sind die Standard-Handles der Konsole (Etappe 23), alle
  anderen Handles von Windows (Etappe 25). }
function OsHandle(Fd: Integer): Integer;
begin
  if (Fd >= 0) and (Fd <= 2) then
    OsHandle := GetStdHandle(-10 - Fd)
  else
    OsHandle := Fd
end;
{$I windows/console.inc}
var
  LastOut: Char;   { letztes Byte auf stdout/stderr (#10 am Anfang), fuer die Fehlermeldung }

function SysWrite(Fd: Integer; Buf, Len: Cardinal; var Done: Cardinal): LongInt;
var
  N: LongWord;
begin
  SysWrite := 0;
  N := 0;
  if not ConWrite(Fd, Buf, Len, N) and (WriteFile(OsHandle(Fd), Buf, Len, Cardinal(@N), 0) = 0) then
    SysWrite := 29   { EIO }
  else
  begin
    Done := N;
    if ((Fd = 1) or (Fd = 2)) and (Done > 0) then
      LastOut := PChar(Ptr(0, Buf + Done - 1))^
  end
end;

function SysRead(Fd: Integer; Buf, Len: Cardinal; var Done: Cardinal): LongInt;
var
  N: LongWord;
begin
  SysRead := 0;
  Done := 0;
  N := 0;
  if ReadFile(OsHandle(Fd), Buf, Len, Cardinal(@N), 0) = 0 then
    case GetLastError of
      38, 109: ;      { ERROR_HANDLE_EOF, ERROR_BROKEN_PIPE: Ende der Eingabe }
    else
      SysRead := 29   { EIO }
    end
  else
    Done := N
end;

{ Fehlernummer von Windows (GetLastError) als WASI-Fehlernummer fuer
  IoError (Etappe 25). }
function WinErrno(E: LongInt): LongInt;
begin
  case E of
    0: WinErrno := 0;
    2, 123: WinErrno := 44;     { FILE_NOT_FOUND, INVALID_NAME }
    3, 206, 267: WinErrno := 54;   { PATH_NOT_FOUND, FILENAME_EXCED_RANGE, DIRECTORY }
    4: WinErrno := 33;          { TOO_MANY_OPEN_FILES }
    5, 32, 33: WinErrno := 2;   { ACCESS_DENIED, SHARING/LOCK_VIOLATION }
    80, 183: WinErrno := 20;    { FILE_EXISTS, ALREADY_EXISTS }
    145: WinErrno := 55;        { DIR_NOT_EMPTY }
  else
    WinErrno := 29              { EIO }
  end
end;

function SysErr: LongInt;
begin
  SysErr := WinErrno(GetLastError)
end;

type
  TWBuf = array[0..1023] of Word;   { UTF-16, nullterminiert }

{ UTF-8 -> UTF-16 in W; liefert die Adresse von W. }
function WStr(const S: string; var W: TWBuf): Cardinal;
var
  N: LongInt;
  T: string;
begin
  N := 0;
  T := S;
  if Length(T) > 0 then
    N := MultiByteToWideChar(65001, 0, Cardinal(@T[1]), Length(T), Cardinal(@W), High(W));
  W[N] := 0;
  WStr := Cardinal(@W)
end;

{ UTF-16 ab Adresse P (N Zeichen, -1 = bis #0) -> UTF-8, hoechstens 255 Bytes }
function UStr(P: Cardinal; N: LongInt): string;
var
  Buf: array[0..1023] of Char;
  L: LongInt;
begin
  L := WideCharToMultiByte(65001, 0, P, N, Cardinal(@Buf), SizeOf(Buf), 0, 0);
  if (N = -1) and (L > 0) then
    Dec(L);   { ohne #0 }
  if L > 255 then
    L := 255;
  if L < 0 then
    L := 0;
  Move(Buf, Result[1], L);
  Result[0] := Chr(L)
end; {$I windows/path.inc}

{ Konsole (Handle 0 bis 2) bleibt offen. }
function SysClose(Fd: Integer): LongInt;
begin
  SysClose := 0;
  if Fd > 2 then
    if CloseHandle(Fd) = 0 then
      SysClose := SysErr
end;

function SysSeek(Fd: Integer; Offset: Int64; Whence: LongInt; var NewOffset: Int64): LongInt;
begin
  SysSeek := 0;
  NewOffset := SetFilePointer(OsHandle(Fd), LongInt(Offset), 0, Whence);
  if NewOffset = -1 then
    SysSeek := SysErr
end;

function SysSize(Fd: Integer; var Size: Int64): LongInt;
begin
  SysSize := 0;
  Size := GetFileSize(OsHandle(Fd), 0);
  if Size = -1 then
    SysSize := SysErr
end;

{ FILETIME (100 ns seit 1601) als Nanosekunden seit 1970 }
function FileTimeNs(Lo, Hi: LongInt): Real;
begin
  FileTimeNs := (U64(Lo, Hi) - 116444736000000000.0) * 100
end;

{ Art, Groesse (ueber 2 GB als MaxLongInt) und Aenderungszeit aus den
  Attributen und den beiden Haelften der Groesse }
procedure WinInfo(Attr, SizeHi, SizeLo, TimeLo, TimeHi: LongInt; var Kind, Size: LongInt; var MTime: Real);
begin
  if Attr and $10 <> 0 then
    Kind := _KindDir
  else
    Kind := _KindFile;
  if (SizeHi <> 0) or (SizeLo < 0) then
    Size := MaxLongInt
  else
    Size := SizeLo;
  MTime := FileTimeNs(TimeLo, TimeHi)
end;

function SysStatFd(Fd: Integer; var Kind, Size: LongInt; var MTime: Real): LongInt;
var
  I: array[0..12] of LongInt;   { BY_HANDLE_FILE_INFORMATION }
begin
  SysStatFd := 0;
  if GetFileInformationByHandle(OsHandle(Fd), Cardinal(@I)) = 0 then
    SysStatFd := SysErr
  else
    WinInfo(I[0], I[8], I[9], I[5], I[6], Kind, Size, MTime)
end;

function SysStatP(P: PChar; var Kind, Size: LongInt; var MTime: Real): LongInt;
var
  W: TWPath;
  D: array[0..8] of LongInt;   { WIN32_FILE_ATTRIBUTE_DATA }
begin
  SysStatP := 0;
  if GetFileAttributesExW(WPath(P, W), 0, Cardinal(@D)) = 0 then
    SysStatP := SysErr
  else
    WinInfo(D[0], D[7], D[8], D[5], D[6], Kind, Size, MTime)
end;

{ Laenge setzen, ohne die Position zu aendern }
function SysSetSize(Fd: Integer; Size: Int64): LongInt;
var
  H: Integer;
  Cur: LongInt;
begin
  H := OsHandle(Fd);
  Cur := SetFilePointer(H, 0, 0, 1);
  SysSetSize := 0;
  if (SetFilePointer(H, LongInt(Size), 0, 0) = -1) or (SetEndOfFile(H) = 0) then
    SysSetSize := SysErr;
  if SetFilePointer(H, Cur, 0, 0) = -1 then;
end;

{ OFlags und Rechte wie bei WASI (path_open): O_CREAT 1, O_EXCL 4, O_TRUNC 8;
  fd_read 2, fd_write $40; FdFlags 1 = ans Ende. Geteilt zum Lesen,
  Schreiben und Loeschen wie unter POSIX. }
function SysOpenP(P: PChar; OFlags, Rights, FdFlags: LongInt; var Fd: Integer): LongInt;
var
  W: TWPath;
  Access, Disp: LongInt;
  H: Integer;
begin
  Access := 0;
  if Rights and 2 <> 0 then
    Access := Access or $80000000;   { GENERIC_READ }
  if Rights and $40 <> 0 then
    Access := Access or $40000000;   { GENERIC_WRITE }
  case OFlags and 13 of
    1: Disp := 4;        { OPEN_ALWAYS }
    5, 13: Disp := 1;    { CREATE_NEW }
    9: Disp := 2;        { CREATE_ALWAYS }
    8: Disp := 5;        { TRUNCATE_EXISTING }
  else
    Disp := 3            { OPEN_EXISTING }
  end;
  H := CreateFileW(WPath(P, W), Access, 7, 0, Disp, $80, 0);
  if H = -1 then
  begin
    SysOpenP := SysErr;
    Exit
  end;
  if FdFlags and 1 <> 0 then
    if SetFilePointer(H, 0, 0, 2) = -1 then;
  Fd := H;
  SysOpenP := 0
end;

function SysUnlinkP(P: PChar): LongInt;
var
  W: TWPath;
begin
  SysUnlinkP := 0;
  if DeleteFileW(WPath(P, W)) = 0 then
    SysUnlinkP := SysErr
end;

{ wie rename unter POSIX: ein vorhandenes Ziel wird ersetzt }
function SysRenameP(P, Q: PChar): LongInt;
var
  W, V: TWPath;
begin
  SysRenameP := 0;
  if MoveFileExW(WPath(P, W), WPath(Q, V), 1) = 0 then   { MOVEFILE_REPLACE_EXISTING }
    SysRenameP := SysErr
end;

function SysMkDirP(P: PChar): LongInt;
var
  W: TWPath;
begin
  SysMkDirP := 0;
  if CreateDirectoryW(WPath(P, W), 0) = 0 then
    SysMkDirP := SysErr
end;

function SysRmDirP(P: PChar): LongInt;
var
  W: TWPath;
begin
  SysRmDirP := 0;
  if RemoveDirectoryW(WPath(P, W)) = 0 then
    SysRmDirP := SysErr
end;

{$ELSE}
const
  ENOTCAPABLE = 76;

function WasiWrite(Fd: LongInt; Buf, Len: Cardinal; var Done: Cardinal): LongInt;
begin
  IoVec.Buf := Buf;
  IoVec.Len := Len;
  WasiWrite := _FdWrite(Fd, Cardinal(@IoVec), 1, Cardinal(@IoCount));
  Done := IoCount
end;

function WasiRead(Fd: LongInt; Buf, Len: Cardinal; var Done: Cardinal): LongInt;
begin
  IoVec.Buf := Buf;
  IoVec.Len := Len;
  WasiRead := _FdRead(Fd, Cardinal(@IoVec), 1, Cardinal(@IoCount));
  Done := IoCount
end;

{ Konsole (Handle 0 bis 2) bleibt offen. }
function SysClose(Fd: Integer): LongInt;
begin
  if Fd <= 2 then
    SysClose := 0
  else
    SysClose := _FdClose(Fd)
end;

function SysSeek(Fd: Integer; Offset: Int64; Whence: LongInt; var NewOffset: Int64): LongInt;
var
  R: Int64;
begin
  SysSeek := _FdSeek(Fd, Offset, Whence, Cardinal(@R));
  NewOffset := R
end;

function SysSize(Fd: Integer; var Size: Int64): LongInt;
var
  Stat: array[0..7] of Int64;
begin
  SysSize := _FdFilestatGet(Fd, Cardinal(@Stat));
  Size := Stat[4]   { size liegt bei Offset 32 }
end;

type
  TStat = array[0..15] of LongInt;   { filestat, 64 Byte }

{ Art aus einem WASI-filetype (3 Verzeichnis, 4 regulaere Datei) }
function KindOf(FileType: LongInt): LongInt;
begin
  case FileType and 255 of
    3: KindOf := _KindDir;
    4: KindOf := _KindFile;
  else
    KindOf := _KindOther
  end
end;

{ filestat (64 Byte) auswerten: Art aus filetype (Offset 16), Groesse
  (Offset 32, ueber 2 GB als MaxLongInt), Aenderungszeit mtim (Offset 48) }
procedure StatInfo(var St: TStat; var Kind, Size: LongInt; var MTime: Real);
begin
  Kind := KindOf(St[4]);
  if (St[9] <> 0) or (St[8] < 0) then
    Size := MaxLongInt
  else
    Size := St[8];
  MTime := U64(St[12], St[13])
end;

function SysStatFd(Fd: Integer; var Kind, Size: LongInt; var MTime: Real): LongInt;
var
  St: TStat;
begin
  SysStatFd := _FdFilestatGet(Fd, Cardinal(@St));
  StatInfo(St, Kind, Size, MTime)
end;

function SysStatP(P: PChar; var Kind, Size: LongInt; var MTime: Real): LongInt;
var
  St: TStat;
begin
  { Flag 1: symbolischen Verweisen folgen }
  SysStatP := _PathFilestatGet(RootFd, 1, Cardinal(P), ZLen(P), Cardinal(@St));
  StatInfo(St, Kind, Size, MTime)
end;

{ liest den Verzeichniseintrag ab Cookie; Next ist das Cookie des folgenden.
  Ergebnis 0 mit Eintrag (Name mit #0), -1 am Ende, sonst errno. Cookies
  haben 64 Bit (wazero zaehlt sie hoch, unter Linux d_off von getdents64). }
function SysReadDir(Fd: LongInt; Cookie: Int64; var Next: Int64; Name: PChar; var Kind: LongInt): LongInt;
var
  Buf: array[0..197] of LongInt;   { 792 Byte: Kopf 24 + Name bis _NameMax }
  Used: Cardinal;
  N: LongInt;
begin
  SysReadDir := _FdReaddir(Fd, Cardinal(@Buf), SizeOf(Buf), Cookie, Cardinal(@Used));
  if Result <> 0 then
    Exit;
  if Used < 24 then
  begin
    SysReadDir := -1;
    Exit
  end;
  Next := Int64(LongWord(Buf[0])) or (Int64(Buf[1]) shl 32);
  N := Buf[4];
  if N > Used - 24 then
    N := Used - 24;
  if N > _NameMax then
    N := _NameMax;
  { Name hinter dem Kopf von 24 Byte }
  Move(Buf[6], Name^, N);
  Name[N] := #0;
  Kind := KindOf(Buf[5])
end;

function SysSetSize(Fd: Integer; Size: Int64): LongInt;
begin
  SysSetSize := _FdFilestatSetSize(Fd, Size)
end;

function SysOpenP(P: PChar; OFlags, Rights, FdFlags: LongInt; var Fd: Integer): LongInt;
var
  R: LongInt;
begin
  SysOpenP := _PathOpen(RootFd, 1, Cardinal(P), ZLen(P), OFlags, Rights, Rights, FdFlags, Cardinal(@R));
  Fd := R
end;

function SysUnlinkP(P: PChar): LongInt;
begin
  SysUnlinkP := _PathUnlinkFile(RootFd, Cardinal(P), ZLen(P))
end;

function SysRenameP(P, Q: PChar): LongInt;
begin
  SysRenameP := _PathRename(RootFd, Cardinal(P), ZLen(P), RootFd, Cardinal(Q), ZLen(Q))
end;

function SysMkDirP(P: PChar): LongInt;
begin
  SysMkDirP := _PathCreateDirectory(RootFd, Cardinal(P), ZLen(P))
end;

function SysRmDirP(P: PChar): LongInt;
begin
  SysRmDirP := _PathRemoveDirectory(RootFd, Cardinal(P), ZLen(P))
end;


function SysWrite(Fd: Integer; Buf, Len: Cardinal; var Done: Cardinal): LongInt;
begin
  SysWrite := WasiWrite(Fd, Buf, Len, Done)
end;

function SysRead(Fd: Integer; Buf, Len: Cardinal; var Done: Cardinal): LongInt;
begin
  SysRead := WasiRead(Fd, Buf, Len, Done)
end;
{$ENDIF}

procedure MemGrown;
begin
end;

{$IFDEF MSWINDOWS}
type
  PWord16 = ^Word;

function _Clock(Id: LongInt): Real;
var
  T: array[0..1] of LongInt;
begin
  if Id = 0 then
  begin
    GetSystemTimeAsFileTime(Cardinal(@T));
    _Clock := FileTimeNs(T[0], T[1])
  end
  else
    _Clock := U64(GetTickCount, 0) * 1E6
end;

{ Zeichen eines UTF-16-Strings ab P bis #0 }
function WLen(P: Cardinal): Cardinal;
var
  N: Cardinal;
begin
  N := 0;
  while PWord16(Ptr(0, P + 2 * N))^ <> 0 do
    Inc(N);
  WLen := N
end;

{ N UTF-16-Zeichen ab P als UTF-8 mit #0 in neuem Speicher; liefert die
  Adresse }
function UBlock(P, N: Cardinal): Cardinal;
var
  L: LongInt;
  D: Cardinal;
begin
  L := 0;
  if N > 0 then
    L := WideCharToMultiByte(65001, 0, P, N, 0, 0, 0, 0);
  D := Cardinal(_GetMem(Cardinal(L) + 1));
  if L > 0 then
    L := WideCharToMultiByte(65001, 0, P, N, D, L, 0, 0);
  PChar(Ptr(0, D + Cardinal(L)))^ := #0;
  UBlock := D
end;

{ Umgebung aus GetEnvironmentStringsW; Eintraege mit "=" am Anfang
  (Verzeichnisse der Laufwerke) zaehlen nicht. }
procedure SysEnv;
var
  B, P, N: Cardinal;
  Count: LongInt;
begin
  B := GetEnvironmentStringsW;
  if B = 0 then
    Exit;
  Count := 0;
  P := B;
  while PWord16(Ptr(0, P))^ <> 0 do
  begin
    N := WLen(P);
    if PWord16(Ptr(0, P))^ <> Ord('=') then
      Inc(Count);
    P := P + 2 * (N + 1)
  end;
  EnvPtrs := Cardinal(_GetMem(Cardinal(Count) * EnvStride + EnvStride));
  EnvN := 0;
  P := B;
  while PWord16(Ptr(0, P))^ <> 0 do
  begin
    N := WLen(P);
    if PWord16(Ptr(0, P))^ <> Ord('=') then
    begin
      PCardinal(Ptr(0, EnvPtrs + Cardinal(EnvN) * EnvStride))^ := UBlock(P, N);
      Inc(EnvN)
    end;
    P := P + 2 * (N + 1)
  end;
  if FreeEnvironmentStringsW(B) = 0 then;
end;

{ Argumente aus GetCommandLineW, zerlegt nach den Regeln von
  CommandLineToArgvW: Leerraum trennt, Anfuehrungszeichen schalten um;
  2n Rueckstriche vor " ergeben n und schalten um, 2n+1 ergeben n und ein
  "; "" in Anfuehrungszeichen ist ein ". Der Programmname endet ohne diese
  Regeln am Leerraum. ParamStr(0) ist wie in TP der volle Pfad der .exe. }
procedure SysArgs;
var
  Src, Dst: PChar;
  I, K, Slashes: LongInt;
  L: Cardinal;
  Quoted, First: Boolean;
  Name: TWBuf;

  procedure Emit(C: Char);
  begin
    Dst^ := C;
    Dst := Dst + 1
  end;

begin
  Src := PChar(Ptr(0, UBlock(GetCommandLineW, WLen(GetCommandLineW))));
  L := 0;
  while Src[L] <> #0 do
    Inc(L);
  ArgBuf := Cardinal(_GetMem(L + 2));
  ArgPtrs := Cardinal(_GetMem(ArgStride * (L + 2)));
  ArgCount := 0;
  Dst := PChar(Ptr(0, ArgBuf));
  I := 0;
  First := True;
  while True do
  begin
    while (Src[I] = ' ') or (Src[I] = #9) do
      Inc(I);
    if Src[I] = #0 then
      Break;
    PCardinal(Ptr(0, ArgPtrs + ArgStride * Cardinal(ArgCount)))^ := Cardinal(Dst);
    Inc(ArgCount);
    Quoted := False;
    while (Src[I] <> #0) and (Quoted or ((Src[I] <> ' ') and (Src[I] <> #9))) do
      if First then
      begin
        if Src[I] = '"' then
          Quoted := not Quoted
        else
          Emit(Src[I]);
        Inc(I)
      end
      else if Src[I] = '\' then
      begin
        Slashes := 0;
        while Src[I] = '\' do
        begin
          Inc(Slashes);
          Inc(I)
        end;
        if Src[I] = '"' then
        begin
          for K := 1 to Slashes div 2 do
            Emit('\');
          if Odd(Slashes) then
          begin
            Emit('"');
            Inc(I)
          end
        end
        else
          for K := 1 to Slashes do
            Emit('\')
      end
      else if Src[I] = '"' then
      begin
        if Quoted and (Src[I + 1] = '"') then
        begin
          Emit('"');
          Inc(I, 2)
        end
        else
        begin
          Quoted := not Quoted;
          Inc(I)
        end
      end
      else
      begin
        Emit(Src[I]);
        Inc(I)
      end;
    Emit(#0);
    First := False
  end;
  K := GetModuleFileNameW(0, Cardinal(@Name), High(Name));
  if (K > 0) and (ArgCount > 0) then
    PCardinal(Ptr(0, ArgPtrs))^ := UBlock(Cardinal(@Name), K)
end;
{$ELSE}
function _Clock(Id: LongInt): Real;
var
  T: array[0..1] of LongInt;
  Lo: Real;
begin
  _Clock := 0;
  if _ClockTimeGet(Id, 1, Cardinal(@T)) = 0 then
  begin
    Lo := T[0];
    if Lo < 0 then
      Lo := Lo + 4294967296.0;
    _Clock := T[1] * 4294967296.0 + Lo
  end
end;

procedure SysEnv;
var
  Sizes: array[0..1] of Cardinal;
begin
  if _EnvironSizesGet(Cardinal(@Sizes[0]), Cardinal(@Sizes[1])) <> 0 then
    Exit;
  EnvN := Sizes[0];
  EnvPtrs := Cardinal(_GetMem(Sizes[0] * EnvStride + EnvStride));
  if _EnvironGet(EnvPtrs, Cardinal(_GetMem(Sizes[1] + 1))) <> 0 then
    EnvN := 0
end;

procedure SysArgs;
var
  Sizes: array[0..1] of Cardinal;
begin
  if _ArgsSizesGet(Cardinal(@Sizes[0]), Cardinal(@Sizes[1])) <> 0 then
    Exit;
  ArgCount := Sizes[0];
  ArgPtrs := Cardinal(_GetMem(Sizes[0] * ArgStride + ArgStride));
  ArgBuf := Cardinal(_GetMem(Sizes[1] + 1));
  if _ArgsGet(ArgPtrs, ArgBuf) <> 0 then
    ArgCount := 0
end;

{$ENDIF}

{$IFDEF MSWINDOWS}
procedure _Sleep(MS: LongInt);
begin
  if MS > 0 then
    WinSleep(MS)
end;
{$ELSE}
{ Wartet MS Millisekunden: ein Abo auf die monotone Uhr mit relativer
  Frist, poll_oneoff blockiert bis dahin. }
procedure _Sleep(MS: LongInt);
var
  Sub: array[0..11] of LongInt;   { subscription, 48 Byte }
  Ev: array[0..7] of LongInt;     { event, 32 Byte }
  N: Cardinal;
  T: Real;
begin
  if MS <= 0 then
    Exit;
  FillChar(Sub, SizeOf(Sub), 0);
  Sub[4] := 1;                      { clock_id: monotonic }
  T := MS * 1E6;                    { Nanosekunden }
  Sub[7] := Trunc(T / 4294967296.0);
  T := T - Sub[7] * 4294967296.0;
  if T >= 2147483648.0 then
    T := T - 4294967296.0;
  Sub[6] := Trunc(T);
  if _PollOneoff(Cardinal(@Sub), Cardinal(@Ev), 1, Cardinal(@N)) <> 0 then;
end;
{$ENDIF}


{ ------------------------------------------------------------- Dateien }

function IoError(Errno, Default: LongInt): Integer;
begin
  case Errno of
    0: IoError := 0;
    44: IoError := 2;                 { ENOENT: Datei nicht gefunden }
    37, 54: IoError := 3;             { ENAMETOOLONG, ENOTDIR: Pfad nicht gefunden }
    33: IoError := 4;                 { EMFILE: zu viele offene Dateien }
    2, 20, 31, 55, 63, 76: IoError := 5; { Zugriff verweigert }
  else
    IoError := Default
  end
end;

function IsAssigned(Mode: LongInt): Boolean;
begin
  IsAssigned := (Mode >= fmClosed) and (Mode <= fmInOut)
end;

{ Bereit fuer eine Dateioperation: kein offener E/A-Fehler, und die Datei
  ist mit Assign zugewiesen (sonst E/A-Fehler Err: 102 beim Oeffnen, 2 bei
  Erase und Rename wie TP 7.0). }
function IoReady(Mode, Err: LongInt): Boolean;
begin
  IoReady := False;
  if InOutRes <> 0 then
    Exit;
  if not IsAssigned(Mode) then
  begin
    InOutRes := Err;
    Exit
  end;
  IoReady := True
end;

{ Prueft den Modus fuer eine Operation; setzt sonst InOutRes wie TP 7.0
  (Etappe 49): 104 beim Lesen, 105 beim Schreiben von Textdateien, 103
  sonst, gleich ob die Datei geschlossen, falsch geoeffnet oder nie mit
  Assign zugewiesen ist. }
function CheckMode(Mode, Want: LongInt): Boolean;
begin
  CheckMode := False;
  if InOutRes <> 0 then
    Exit;
  if (Mode = Want) or ((Want = fmInOut) and IsAssigned(Mode) and (Mode <> fmClosed)) then
    CheckMode := True
  else if Want = fmInput then
    InOutRes := 104
  else if Want = fmOutput then
    InOutRes := 105
  else
    InOutRes := 103
end;

{ Pascal-Dateiname in einen Pfad bis _PathMax Bytes (Etappe 59; Windows:
  rtl/windows/path.inc) }
{$IFNDEF MSWINDOWS}
{ Loest Name (Len Bytes) gegen CurDir auf: "\" gilt als "/", ein fuehrendes
  "/" meint die Wurzel, "." und leere Teile entfallen, ".." geht eine Ebene
  zurueck. P ist der Pfad relativ zur Wurzel ohne "/" davor mit #0 ('' =
  die Wurzel selbst), PLen seine Laenge. Ergebnis 0; 3, wenn der Pfad mit
  "/" davor laenger als _PathMax Bytes wuerde (auch unterwegs); 5, wenn er
  die Wurzel verlassen wuerde. Mit Clamp bleibt ".." in der Wurzel stehen
  (FExpand, wie DOS), statt zu scheitern.
  TP-ANNAHME: Unter DOS bleibt ".." in der Wurzel stehen; wir melden einen
  Fehler (ChDir 3, sonst 5), damit nichts ausserhalb der Wurzel erreichbar
  scheint. }
function NormPathP(Name: PChar; Len: Integer; Clamp: Boolean; var P: _TPathBuf; var PLen: Integer): Integer;
var
  I, J, K: Integer;
begin
  NormPathP := 3;
  PLen := 0;
  if Len > _PathMax then
    Exit;
  if (Len = 0) or not IsSep(Name[0]) then
  begin
    Move(CurDir, P, CurLen);
    PLen := CurLen
  end;
  I := 0;
  while I < Len do
  begin
    J := I;
    while (J < Len) and not IsSep(Name[J]) do
      Inc(J);
    if (J - I = 2) and (Name[I] = '.') and (Name[I + 1] = '.') then
    begin
      if PLen > 0 then
      begin
        K := PLen;
        while (K > 0) and (P[K - 1] <> '/') do
          Dec(K);
        if K > 0 then
          Dec(K);
        PLen := K
      end
      else if not Clamp then
      begin
        NormPathP := 5;
        Exit
      end
    end
    else if (J > I) and not ((J - I = 1) and (Name[I] = '.')) then
    begin
      K := J - I;
      if PLen > 0 then
        Inc(K);
      if 1 + PLen + K > _PathMax then
        Exit;
      if PLen > 0 then
        P[PLen] := '/';
      Move(Name[I], P[PLen + K - (J - I)], J - I);
      PLen := PLen + K
    end;
    I := J + 1
  end;
  P[PLen] := #0;
  NormPathP := 0
end;

{ Pfad fuer die Sys-Routinen: wie NormPathP, die Wurzel selbst als "." }
function HostPathP(Name: PChar; Len: Integer; var P: _TPathBuf): Integer;
var
  L: Integer;
begin
  HostPathP := NormPathP(Name, Len, False, P, L);
  if (Result = 0) and (L = 0) then
  begin
    P[0] := '.';
    P[1] := #0
  end
end;
{$ENDIF}

{ Oeffnet Name; Ergebnis 0 oder ein E/A-Fehler (3, wenn der Pfad zu lang
  ist, 5 ausserhalb der Wurzel). }
function OpenPath(var Name: string; OFlags, Rights, FdFlags: LongInt; var Handle: Integer): Integer;
var
  P: _TPathBuf;
  Fd: Integer;
  Err: LongInt;
begin
  OpenPath := HostPathP(@Name[1], Length(Name), P);
  if Result <> 0 then
    Exit;
  Err := SysOpenP(@P, OFlags, Rights, FdFlags, Fd);
  if Err = 0 then
  begin
    Handle := Fd;
    OpenPath := 0
  end
  else
    OpenPath := IoError(Err, 5)
end;

function WriteBytes(Handle: Integer; Buf, Len: Cardinal): Boolean;
var
  Done: Cardinal;
begin
  WriteBytes := True;
  while Len > 0 do
  begin
    if (SysWrite(Handle, Buf, Len, Done) <> 0) or (Done = 0) then
    begin
      WriteBytes := False;
      Exit
    end;
    Buf := Buf + Done;
    Len := Len - Done
  end
end;

function ReadBytes(Handle: Integer; Buf, Len: Cardinal; var Got: Cardinal): Boolean;
var
  Done: Cardinal;
begin
  Got := 0;
  while Got < Len do
  begin
    if SysRead(Handle, Buf + Got, Len - Got, Done) <> 0 then
    begin
      ReadBytes := False;
      Exit
    end;
    if Done = 0 then
      Break;
    Got := Got + Done
  end;
  ReadBytes := True
end;

function _IOResult: LongInt;
begin
  _IOResult := InOutRes;
  InOutRes := 0
end;

procedure FlushText(var F: TTextRec); forward;

procedure _Assign(var F: TFileRec; const Name: string);
begin
  F.Handle := -1;
  F.Mode := fmClosed;
  F.RecSize := 0;
  F.Access := 2;
  F.Name := Name
end;

{ Assign fuer Textdateien: zusaetzlich der eingebaute Puffer (Etappe 22a). }
procedure _AssignText(var F: TTextRec; const Name: string);
begin
  F.Handle := -1;
  F.Mode := fmClosed;
  F.BufPos := 0;
  F.BufEnd := 0;
  F.Name := Name;
  F.BufSize := SizeOf(F.Buffer);
  F.BufPtr := @F.Buffer
end;

{ SetTextBuf(F, Buf, Size): Buf wird der Puffer von F (Etappe 22a).
  TP-ANNAHME: Noch nicht geschriebene Ausgabe wird vorher geleert, statt
  verloren zu gehen; gelesene, noch nicht verarbeitete Eingabe verfaellt
  wie in TP. }
procedure _SetTextBuf(var F: TTextRec; Buf: Pointer; Size: Cardinal);
begin
  FlushText(F);
  if Size = 0 then
    Size := 1;
  F.BufPtr := Buf;
  F.BufSize := Size;
  F.BufPos := 0;
  F.BufEnd := 0
end;

{ --------------------------------------------------------- Textdateien }

procedure FlushText(var F: TTextRec);
begin
  if (F.Mode = fmOutput) and (F.BufPos > 0) then
  begin
    if not WriteBytes(F.Handle, Cardinal(F.BufPtr), F.BufPos) and (InOutRes = 0) then
      InOutRes := 101;
    F.BufPos := 0
  end
end;

procedure _Flush(var F: TTextRec);
begin
  if CheckMode(F.Mode, fmInOut) then   { nach Reset ohne Wirkung }
    FlushText(F)
end;

procedure CloseText(var F: TTextRec);
begin
  FlushText(F);
  if F.Handle > 2 then
    if SysClose(F.Handle) <> 0 then;
  F.Mode := fmClosed
end;

procedure OpenText(var F: TTextRec; Mode, OFlags, Rights, FdFlags, StdHandle: LongInt);
var
  Err: Integer;
begin
  if not IoReady(F.Mode, 102) then
    Exit;
  if F.Mode <> fmClosed then
    CloseText(F);
  if F.Name = '' then
    F.Handle := StdHandle
  else
  begin
    Err := OpenPath(F.Name, OFlags, Rights, FdFlags, F.Handle);
    if Err <> 0 then
    begin
      InOutRes := Err;
      Exit
    end
  end;
  F.Mode := Mode;
  F.BufPos := 0;
  F.BufEnd := 0
end;

procedure _ResetText(var F: TTextRec);
begin
  OpenText(F, fmInput, 0, RightsRead, 0, 0)
end;

procedure _RewriteText(var F: TTextRec);
begin
  OpenText(F, fmOutput, 9, RightsWrite, 0, 1)   { O_CREAT + O_TRUNC }
end;

procedure _AppendText(var F: TTextRec);
begin
  OpenText(F, fmOutput, 0, RightsWrite, 1, 1)   { FDFLAGS_APPEND }
end;

procedure _CloseText(var F: TTextRec);
begin
  if CheckMode(F.Mode, fmInOut) then
    CloseText(F)
end;

procedure PutChar(var F: TTextRec; C: Char);
begin
  if F.BufPos >= F.BufSize then
    FlushText(F);
  F.BufPtr^[F.BufPos] := C;
  Inc(F.BufPos)
end;

procedure _WriteStr(var F: TTextRec; const S: string; Width: LongInt);
var
  I: LongInt;
begin
  if not CheckMode(F.Mode, fmOutput) then
    Exit;
  for I := Length(S) + 1 to Width do
    PutChar(F, ' ');
  for I := 1 to Length(S) do
    PutChar(F, S[I])
end;

{ Write fuer PChar (Etappe 19): Bytes bis #0, Breite in Bytes; nil schreibt
  nur die Auffuellung (TP-ANNAHME). }
procedure _WritePChar(var F: TTextRec; P: PChar; Width: LongInt);
var
  I, N: LongInt;
begin
  if not CheckMode(F.Mode, fmOutput) then
    Exit;
  N := 0;
  if P <> nil then
    while P[N] <> #0 do
      Inc(N);
  for I := N + 1 to Width do
    PutChar(F, ' ');
  for I := 0 to N - 1 do
    PutChar(F, P[I])
end;

{ Write mit PWideChar oder null-basiertem WideChar-Array (Etappe 27): UTF-16
  bis #0 als UTF-8, Surrogatpaare zusammengesetzt, einzelne als U+FFFD;
  die Breite zaehlt Zeichen. }
procedure _WritePWideChar(var F: TTextRec; P: PWideChar; Width: LongInt);
var
  I, N, K: LongInt;
  C, D: LongInt;
begin
  if not CheckMode(F.Mode, fmOutput) then
    Exit;
  N := 0;   { Zeichen }
  I := 0;
  if P <> nil then
    while Ord(P[I]) <> 0 do
    begin
      C := Ord(P[I]);
      Inc(I);
      if (C >= $D800) and (C <= $DBFF) and (Ord(P[I]) >= $DC00) and (Ord(P[I]) <= $DFFF) then
        Inc(I);
      Inc(N)
    end;
  for K := N + 1 to Width do
    PutChar(F, ' ');
  I := 0;
  if P <> nil then
    while Ord(P[I]) <> 0 do
    begin
      C := Ord(P[I]);
      Inc(I);
      D := Ord(P[I]);
      if (C >= $D800) and (C <= $DBFF) and (D >= $DC00) and (D <= $DFFF) then
      begin
        C := $10000 + (C - $D800) shl 10 + (D - $DC00);
        Inc(I)
      end
      else if (C >= $D800) and (C <= $DFFF) then
        C := $FFFD;
      if C < $80 then
        PutChar(F, Chr(C))
      else if C < $800 then
      begin
        PutChar(F, Chr($C0 or C shr 6));
        PutChar(F, Chr($80 or C and $3F))
      end
      else if C < $10000 then
      begin
        PutChar(F, Chr($E0 or C shr 12));
        PutChar(F, Chr($80 or (C shr 6) and $3F));
        PutChar(F, Chr($80 or C and $3F))
      end
      else
      begin
        PutChar(F, Chr($F0 or C shr 18));
        PutChar(F, Chr($80 or (C shr 12) and $3F));
        PutChar(F, Chr($80 or (C shr 6) and $3F));
        PutChar(F, Chr($80 or C and $3F))
      end
    end
end;

procedure _WriteChar(var F: TTextRec; C: Char; Width: LongInt);
var
  I: LongInt;
begin
  if not CheckMode(F.Mode, fmOutput) then
    Exit;
  for I := 2 to Width do
    PutChar(F, ' ');
  PutChar(F, C)
end;

procedure _WriteInt(var F: TTextRec; V: Int64; Width: LongInt);
begin
  _WriteStr(F, _IntStr(V, Width), 0)
end;

procedure _WriteReal(var F: TTextRec; V: Real; Width, Prec: LongInt);
begin
  _WriteStr(F, _RealStr(V, Width, Prec), 0)
end;

procedure _WriteBool(var F: TTextRec; B: Boolean; Width: LongInt);
begin
  if B then
    _WriteStr(F, 'TRUE', Width)
  else
    _WriteStr(F, 'FALSE', Width)
end;

procedure _WriteLn(var F: TTextRec);
begin
  if CheckMode(F.Mode, fmOutput) then
    PutChar(F, #10)
end;

{ Nach jedem Write/WriteLn: Konsolenausgaben sofort weitergeben. }
procedure _WriteEnd(var F: TTextRec);
begin
  if (F.Mode = fmOutput) and (F.Handle <= 2) then
    FlushText(F)
end;

{ Liefert False am Dateiende; liest bei Bedarf nach. }
function PeekChar(var F: TTextRec; var C: Char): Boolean;
var
  N: Cardinal;
begin
  if F.BufPos >= F.BufEnd then
  begin
    if F.Handle = 0 then
      FlushText(TTextRec(Output));   { vor dem Warten auf Eingabe }
    if SysRead(F.Handle, Cardinal(F.BufPtr), F.BufSize, N) <> 0 then
    begin
      if InOutRes = 0 then
        InOutRes := 100;
      N := 0
    end;
    F.BufPos := 0;
    F.BufEnd := N
  end;
  if F.BufPos < F.BufEnd then
  begin
    C := F.BufPtr^[F.BufPos];
    PeekChar := True
  end
  else
  begin
    C := #26;
    PeekChar := False
  end
end;

function _ReadChar(var F: TTextRec): Char;
var
  C: Char;
begin
  _ReadChar := #26;
  if not CheckMode(F.Mode, fmInput) then
    Exit;
  if PeekChar(F, C) then
  begin
    _ReadChar := C;
    Inc(F.BufPos)
  end
end;

procedure _ReadStr(var F: TTextRec; var S: string; Max: LongInt);
var
  C: Char;
  N: LongInt;
begin
  S[0] := #0;
  if not CheckMode(F.Mode, fmInput) then
    Exit;
  N := 0;
  while (N < Max) and PeekChar(F, C) and (C <> #10) and (C <> #13) do
  begin
    Inc(N);
    S[N] := C;
    Inc(F.BufPos)
  end;
  S[0] := Chr(N)
end;

procedure ReadToken(var F: TTextRec; var T: string);
var
  C: Char;
begin
  T := '';
  while PeekChar(F, C) and ((C = ' ') or (C = #9) or (C = #10) or (C = #13)) do
    Inc(F.BufPos);
  while PeekChar(F, C) and (C <> ' ') and (C <> #9) and (C <> #10) and (C <> #13) and (Length(T) < 255) do
  begin
    T := T + C;
    Inc(F.BufPos)
  end
end;

{ Naechstes Wort fuer Read einer Zahl; False ohne Wort (Dateiende) oder
  wenn F nicht zum Lesen offen ist. }
function ReadNumber(var F: TTextRec; var T: string): Boolean;
begin
  ReadNumber := False;
  if not CheckMode(F.Mode, fmInput) then
    Exit;
  ReadToken(F, T);
  ReadNumber := T <> ''
end;

function _ReadInt(var F: TTextRec): LongInt;
var
  T: string;
  Code: Integer;
begin
  _ReadInt := 0;
  if ReadNumber(F, T) then
  begin
    _ReadInt := _ValInt(T, Code);
    if Code <> 0 then
      InOutRes := 106
  end
end;

function _ReadInt64(var F: TTextRec): Int64;
var
  T: string;
  Code: Integer;
begin
  _ReadInt64 := 0;
  if ReadNumber(F, T) then
  begin
    _ReadInt64 := _ValInt64(T, Code);
    if Code <> 0 then
      InOutRes := 106
  end
end;

function _ReadReal(var F: TTextRec): Real;
var
  T: string;
  Code: Integer;
begin
  _ReadReal := 0;
  if ReadNumber(F, T) then
  begin
    _ReadReal := _ValReal(T, Code);
    if Code <> 0 then
      InOutRes := 106
  end
end;

procedure _ReadLn(var F: TTextRec);
var
  C: Char;
begin
  if not CheckMode(F.Mode, fmInput) then
    Exit;
  while PeekChar(F, C) and (C <> #10) do
    Inc(F.BufPos);
  if PeekChar(F, C) then
    Inc(F.BufPos)
end;

function _EofText(var F: TTextRec): Boolean;
var
  C: Char;
begin
  _EofText := True;
  if CheckMode(F.Mode, fmInput) then
    _EofText := not PeekChar(F, C)
end;

function _Eoln(var F: TTextRec): Boolean;
var
  C: Char;
begin
  _Eoln := True;
  if CheckMode(F.Mode, fmInput) then
    _Eoln := not PeekChar(F, C) or (C = #10) or (C = #13)
end;

function _SeekEof(var F: TTextRec): Boolean;
var
  C: Char;
begin
  _SeekEof := True;
  if not CheckMode(F.Mode, fmInput) then
    Exit;
  while PeekChar(F, C) and ((C = ' ') or (C = #9) or (C = #10) or (C = #13)) do
    Inc(F.BufPos);
  _SeekEof := not PeekChar(F, C)
end;

function _SeekEoln(var F: TTextRec): Boolean;
var
  C: Char;
begin
  _SeekEoln := True;
  if not CheckMode(F.Mode, fmInput) then
    Exit;
  while PeekChar(F, C) and ((C = ' ') or (C = #9)) do
    Inc(F.BufPos);
  _SeekEoln := not PeekChar(F, C) or (C = #10) or (C = #13)
end;

{ ------------------------------------- typisierte und untypisierte Dateien }

{ Oeffnet eine typisierte oder untypisierte Datei mit der Zugriffsart
  Access (0 lesen, 1 schreiben, 2 beides). }
procedure OpenFile(var F: TFileRec; RecSize: Cardinal; OFlags, Access: LongInt);
var
  Err: Integer;
  Rights: LongInt;
begin
  if not IoReady(F.Mode, 102) then
    Exit;
  if (F.Mode <> fmClosed) and (F.Handle > 2) then
    if SysClose(F.Handle) <> 0 then;
  case Access of
    0: Rights := RightsRead;
    1: Rights := RightsWriteOnly;
  else
    Rights := RightsWrite
  end;
  Err := OpenPath(F.Name, OFlags, Rights, 0, F.Handle);
  if Err <> 0 then
  begin
    F.Mode := fmClosed;
    InOutRes := Err;
    Exit
  end;
  F.Mode := fmInOut;
  F.RecSize := RecSize;
  F.Access := Access
end;

{ Reset beachtet FileMode wie in TP: 0 lesen, 1 schreiben, 2 beides.
  TP-ANNAHME: Nur die unteren zwei Bits zaehlen (die Sharing-Bits ab $10
  entfallen), 3 gilt wie 2. }
procedure _ResetFile(var F: TFileRec; RecSize: Cardinal);
var
  Access: LongInt;
begin
  Access := FileMode and 3;
  if Access = 3 then
    Access := 2;
  OpenFile(F, RecSize, 0, Access)
end;

{ Rewrite oeffnet wie in TP immer zum Lesen und Schreiben. }
procedure _RewriteFile(var F: TFileRec; RecSize: Cardinal);
begin
  OpenFile(F, RecSize, 9, 2)
end;

{ Prueft vor dem Lesen bzw. Schreiben die Zugriffsart aus FileMode.
  TP-ANNAHME: Wie DOS meldet die Laufzeit "Zugriff verweigert" (5), und
  zwar selbst, damit beide Ziele gleich reagieren. }
function CanRead(var F: TFileRec): Boolean;
begin
  CanRead := CheckMode(F.Mode, fmInOut);
  if Result and (F.Access = 1) then
  begin
    InOutRes := 5;
    CanRead := False
  end
end;

function CanWrite(var F: TFileRec): Boolean;
begin
  CanWrite := CheckMode(F.Mode, fmInOut);
  if Result and (F.Access = 0) then
  begin
    InOutRes := 5;
    CanWrite := False
  end
end;

procedure _CloseFile(var F: TFileRec);
begin
  if CheckMode(F.Mode, fmInOut) then
  begin
    if F.Handle > 2 then
      if SysClose(F.Handle) <> 0 then;
    F.Mode := fmClosed
  end
end;

procedure _ReadRec(var F: TFileRec; Buf: Cardinal);
var
  Got: Cardinal;
begin
  if CanRead(F) then
    if not ReadBytes(F.Handle, Buf, F.RecSize, Got) or (Got <> F.RecSize) then
      InOutRes := 100
end;

procedure _WriteRec(var F: TFileRec; Buf: Cardinal);
begin
  if CanWrite(F) then
    if not WriteBytes(F.Handle, Buf, F.RecSize) then
      InOutRes := 101
end;

function _BlockRead(var F: TFileRec; Buf, Count: Cardinal; WantResult: Boolean): Cardinal;
var
  Got: Cardinal;
begin
  _BlockRead := 0;
  if not CanRead(F) then
    Exit;
  if not ReadBytes(F.Handle, Buf, Count * F.RecSize, Got) then
  begin
    InOutRes := 100;
    Exit
  end;
  _BlockRead := Got div F.RecSize;
  if not WantResult and (Got < Count * F.RecSize) then
    InOutRes := 100
end;

function _BlockWrite(var F: TFileRec; Buf, Count: Cardinal; WantResult: Boolean): Cardinal;
begin
  _BlockWrite := 0;
  if not CanWrite(F) then
    Exit;
  if WriteBytes(F.Handle, Buf, Count * F.RecSize) then
    _BlockWrite := Count
  else if not WantResult then
    InOutRes := 101
end;

function SeekTo(Handle: Integer; Offset: Int64; Whence: LongInt): Int64;
var
  NewOffset: Int64;
begin
  if SysSeek(Handle, Offset, Whence, NewOffset) <> 0 then
  begin
    if InOutRes = 0 then
      InOutRes := 100;
    SeekTo := 0
  end
  else
    SeekTo := NewOffset
end;

procedure _Seek(var F: TFileRec; N: LongInt);
begin
  if CheckMode(F.Mode, fmInOut) then
    if SeekTo(F.Handle, Int64(N) * F.RecSize, 0) = 0 then;
end;

function _FilePos(var F: TFileRec): LongInt;
begin
  _FilePos := 0;
  if CheckMode(F.Mode, fmInOut) then
    _FilePos := LongInt(SeekTo(F.Handle, 0, 1) div F.RecSize)
end;

function _FileSize(var F: TFileRec): LongInt;
var
  Size: Int64;
begin
  _FileSize := 0;
  if not CheckMode(F.Mode, fmInOut) then
    Exit;
  if SysSize(F.Handle, Size) <> 0 then
    InOutRes := 100
  else
    _FileSize := LongInt(Size div F.RecSize)
end;

function _EofFile(var F: TFileRec): Boolean;
begin
  _EofFile := _FilePos(F) >= _FileSize(F)
end;

procedure _Truncate(var F: TFileRec);
begin
  if CanWrite(F) then
    if SysSetSize(F.Handle, SeekTo(F.Handle, 0, 1)) <> 0 then
      InOutRes := 101
end;

{ Hostpfad zu Name; sonst E/A-Fehler 3 (zu lang) bzw. 5 (ausserhalb der
  Wurzel) }
function IoPath(var Name: string; var P: _TPathBuf): Boolean;
var
  E: Integer;
begin
  E := HostPathP(@Name[1], Length(Name), P);
  IoPath := E = 0;
  if E <> 0 then
    InOutRes := E
end;

{ Ergebnis Err eines WASI-Aufrufs als E/A-Fehler (sonst 5); liefert, ob
  der Aufruf gelang. }
function IoCheck(Err: LongInt): Boolean;
begin
  IoCheck := Err = 0;
  if Err <> 0 then
    InOutRes := IoError(Err, 5)
end;

procedure _Erase(var F: TFileRec);
var
  P: _TPathBuf;
begin
  if IoReady(F.Mode, 2) and IoPath(F.Name, P) then
    IoCheck(SysUnlinkP(@P))
end;

procedure _Rename(var F: TFileRec; NewName: string);
var
  P, Q: _TPathBuf;
begin
  if IoReady(F.Mode, 2) and IoPath(F.Name, P) and IoPath(NewName, Q) then
    if IoCheck(SysRenameP(@P, @Q)) then
      F.Name := NewName
end;

{ ---------------------------------------------------------- Verzeichnisse }

{ Die Routinen mit string setzen InOutRes, _ChDirP usw. liefern die
  Fehlernummer (Etappe 59). ChDirCore und GetDirCore stehen in
  rtl/curdir.inc bzw. rtl/windows/path.inc. Relative Namen gelten in
  allen Dateiroutinen gegen das aktuelle Verzeichnis, auch wenn es laenger
  als 255 Bytes ist. }
{$IFNDEF MSWINDOWS} {$I curdir.inc} {$ENDIF}
function _ChDirP(Dir: PChar; Len: Integer): Integer;
begin
  _ChDirP := ChDirCore(Dir, Len)
end;

function _MkDirP(Dir: PChar; Len: Integer): Integer;
var
  P: _TPathBuf;
begin
  _MkDirP := HostPathP(Dir, Len, P);
  if Result = 0 then
    _MkDirP := IoError(SysMkDirP(@P), 5)
end;

function _RmDirP(Dir: PChar; Len: Integer): Integer;
var
  P: _TPathBuf;
begin
  _RmDirP := HostPathP(Dir, Len, P);
  if Result = 0 then
    _RmDirP := IoError(SysRmDirP(@P), 5)
end;

function _GetDirP(Drive: LongInt; Dest: PChar; Max: Integer): Integer;
begin
  _GetDirP := 0;
  if GetDirCore(Drive, Dest, Max) < 0 then
    _GetDirP := 3
end;

procedure _ChDir(Dir: string);
begin
  if InOutRes = 0 then
    InOutRes := ChDirCore(@Dir[1], Length(Dir))
end;

procedure _MkDir(Dir: string);
begin
  if InOutRes = 0 then
    InOutRes := _MkDirP(@Dir[1], Length(Dir))
end;

procedure _RmDir(Dir: string);
begin
  if InOutRes = 0 then
    InOutRes := _RmDirP(@Dir[1], Length(Dir))
end;

{ GetDir; passt das Verzeichnis nicht in 255 Bytes, ist das Ergebnis leer
  und IOResult 3 (Etappe 59). Drive 1 = A: usw. nur unter Windows. }
function _GetDir(Drive: LongInt): string;
var
  B: array[0..255] of Char;
  L: Integer;
begin
  L := GetDirCore(Drive, @B, 255);
  if L < 0 then
  begin
    L := 0;
    if InOutRes = 0 then
      InOutRes := 3
  end;
  Move(B, Result[1], L);
  Result[0] := Chr(L)
end;

{ ----------------------------------------------------------- Mathematik }

const
  Ln2Hi = 6.93147180369123816490E-01;
  Ln2Lo = 1.90821492927058770002E-10;
  PiHalfHi = 1.57079632679489655800E+00;
  PiHalfLo = 6.12323399573676588613E-17;

function Scale2(X: Real; N: LongInt): Real;
begin
  while N > 0 do
  begin
    X := X * 2;
    Dec(N)
  end;
  while N < 0 do
  begin
    X := X / 2;
    Inc(N)
  end;
  Scale2 := X
end;

function _Exp(X: Real): Real;
var
  N, I: LongInt;
  R, Term, Sum: Real;
begin
  if X > 709.8 then
  begin
    _Exp := 1E308 * 10;   { +Inf }
    Exit
  end;
  if X < -745.2 then
  begin
    _Exp := 0;
    Exit
  end;
  if X >= 0 then
    N := Trunc(X / 0.6931471805599453 + 0.5)
  else
    N := Trunc(X / 0.6931471805599453 - 0.5);
  R := (X - N * Ln2Hi) - N * Ln2Lo;
  Sum := 1;
  Term := 1;
  for I := 1 to 20 do
  begin
    Term := Term * R / I;
    Sum := Sum + Term
  end;
  _Exp := Scale2(Sum, N)
end;

function _Ln(X: Real): Real;
var
  K, I: LongInt;
  M, S, S2, Term, Sum: Real;
begin
  if X <= 0 then
    _RunError(207);
  if X * 0 <> 0 then
  begin
    _Ln := X;
    Exit
  end;
  K := 0;
  M := X;
  while M >= 2 do
  begin
    M := M / 2;
    Inc(K)
  end;
  while M < 1 do
  begin
    M := M * 2;
    Dec(K)
  end;
  if M > 1.4142135623730951 then
  begin
    M := M / 2;
    Inc(K)
  end;
  S := (M - 1) / (M + 1);
  S2 := S * S;
  Sum := 0;
  Term := S;
  for I := 0 to 30 do
  begin
    Sum := Sum + Term / (2 * I + 1);
    Term := Term * S2
  end;
  _Ln := 2 * Sum + (K * Ln2Lo + K * Ln2Hi)
end;

{ Reduziert X auf R in [-Pi/4, Pi/4] mit X = R + Q * Pi/2. }
function Reduce(X: Real; var Q: LongInt): Real;
var
  N: Real;
begin
  if X >= 0 then
    N := Int(X / PiHalfHi + 0.5)
  else
    N := Int(X / PiHalfHi - 0.5);
  Q := Trunc(N - 4 * Int(N / 4));
  if Q < 0 then
    Q := Q + 4;
  Reduce := (X - N * PiHalfHi) - N * PiHalfLo
end;

function SinPoly(R: Real): Real;
var
  I: LongInt;
  Term, Sum, R2: Real;
begin
  R2 := R * R;
  Term := R;
  Sum := R;
  for I := 1 to 12 do
  begin
    Term := -Term * R2 / ((2 * I) * (2 * I + 1));
    Sum := Sum + Term
  end;
  SinPoly := Sum
end;

function CosPoly(R: Real): Real;
var
  I: LongInt;
  Term, Sum, R2: Real;
begin
  R2 := R * R;
  Term := 1;
  Sum := 1;
  for I := 1 to 12 do
  begin
    Term := -Term * R2 / ((2 * I - 1) * (2 * I));
    Sum := Sum + Term
  end;
  CosPoly := Sum
end;

function _Sin(X: Real): Real;
var
  Q: LongInt;
  R: Real;
begin
  R := Reduce(X, Q);
  case Q of
    0: _Sin := SinPoly(R);
    1: _Sin := CosPoly(R);
    2: _Sin := -SinPoly(R);
  else
    _Sin := -CosPoly(R)
  end
end;

function _Cos(X: Real): Real;
var
  Q: LongInt;
  R: Real;
begin
  R := Reduce(X, Q);
  case Q of
    0: _Cos := CosPoly(R);
    1: _Cos := -SinPoly(R);
    2: _Cos := -CosPoly(R);
  else
    _Cos := SinPoly(R)
  end
end;

function _ArcTan(X: Real): Real;
var
  Neg, Inv: Boolean;
  Add, Term, Sum, X2: Real;
  I: LongInt;
begin
  Neg := X < 0;
  if Neg then
    X := -X;
  Inv := X > 1;
  if Inv then
    X := 1 / X;
  Add := 0;
  if X > 0.2679491924311227 then   { tan(Pi/12) }
  begin
    X := (X * 1.7320508075688772 - 1) / (X + 1.7320508075688772);
    Add := 0.5235987755982989      { Pi/6 }
  end;
  X2 := X * X;
  Term := X;
  Sum := 0;
  for I := 0 to 40 do
  begin
    Sum := Sum + Term / (2 * I + 1);
    Term := -Term * X2
  end;
  Sum := Sum + Add;
  if Inv then
    Sum := 1.5707963267948966 - Sum;
  if Neg then
    Sum := -Sum;
  _ArcTan := Sum
end;

{ --------------------------------------------------------------- Zufall }

{ Lineare Kongruenz wie in TP: RandSeed := RandSeed * 134775813 + 1. }
function NextRandom: Real;
var
  U: Real;
begin
  RandSeed := RandSeed * 134775813 + 1;
  U := RandSeed;
  if U < 0 then
    U := U + 4294967296.0;
  NextRandom := U / 4294967296.0
end;

function _Random(Range: LongInt): LongInt;
begin
  if Range <= 0 then
    _Random := 0
  else
    _Random := Trunc(NextRandom * Range)
end;

function _RandomReal: Real;
begin
  _RandomReal := NextRandom
end; {$I random.inc}

procedure _Randomize;
var
  T: Real;
begin
  T := _Clock(0);
  T := T - Int(T / 4294967296.0) * 4294967296.0;
  RandSeed := Trunc(T - 2147483648.0)
end;

{ ---------------------------------------------------- WideChar und UTF-8 }

const
  Replacement = $FFFD;

{ Laenge einer UTF-8-Folge nach ihrem ersten Byte; 0 = nie gueltig
  (80..C1 und F5..FF). }
function SeqLen(B: Integer): Integer;
begin
  if B < $80 then
    SeqLen := 1
  else if B < $C2 then
    SeqLen := 0
  else if B < $E0 then
    SeqLen := 2
  else if B < $F0 then
    SeqLen := 3
  else if B < $F5 then
    SeqLen := 4
  else
    SeqLen := 0
end;

{ Nutzbits des ersten Bytes B einer Folge mit N Bytes (2 bis 4) }
function LeadBits(B, N: Integer): LongInt;
begin
  case N of
    2: LeadBits := B and $1F;
    3: LeadBits := B and $0F;
  else
    LeadBits := B and $07
  end
end;

{ Ist B als K-tes Folgebyte nach Lead gueltig? Das erste Folgebyte schliesst
  Ueberlangkodierungen (E0, F0), Surrogate (ED) und Werte ueber U+10FFFF (F4)
  aus. }
function ContOk(Lead, K, B: Integer): Boolean;
begin
  if K = 1 then
    case Lead of
      $E0: ContOk := (B >= $A0) and (B <= $BF);
      $ED: ContOk := (B >= $80) and (B <= $9F);
      $F0: ContOk := (B >= $90) and (B <= $BF);
      $F4: ContOk := (B >= $80) and (B <= $8F);
    else
      ContOk := (B >= $80) and (B <= $BF)
    end
  else
    ContOk := (B >= $80) and (B <= $BF)
end;

{ Dekodiert das Zeichen ab S[I] (1 <= I <= Length(S)) und liefert in Width
  die verbrauchten Bytes. Ungueltig: #$FFFD fuer den laengsten gueltigen
  Anfang (mindestens ein Byte); auch Zeichen ab U+10000. }
function DecodeFull(const S: string; I: Integer; var Width: Integer): LongInt;
var
  B, N, K, C: Integer;
  R: LongInt;
begin
  B := Ord(S[I]);
  N := SeqLen(B);
  Width := 1;
  if N = 1 then
  begin
    DecodeFull := B;
    Exit
  end;
  DecodeFull := Replacement;
  if N = 0 then
    Exit;
  R := LeadBits(B, N);
  for K := 1 to N - 1 do
  begin
    if I + K > Length(S) then
      Exit;
    C := Ord(S[I + K]);
    if not ContOk(B, K, C) then
      Exit;
    R := (R shl 6) or (C and $3F);
    Width := K + 1
  end;
  DecodeFull := R
end;

{ wie DecodeFull; Zeichen ab U+10000: #$FFFD fuer alle Bytes. }
function DecodeAt(const S: string; I: Integer; var Width: Integer): LongInt;
begin
  DecodeAt := DecodeFull(S, I, Width);
  if Result > $FFFF then
    DecodeAt := Replacement
end;

function StringToWideChar(const Source: string; Dest: PWideChar; DestSize: Cardinal): PWideChar;
var
  I, W: Integer;
  N: Cardinal;
  C: LongInt;
begin
  StringToWideChar := Dest;
  if DestSize = 0 then
    Exit;
  N := 0;
  I := 1;
  while I <= Length(Source) do
  begin
    C := DecodeFull(Source, I, W);
    if C > $FFFF then
    begin
      if N + 2 > DestSize - 1 then
        Break;
      C := C - $10000;
      Dest[N] := WideChar($D800 + C shr 10);
      Dest[N + 1] := WideChar($DC00 + C and $3FF);
      N := N + 2
    end
    else
    begin
      if N + 1 > DestSize - 1 then
        Break;
      Dest[N] := WideChar(C);
      Inc(N)
    end;
    I := I + W
  end;
  Dest[N] := WideChar(0)
end;

function WideCharToString(Source: PWideChar): string;
var
  N, L: Integer;
  C, D: LongInt;
begin
  Result := '';
  if Source = nil then
    Exit;
  N := 0;
  while Ord(Source[N]) <> 0 do
  begin
    C := Ord(Source[N]);
    Inc(N);
    if (C >= $D800) and (C <= $DBFF) then
    begin
      D := Ord(Source[N]);
      if (D >= $DC00) and (D <= $DFFF) then
      begin
        C := $10000 + (C - $D800) shl 10 + (D - $DC00);
        Inc(N)
      end
      else
        C := Replacement
    end
    else if (C >= $DC00) and (C <= $DFFF) then
      C := Replacement;
    L := Length(Result);
    if C < $80 then
    begin
      if L + 1 > 255 then
        Exit;
      Result := Result + Chr(C)
    end
    else if C < $800 then
    begin
      if L + 2 > 255 then
        Exit;
      Result := Result + Chr($C0 or C shr 6) + Chr($80 or C and $3F)
    end
    else if C < $10000 then
    begin
      if L + 3 > 255 then
        Exit;
      Result := Result + Chr($E0 or C shr 12) + Chr($80 or (C shr 6) and $3F) + Chr($80 or C and $3F)
    end
    else
    begin
      if L + 4 > 255 then
        Exit;
      Result := Result + Chr($F0 or C shr 18) + Chr($80 or (C shr 12) and $3F) +
        Chr($80 or (C shr 6) and $3F) + Chr($80 or C and $3F)
    end
  end
end; {$I charbuf.inc}

{ WideChar als UTF-8 (1-3 Bytes); Surrogate werden zu U+FFFD, damit nie
  ungueltiges UTF-8 entsteht. }
function _WideCharToStr(W: LongInt): string;
begin
  W := W and $FFFF;
  if (W >= $D800) and (W <= $DFFF) then
    W := Replacement;
  if W < $80 then
  begin
    Result[0] := #1;
    Result[1] := Chr(W)
  end
  else if W < $800 then
  begin
    Result[0] := #2;
    Result[1] := Chr($C0 or (W shr 6));
    Result[2] := Chr($80 or (W and $3F))
  end
  else
  begin
    Result[0] := #3;
    Result[1] := Chr($E0 or (W shr 12));
    Result[2] := Chr($80 or ((W shr 6) and $3F));
    Result[3] := Chr($80 or (W and $3F))
  end
end;

{ Write(w:n): die Breite zaehlt Zeichen, nicht Bytes. }
procedure _WriteWideChar(var F: TTextRec; W, Width: LongInt);
var
  S: string;
  I: LongInt;
begin
  if not CheckMode(F.Mode, fmOutput) then
    Exit;
  for I := 2 to Width do
    PutChar(F, ' ');
  S := _WideCharToStr(W);
  for I := 1 to Length(S) do
    PutChar(F, S[I])
end;

{ Read(F, w): eine UTF-8-Folge; ungueltige Folgen wie DecodeAt (das erste
  nicht passende Folgebyte bleibt fuer das naechste Read stehen). Am
  Zeilenende #10, am Dateiende #26 wie _ReadChar. }
function _ReadWideChar(var F: TTextRec): LongInt;
var
  C: Char;
  B, N, K: Integer;
  R: LongInt;
begin
  B := Ord(_ReadChar(F));
  N := SeqLen(B);
  if N = 1 then
  begin
    _ReadWideChar := B;
    Exit
  end;
  _ReadWideChar := Replacement;
  if N = 0 then
    Exit;
  R := LeadBits(B, N);
  for K := 1 to N - 1 do
  begin
    if not PeekChar(F, C) or not ContOk(B, K, Ord(C)) then
      Exit;
    Inc(F.BufPos);
    R := (R shl 6) or (Ord(C) and $3F)
  end;
  if R <= $FFFF then
    _ReadWideChar := R
end;

function UTF8Length(const S: string): Integer;
var
  I, W, N: Integer;
begin
  N := 0;
  I := 1;
  while I <= Length(S) do
  begin
    if DecodeAt(S, I, W) <> 0 then;
    I := I + W;
    Inc(N)
  end;
  UTF8Length := N
end;

function UTF8Next(const S: string; var Index: Integer): WideChar;
var
  W: Integer;
begin
  if (Index < 1) or (Index > Length(S)) then
  begin
    UTF8Next := #0;
    Exit
  end;
  UTF8Next := WideChar(DecodeAt(S, Index, W));
  Index := Index + W
end;

function UTF8Index(const S: string; CharIndex: Integer): Integer;
var
  I, W, N: Integer;
begin
  I := 1;
  N := 1;
  while (N < CharIndex) and (I <= Length(S)) do
  begin
    if DecodeAt(S, I, W) <> 0 then;
    I := I + W;
    Inc(N)
  end;
  UTF8Index := I
end;

function UTF8Copy(const S: string; Index, Count: Integer): string;
var
  A: Integer;
begin
  if Index < 1 then
    Index := 1;
  if Count < 0 then
    Count := 0;
  A := UTF8Index(S, Index);
  UTF8Copy := Copy(S, A, UTF8Index(S, Index + Count) - A)
end;

{ ------------------------------------------------------------ Parameter }

procedure LoadArgs;
begin
  if ArgPtrs <> 0 then
    Exit;
  SysArgs
end;

function _ParamCount: Integer;
begin
  LoadArgs;
  if ArgCount > 0 then
    _ParamCount := ArgCount - 1
  else
    _ParamCount := 0
end;

{ nullterminierte Zeichenkette ab Adresse P (hoechstens 255 Bytes) }
function CStr(P: Cardinal): string;
var
  N: Cardinal;
begin
  N := 0;
  while (N < 255) and (PChar(Ptr(0, P + N))^ <> #0) do
  begin
    Result[N + 1] := PChar(Ptr(0, P + N))^;
    Inc(N)
  end;
  Result[0] := Chr(N)
end;

function _ParamStr(I: LongInt): string;
begin
  LoadArgs;
  Result := '';
  if (I < 0) or (I >= ArgCount) then
    Exit;
  Result := CStr(PCardinal(Ptr(0, ArgPtrs + Cardinal(I) * ArgStride))^)
end;

{ ------------------------------------------------------------ Umgebung }

procedure LoadEnv;
begin
  if EnvPtrs = 0 then
    SysEnv
end;

function _EnvCount: Integer;
begin
  LoadEnv;
  _EnvCount := EnvN
end;

{ I-te Variable als "NAME=WERT" (ab 1), ausserhalb '' }
function _EnvStr(I: LongInt): string;
begin
  LoadEnv;
  Result := '';
  if (I < 1) or (I > EnvN) then
    Exit;
  Result := CStr(PCardinal(Ptr(0, EnvPtrs + Cardinal(I - 1) * EnvStride))^)
end; {$I env.inc}

{ ------------------------------------------------- Dateiinfos fuer Dos }

function _LastSep(const P: string): Integer;
var
  I: Integer;
begin
  I := Length(P);
  while (I > 0) and (P[I] <> '/') and (P[I] <> '\') do
    Dec(I);
  _LastSep := I
end;

{ FullPathLen, _FullPath, die Suche (_FindFirstP) und die uebrigen
  Routinen fuer Dos und WinDos stehen in rtl/pathdir.inc (Etappe 59). }

function _FileName(var F): string;
begin
  _FileName := TFileRec(F).Name
end;

{ DOS-Nummer fuer einen gescheiterten Zugriff auf den Hostpfad P: 3, wenn
  das Verzeichnis davor fehlt, sonst 2 }
function MissingCode(var P: _TPathBuf): Integer;
var
  K, Kind, Size: LongInt;
  M: Real;
begin
  MissingCode := 2;
  K := ZLen(@P);
  while (K > 0) and not IsSep(P[K - 1]) do
    Dec(K);
  if K = 0 then
    Exit;
  P[K - 1] := #0;
  if (SysStatP(@P, Kind, Size, M) <> 0) or (Kind <> _KindDir) then
    MissingCode := 3
end;

{ Art, Groesse und Zeit zu Name; Ergebnis 0, 2 oder 3 }
function FileStatCore(Name: PChar; Len: Integer; var Kind, Size: LongInt; var MTime: Real): Integer;
var
  P: _TPathBuf;
begin
  Kind := _KindOther;
  Size := 0;
  MTime := 0;
  if HostPathP(Name, Len, P) <> 0 then
  begin
    FileStatCore := 3;
    Exit
  end;
  if SysStatP(@P, Kind, Size, MTime) = 0 then
    FileStatCore := 0
  else
    FileStatCore := MissingCode(P)
end;

{ Datei muss geoeffnet sein, sonst 6 (ungueltiges Handle) }
function _FileStatF(var F; var Kind, Size: LongInt; var MTime: Real): Integer;
begin
  Kind := _KindOther;
  Size := 0;
  MTime := 0;
  if (TFileRec(F).Mode < fmInput) or (TFileRec(F).Mode > fmInOut) then
    _FileStatF := 6
  else if SysStatFd(TFileRec(F).Handle, Kind, Size, MTime) <> 0 then
    _FileStatF := 6
  else
    _FileStatF := 0
end;

{$IFDEF MSWINDOWS}
{ Verzeichnis lesen mit FindFirstFileW/FindNextFileW: DirOpenP liest alle
  Eintraege in eine Liste im Heap und schliesst das Suchhandle sofort, weil
  ein offenes Handle unter Windows RmDir des Verzeichnisses verhindert und
  TP kein FindClose kennt. Handle zeigt auf den Kopf der Liste; jeder
  Eintrag ist nur so gross wie sein Name (bis _NameMax Bytes, 255
  UTF-16-Einheiten). }
type
  PDirEntry = ^TDirEntry;
  TDirEntry = record
    Next: PDirEntry;
    Kind, Len: LongInt;
    Name: array[0.._NameMax] of Char
  end;

function EntrySize(Len: LongInt): Cardinal;
begin
  EntrySize := SizeOf(TDirEntry) - _NameMax + Cardinal(Len)
end;

function DirOpenP(Dir: PChar; Len: Integer; var Handle: Cardinal): Integer;
var
  P: _TPathBuf;
  W: TWPath;
  Data: array[0..147] of LongInt;   { WIN32_FIND_DATAW, 592 Byte }
  H: Integer;
  Head, Last, E: PDirEntry;
  L: LongInt;
begin
  DirOpenP := 3;
  if HostPathP(Dir, Len, P) <> 0 then
    Exit;
  L := ZLen(@P);
  if L + 2 > _PathMax then
    Exit;
  if not IsSep(P[L - 1]) and (P[L - 1] <> ':') then
  begin
    P[L] := '\';
    Inc(L)
  end;
  P[L] := '*';
  P[L + 1] := #0;
  H := FindFirstFileW(WPath(@P, W), Cardinal(@Data));
  if (H = -1) and (GetLastError <> 2) then   { ERROR_FILE_NOT_FOUND: leeres Verzeichnis }
    Exit;
  Head := _GetMem(EntrySize(0));
  Head^.Next := nil;
  Head^.Len := 0;
  Last := Head;
  if H <> -1 then
  begin
    repeat
      { Name als UTF-8 mit #0, voruebergehend in P }
      L := WideCharToMultiByte(65001, 0, Cardinal(@Data[11]), -1, Cardinal(@P), _NameMax + 1, 0, 0) - 1;
      if L >= 0 then
      begin
        E := _GetMem(EntrySize(L));
        E^.Next := nil;
        E^.Len := L;
        Move(P, E^.Name, L + 1);
        if Data[0] and $10 <> 0 then
          E^.Kind := _KindDir
        else
          E^.Kind := _KindFile;
        Last^.Next := E;
        Last := E
      end
    until FindNextFileW(H, Cardinal(@Data)) = 0;
    if FindClose(H) = 0 then;
  end;
  Handle := Cardinal(Head);
  DirOpenP := 0
end;

function DirNextP(Handle: Cardinal; var Cookie: Int64; Name: PChar; var Kind: LongInt): Boolean;
var
  Head, E: PDirEntry;
begin
  Head := PDirEntry(Ptr(0, Handle));
  E := Head^.Next;
  DirNextP := E <> nil;
  if E = nil then
    Exit;
  Move(E^.Name, Name^, E^.Len + 1);
  Kind := E^.Kind;
  Inc(Cookie);
  Head^.Next := E^.Next;
  _FreeMem(E, EntrySize(E^.Len))
end;

procedure DirClose(Handle: Cardinal);
var
  Head, E: PDirEntry;
begin
  Head := PDirEntry(Ptr(0, Handle));
  while Head^.Next <> nil do
  begin
    E := Head^.Next;
    Head^.Next := E^.Next;
    _FreeMem(E, EntrySize(E^.Len))
  end;
  _FreeMem(Head, EntrySize(0))
end;

{$ELSE}
function DirOpenP(Dir: PChar; Len: Integer; var Handle: Cardinal): Integer;
var
  P: _TPathBuf;
  Fd: Integer;
begin
  DirOpenP := 3;
  if HostPathP(Dir, Len, P) <> 0 then
    Exit;
  if SysOpenP(@P, 2, $4000, 0, Fd) = 0 then   { O_DIRECTORY, fd_readdir }
  begin
    Handle := Cardinal(Fd);
    DirOpenP := 0
  end
end;

function DirNextP(Handle: Cardinal; var Cookie: Int64; Name: PChar; var Kind: LongInt): Boolean;
var
  Next: Int64;
begin
  DirNextP := False;
  if SysReadDir(LongInt(Handle), Cookie, Next, Name, Kind) = 0 then
  begin
    Cookie := Next;
    DirNextP := True
  end
end;

procedure DirClose(Handle: Cardinal);
begin
  if SysClose(LongInt(Handle)) <> 0 then;
end;

{$ENDIF} {$I pathdir.inc}

{ ---------------------------------------------------------- Programmende }

type
  TExitProc = procedure;

var
  ErrorExiting: Boolean;  { Programmende nach einem Laufzeitfehler (_ErrorExit) }

procedure _Done;
begin
  FlushText(TTextRec(Output))
end;

{ Ruft die Exit-Prozeduren wie TP: vor jedem Aufruf wird ExitProc nil,
  damit eine Prozedur die Kette fortsetzen kann (ExitProc := Alt). }
procedure ExitChain;
var
  P: TExitProc;
begin
  while ExitProc <> nil do
  begin
    P := TExitProc(ExitProc);
    ExitProc := nil;
    P
  end
end;

{$IFDEF NATIVE} {$IFDEF MSWINDOWS}
{ Subsystem der eigenen .exe aus dem PE-Kopf (APPTYPE): 2 = GUI }
function IsGui: Boolean;
var
  B: Cardinal;
begin
  B := GetModuleHandleW(0);
  IsGui := PWord16(Ptr(0, B + Cardinal(PLongInt(Ptr(0, B + $3C))^) + 24 + 68))^ = 2
end; {$ENDIF}

{ Laufzeitfehler nativ (win32 Etappe 26, 33, 34; linux64 Etappe 55). Der Codegenerator merkt die
  Nummer der Quelltextstelle in _RtPos vor (wie __rt_pos unter wasip1, 0 = keine),
  wo die Code-Adresse sie nicht liefert, und traegt in _RtNames die Adresse der
  Namentabelle in .rdata ein: Anzahl Dateien, Routinen und Stellen, Zeiger auf
  die Stellen (je Datei-Index, Routine ab 1 und Zeile als LongInt), Zeiger und
  Anzahl der Tabelle der Code-Adressen (win32/pcpos.inc), Anfang und Laenge von
  .text, dann je ein Zeiger auf den Namen. Ein Trap ruft _ErrorTrap. }
var
  _RtPos: LongInt;
  _RtNames: Cardinal = 0;
  ErrLine: LongInt;
  ErrFile, ErrProc, ErrMsg: string;   { global: wenig Stack bei Fehler 202 }

type
  PShortStr = ^string;
  {$IFDEF MSWINDOWS} TMessageBoxW = function(Wnd: Cardinal; Text, Caption: PWideChar; Kind: LongInt): LongInt; stdcall; {$ENDIF}

{$IFDEF MSWINDOWS} function LoadLibraryW(Name: PWideChar): Cardinal; stdcall; external 'kernel32.dll' name 'LoadLibraryW';
function GetProcAddress(Module: Cardinal; Name: PChar): Cardinal; stdcall; external 'kernel32.dll' name 'GetProcAddress'; {$ENDIF}

{ Name Nr. I (ab 0) aus der Namentabelle: Dateien ab Index 0, Routinen
  ab Index NFiles; ausserhalb '' }
function RtName(I: LongInt): string;
var
  N: LongInt;
begin
  RtName := '';
  if _RtNames = 0 then
    Exit;
  N := PLongInt(Ptr(0, _RtNames))^ + PLongInt(Ptr(0, _RtNames + 4))^;
  if (I >= 0) and (I < N) then
{$IFDEF CPU64}
    RtName := PShortStr(Ptr(0, PCardinal(Ptr(0, _RtNames + 56 + SizeOf(Pointer) * Cardinal(I)))^))^
{$ELSE}
    RtName := PShortStr(Ptr(0, PCardinal(Ptr(0, _RtNames + 32 + SizeOf(Pointer) * Cardinal(I)))^))^
{$ENDIF}
end;

{ Fehlerstelle festhalten (Exit-Prozeduren setzen _RtPos weiter) }
procedure CatchPos;
var
  E: Cardinal;
  F: LongInt;
begin
  ErrLine := 0;
  ErrFile := '';
  ErrProc := '';
  if (_RtNames = 0) or (_RtPos <= 0) or (_RtPos > PLongInt(Ptr(0, _RtNames + 8))^) then
    Exit;
{$IFDEF CPU64}
  E := PCardinal(Ptr(0, _RtNames + 16))^ + 12 * Cardinal(_RtPos - 1);
{$ELSE}
  E := PCardinal(Ptr(0, _RtNames + 12))^ + 12 * Cardinal(_RtPos - 1);
{$ENDIF}
  ErrFile := RtName(PLongInt(Ptr(0, E))^);
  F := PLongInt(Ptr(0, E + 4))^;
  if F > 0 then
    ErrProc := RtName(PLongInt(Ptr(0, _RtNames))^ + F - 1);
  ErrLine := PLongInt(Ptr(0, E + 8))^
end;
{$I windows/pcpos.inc}
function NoMessageBox: Boolean;
var
  I: Integer;
begin
  NoMessageBox := False;
  for I := 1 to _EnvCount do
    if _EnvStr(I) = 'TPWA_NOMSGBOX=1' then
      NoMessageBox := True
end;

{ "Runtime error NNN at datei.pas(zeile) in Routine" auf der
  Standardausgabe wie in TP, auf eigener Zeile; GUI-Programme zeigen sie in einer MessageBoxW (user32.dll
  wird erst dann geladen), ausser mit TPWA_NOMSGBOX=1 in der Umgebung. }
procedure ShowError;
var
  Done, Lib: Cardinal;
  {$IFDEF MSWINDOWS} Box: TMessageBoxW; {$ENDIF}
  Text, Caption: array[0..299] of WideChar;
begin
  ErrMsg := _IntStr(ExitCode, 0);
  while Length(ErrMsg) < 3 do   { dreistellig wie TP }
    ErrMsg := '0' + ErrMsg;
  ErrMsg := 'Runtime error ' + ErrMsg;
  if ErrLine > 0 then
  begin
    if ErrFile <> '' then
      ErrMsg := ErrMsg + ' at ' + ErrFile + '(' + _IntStr(ErrLine, 0) + ')';
    if ErrProc <> '' then
      ErrMsg := ErrMsg + ' in ' + ErrProc
  end;
  {$IFDEF MSWINDOWS} if IsGui then
  begin
    if NoMessageBox then
      Exit;
    Lib := LoadLibraryW(StringToWideChar('user32.dll', Text, 300));
    if Lib = 0 then
      Exit;
    Box := TMessageBoxW(Ptr(0, GetProcAddress(Lib, 'MessageBoxW')));
    if @Box <> nil then
      Box(0, StringToWideChar(ErrMsg, Text, 300), StringToWideChar('Error', Caption, 300), $10);
    Exit
  end; {$ENDIF}
  ErrMsg := ErrMsg + #10;
  if LastOut <> #10 then
    ErrMsg := #10 + ErrMsg;
  if SysWrite(1, Cardinal(@ErrMsg[1]), Length(ErrMsg), Done) <> 0 then;
end;
{$ENDIF}

{ Beendet das Programm: Exit-Prozeduren, Ausgabe leeren, dann proc_exit.
  Nach einem Laufzeitfehler meldet der Exit-Code dem Host zusaetzlich, ob
  ErrorAddr noch gesetzt ist: ExitCode * 2 + 1 mit Meldung, ExitCode * 2
  ohne. }
procedure Terminate;
var
  Code: LongInt;
begin
  ExitChain;
  _Done;
  Code := ExitCode;
{$IFDEF NATIVE}
  { kein Host: die Meldung kommt von hier (Etappe 26) }
  if ErrorExiting and (ErrorAddr <> nil) then
    ShowError;
{$ELSE}
  if ErrorExiting then
  begin
    Code := Code * 2;
    if ErrorAddr <> nil then
      Code := Code + 1
  end;
{$ENDIF}
  _ProcExit(Code)
end;

{ Halt und das Programmende (Halt(0)). }
procedure _Halt(Code: LongInt);
begin
  ExitCode := Code;
  ErrorAddr := nil;
  Terminate
end;

{ Nach einem Laufzeitfehler (Trap) ruft der Host diese Routine ueber den
  Export _exit, mit Fehlernummer und Zeile der Fehlerstelle (0 = unbekannt).
  TP-ANNAHME: ErrorAddr ist die Zeilennummer als Zeiger (mindestens 1). }
procedure _ErrorExit(Code, Line: LongInt);
begin
  ErrorExiting := True;
  ExitCode := Code;
  if Line < 1 then
    Line := 1;
  ErrorAddr := Ptr(0, Line);
  Terminate
end;

{$IFDEF NATIVE}
{ Laufzeitfehler Code an der vorgemerkten Stelle (Trap im Code, Etappe 26):
  wie _exit unter wasip1. Ein weiterer Fehler in einer Exit-Prozedur
  ersetzt den ersten; die Kette laeuft weiter. }
procedure _ErrorTrap(Code: LongInt);
begin
  CatchPos;
  _ErrorExit(Code, ErrLine)
end; {$IFDEF GNULINUX} {$I linux/signal.inc} {$ENDIF} {$IFDEF MSWINDOWS}

type
  TExceptionFilter = function(Info: Cardinal): LongInt; stdcall;

function SetUnhandledExceptionFilter(Filter: TExceptionFilter): Cardinal; stdcall;
  external 'kernel32.dll' name 'SetUnhandledExceptionFilter';

{ Ausnahmen von Windows als Laufzeitfehler: Division durch 0 und Ueberlauf
  bei idiv 200, Stapelueberlauf 202, alles andere (Zugriffsverletzung …)
  216. Bei 202 ist der Stack fast erschoepft: nur die Meldung, ohne
  Exit-Prozeduren. Stelle ueber die Code-Adresse (TakeFaultPos, Etappe 34). }
function ExceptionFilter(Info: Cardinal): LongInt; stdcall;
var E: LongInt;
begin
  TakeFaultPos(Info);
  case PLongInt(Ptr(0, PCardinal(Ptr(0, Info))^))^ of
    -1073741676, -1073741675: E := 200;   { $C0000094, $C0000095 }
    -1073741571: E := 202;                { $C00000FD }
  else
    E := 216
  end;
  if E = 202 then
  begin
    CatchPos;
    ErrorExiting := True;
    ExitCode := E;
    ShowError;
    _ProcExit(E)
  end;
  _ErrorTrap(E);
  ExceptionFilter := 0
end; {$I windows/veh.inc}
{$ENDIF} {$ENDIF}

{$IFDEF MSWINDOWS}
{ Konsole auf UTF-8 und VT-Sequenzen schalten, soweit Windows das kann
  (ENABLE_VIRTUAL_TERMINAL_PROCESSING ab Windows 10) }
procedure InitConsole;
var
  M, Fd: LongInt;
begin
  if SetConsoleOutputCP(65001) = 0 then;
  if SetConsoleCP(65001) = 0 then;
  for Fd := 1 to 2 do
    if GetConsoleMode(OsHandle(Fd), Cardinal(@M)) <> 0 then
      if SetConsoleMode(OsHandle(Fd), M or 4) = 0 then;
end;

function _TzOffsetMin: LongInt;
var
  Z: array[0..42] of LongInt;   { TIME_ZONE_INFORMATION, 172 Byte }
  B: LongInt;
begin
  B := Z[0];
  case GetTimeZoneInformation(Cardinal(@Z)) of
    1: B := Z[0] + Z[21];   { Normalzeit: Bias + StandardBias }
    2: B := Z[0] + Z[42];   { Sommerzeit: Bias + DaylightBias }
  else
    B := Z[0]
  end;
  _TzOffsetMin := -B
end;
{$ELSE}
function _TzOffsetMin: LongInt;
begin
  _TzOffsetMin := 0
end;
{$ENDIF}

procedure InitText(var F: TTextRec; Handle: Integer; Mode: LongInt);
begin
  F.Handle := Handle;
  F.Mode := Mode;
  F.BufPos := 0;
  F.BufEnd := 0;
  F.Name := '';
  F.BufSize := SizeOf(F.Buffer);
  F.BufPtr := @F.Buffer
end;

{ Heap beim Start (Etappe 32): Obergrenze HeapLimit aus dem verfuegbaren
  Bereich (wasip1: bis HeapTop, win32: die Reserve), mit heapmax enger;
  heapmin wird gleich bereitgestellt. False, wenn heapmin nicht zu bekommen
  ist. }
function HeapInit: Boolean;
var
  Need: Cardinal;
begin
  HeapInit := False;
{$IFDEF NATIVE}
  if not HeapReserveInit then
    Exit;
{$ENDIF}
  HeapPtr := _HeapBase;
  HeapEnd := _MemSize * PageSize;
  HeapLimit := HeapTop;
{$IFDEF NATIVE}
  HeapLimit := HeapPtr + HeapResSize;
{$ENDIF}
  if _HasHeapMax and (_HeapMax < HeapLimit - HeapPtr) then
    HeapLimit := HeapPtr + _HeapMax;
  if _HeapMin > HeapLimit - HeapPtr then
    Exit;
  if _HeapMin > HeapEnd - HeapPtr then
  begin
    Need := (_HeapMin - (HeapEnd - HeapPtr) + PageSize - 1) div PageSize;
    if _MemGrow(Need) < 0 then
      Exit;
    MemGrown;
    HeapEnd := HeapEnd + Need * PageSize
  end;
  HeapInit := True
end; {$I qword.inc} {$IFDEF GNULINUX} {$I linux/tz.inc} {$I linux/init.inc} {$ENDIF}

begin
{$IFDEF NATIVE}
  LastOut := #10;   { fuer die Meldung eines Fehlers beim Start }
{$ENDIF}
  { TP-ANNAHME: Ist heapmin nicht zu bekommen (DOS: "Program too big to fit
    in memory"), endet das Programm vor der ersten Anweisung mit Runtime
    error 203 ohne Stelle; Exit-Prozeduren gibt es noch keine. }
  if not HeapInit then
    _RunError(203);
  FreeList := nil;
  InOutRes := 0;
  CurLen := 0; {$IFDEF GNULINUX} LinuxInit; {$ENDIF}
  ArgPtrs := 0;
  EnvPtrs := 0;
  EnvN := 0;
  RandSeed := 0;
  FileMode := 2;
  ExitCode := 0;
  ExitProc := nil;
  ErrorAddr := nil;
  ErrorExiting := False;
  InitText(TTextRec(Input), 0, fmInput);
  InitText(TTextRec(Output), 1, fmOutput);
{$IFDEF MSWINDOWS}
  { GUI-Programme wie in Delphi: Input und Output nicht geoeffnet, Read
    ergibt E/A-Fehler 104, Write 105 }
  if IsGui then
  begin
    TTextRec(Input).Mode := fmOutput;
    TTextRec(Output).Mode := fmInput
  end
  else
    InitConsole;
  LastOut := #10;
  HInstance := GetModuleHandleW(0);
  if SetUnhandledExceptionFilter(ExceptionFilter) = 0 then; InitVectored;
{$ENDIF}
end.
