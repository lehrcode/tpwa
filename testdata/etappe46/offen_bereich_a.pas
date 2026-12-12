{$R+}
program OffenBereichA;
{ Index High + 1 mit Bereichsprüfung: Runtime error 201 }
var
  Feld: array[1..4] of LongInt;

procedure Setze(var A: array of LongInt; I: LongInt);
begin
  A[I] := I;
  WriteLn('gesetzt: ', I)
end;

begin
  Setze(Feld, 0);
  Setze(Feld, 3);
  Setze(Feld, 4)
end.
