{$R+}
program Lesen;
{ Bereichsprüfung: Read in einen Teilbereich }
var
  M: 1..12;
  C: 'a'..'z';
begin
  ReadLn(M);
  WriteLn('Monat ', M);
  ReadLn(C);
  WriteLn('Zeichen ', C);
  Read(M);
  WriteLn('nicht erreicht');
end.
