program RoFillChar;
var
  P: PChar;
  Buf: array[0..7] of Char = 'beschri'#0;
begin
  FillChar(Buf, 3, 'x');          { eigener Puffer geht }
  WriteLn(Buf);
  P := 'Literal';
  FillChar(P^, 2, 'x')
end.
