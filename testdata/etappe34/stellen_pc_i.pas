program StellenPcI;
{ Etappe 34: Fehler beim Kopieren (Move) aus ungültigem Speicher }
type
  PLongInt = ^LongInt;
var
  Buf: array[1..16] of Byte;
  I: LongInt;
begin
  for I := 1 to 16 do
    Buf[I] := I;
  WriteLn(Buf[16]);
  Move(PLongInt(Ptr(0, $7FFFFFF0))^, Buf, 16);
  WriteLn(Buf[1])
end.
