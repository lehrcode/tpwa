program Feldzeiger;
{$T+}
{ @ auf ein Array ist ein Zeiger auf das Array, nicht auf Char }
var B: array[0..9] of Char; P: PChar;
begin
  P := B;
  P := @B[0];
  P := @B;
end.
