{ Etappe 32: Ist heapmin nicht zu bekommen, endet das Programm vor der
  ersten Anweisung mit Runtime error 203 (ohne Stelle, Exit-Code 203).
  High(Cardinal) passt unter keinem Ziel: unter wasip1 nicht unter HeapTop,
  unter win32 nicht in den Adressraum. }
program ZuViel;
{$M 1048576,$FFFFFFFF,$FFFFFFFF}
begin
  WriteLn('nie erreicht')
end.
