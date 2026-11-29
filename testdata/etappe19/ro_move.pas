program RoMove;
var
  P: PChar;
  S: string;
begin
  P := 'Literal';
  S := 'neu';
  Move(S[1], P^, 0);              { Länge 0 geht }
  WriteLn('Länge 0 ok');
  Move(S[1], P^, 3)
end.
