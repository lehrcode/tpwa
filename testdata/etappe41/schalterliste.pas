{$O-,D-,R+}
program Schalterliste;
{ Schalterliste: ohne Optimierung, ohne Zeilen, mit Bereichsprüfung }
var
  A: array[1..3] of Byte;
  I: Integer;
begin
  {$IFOPT O-} WriteLn('O-'); {$ENDIF}
  {$IFOPT D-} WriteLn('D-'); {$ENDIF}
  {$IFOPT R+} WriteLn('R+'); {$ENDIF}
  I := 4;
  A[I] := 1;
end.
