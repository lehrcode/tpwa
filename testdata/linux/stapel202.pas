program Stapel202;
(* Ohne {$M} bleibt es bei 1 MB Stapel: Runtime error 202. *)
function Tief(N: LongInt): LongInt;
var
  Puffer: array[0..1023] of Byte;
begin
  Puffer[N and 1023] := N and $FF;
  if N = 0 then
    Tief := 0
  else
    Tief := Tief(N - 1) + Puffer[N and 1023]
end;

begin
  WriteLn(Tief(24000))
end.
