program RoKonst;
const
  K: PChar = 'Konstante';
var
  P: PChar;
begin
  P := K + 2;
  WriteLn(P);
  P[1] := 'X'
end.
