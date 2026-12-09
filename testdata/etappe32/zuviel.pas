{ Etappe 32: Ist heapmin nicht zu bekommen, endet das Programm vor der
  ersten Anweisung mit Runtime error 203 (ohne Stelle, Exit-Code 203).
  High(Cardinal) passt unter keinem Ziel: unter wasip1 nicht unter HeapTop,
  unter win32 und win64 nicht in den Adressraum. }
program ZuViel;
{$IFDEF CPU64}
{$M 1048576,$FFFFFFFFFFFFFFFF,$FFFFFFFFFFFFFFFF}
{$ELSE}
{$M 1048576,$FFFFFFFF,$FFFFFFFF}
{$ENDIF}
begin
  WriteLn('nie erreicht')
end.
