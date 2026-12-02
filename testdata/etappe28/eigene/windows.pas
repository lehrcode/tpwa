unit Windows;
{ Eigene Unit Windows im Programmverzeichnis: verdeckt unter win32 die
  eingebaute und geht auch unter wasip1 (Etappe 28). }
interface
function Plattform(): string;
implementation
function Plattform(): string;
begin
  Plattform := 'eigene Unit Windows'
end;
end.
