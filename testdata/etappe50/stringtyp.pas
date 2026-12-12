program StringTyp;
{ string als Typname in Ausdruecken (TP 7.0) }
const
  N = SizeOf(string);
var
  P: ^string;
  S: string;
  A: array[0..255] of Char;
begin
  WriteLn(N, ' ', SizeOf(string), ' ', Low(string), ' ', High(string));
  S := 'abc';
  WriteLn(string(S)[2], Length(string(S)));
  Move(S, A, 4);
  WriteLn(string(A));
  P := @string(A);
  string(A) := 'xy';
  WriteLn(P^, ' ', Ord(A[0]))
end.
