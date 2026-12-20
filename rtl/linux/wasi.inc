{ Teil von system.pas (Linux, Etappe 55): die Grundfunktionen von WASI
  Preview 1, auf die sich der Zweig fuer wasip1 stuetzt, als Pascal-Routinen
  ueber Systemaufrufe von Linux (_Syscall). Sie bedeuten dasselbe wie unter
  wasip1: Ergebnis 0 oder ein WASI-Fehlercode, Strukturen von WASI
  (filestat, dirent, subscription, event), Zeiger als Cardinal; ein iovec
  sind zwei Cardinal wie im Kernel. Von der ABI haengen nur die Tabellen am
  Anfang ab (Nummern der Systemaufrufe, Versaetze in Strukturen des
  Kernels; unter i386 die Systemaufrufe mit 64-Bit-Versatz und -Zeit,
  Etappe 57). Ergebnisse von -4095 bis -1 sind Fehler (-errno), alles
  andere Erfolg: Unter i386 sind Adressen ab 2 GB als Integer negativ.
  Dazu die Nachbildung von VirtualAlloc fuer den Heap der
  nativen Ziele (mmap und mprotect). Eingebunden mit $I, damit die Zeilen
  der uebrigen Laufzeit gleich bleiben. }

const
{$I sysnr.inc}
  LxAtFdCwd = -100;
  LxAtRemoveDir = $200;
  LxAtSymlinkNoFollow = $100;
  LxAtEmptyPath = $1000;
  LxOWrOnly = 1;
  LxORdWr = 2;
  LxOCreat = $40;
  LxOExcl = $80;
  LxOTrunc = $200;
  LxOAppend = $400;
  LxONonBlock = $800;
  LxODSync = $1000;
  LxOSync = $101000;
  LxODirectory = $10000;
  LxONoFollow = $20000;
  LxOCloExec = $80000;
  LxEIntr = -4;
  LxENoSys = -38;
  LxStatxBasic = $7FF;

type
  LxPCard = ^Cardinal;
  LxPLong = ^LongInt;
  LxPLongWord = ^LongWord;
  LxPInt64 = ^Int64;
  LxPWord = ^Word;
  LxPByte = ^Byte;
  LxPath = array[0..4096] of Char;   { Pfad mit #0 (bis 4095 Bytes, Etappe 59) }
  { struct statx des Kernels (256 Byte, auf allen Breiten gleich) }
  LxStatx = array[0..63] of LongInt;
  LxTermios = array[0..15] of LongInt;   { struct termios des Kernels (36 Byte) }
  { struct sigaction des Kernels: Handler, Flags, Restorer, Maske (8 Byte);
    32 Byte unter x86-64, 20 Byte unter i386 }
  LxSigAction = array[0..4] of Cardinal;

var
  _StartSP: Cardinal;   { Stapelzeiger des Kernels beim Start (_start): argc, argv, envp }
  _StackGuard: Cardinal;   { Schutzseite unter dem eigenen Stapel (_start, Etappe 56) }
  LastOut: Char;        { letztes Byte auf stdout/stderr (#10 am Anfang), fuer die Fehlermeldung }
  LxArg0: array[0..255] of Char;   { ParamStr(0) aus /proc/self/exe }
  LxArg0Len: Integer;
  { Terminal auf stdin (Etappe 56): 0 ungeprueft, 1 kein Terminal, 2
    Terminal im alten Zustand LxTermOrig, 3 im Raw-Mode }
  LxTermState: Byte;
  LxTermOrig: LxTermios;
  LxSigIntHook, LxSigRestorer: Cardinal;   { Handler fuer SIGINT im Raw-Mode und Ruecksprung (signal.inc) }

{ Fehler eines Systemaufrufs (-errno) als WASI-Fehlercode, 0 bei Erfolg }
function LxErr(R: Integer): LongInt;
const
  Map: array[1..40] of Byte = (63, 44, 71, 27, 29, 60, 1, 45, 8, 12, 6, 48, 2, 21, 29, 10, 20, 75, 43, 54,
    31, 28, 41, 33, 59, 74, 22, 51, 70, 69, 34, 64, 18, 68, 16, 37, 46, 52, 55, 32);
begin
  LxErr := 0;
  if (R >= 0) or (R < -4095) then
    Exit;
  R := -R;
  if R <= 40 then
    LxErr := Map[R]
  else
    case R of
      75: LxErr := 61;    { EOVERFLOW }
      84: LxErr := 25;    { EILSEQ }
      95: LxErr := 58;    { EOPNOTSUPP }
      110: LxErr := 73;   { ETIMEDOUT }
      122: LxErr := 19;   { EDQUOT }
      125: LxErr := 11;   { ECANCELED }
    else
      LxErr := 29         { EIO }
    end
end;

function LxGet(A: Cardinal): Cardinal;
begin
  LxGet := LxPCard(Ptr(0, A))^
end;

function LxGet64(A: Cardinal): Int64;
begin
  LxGet64 := LxPInt64(Ptr(0, A))^
end;

{ WASI-Pfad (Adresse, Laenge) als nullterminierter Pfad nach Buf; False,
  wenn er zu lang ist oder #0 enthaelt }
function LxPathZ(Path, Len: Cardinal; var Buf: LxPath): Boolean;
var
  I: Cardinal;
begin
  LxPathZ := False;
  if Len > High(Buf) then
    Exit;
  I := 0;
  while I < Len do
  begin
    Buf[I] := PChar(Ptr(0, Path + I))^;
    if Buf[I] = #0 then
      Exit;
    Inc(I)
  end;
  Buf[Len] := #0;
  LxPathZ := True
end;

function _FdWrite(Fd: LongInt; Iovs, IovsLen, NWritten: Cardinal): LongInt;
var
  I, Buf, Len, Done: Cardinal;
  R: Integer;
begin
  _FdWrite := 0;
  Done := 0;
  I := 0;
  while I < IovsLen do
  begin
    Buf := LxGet(Iovs + 2 * SizeOf(Cardinal) * I);
    Len := LxGet(Iovs + 2 * SizeOf(Cardinal) * I + SizeOf(Cardinal));
    while Len > 0 do
    begin
      R := _Syscall(NrWrite, Fd, Buf, Len);
      if R = LxEIntr then
        Continue;
      if R < 0 then
      begin
        if Done = 0 then
          _FdWrite := LxErr(R);
        LxPCard(Ptr(0, NWritten))^ := Done;
        Exit
      end;
      if ((Fd = 1) or (Fd = 2)) and (R > 0) then
        LastOut := PChar(Ptr(0, Buf + Cardinal(R) - 1))^;
      Done := Done + Cardinal(R);
      Buf := Buf + Cardinal(R);
      Len := Len - Cardinal(R)
    end;
    Inc(I)
  end;
  LxPCard(Ptr(0, NWritten))^ := Done
end;

function _FdRead(Fd: LongInt; Iovs, IovsLen, NRead: Cardinal): LongInt;
var
  R: Integer;
begin
  if Fd = 0 then
    _LxTermRestore;   { ReadLn im Zeilenmodus mit Echo }
  repeat
    R := _Syscall(NrReadv, Fd, Iovs, IovsLen)
  until R <> LxEIntr;
  _FdRead := LxErr(R);
  if R < 0 then
    R := 0;
  LxPCard(Ptr(0, NRead))^ := Cardinal(R)
end;

function _FdClose(Fd: LongInt): LongInt;
begin
  _FdClose := LxErr(_Syscall(NrClose, Fd))
end;

{ lseek mit 64-Bit-Versatz nach Pos; unter i386 ueber _llseek }
function LxSeek(Fd: LongInt; Offset: Int64; Whence: LongInt; var Pos: Int64): Integer;
var
  R: Integer;
begin
{$IFDEF CPU64}
  R := _Syscall(NrLlseek, Fd, Offset, Whence);
  if R >= 0 then
    Pos := R;
{$ELSE}
  R := _Syscall(NrLlseek, Fd, LongInt(Offset shr 32), LongInt(Offset), Cardinal(@Pos), Whence);
{$ENDIF}
  LxSeek := R
end;

function _FdSeek(Fd: LongInt; Offset: Int64; Whence: LongInt; NewOffset: Cardinal): LongInt;
var
  R: Integer;
  Pos: Int64;
begin
  R := LxSeek(Fd, Offset, Whence, Pos);
  _FdSeek := LxErr(R);
  if R >= 0 then
    LxPInt64(Ptr(0, NewOffset))^ := Pos
end;

{ statx als WASI-filestat (64 Byte) nach Buf }
procedure LxFilestat(var St: LxStatx; Buf: Cardinal);
var
  S: Cardinal;
  T: Byte;
begin
  S := Cardinal(@St);
  FillChar(LxPByte(Ptr(0, Buf))^, 64, 0);
  case LxPWord(Ptr(0, S + 28))^ and $F000 of
    $4000: T := 3;   { Verzeichnis }
    $8000: T := 4;   { regulaere Datei }
    $A000: T := 7;   { symbolischer Verweis }
    $2000: T := 2;   { zeichenorientiertes Geraet }
    $6000: T := 1;   { blockorientiertes Geraet }
    $C000: T := 6;   { Socket }
  else
    T := 0
  end;
  LxPInt64(Ptr(0, Buf))^ := Int64(LxPLongWord(Ptr(0, S + 136))^) shl 20 + LxPLongWord(Ptr(0, S + 140))^;
  LxPInt64(Ptr(0, Buf + 8))^ := LxGet64(S + 32);
  LxPByte(Ptr(0, Buf + 16))^ := T;
  LxPInt64(Ptr(0, Buf + 24))^ := LxPLongWord(Ptr(0, S + 16))^;
  LxPInt64(Ptr(0, Buf + 32))^ := LxGet64(S + 40);
  LxPInt64(Ptr(0, Buf + 40))^ := LxGet64(S + 64) * 1000000000 + LxPLongWord(Ptr(0, S + 72))^;
  LxPInt64(Ptr(0, Buf + 48))^ := LxGet64(S + 112) * 1000000000 + LxPLongWord(Ptr(0, S + 120))^;
  LxPInt64(Ptr(0, Buf + 56))^ := LxGet64(S + 96) * 1000000000 + LxPLongWord(Ptr(0, S + 104))^
end;

function _FdFilestatGet(Fd: LongInt; Buf: Cardinal): LongInt;
var
  St: LxStatx;
  Empty: Char;
  R: Integer;
begin
  Empty := #0;
  R := _Syscall(NrStatx, Fd, Cardinal(@Empty), LxAtEmptyPath, LxStatxBasic, Cardinal(@St));
  _FdFilestatGet := LxErr(R);
  if R >= 0 then
    LxFilestat(St, Buf)
end;

function _PathFilestatGet(Fd, Flags: LongInt; Path, PathLen, Buf: Cardinal): LongInt;
var
  St: LxStatx;
  Z: LxPath;
  F, R: Integer;
begin
  _PathFilestatGet := 37;   { ENAMETOOLONG }
  if not LxPathZ(Path, PathLen, Z) then
    Exit;
  F := 0;
  if Flags and 1 = 0 then   { ohne symlink_follow }
    F := LxAtSymlinkNoFollow;
  R := _Syscall(NrStatx, Fd, Cardinal(@Z), F, LxStatxBasic, Cardinal(@St));
  _PathFilestatGet := LxErr(R);
  if R >= 0 then
    LxFilestat(St, Buf)
end;

function _FdFilestatSetSize(Fd: LongInt; Size: Int64): LongInt;
begin
{$IFDEF CPU64}
  _FdFilestatSetSize := LxErr(_Syscall(NrFtruncate, Fd, Size))
{$ELSE}
  _FdFilestatSetSize := LxErr(_Syscall(NrFtruncate, Fd, LongInt(Size), LongInt(Size shr 32)))
{$ENDIF}
end;

{ path_open: Zugriff aus den Rechten (fd_read $2, fd_write $40), oflags
  (creat, directory, excl, trunc) und fdflags (append, dsync, nonblock,
  rsync, sync) als O_*; ohne symlink_follow O_NOFOLLOW }
function _PathOpen(Fd, DirFlags: LongInt; Path, PathLen: Cardinal; OFlags: LongInt; RightsBase, RightsInheriting: Int64;
  FdFlags: LongInt; FdPtr: Cardinal): LongInt;
var
  Z: LxPath;
  F, R: Integer;
begin
  _PathOpen := 37;
  if not LxPathZ(Path, PathLen, Z) then
    Exit;
  F := LxOCloExec or LxLargeFile;
  if RightsBase and $40 <> 0 then
    if RightsBase and 2 <> 0 then
      F := F or LxORdWr
    else
      F := F or LxOWrOnly;
  if OFlags and 1 <> 0 then
    F := F or LxOCreat;
  if OFlags and 2 <> 0 then
    F := F or LxODirectory;
  if OFlags and 4 <> 0 then
    F := F or LxOExcl;
  if OFlags and 8 <> 0 then
    F := F or LxOTrunc;
  if FdFlags and 1 <> 0 then
    F := F or LxOAppend;
  if FdFlags and 2 <> 0 then
    F := F or LxODSync;
  if FdFlags and 4 <> 0 then
    F := F or LxONonBlock;
  if FdFlags and 24 <> 0 then
    F := F or LxOSync;
  if DirFlags and 1 = 0 then
    F := F or LxONoFollow;
  repeat
    R := _Syscall(NrOpenat, Fd, Cardinal(@Z), F, $1B6)   { 0666, umask gilt }
  until R <> LxEIntr;
  _PathOpen := LxErr(R);
  if R >= 0 then
    LxPLong(Ptr(0, FdPtr))^ := R
end;

function _PathUnlinkFile(Fd: LongInt; Path, PathLen: Cardinal): LongInt;
var
  Z: LxPath;
begin
  _PathUnlinkFile := 37;
  if LxPathZ(Path, PathLen, Z) then
    _PathUnlinkFile := LxErr(_Syscall(NrUnlinkat, Fd, Cardinal(@Z), 0))
end;

function _PathRename(Fd: LongInt; OldPath, OldLen: Cardinal; NewFd: LongInt; NewPath, NewLen: Cardinal): LongInt;
var
  Z, Y: LxPath;
begin
  _PathRename := 37;
  if LxPathZ(OldPath, OldLen, Z) and LxPathZ(NewPath, NewLen, Y) then
    _PathRename := LxErr(_Syscall(NrRenameat, Fd, Cardinal(@Z), NewFd, Cardinal(@Y)))
end;

function _PathCreateDirectory(Fd: LongInt; Path, PathLen: Cardinal): LongInt;
var
  Z: LxPath;
begin
  _PathCreateDirectory := 37;
  if LxPathZ(Path, PathLen, Z) then
    _PathCreateDirectory := LxErr(_Syscall(NrMkdirat, Fd, Cardinal(@Z), $1FF))   { 0777 }
end;

function _PathRemoveDirectory(Fd: LongInt; Path, PathLen: Cardinal): LongInt;
var
  Z: LxPath;
begin
  _PathRemoveDirectory := 37;
  if LxPathZ(Path, PathLen, Z) then
    _PathRemoveDirectory := LxErr(_Syscall(NrUnlinkat, Fd, Cardinal(@Z), LxAtRemoveDir))
end;

{ ------------------------------------------- Argumente und Umgebung }

{ Laenge des nullterminierten Strings an A }
function LxStrLen(A: Cardinal): Cardinal;
var
  N: Cardinal;
begin
  N := 0;
  while PChar(Ptr(0, A + N))^ <> #0 do
    Inc(N);
  LxStrLen := N
end;

function LxArgc: Cardinal;
begin
  LxArgc := LxGet(_StartSP)
end;

{ Adresse des Arguments I (ab 0); ParamStr(0) aus /proc/self/exe }
function LxArgAddr(I: Cardinal): Cardinal;
begin
  if (I = 0) and (LxArg0Len > 0) then
    LxArgAddr := Cardinal(@LxArg0)
  else
    LxArgAddr := LxGet(_StartSP + SizeOf(Pointer) * (I + 1))
end;

{ Adresse des ersten Zeigers der Umgebung (hinter argv und nil) }
function LxEnvp: Cardinal;
begin
  LxEnvp := _StartSP + SizeOf(Pointer) * (LxArgc + 2)
end;

{ envp des Kernels fuer execve (Unit Dos, Etappe 56) }
function _LxEnviron: Cardinal;
begin
  _LxEnviron := LxEnvp
end;

function LxEnvCount: Cardinal;
var
  N: Cardinal;
begin
  N := 0;
  while LxGet(LxEnvp + SizeOf(Pointer) * N) <> 0 do
    Inc(N);
  LxEnvCount := N
end;

{ Kopiert die Strings Addr(0..N-1) mit #0 nach Buf, die Zeiger nach Ptrs }
procedure LxCopyStrs(N, Ptrs, Buf: Cardinal; Env: Boolean);
var
  I, A, L: Cardinal;
begin
  I := 0;
  while I < N do
  begin
    if Env then
      A := LxGet(LxEnvp + SizeOf(Pointer) * I)
    else
      A := LxArgAddr(I);
    L := LxStrLen(A) + 1;
    LxPCard(Ptr(0, Ptrs + SizeOf(Pointer) * I))^ := Buf;
    Move(LxPByte(Ptr(0, A))^, LxPByte(Ptr(0, Buf))^, L);
    Buf := Buf + L;
    Inc(I)
  end
end;

function _ArgsSizesGet(Count, BufSize: Cardinal): LongInt;
var
  I, N: Cardinal;
begin
  N := 0;
  I := 0;
  while I < LxArgc do
  begin
    N := N + LxStrLen(LxArgAddr(I)) + 1;
    Inc(I)
  end;
  LxPCard(Ptr(0, Count))^ := LxArgc;
  LxPCard(Ptr(0, BufSize))^ := N;
  _ArgsSizesGet := 0
end;

function _ArgsGet(Argv, ArgvBuf: Cardinal): LongInt;
begin
  LxCopyStrs(LxArgc, Argv, ArgvBuf, False);
  _ArgsGet := 0
end;

function _EnvironSizesGet(Count, BufSize: Cardinal): LongInt;
var
  I, N: Cardinal;
begin
  N := 0;
  I := 0;
  while I < LxEnvCount do
  begin
    N := N + LxStrLen(LxGet(LxEnvp + SizeOf(Pointer) * I)) + 1;
    Inc(I)
  end;
  LxPCard(Ptr(0, Count))^ := LxEnvCount;
  LxPCard(Ptr(0, BufSize))^ := N;
  _EnvironSizesGet := 0
end;

function _EnvironGet(Environ, EnvironBuf: Cardinal): LongInt;
begin
  LxCopyStrs(LxEnvCount, Environ, EnvironBuf, True);
  _EnvironGet := 0
end;

{ --------------------------------------------------- Uhr und Warten }

{ Uhr Id (WASI und Linux zaehlen gleich: 0 Echtzeit, 1 monoton) in ns;
  unter i386 mit 64-Bit-Sekunden (clock_gettime64, Zeiten nach 2038), vor
  Kernel 5.1 ueber clock_gettime }
function LxNow(Id: LongInt; var T: Int64): Integer;
var
  TS: array[0..1] of Int64;   { struct timespec bzw. __kernel_timespec }
{$IFNDEF CPU64}
  TS32: array[0..1] of LongInt;
{$ENDIF}
  R: Integer;
begin
  R := _Syscall(NrClockGettime64, Id, Cardinal(@TS));
{$IFNDEF CPU64}
  if R = LxENoSys then
  begin
    R := _Syscall(NrClockGettime, Id, Cardinal(@TS32));
    TS[0] := TS32[0];
    TS[1] := TS32[1]
  end;
{$ENDIF}
  LxNow := R;
  T := TS[0] * 1000000000 + TS[1]
end;

function _ClockTimeGet(Id: LongInt; Precision: Int64; Time: Cardinal): LongInt;
var
  T: Int64;
  R: Integer;
begin
  R := LxNow(Id, T);
  _ClockTimeGet := LxErr(R);
  if R >= 0 then
    LxPInt64(Ptr(0, Time))^ := T
end;

{ poll_oneoff: Abos auf eine Uhr (Frist relativ oder mit Flag 1 absolut)
  und auf Lesen/Schreiben von Deskriptoren (bis 8). Ohne Deskriptoren
  wartet clock_nanosleep, sonst ppoll mit der kuerzesten Frist. Es gibt
  ein Ereignis je bereitem Deskriptor bzw. eines fuer die abgelaufene Uhr. }
function _PollOneoff(InPtr, OutPtr, NSubs, NEvents: Cardinal): LongInt;
var
  I, S, E, N, NFds, Clock: Cardinal;
  Timeout, T, Now: Int64;
  TS: array[0..1] of Integer;
  Fds: array[0..7] of record
    Fd: LongInt;
    Events, REvents: SmallInt
  end;
  Sub: array[0..7] of Cardinal;   { Abo je Deskriptor }
  R: Integer;
begin
  _PollOneoff := 0;
  Timeout := -1;
  Clock := 0;
  NFds := 0;
  I := 0;
  while I < NSubs do
  begin
    S := InPtr + 48 * I;
    if LxPByte(Ptr(0, S + 8))^ = 0 then
    begin
      T := LxGet64(S + 24);
      if LxPWord(Ptr(0, S + 40))^ and 1 <> 0 then
      begin
        if LxNow(LxPLong(Ptr(0, S + 16))^, Now) < 0 then
          Now := 0;
        T := T - Now
      end;
      if T < 0 then
        T := 0;
      if (Timeout < 0) or (T < Timeout) then
      begin
        Timeout := T;
        Clock := S
      end
    end
    else if NFds <= High(Fds) then
    begin
      Fds[NFds].Fd := LxPLong(Ptr(0, S + 16))^;
      if LxPByte(Ptr(0, S + 8))^ = 1 then
        Fds[NFds].Events := 1    { POLLIN }
      else
        Fds[NFds].Events := 4;   { POLLOUT }
      Fds[NFds].REvents := 0;
      Sub[NFds] := S;
      Inc(NFds)
    end;
    Inc(I)
  end;
  TS[0] := Timeout div 1000000000;
  TS[1] := Timeout mod 1000000000;
  N := 0;
  if NFds = 0 then
  begin
    if Timeout < 0 then
    begin
      _PollOneoff := 28;   { EINVAL: nichts zu warten }
      Exit
    end;
    repeat
      R := _Syscall(NrClockNanosleep, 1, 0, Cardinal(@TS), Cardinal(@TS))
    until R <> LxEIntr;
    R := 0
  end
  else
  begin
    repeat
      if Timeout < 0 then
        R := _Syscall(NrPpoll, Cardinal(@Fds), NFds, 0, 0, 8)
      else
        R := _Syscall(NrPpoll, Cardinal(@Fds), NFds, Cardinal(@TS), 0, 8)
    until R <> LxEIntr;
    if R < 0 then
    begin
      _PollOneoff := LxErr(R);
      Exit
    end;
    I := 0;
    while I < NFds do
    begin
      if Fds[I].REvents <> 0 then
      begin
        E := OutPtr + 32 * N;
        FillChar(LxPByte(Ptr(0, E))^, 32, 0);
        LxPInt64(Ptr(0, E))^ := LxGet64(Sub[I]);
        LxPByte(Ptr(0, E + 10))^ := LxPByte(Ptr(0, Sub[I] + 8))^;
        if Fds[I].REvents and 16 <> 0 then   { POLLHUP }
          LxPWord(Ptr(0, E + 24))^ := 1;
        Inc(N)
      end;
      Inc(I)
    end
  end;
  if (N = 0) and (Clock <> 0) then
  begin
    E := OutPtr;
    FillChar(LxPByte(Ptr(0, E))^, 32, 0);
    LxPInt64(Ptr(0, E))^ := LxGet64(Clock);
    N := 1
  end;
  LxPCard(Ptr(0, NEvents))^ := N
end;

{ ------------------------------------------------------ Verzeichnisse }

{ fd_readdir ueber getdents64: ab Cookie (d_off eines Eintrags, 0 = von
  vorn) so viele WASI-dirent (24 Byte Kopf + Name) wie in Buf passen, der
  letzte gekuerzt; BufUsed < BufLen heisst: Ende des Verzeichnisses. }
function _FdReaddir(Fd: LongInt; Buf, BufLen: Cardinal; Cookie: Int64; BufUsed: Cardinal): LongInt;
var
  D: array[0..2047] of Byte;
  H: array[0..5] of LongInt;   { Kopf eines WASI-dirent }
  N, P, E, L, Used, Take: Cardinal;
  R: Integer;
  T: Byte;
  Pos: Int64;
begin
  _FdReaddir := 0;
  Used := 0;
  R := LxSeek(Fd, Cookie, 0, Pos);
  if R < 0 then
  begin
    _FdReaddir := LxErr(R);
    Exit
  end;
  while Used < BufLen do
  begin
    R := _Syscall(NrGetdents64, Fd, Cardinal(@D), SizeOf(D));
    if R < 0 then
    begin
      _FdReaddir := LxErr(R);
      Exit
    end;
    if R = 0 then
      Break;
    N := Cardinal(R);
    P := 0;
    while (P < N) and (Used < BufLen) do
    begin
      E := Cardinal(@D) + P;
      L := LxStrLen(E + 19);
      case LxPByte(Ptr(0, E + 18))^ of
        2: T := 2;    { DT_CHR }
        4: T := 3;    { DT_DIR }
        6: T := 1;    { DT_BLK }
        8: T := 4;    { DT_REG }
        10: T := 7;   { DT_LNK }
        12: T := 6;   { DT_SOCK }
      else
        T := 0
      end;
      LxPInt64(@H[0])^ := LxGet64(E + 8);   { d_next }
      LxPInt64(@H[2])^ := LxGet64(E);       { d_ino }
      H[4] := L;
      H[5] := T;
      Take := 24;
      if Take > BufLen - Used then
        Take := BufLen - Used;
      Move(H, LxPByte(Ptr(0, Buf + Used))^, Take);
      Used := Used + Take;
      Take := L;
      if Take > BufLen - Used then
        Take := BufLen - Used;
      Move(LxPByte(Ptr(0, E + 19))^, LxPByte(Ptr(0, Buf + Used))^, Take);
      Used := Used + Take;
      P := P + LxPWord(Ptr(0, E + 16))^
    end
  end;
  LxPCard(Ptr(0, BufUsed))^ := Used
end;

{ ----------------------------------------------------------- Sonstiges }

procedure _ProcExit(Code: LongInt);
begin
  _LxTermRestore;
  if _Syscall(NrExitGroup, Code) = 0 then;
end;

{ ------------------------------------------------- Terminal (Etappe 56) }

{ Raw-Mode wie cfmakeraw, aber mit ISIG (Strg+C bleibt SIGINT) und OPOST
  (#10 der Ausgabe wird weiter zu #13#10); VMIN = 1, VTIME = 0. Beim ersten
  Mal meldet sich der Handler fuer SIGINT an, der den alten Zustand
  wiederherstellt (nicht, wenn SIGINT ignoriert wird). }
function _LxTermRaw: Boolean;
var
  T: LxTermios;
  SA, Old: LxSigAction;
begin
  if LxTermState = 0 then
  begin
    if _Syscall(NrIoctl, 0, $5401, Cardinal(@LxTermOrig)) = 0 then   { TCGETS }
    begin
      LxTermState := 2;
      if LxSigIntHook <> 0 then
      begin
        SA[0] := LxSigIntHook;
        SA[1] := $4C000004;   { SA_SIGINFO, SA_RESTORER, SA_NODEFER }
        SA[2] := LxSigRestorer;
        SA[3] := 0;
        SA[4] := 0;
        if (_Syscall(NrRtSigaction, 2, 0, Cardinal(@Old), 8) = 0) and (Old[0] <> 1) then
          if _Syscall(NrRtSigaction, 2, Cardinal(@SA), 0, 8) = 0 then;
      end
    end
    else
      LxTermState := 1
  end;
  _LxTermRaw := LxTermState >= 2;
  if LxTermState <> 2 then
    Exit;
  T := LxTermOrig;
  T[0] := T[0] and not $5EB;   { IGNBRK BRKINT PARMRK ISTRIP INLCR IGNCR ICRNL IXON }
  T[3] := T[3] and not $804A;  { ECHO ECHONL ICANON IEXTEN }
  T[2] := (T[2] and not $130) or $30;   { CS8 ohne PARENB }
  LxPByte(Ptr(0, Cardinal(@T) + 22))^ := 0;   { c_cc[VTIME] }
  LxPByte(Ptr(0, Cardinal(@T) + 23))^ := 1;   { c_cc[VMIN] }
  if _Syscall(NrIoctl, 0, $5402, Cardinal(@T)) = 0 then   { TCSETS }
    LxTermState := 3
end;

procedure _LxTermRestore;
begin
  if LxTermState = 3 then
  begin
    if _Syscall(NrIoctl, 0, $5402, Cardinal(@LxTermOrig)) = 0 then;
    LxTermState := 2
  end
end;

{ fd_fdstat_set_flags: append (1) und nonblock (4) ueber fcntl }
function _FdFdstatSetFlags(Fd, Flags: LongInt): LongInt;
var
  R: Integer;
begin
  R := _Syscall(NrFcntl, Fd, 3);   { F_GETFL }
  if R >= 0 then
  begin
    R := R and not (LxOAppend or LxONonBlock);
    if Flags and 1 <> 0 then
      R := R or LxOAppend;
    if Flags and 4 <> 0 then
      R := R or LxONonBlock;
    R := _Syscall(NrFcntl, Fd, 4, R)   { F_SETFL }
  end;
  _FdFdstatSetFlags := LxErr(R)
end;

{ Nachbildung von VirtualAlloc fuer den gemeinsamen Heap der nativen Ziele:
  MEM_RESERVE ($2000) legt mit mmap einen Bereich ohne Zugriff an (ohne
  Speicher zu belegen), auf 64 KB ausgerichtet wie unter Windows (der Heap
  zaehlt in Seiten zu 64 KB); MEM_COMMIT ($1000) gibt einen Teil davon mit
  mprotect zum Lesen und Schreiben frei. 0 bei Fehlschlag. }
function VirtualAlloc(Addr, Size: Cardinal; AllocType, Protect: LongInt): Cardinal;
var
  R: Integer;
begin
  VirtualAlloc := 0;
  if AllocType = $2000 then
  begin
    R := _Syscall(NrMmap, 0, Size + 65536, 0, $4022, -1, 0);   { MAP_PRIVATE|MAP_ANONYMOUS|MAP_NORESERVE }
    if LxErr(R) = 0 then
      VirtualAlloc := (Cardinal(R) + 65535) and not Cardinal(65535)
  end
  else if _Syscall(NrMprotect, Addr, Size, 3) = 0 then
    VirtualAlloc := Addr
end;

{ chdir zum Pfad P (Len Bytes) relativ zur Wurzel, damit Kindprozesse das
  Verzeichnis erben (ChDir) }
procedure LxChDir(P: PChar; Len: Integer);
var
  Z: LxPath;
begin
  Z[0] := '/';
  Move(P^, Z[1], Len);
  Z[Len + 1] := #0;
  if _Syscall(NrChdir, Cardinal(@Z)) = 0 then;
end;
