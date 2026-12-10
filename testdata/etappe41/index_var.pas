{$R+}
program IndexVar;
{ Bereichsprüfung: Index eines var-Parameters }
type
  TFeld = array[1..5] of Integer;
var
  A: TFeld;
  I: Integer;

procedure Fuelle(var F: TFeld; K: Integer);
begin
  F[K] := K * 10;
end;

begin
  for I := 1 to 5 do Fuelle(A, I);
  WriteLn(A[1], ' ', A[5]);
  Fuelle(A, 6);
  WriteLn('nicht erreicht');
end.
