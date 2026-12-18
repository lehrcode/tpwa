program Mod0LongInt;
{ Etappe 56: mod 0 mit LongInt ist Runtime error 200. }
var
  A, B: LongInt;

procedure Rest;
begin
  WriteLn(A mod B)
end;

begin
  A := 12345;
  B := 0;
  Rest
end.
