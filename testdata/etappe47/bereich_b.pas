{$R+}
program BereichB;
{ konstanter Index }
var
  S: string[5];
  T: string;

procedure Setze(var S: string);
begin
  S[0] := #7;
  S[7] := 'x';
  WriteLn('ok')
end;

begin
  Setze(T);
  Setze(S)
end.
