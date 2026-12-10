{$D-}
program ZeilenAus;
(* {$D-} wie -nolines: Laufzeitfehler ohne Stelle *)
var
  N: Integer;
begin
  WriteLn('vorher');
  N := 0;
  WriteLn(10 div N);
end.
