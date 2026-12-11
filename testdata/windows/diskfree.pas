{ DiskFree und DiskSize wie in TP: Laufwerk 0 = aktuelles, 1 = A, 2 = B,
  3 = C …; ein ungueltiges Laufwerk ergibt -1. Ergebnis Int64.
  Das Testverzeichnis liegt nicht immer auf einem Laufwerk (aus WSL:
  \\wsl.localhost\...), deshalb der Vergleich auf dem Systemlaufwerk. }
program DiskFreeTest;

uses Dos;

var
  Frei, Groesse: Int64;
  S: string;
  D: Byte;

begin
  Frei := DiskFree(0);
  Groesse := DiskSize(0);
  WriteLn('Groesse > 0: ', Groesse > 0);
  WriteLn('0 <= Frei <= Groesse: ', (Frei >= 0) and (Frei <= Groesse));
  ChDir(GetEnv('SystemDrive') + '\');
  Groesse := DiskSize(0);
  GetDir(0, S);
  D := Ord(UpCase(S[1])) - Ord('A') + 1;
  WriteLn('aktuelles Laufwerk wie 0: ', DiskSize(D) = Groesse);
  WriteLn('Laufwerk 27: ', DiskFree(27), ' ', DiskSize(27));
  WriteLn('Laufwerk 255: ', DiskFree(255), ' ', DiskSize(255));
  WriteLn('SizeOf: ', SizeOf(DiskFree(0)), ' ', SizeOf(DiskSize(0)))
end.
