program IfOpt;
{ Vorgaben der Schalter in IFOPT (O prüft compiler/etappe41_test.go); X- bleibt ohne Wirkung }
{$X-}
function Eins: Integer;
begin
  Eins := 1;
end;

begin
  {$IFOPT D+} WriteLn('D+'); {$ELSE} WriteLn('D-'); {$ENDIF}
  {$IFOPT R-} WriteLn('R-'); {$ELSE} WriteLn('R+'); {$ENDIF}
  {$IFOPT X-} WriteLn('X-'); {$ELSE} WriteLn('X+'); {$ENDIF}
  Eins;                 { Funktion als Anweisung trotz X- }
  WriteLn('fertig');
end.
