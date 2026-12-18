{ Nummern der Systemaufrufe von Linux je ABI (Etappen 55, 56), fuer
  rtl/linux/wasi.inc (System), dos.inc (Dos) und Crt; eingebunden mit $I
  in einen const-Abschnitt. }
{$IFDEF CPU64}
  { Linux x86-64 }
  NrRead = 0;
  NrWrite = 1;
  NrClose = 3;
  NrLseek = 8;
  NrMmap = 9;
  NrMprotect = 10;
  NrRtSigaction = 13;
  NrReadv = 19;
  NrFcntl = 72;
  NrFtruncate = 77;
  NrGetcwd = 79;
  NrChdir = 80;
  NrReadlink = 89;
  NrGetdents64 = 217;
  NrClockGettime = 228;
  NrClockNanosleep = 230;
  NrExitGroup = 231;
  NrOpenat = 257;
  NrMkdirat = 258;
  NrUnlinkat = 263;
  NrRenameat = 264;
  NrPpoll = 271;
  NrDup3 = 292;
  NrStatx = 332;
  NrFork = 57;
  NrExecve = 59;
  NrWait4 = 61;
  NrKill = 62;
  NrUname = 63;
  NrStatfs = 137;
  NrGetpid = 39;
  NrIoctl = 16;
  NrPipe2 = 293;
  LxLargeFile = 0;   { O_LARGEFILE ist unter x86-64 Vorgabe }
{$ENDIF}
