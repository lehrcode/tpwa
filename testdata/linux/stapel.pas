program Stapel;
(* Der Stapel kommt unter linux64 aus {$M}, nicht aus ulimit -s:
  24 MB Rekursion gehen über die üblichen 8 MB hinaus. *)
{$M 33554432}
const
  Tiefe = 24000;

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
  WriteLn(Tief(Tiefe))
end.
