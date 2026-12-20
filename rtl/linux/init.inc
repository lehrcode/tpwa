{ Teil von system.pas (Linux, Etappe 55): Start der Laufzeit. Eingebunden
  mit $I, damit die Zeilen der uebrigen Laufzeit gleich bleiben.

  SIGPIPE wird ignoriert: Schreiben in eine geschlossene Pipe ist ein
  E/A-Fehler wie unter den anderen Zielen, kein stilles Ende; SigInit
  meldet die Handler fuer Laufzeitfehler der Hardware an. Die Wurzel
  "/" liegt als Verzeichnis-Deskriptor auf RootFd (3) wie unter wasip1;
  CurDir beginnt mit dem aktuellen Verzeichnis ohne fuehrendes "/" (bis
  _PathMax Bytes mit "/", sonst gilt die Wurzel; Etappe 59). ParamStr(0)
  ist der Pfad aus /proc/self/exe, sonst argv[0]. }
procedure LinuxInit;
var
  SA: LxSigAction;
  B: array[0..4096] of Char;
  P: PChar;
  R: Integer;
begin
  FillChar(SA, SizeOf(SA), 0);
  SA[0] := 1;   { SIG_IGN }
  if _Syscall(NrRtSigaction, 13, Cardinal(@SA), 0, 8) = 0 then;
  SigInit;
  P := '/';
  R := _Syscall(NrOpenat, LxAtFdCwd, Cardinal(P), LxODirectory or LxOCloExec);
  if (R >= 0) and (R <> RootFd) then
  begin
    if _Syscall(NrDup3, R, RootFd, LxOCloExec) = 0 then;
    if _Syscall(NrClose, R) = 0 then;
  end;
  R := _Syscall(NrGetcwd, Cardinal(@B), SizeOf(B));
  { R zaehlt das #0 mit }
  if (R > 1) and (R - 1 <= _PathMax) and (B[0] = '/') then
  begin
    CurLen := R - 2;
    Move(B[1], CurDir, CurLen + 1)
  end;
  P := '/proc/self/exe';
  R := _Syscall(NrReadlink, Cardinal(P), Cardinal(@LxArg0), High(LxArg0));
  if R > 0 then
  begin
    LxArg0[R] := #0;
    LxArg0Len := R
  end
end;
