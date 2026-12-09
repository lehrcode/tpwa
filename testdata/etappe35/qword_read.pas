program QWordRead;
var
  A, B: QWord;
  C: QWord;
begin
  ReadLn(A, B);
  WriteLn(A, ' ', B, ' ', A + B);
  {$I-}
  ReadLn(C);
  {$I+}
  WriteLn(IOResult)
end.
