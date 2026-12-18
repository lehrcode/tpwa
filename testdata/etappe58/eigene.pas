program Eigene;
{ Siehe eigeneu.pas; im Programm gilt wie immer die zuletzt genannte Unit. }
uses Dos, EigeneU;
var
  Y, M, D, W: Word;
begin
  WriteLn(Wer);
  GetDate(Y, M, D, W);
  WriteLn(Y);
  Dos.GetDate(Y, M, D, W);
  WriteLn(Y > 1)
end.
