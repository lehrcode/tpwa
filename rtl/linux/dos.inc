{ Teil von dos.pas (Linux, Etappe 56): Exec, DiskSpace und DosVersion ueber
  Systemaufrufe. Eingebunden mit $I im Implementation-Teil. }
const
{$I sysnr.inc}

{ Fehler von execve als DOS-Fehlernummer: 2 Datei fehlt, 3 Pfad fehlt, 5
  Zugriff verweigert, 8 zu wenig Speicher, 11 kein Programm.
  TP-ANNAHME: alle uebrigen Fehler sind 5. }
function LxDosError(Errno: LongInt): Integer;
begin
  case Errno of
    2: LxDosError := 2;            { ENOENT }
    20, 36, 40: LxDosError := 3;   { ENOTDIR, ENAMETOOLONG, ELOOP }
    12, 7: LxDosError := 8;        { ENOMEM, E2BIG }
    8: LxDosError := 11;           { ENOEXEC }
  else
    LxDosError := 5                { EACCES, EPERM, ETXTBSY … }
  end
end;

{ Zerlegt CmdLine in Argumente nach den Regeln von Windows
  (CommandLineToArgvW): Leerzeichen und Tabulatoren trennen ausserhalb von
  Anfuehrungszeichen, " schaltet sie um; 2n Backslashes vor " werden zu n,
  2n+1 Backslashes vor " zu n und einem ". Die Argumente kommen mit #0
  dahinter nach Buf ab Pos, ihre Adressen nach Argv ab N. }
procedure LxSplit(const CmdLine: string; var Buf: array of Char; var Pos: Integer;
  var Argv: array of Cardinal; var N: Integer);
var
  I, K, Slashes: Integer;
  InQuote, InArg: Boolean;
begin
  I := 1;
  InQuote := False;
  InArg := False;
  while I <= Length(CmdLine) do
  begin
    if not InQuote and ((CmdLine[I] = ' ') or (CmdLine[I] = #9)) then
    begin
      if InArg then
      begin
        Buf[Pos] := #0;
        Inc(Pos);
        InArg := False
      end;
      Inc(I);
      Continue
    end;
    if not InArg then
    begin
      Argv[N] := Cardinal(@Buf[Pos]);
      Inc(N);
      InArg := True
    end;
    if CmdLine[I] = '\' then
    begin
      Slashes := 0;
      while (I <= Length(CmdLine)) and (CmdLine[I] = '\') do
      begin
        Inc(Slashes);
        Inc(I)
      end;
      if (I <= Length(CmdLine)) and (CmdLine[I] = '"') then
      begin
        for K := 1 to Slashes div 2 do
        begin
          Buf[Pos] := '\';
          Inc(Pos)
        end;
        if Odd(Slashes) then
        begin
          Buf[Pos] := '"';
          Inc(Pos);
          Inc(I)
        end
      end
      else
        for K := 1 to Slashes do
        begin
          Buf[Pos] := '\';
          Inc(Pos)
        end
    end
    else if CmdLine[I] = '"' then
    begin
      InQuote := not InQuote;
      Inc(I)
    end
    else
    begin
      Buf[Pos] := CmdLine[I];
      Inc(Pos);
      Inc(I)
    end
  end;
  if InArg then
  begin
    Buf[Pos] := #0;
    Inc(Pos)
  end
end;

{ Exec: fork, im Kind SIGPIPE zuruecksetzen (die Laufzeit ignoriert es,
  das wuerde execve vererben) und execve; scheitert execve, meldet das Kind
  errno ueber eine Pipe mit O_CLOEXEC und endet mit 127. Der Elternprozess
  wartet mit wait4. ChildCode: Exit-Code im unteren Byte, Ende durch SIGINT
  $100 (oberes Byte 1 wie Strg+C in TP). TP-ANNAHME: Ende durch ein
  anderes Signal 128 + Signalnummer wie in der Shell. }
procedure LxExec(const Path, CmdLine: string);
var
  Buf: array[0..1023] of Char;
  Argv: array[0..129] of Cardinal;
  Full: string;
  Pos, N, I: Integer;
  Fds: array[0..1] of LongInt;
  SA: array[0..4] of Cardinal;   { struct sigaction des Kernels }
  Pid, R: Integer;
  Status, Err: LongInt;
begin
  ChildCode := 0;
  Full := _FullPath(Path);
  for I := 1 to Length(Full) do
    Buf[I - 1] := Full[I];
  Buf[Length(Full)] := #0;
  Pos := Length(Full) + 1;
  for I := 1 to Length(Path) do
    Buf[Pos + I - 1] := Path[I];
  Argv[0] := Cardinal(@Buf[Pos]);
  Buf[Pos + Length(Path)] := #0;
  Pos := Pos + Length(Path) + 1;
  N := 1;
  LxSplit(CmdLine, Buf, Pos, Argv, N);
  Argv[N] := 0;
  _LxTermRestore;   { das Kind bekommt das Terminal im alten Zustand }
  if _Syscall(NrPipe2, Cardinal(@Fds), $80000) <> 0 then   { O_CLOEXEC }
  begin
    DosError := 8;
    Exit
  end;
  Pid := _Syscall(NrFork);
  if Pid = 0 then
  begin
    FillChar(SA, SizeOf(SA), 0);   { SIG_DFL }
    if _Syscall(NrRtSigaction, 13, Cardinal(@SA), 0, 8) = 0 then;
    Err := -_Syscall(NrExecve, Cardinal(@Buf), Cardinal(@Argv), _LxEnviron);
    if _Syscall(NrWrite, Fds[1], Cardinal(@Err), 4) = 0 then;
    if _Syscall(NrExitGroup, 127) = 0 then;
  end;
  if _Syscall(NrClose, Fds[1]) = 0 then;
  if Pid < 0 then
  begin
    if _Syscall(NrClose, Fds[0]) = 0 then;
    DosError := 8;
    Exit
  end;
  repeat
    R := _Syscall(NrRead, Fds[0], Cardinal(@Err), 4)
  until R <> -4;   { EINTR }
  if _Syscall(NrClose, Fds[0]) = 0 then;
  repeat
    I := _Syscall(NrWait4, Pid, Cardinal(@Status), 0, 0)
  until I <> -4;
  if R = 4 then
  begin
    DosError := LxDosError(Err);
    Exit
  end;
  DosError := 0;
  if Status and $7F = 0 then
    ChildCode := (Status shr 8) and $FF
  else if Status and $7F = 2 then
    ChildCode := $100
  else
    ChildCode := 128 + Status and $7F
end;

{ statfs auf das aktuelle Verzeichnis (Laufwerk 0); andere Laufwerke gibt
  es nicht (-1). Frei ist, was dem Programm zur Verfuegung steht (f_bavail),
  in Einheiten von f_frsize (sonst f_bsize). }
function LxDiskSpace(Drive: Byte; Total: Boolean): Int64;
type
  PLongWord = ^LongWord;
var
  St: array[0..15] of Int64;   { struct statfs (120 Byte) bzw. statfs64 (84 Byte) }
  P: PChar;
  Unit_, Blocks: Int64;
begin
  LxDiskSpace := -1;
  if Drive <> 0 then
    Exit;
  P := '.';
{$IFDEF CPU64}
  if _Syscall(NrStatfs, Cardinal(P), Cardinal(@St)) <> 0 then
    Exit;
  Unit_ := St[9];   { f_frsize }
  if Unit_ = 0 then
    Unit_ := St[1];   { f_bsize }
  if Total then
    Blocks := St[2]   { f_blocks }
  else
    Blocks := St[4];  { f_bavail }
{$ELSE}
  { statfs64 unter i386: f_bsize an 4, f_blocks 8, f_bavail 24, f_frsize 60 }
  if _Syscall(NrStatfs, Cardinal(P), 84, Cardinal(@St)) <> 0 then
    Exit;
  Unit_ := PLongWord(Ptr(0, Cardinal(@St) + 60))^;
  if Unit_ = 0 then
    Unit_ := PLongWord(Ptr(0, Cardinal(@St) + 4))^;
  if Total then
    Blocks := St[1]
  else
    Blocks := St[3];
{$ENDIF}
  LxDiskSpace := Blocks * Unit_
end;

{ Version des Kernels aus uname (release, etwa "6.8.0-45"): Hauptversion
  im unteren, Nebenversion im oberen Byte wie bei DOS }
function LxDosVersion: Word;
var
  U: array[0..389] of Char;   { struct utsname: 6 Felder zu 65 Byte }
  I, Major, Minor: Integer;
begin
  LxDosVersion := 0;
  if _Syscall(NrUname, Cardinal(@U)) <> 0 then
    Exit;
  I := 130;   { release }
  Major := 0;
  while (U[I] >= '0') and (U[I] <= '9') do
  begin
    Major := Major * 10 + Ord(U[I]) - Ord('0');
    Inc(I)
  end;
  Minor := 0;
  if U[I] = '.' then
  begin
    Inc(I);
    while (U[I] >= '0') and (U[I] <= '9') do
    begin
      Minor := Minor * 10 + Ord(U[I]) - Ord('0');
      Inc(I)
    end
  end;
  LxDosVersion := (Major and $FF) or ((Minor and $FF) shl 8)
end;
