{ Etappe 20: Das Modul "gojs" ist ein normaler Import wie jedes andere
  (Modul und Funktion stellt der Test-Harness bereit). }
program GojsImport;
function X: LongInt; external 'gojs' name 'x';
begin
  WriteLn(X)
end.
