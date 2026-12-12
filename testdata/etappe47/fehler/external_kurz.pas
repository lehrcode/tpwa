program T;
var
  K: string[5];

procedure P(var S: string); external 'm' name 'p';

begin
  P(K)
end.
