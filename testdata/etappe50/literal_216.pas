program Literal216;
{ Literale bleiben auch ueber einen Pointer schreibgeschuetzt }
var
  P: Pointer;
  C: PChar;
begin
  C := 'abc';
  P := C;
  WriteLn(Char(P^));
  Char(P^) := 'x'
end.
