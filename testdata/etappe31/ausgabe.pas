library Ausgabe;

uses
  Crt;

procedure Sag(N: LongInt);
begin
  WriteLn('Bib ', N)
end;

procedure LiesUndWarte;
var
  S: string;
begin
  ReadLn(S);
  Delay(1);
  WriteLn('Gelesen: ', S)
end;

exports
  Sag,
  LiesUndWarte;

begin
  WriteLn('Init Ausgabe')
end.
