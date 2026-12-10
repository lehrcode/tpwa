{$R+}
program Parameter;
{ Bereichsprüfung: Wertparameter }
var
  I: Integer;

procedure Zeige(C: Char; P: ShortInt);
begin
  WriteLn(C, ' ', P);
end;

begin
  I := 65;
  Zeige(Chr(I), -128);
  I := 127;
  Zeige('a', I);
  Zeige('b', I + 1);
  WriteLn('nicht erreicht');
end.
