program Groesse;
{ WinDos: Konstanten und Groessen (TP 7.0: TSearchRec 43 Byte mit Name
  array[0..12], fsPathName 79 usw.; in TPWA seit Etappe 59 4095 bzw. 765,
  docs/abweichungen.md). }
uses WinDos;
var
  S: TSearchRec;
begin
  WriteLn(fmClosed, ' ', fmInput, ' ', fmOutput, ' ', fmInOut);
  WriteLn(faReadOnly, ' ', faHidden, ' ', faSysFile, ' ', faVolumeID, ' ', faDirectory, ' ', faArchive, ' ', faAnyFile);
  WriteLn(fsPathName, ' ', fsDirectory, ' ', fsFileName, ' ', fsExtension);
  WriteLn(fcExtension, ' ', fcFileName, ' ', fcDirectory, ' ', fcWildcards);
  WriteLn(SizeOf(TSearchRec), ' ', SizeOf(S.Fill), ' ', SizeOf(S.Name), ' ', SizeOf(TDateTime));
  WriteLn(DosError, ' ', DosVersion > 0)
end.
