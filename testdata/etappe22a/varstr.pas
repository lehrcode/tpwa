program VarStr;
{ Etappe 22a: Mit $V- nimmt ein var-Parameter vom Typ String jede
  String-Variable, gleich welcher Maximallänge. }
type
  Str10 = string[10];
var
  Kurz: Str10;
  Lang: string;

procedure Setze(var S: string; const Wert: string);
begin
  S := Wert
end;

procedure Kuerze(var S: Str10);
begin
  S := Copy(S, 1, 3)
end;

begin
  {$V-}
  Setze(Kurz, 'abc');
  WriteLn(Kurz, ' ', Length(Kurz));
  Lang := 'Turbo Pascal';
  Kuerze(Lang);
  WriteLn(Lang);
  {$V+}
  Setze(Lang, 'wieder streng');
  WriteLn(Lang)
end.
