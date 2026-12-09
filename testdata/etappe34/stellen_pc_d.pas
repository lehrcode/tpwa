program StellenPcD;
{ Etappe 34: Stapelüberlauf durch Rekursion mit vielen Argumenten; 202
  meldet die Deklaration der Routine (docs/abweichungen.md) }
{$M 65536}

function Tief(A, B, C, D, E, F, G, H: LongInt): LongInt;
var
  Puffer: array[1..64] of Byte;
begin
  Puffer[A mod 64 + 1] := B mod 256;
  if A = 0 then
    Tief := B + Puffer[1]
  else
    Tief := Tief(A - 1, B + 1, C, D, E, F, G, H) + 1
end;

begin
  WriteLn(Tief(10, 0, 0, 0, 0, 0, 0, 0));
  WriteLn(Tief(10000000, 0, 0, 0, 0, 0, 0, 0))
end.
