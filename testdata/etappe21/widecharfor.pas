{ Etappe 21: for ... in mit WideChar-Laufvariable in einer Funktion ohne
  Ein- und Ausgabe. Der Index des Strings geht als Adresse an UTF8Next;
  bis Etappe 20 fiel nicht auf, dass er dafuer im Speicher liegen muss. }
program WideCharFor;

function Zeichen(const S: string): Integer;
var
  C: WideChar;
begin
  Result := 0;
  for C in S do
    Inc(Result)
end;

begin
  WriteLn(Zeichen('Größe'), ' ', Length('Größe'))
end.
