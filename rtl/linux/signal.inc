{ Teil von system.pas (Linux, Etappe 56): Laufzeitfehler aus der Hardware
  ueber Signale. Eingebunden mit $I, damit die Zeilen der uebrigen Laufzeit
  gleich bleiben.

  SigHandler laeuft auf dem Signal-Stapel, den _start oberhalb der
  Stapelgrenze anlegt (sigaltstack), und kehrt nie zurueck: SIGFPE ist 200
  (Division durch 0, Ueberlauf bei idiv), ein Zugriff auf die Schutzseite
  des Stapels 202, alles andere (SIGSEGV, SIGBUS, SIGILL) 216. Die Stelle
  kommt wie unter Windows aus der Tabelle der Code-Adressen (PCPos), sonst
  gilt die vorgemerkte. Bei 202 nur die Meldung, ohne Exit-Prozeduren (wie
  unter Windows); sonst _ErrorTrap. Mit SA_NODEFER kommt auch ein Fehler in
  einer Exit-Prozedur wieder hier an und ersetzt den ersten. }
const
  SigIll = 4;
  SigBus = 7;
  SigFpe = 8;
  SigSegv = 11;
  SaSigInfo = 4;
  SaOnStack = $08000000;
  SaRestorer = $04000000;
  SaNoDefer = $40000000;

var
  SigLookup: Boolean;   { SigHandler sucht gerade die Stelle }
  SigCode: LongInt;     { dabei die Fehlernummer }

{ Stelle zur Code-Adresse Ip wie FaultPos unter Windows: -2 = die des
  Aufrufers ueber [rsp], -1 = ueber die Frame-Kette ab Bp }
function SigFaultPos(Ip, Sp, Bp: Cardinal): LongInt;
var
  P, I: LongInt;
begin
  P := PCPos(Ip);
  if P = -2 then
    P := PCPos(PCardinal(Ptr(0, Sp))^ - 1);
  I := 0;
  while (P = -1) and (I < 64) and (Bp <> 0) do
  begin
    P := PCPos(PCardinal(Ptr(0, Bp + SizeOf(Pointer)))^ - 1);
    Bp := PCardinal(Ptr(0, Bp))^;
    Inc(I)
  end;
  if P < 0 then
    P := 0;
  SigFaultPos := P
end;

{ Einsprung aus dem Kern (cdecl = System V unter x86-64, die normale
  Konvention von i386 unter linux32): Signalnummer, siginfo_t und
  ucontext_t. Gerat die Suche nach der Stelle selbst an
  einen Fehler (kaputte Frame-Kette), gilt die vorgemerkte. }
procedure SigHandler(Sig: LongInt; Info, Ctx: Cardinal); cdecl;
var
  E, P: LongInt;
  Addr, Regs: Cardinal;
begin
  if SigLookup then
  begin
    SigLookup := False;
    _ErrorTrap(SigCode)
  end;
{$IFDEF CPU64}
  Addr := PCardinal(Ptr(0, Info + 16))^;   { si_addr }
{$ELSE}
  Addr := PCardinal(Ptr(0, Info + 12))^;   { si_addr }
{$ENDIF}
  if Sig = SigFpe then
    E := 200
  else if (Addr >= _StackGuard) and (Addr - _StackGuard < 4096) then
    E := 202
  else
    E := 216;
  SigCode := E;
  SigLookup := True;
{$IFDEF CPU64}
  Regs := Ctx + 40;   { uc_mcontext.gregs: rbp 10, rsp 15, rip 16 }
  P := SigFaultPos(PCardinal(Ptr(0, Regs + 128))^, PCardinal(Ptr(0, Regs + 120))^, PCardinal(Ptr(0, Regs + 80))^);
{$ELSE}
  Regs := Ctx + 20;   { uc_mcontext (sigcontext): ebp 6, esp 7, eip 14 }
  P := SigFaultPos(PCardinal(Ptr(0, Regs + 56))^, PCardinal(Ptr(0, Regs + 28))^, PCardinal(Ptr(0, Regs + 24))^);
{$ENDIF}
  SigLookup := False;
  if P > 0 then
    _RtPos := P;
  if E = 202 then
  begin
    CatchPos;
    ErrorExiting := True;
    ExitCode := E;
    ShowError;
    _ProcExit(E)
  end;
  _ErrorTrap(E)
end;

{ Ruecksprung aus einem Handler (SA_RESTORER ist unter x86-64 Pflicht,
  unter i386 ersetzt er den des vDSO);
  SigHandler kehrt nie zurueck. }
procedure SigRestorer;
begin
  _ProcExit(216)
end;

{ SIGINT im Raw-Mode (_LxTermRaw meldet ihn an): alten Zustand des
  Terminals wiederherstellen, dann SIGINT mit der Vorgabe erneut ausloesen,
  damit das Programm wie ohne Handler endet (Exit-Status 130 in der Shell). }
procedure SigIntHandler(Sig: LongInt; Info, Ctx: Cardinal); cdecl;
var
  SA: LxSigAction;
begin
  _LxTermRestore;
  FillChar(SA, SizeOf(SA), 0);   { SIG_DFL }
  if _Syscall(NrRtSigaction, 2, Cardinal(@SA), 0, 8) = 0 then;
  if _Syscall(NrKill, _Syscall(NrGetpid), 2) = 0 then;
end;

{ Handler fuer SIGSEGV, SIGBUS, SIGFPE und SIGILL anmelden (LinuxInit) }
procedure SigInit;
var
  SA: LxSigAction;
  I: Integer;
const
  Sigs: array[0..3] of Byte = (SigSegv, SigBus, SigFpe, SigIll);
begin
  SA[0] := Cardinal(@SigHandler);
  SA[1] := SaSigInfo or SaOnStack or SaRestorer or SaNoDefer;
  SA[2] := Cardinal(@SigRestorer);
  SA[3] := 0;
  SA[4] := 0;
  for I := 0 to 3 do
    if _Syscall(NrRtSigaction, Sigs[I], Cardinal(@SA), 0, 8) = 0 then;
  LxSigIntHook := Cardinal(@SigIntHandler);
  LxSigRestorer := SA[2]
end;
