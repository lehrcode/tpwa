{ Teil von system.pas (Linux, Etappe 55), im Interface: Grundfunktionen der
  WASI-Schicht, die auch die Unit Crt braucht (rtl/linux/wasi.inc). }
function _FdRead(Fd: LongInt; Iovs, IovsLen, NRead: Cardinal): LongInt;
function _FdFdstatSetFlags(Fd, Flags: LongInt): LongInt;
