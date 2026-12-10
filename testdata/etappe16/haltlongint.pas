{ Halt nimmt ein LongInt; ein Int64 wird ohne Bereichsprüfung gekürzt }
program HaltLongInt;

var
  G: Int64;

begin
  G := 4294967298;
  Halt(G)
end.
