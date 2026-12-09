program ZeigerLongInt;
{ Nur win64 (Etappe 38): Eine LongInt-Variable laesst sich nicht in einen
  Zeiger umwandeln (4 statt 8 Byte); Konstanten schon (Pointer($12345678)
  in windows/rueckruf_neun.pas). }
var
  L: LongInt;
  P: Pointer;
begin
  L := 1;
  P := Pointer(L)
end.
