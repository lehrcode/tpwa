{ Nummern der Systemaufrufe von Linux je ABI (Etappen 55 bis 57), fuer
  rtl/linux/wasi.inc (System), dos.inc (Dos) und Crt; eingebunden mit $I
  in einen const-Abschnitt. Unter i386 stehen unter den Namen die
  Varianten mit 64-Bit-Dateiversaetzen (_llseek, ftruncate64, statfs64,
  mmap2 mit Versatz in Seiten) und die Uhr mit 64-Bit-Sekunden
  (clock_gettime64, Rueckfall auf clock_gettime). }
{$IFDEF CPU64}
  { Linux x86-64 }
  NrRead = 0;
  NrWrite = 1;
  NrClose = 3;
  NrLseek = 8;
  NrLlseek = 8;       { lseek mit 64-Bit-Versatz }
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
  NrClockGettime64 = 228;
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
{$IFDEF CPUX86}
  { Linux i386 (Etappe 57) }
  NrRead = 3;
  NrWrite = 4;
  NrClose = 6;
  NrLseek = 19;       { 32-Bit-Versatz, nur fuer kleine Dateien }
  NrLlseek = 140;     { _llseek(fd, hoch, niedrig, @Ergebnis, whence) }
  NrMmap = 192;       { mmap2 }
  NrMprotect = 125;
  NrRtSigaction = 174;
  NrReadv = 145;
  NrFcntl = 55;
  NrFtruncate = 194;  { ftruncate64(fd, niedrig, hoch) }
  NrGetcwd = 183;
  NrChdir = 12;
  NrReadlink = 85;
  NrGetdents64 = 220;
  NrClockGettime = 265;
  NrClockGettime64 = 403;   { ab Kernel 5.1 }
  NrClockNanosleep = 267;
  NrExitGroup = 252;
  NrOpenat = 295;
  NrMkdirat = 296;
  NrUnlinkat = 301;
  NrRenameat = 302;
  NrPpoll = 309;
  NrDup3 = 330;
  NrStatx = 383;
  NrFork = 2;
  NrExecve = 11;
  NrWait4 = 114;
  NrKill = 37;
  NrUname = 122;
  NrStatfs = 268;     { statfs64(pfad, 84, @Puffer) }
  NrGetpid = 20;
  NrIoctl = 54;
  NrPipe2 = 331;
  LxLargeFile = $8000;   { O_LARGEFILE }
{$ENDIF}
