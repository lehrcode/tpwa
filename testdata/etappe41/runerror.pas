{$R+}
{ Mit Bereichsprüfung: RunError mit einem Wert außerhalb von Byte ist 201 }
program RunErrorBereich;

var
  I: Integer;

begin
  I := 300;
  RunError(I)
end.
