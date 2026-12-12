program OffenFehler;
{ Laufzeitfehler in einer Routine mit Kopie nennt die richtige Zeile }
var
  Feld: array[1..3000] of LongInt;

function Teile(A: array of LongInt; N: LongInt): LongInt;
var
  S: LongInt;
begin
  S := A[0];
  S := S div N;
  Teile := S + A[High(A)]
end;

begin
  Feld[1] := 100;
  Feld[3000] := 5;
  WriteLn(Teile(Feld, 10));
  WriteLn(Teile(Feld, 0))
end.
