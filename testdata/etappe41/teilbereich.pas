{$R+}
program Teilbereich;
{ Bereichsprüfung: Teilbereich in einem Record-Feld }
type
  TNote = 1..6;
  TSchueler = record
    Name: string[10];
    Note: TNote;
  end;
var
  S: TSchueler;
  I: Integer;
begin
  S.Name := 'Anna';
  for I := 1 to 6 do S.Note := I;
  WriteLn(S.Name, ' ', S.Note);
  I := 0;
  S.Note := I;
  WriteLn('nicht erreicht');
end.
