program LongWordRead;
var
  W: LongWord;
begin
  ReadLn(W);
  WriteLn(W, ' ', W > 3000000000)
end.
