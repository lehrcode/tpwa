{ Exec startet ein Programm und wartet auf sein Ende; DosExitCode liefert
  alle 32 Bit des Exit-Codes. Das Kind ist dieses Programm selbst
  (ParamStr(0)), aufgerufen mit "kind N": Es schreibt eine Zeile in
  dieselbe Ausgabe und endet mit Halt(N). }
program ExecTest;

uses Dos;

var
  N, Code: LongInt;
  F: Text;

procedure Starte(const CmdLine: string);
begin
  SwapVectors;
  Exec(ParamStr(0), CmdLine);
  SwapVectors;
  WriteLn('DosError ', DosError, ', DosExitCode ', DosExitCode)
end;

begin
  if ParamStr(1) = 'kind' then
  begin
    Val(ParamStr(2), N, Code);
    WriteLn('Kind: ', ParamCount, ' Argumente, Halt(', N, ')');
    Halt(N)
  end;
  WriteLn('vorher: DosExitCode ', DosExitCode);
  Starte('kind 0');
  Starte('kind 3');
  Starte('kind 70000');
  Starte('kind -2');
  Starte('  kind   "5"');

  Exec('gibtesnicht.exe', '');
  WriteLn('fehlt: DosError ', DosError, ', DosExitCode ', DosExitCode);
  Exec('nichtda\x.exe', '');
  WriteLn('Pfad fehlt: DosError ', DosError);
  Assign(F, 'kein.exe');
  Rewrite(F);
  WriteLn(F, 'kein Programm');
  Close(F);
  Exec('kein.exe', '');
  WriteLn('kein Programm: DosError ', DosError)
end.
