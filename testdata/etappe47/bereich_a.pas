{$R+}
program BereichA;
{ Index über der Maximallänge des Arguments: Runtime error 201 }
var
  S: string[5];
  T: string[200];

procedure Setze(var S: string; I: LongInt);
begin
  S[I] := 'x';
  WriteLn(I, ' ok')
end;

begin
  Setze(T, 200);
  Setze(S, 0);
  Setze(S, 5);
  Setze(S, 6)
end.
