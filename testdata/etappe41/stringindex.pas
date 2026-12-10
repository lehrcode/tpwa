{$R+}
program StringIndex;
{ Bereichsprüfung: String-Index gegen die deklarierte Maximallänge,
  nicht gegen Length (wie TP) }
var
  S: string[5];
  I: Integer;
begin
  S := 'ab';
  I := 5;
  S[I] := 'x';         { hinter Length, aber innerhalb von High }
  WriteLn(Length(S), ' ', Ord(S[5]));
  I := 0;
  WriteLn(Ord(S[I]));  { Längenbyte }
  I := 6;
  S[I] := 'y';
  WriteLn('nicht erreicht');
end.
