program CommDlgGroessen;
{ Nur Windows (Etappe 61): Größen und Feldversätze der Strukturen der Unit
  CommDlg wie im Windows-SDK. commdlg.h packt unter 32 Bit auf 1 Byte
  (pshpack1.h, nicht unter _WIN64), deshalb hat PRINTDLGW unter win32 66
  statt 68 Byte. Erwartet: win32 in commdlg_groessen.out, win64 in
  commdlg_groessen.win64.out. }
uses Windows, CommDlg;

var
  O: TOpenFileNameW;
  C: TChooseColorW;
  F: TChooseFontW;
  P: TPrintDlgW;
  S: TPageSetupDlgW;
  R: TFindReplaceW;
  D: TDevNames;

procedure Zeige(const Name: string; Groesse: Cardinal);
begin
  WriteLn(Name, ': ', Groesse)
end;

begin
  Zeige('TOpenFileNameW', SizeOf(TOpenFileNameW));
  Zeige('  nMaxCustFilter', Ofs(O.nMaxCustFilter) - Ofs(O));
  Zeige('  nMaxFile', Ofs(O.nMaxFile) - Ofs(O));
  Zeige('  lpstrFileTitle', Ofs(O.lpstrFileTitle) - Ofs(O));
  Zeige('  nFileOffset', Ofs(O.nFileOffset) - Ofs(O));
  Zeige('  lpstrDefExt', Ofs(O.lpstrDefExt) - Ofs(O));
  Zeige('  lpfnHook', Ofs(O.lpfnHook) - Ofs(O));
  Zeige('  pvReserved', Ofs(O.pvReserved) - Ofs(O));
  Zeige('  FlagsEx', Ofs(O.FlagsEx) - Ofs(O));
  Zeige('TChooseColorW', SizeOf(TChooseColorW));
  Zeige('  rgbResult', Ofs(C.rgbResult) - Ofs(C));
  Zeige('  lpCustColors', Ofs(C.lpCustColors) - Ofs(C));
  Zeige('  lpTemplateName', Ofs(C.lpTemplateName) - Ofs(C));
  Zeige('TChooseFontW', SizeOf(TChooseFontW));
  Zeige('  iPointSize', Ofs(F.iPointSize) - Ofs(F));
  Zeige('  lCustData', Ofs(F.lCustData) - Ofs(F));
  Zeige('  nFontType', Ofs(F.nFontType) - Ofs(F));
  Zeige('  nSizeMin', Ofs(F.nSizeMin) - Ofs(F));
  Zeige('  nSizeMax', Ofs(F.nSizeMax) - Ofs(F));
  Zeige('TPrintDlgW', SizeOf(TPrintDlgW));
  Zeige('  Flags', Ofs(P.Flags) - Ofs(P));
  Zeige('  nFromPage', Ofs(P.nFromPage) - Ofs(P));
  Zeige('  nCopies', Ofs(P.nCopies) - Ofs(P));
  Zeige('  hInstance', Ofs(P.hInstance) - Ofs(P));
  Zeige('  lpfnSetupHook', Ofs(P.lpfnSetupHook) - Ofs(P));
  Zeige('  hSetupTemplate', Ofs(P.hSetupTemplate) - Ofs(P));
  Zeige('TPageSetupDlgW', SizeOf(TPageSetupDlgW));
  Zeige('  ptPaperSize', Ofs(S.ptPaperSize) - Ofs(S));
  Zeige('  rtMinMargin', Ofs(S.rtMinMargin) - Ofs(S));
  Zeige('  rtMargin', Ofs(S.rtMargin) - Ofs(S));
  Zeige('  hInstance', Ofs(S.hInstance) - Ofs(S));
  Zeige('  lpfnPagePaintHook', Ofs(S.lpfnPagePaintHook) - Ofs(S));
  Zeige('  hPageSetupTemplate', Ofs(S.hPageSetupTemplate) - Ofs(S));
  Zeige('TFindReplaceW', SizeOf(TFindReplaceW));
  Zeige('  Flags', Ofs(R.Flags) - Ofs(R));
  Zeige('  wFindWhatLen', Ofs(R.wFindWhatLen) - Ofs(R));
  Zeige('  lCustData', Ofs(R.lCustData) - Ofs(R));
  Zeige('  lpTemplateName', Ofs(R.lpTemplateName) - Ofs(R));
  Zeige('TDevNames', SizeOf(TDevNames));
  Zeige('  wDefault', Ofs(D.wDefault) - Ofs(D));
  Zeige('Zeigertypen', SizeOf(POpenFileNameW) + SizeOf(PChooseColorW) + SizeOf(PChooseFontW) +
    SizeOf(PPrintDlgW) + SizeOf(PPageSetupDlgW) + SizeOf(PFindReplaceW) + SizeOf(PDevNames));
  Zeige('Hook-Typen', SizeOf(TOFNHookProc) + SizeOf(TCCHookProc) + SizeOf(TCFHookProc) +
    SizeOf(TPrintHookProc) + SizeOf(TSetupHookProc) + SizeOf(TFRHookProc) + SizeOf(TPagePaintHook) +
    SizeOf(TPageSetupHook))
end.
