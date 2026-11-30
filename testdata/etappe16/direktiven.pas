{ Versionssymbol (VER50 seit Etappe 16, VER60 seit Etappe 22a), Schalter A
  aus TP 5.0 }
program Direktiven;
begin
  {$IFDEF VER60} WriteLn('VER60'); {$ENDIF}
  {$IFDEF VER50} WriteLn('VER50'); {$ENDIF}
  {$IFDEF VER40} WriteLn('VER40'); {$ENDIF}
  {$IFOPT A+} WriteLn('A+'); {$ENDIF}
  {$A-}
  {$IFOPT A-} WriteLn('A-'); {$ENDIF}
  {$A+}
  {$IFOPT A+} WriteLn('wieder A+'); {$ENDIF}
end.
