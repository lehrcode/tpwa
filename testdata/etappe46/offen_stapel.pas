program OffenStapel;
{ Kopie zu groß für den Stack: Runtime error 202 an der Deklaration }
{$M 65520, 0, 655360}
var
  Klein: array[1..20000] of Byte;
  Gross: array[1..20000000] of Byte;

procedure Kopie(A: array of Byte);
begin
  A[0] := 1;
  WriteLn(High(A), ' ', A[0], ' ', A[High(A)])
end;

begin
  Kopie(Klein);
  Kopie(Gross)
end.
