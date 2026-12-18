{ Teil von system.pas (Linux, Etappe 55), im Interface: Grundfunktionen der
  WASI-Schicht, die auch die Unit Crt braucht (rtl/linux/wasi.inc), und
  envp des Kernels fuer Exec der Unit Dos und der Raw-Mode des Terminals
  fuer Crt (Etappe 56). }
function _FdRead(Fd: LongInt; Iovs, IovsLen, NRead: Cardinal): LongInt;
function _FdFdstatSetFlags(Fd, Flags: LongInt): LongInt;
function _LxEnviron: Cardinal;
{ stdin in den Raw-Mode (Tasten ohne Enter und ohne Echo, Strg+C bleibt
  SIGINT); False, wenn stdin kein Terminal ist. Lesen von stdin ueber Input,
  Exec, Programmende und SIGINT stellen den alten Zustand wieder her. }
function _LxTermRaw: Boolean;
procedure _LxTermRestore;
{ Abstand der Ortszeit von UTC in Minuten zum Zeitpunkt UnixSec (Sekunden
  seit 1970, UTC); Zone aus UTC_OFFSET_MIN, TZ oder /etc/localtime
  (rtl/linux/tz.inc, Etappe 56) }
function _TzOffsetAt(UnixSec: Int64): LongInt;
