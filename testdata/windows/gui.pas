program Gui;
{$APPTYPE GUI}
{ Nur Windows (Etappe 25): Ein GUI-Programm hat kein Input/Output (WriteLn
  ergibt E/A-Fehler 105, ReadLn 104), Dateien gehen. Ergebnis als
  Exit-Code: 105 + 104, wenn alles stimmt. }
var
  F: Text;
  S: string;
  W, R: Integer;
begin
  {$I-}
  WriteLn('nicht sichtbar');
  W := IOResult;
  ReadLn(S);
  R := IOResult;
  Assign(F, 'gui.txt');
  Rewrite(F);
  WriteLn(F, 'aus der GUI');
  Close(F);
  Reset(F);
  ReadLn(F, S);
  Close(F);
  if (IOResult = 0) and (S = 'aus der GUI') then
    Halt(W + R)
  else
    Halt(1)
end.
