{$R+}
{ Mit Bereichsprüfung: Halt mit einem Int64 außerhalb von LongInt ist 201 }
program HaltBereich;

var
  G: Int64;

begin
  G := 4294967298;
  Halt(G)
end.
