unit Einheit;
interface
var Puffer: array[0..7] of Char;
const
  Fest: array[0..4] of Char = 'Unit'#0;
  UP: PChar = Puffer + 1;
implementation
begin
  Puffer[0] := 'a'; Puffer[1] := 'b'; Puffer[2] := 'c'; Puffer[3] := #0
end.
