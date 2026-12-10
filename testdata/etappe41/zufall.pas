{$R+}
{ Mit Bereichsprüfung: Random mit einem QWord über High(Int64) ist 201 }
program ZufallBereich;

var
  Q: QWord;

begin
  Q := 18446744073709551615;
  WriteLn(Random(Q))
end.
