{$R+}
program IncDec;
{ Bereichsprüfung: Inc und Dec auf Teilbereiche (TP-ANNAHME) }
type
  TStufe = 1..3;
var
  S: TStufe;
  F: array[1..2] of TStufe;
  B: Byte;
begin
  S := 1;
  Inc(S);
  Inc(S);
  F[2] := S;
  Dec(F[2], 2);
  WriteLn(S, ' ', F[2]);
  B := 255;
  Inc(B);               { Byte: Überlauf, nicht geprüft }
  WriteLn(B);
  Dec(F[2]);
  WriteLn('nicht erreicht');
end.
