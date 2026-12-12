program Literal216;
var
  P: PChar;
begin
  P := 'abc';
  WriteLn((P + 1)^, (P + 1)[1]);
  (P + 1)^ := 'X'
end.
