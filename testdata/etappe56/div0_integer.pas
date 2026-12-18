program Div0Integer;
{ Etappe 56: Division durch 0 mit Integer (unter linux64 und win64 64 Bit)
  ist Runtime error 200 an der Zeile der Division; unter linux64 meldet sie
  das Signal SIGFPE. }
var
  A, B: Integer;

function Teile(X, Y: Integer): Integer;
begin
  Teile := X div Y
end;

begin
  A := 100;
  B := 0;
  WriteLn(Teile(A, 7));
  WriteLn(Teile(A, B))
end.
