{ Etappe 30: Ressourcen-Direktiven. Unter wasip1 ohne Wirkung (die Dateien
  werden nicht gelesen), unter win32 landen sie in der .exe. }
program OhneWirkung;

{$R test.res}
{$RESOURCE test2}
{$ICON test}
{$MANIFEST test}
{$IFDEF WASIP1}
{$R gibt-es-nicht.res}
{$ENDIF}

{$R+}
{$IFOPT R+}
const Bereich = 'an';
{$ELSE}
const Bereich = 'aus';
{$ENDIF}

begin
  WriteLn('Bereichspruefung: ', Bereich)
end.
