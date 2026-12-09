program StellenPcF;
{ Etappe 34: Fehler direkt nach der Rückkehr aus einer eigenen Routine }
var
  N: LongInt;

function Null(X: LongInt): LongInt;
begin
  Null := X - X
end;

procedure Zeige(X: LongInt);
begin
  WriteLn('X = ', X)
end;

begin
  Zeige(3);
  N := Null(5);
  N := 100 div N;
  WriteLn(N)
end.
