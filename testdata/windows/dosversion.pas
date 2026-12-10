{ DosVersion liefert unter Windows die Version von Windows (Lo = Haupt-,
  Hi = Nebenversion), unabhaengig vom Manifest }
program DosVer;

uses Dos;

var
  V: Word;

begin
  V := DosVersion;
  WriteLn('Hauptversion ab 5: ', Lo(V) >= 5);
  WriteLn('Nebenversion bis 3: ', Hi(V) <= 3);
  WriteLn('nicht DOS 5.0: ', V <> 5)
end.
