program Beide;
{ uses Dos, WinDos: WinDos verdeckt die gleichnamigen Bezeichner von Dos;
  qualifiziert geht beides, DosError gibt es zweimal unabhaengig. }
uses Dos, WinDos, Strings;
var
  S: Dos.SearchRec;
  T: TSearchRec;
  DT: Dos.DateTime;
  WT: TDateTime;
  P: LongInt;
begin
  Dos.FindFirst('fehlt\*.*', Dos.AnyFile, S);
  WriteLn('Dos.DosError ', Dos.DosError, ', WinDos.DosError ', WinDos.DosError, ', DosError ', DosError);
  FindFirst('*.gibts', faAnyFile, T);
  WriteLn('Dos.DosError ', Dos.DosError, ', WinDos.DosError ', WinDos.DosError);
  Dos.DosError := 0;
  WriteLn('Dos.DosError ', Dos.DosError, ', WinDos.DosError ', WinDos.DosError);
  DT.Year := 1999; DT.Month := 12; DT.Day := 31; DT.Hour := 12; DT.Min := 30; DT.Sec := 10;
  Dos.PackTime(DT, P);
  UnpackTime(P, WT);
  WriteLn(WT.Year, ' ', WT.Month, ' ', WT.Day, ' ', WT.Hour, ' ', WT.Min, ' ', WT.Sec);
  WriteLn(Dos.ReadOnly = faReadOnly, ' ', Dos.AnyFile = faAnyFile, ' ', Dos.fmInput = WinDos.fmInput);
  WriteLn(SizeOf(Dos.SearchRec) = SizeOf(TSearchRec), ' ', SizeOf(DT) = SizeOf(WT))
end.
