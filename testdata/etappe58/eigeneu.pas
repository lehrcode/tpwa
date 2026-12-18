unit EigeneU;
{ Eine Routine des Interface heisst wie eine in Dos, das erst die
  Implementation benutzt: Die eigene geht vor (wie TP 7.0, Etappe 58). }
interface
procedure GetDate(var Y, M, D, W: Word);
function Wer: string;
implementation
uses Dos;
procedure GetDate(var Y, M, D, W: Word);
begin
  Dos.GetDate(Y, M, D, W);
  Y := 1
end;
function Wer: string;
var
  Y, M, D, W: Word;
begin
  GetDate(Y, M, D, W);
  if Y = 1 then
    Wer := 'eigene'
  else
    Wer := 'Dos'
end;
end.
