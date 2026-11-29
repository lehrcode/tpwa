{ Etappe 20: Nur das Symbol WASIP1 ist definiert; WASI und GOJS gibt es nicht mehr. }
program Zielsymbol;
begin
  {$IFDEF WASIP1} WriteLn('WASIP1'); {$ENDIF}
  {$IFDEF WASI} WriteLn('WASI'); {$ENDIF}
  {$IFDEF GOJS} WriteLn('GOJS'); {$ENDIF}
  WriteLn('TPWA')
end.
