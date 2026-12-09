program GuiFehler;
{$APPTYPE GUI}
{ Nur Windows (Etappe 26): Laufzeitfehler im GUI-Programm. Die Meldung kaeme
  in einer MessageBoxW; die Harness unterdrueckt sie mit TPWA_NOMSGBOX=1,
  geprueft wird der Exit-Code. }
var
  N: Integer;
begin
  N := 0;
  N := 7 div N
end.
