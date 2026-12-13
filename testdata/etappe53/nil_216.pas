program Nil216;
{ Q^ + 1 mit Q = nil }
type TBuf = array[0..9] of Char;
var Q: ^TBuf; P: PChar;
begin
  Q := nil;
  P := Q^ + 1;
  WriteLn('nicht hier')
end.
