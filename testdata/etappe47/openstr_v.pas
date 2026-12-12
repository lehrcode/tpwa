program OpenStrV;
{ $V- lockert weiter nur Parameter mit eigenem Stringtyp; var S: string ist
  offen und kürzt auf die Länge des Arguments }
type
  TZwanzig = string[20];
var
  K: string[10];

procedure Offen(var S: string);
begin
  S := '0123456789ABCDEF'
end;

procedure Fest(var S: TZwanzig);
begin
  S := '0123456789ABCDEF'
end;

begin
  {$V-}
  Offen(K);
  WriteLn(K, ' ', Length(K));
  Fest(K);
  WriteLn(K, ' ', Length(K));
  {$V+}
  Offen(K);
  WriteLn(K, ' ', Length(K));
  {$IFOPT P+}
  WriteLn('P+')
  {$ENDIF}
end.
