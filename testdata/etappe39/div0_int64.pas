program Div0Int64;
{ Etappe 39: Division durch 0 mit Int64 ist Runtime error 200 an der Stelle
  (unter win32/win64 eine Ausnahme der CPU, unter wasip1 ein Trap). }
var
  A, B: Int64;

procedure Teile;
begin
  WriteLn(A div B)
end;

begin
  A := 1 shl 40;
  B := 0;
  WriteLn('vorher');
  Teile
end.
