program Namen;
{ Etappe 59: ein Dateiname mit 255 Byte (die Grenze unter Linux) laesst
  sich mit Assign anlegen und loeschen; Dos.FindFirst und WinDos.FindFirst
  liefern ihn vollstaendig, FExpand und GetFAttr kommen damit zurecht. }
uses Dos, WinDos, Strings;
var
  S: string;
  F: Text;
  D: SearchRec;
  R: TSearchRec;
  B: array[0..fsPathName] of Char;
  A: Word;
  E: Integer;
begin
  FillChar(S, SizeOf(S), 'n');
  S[0] := #255;
  S[1] := '_';
  Assign(F, S);
  Rewrite(F);
  WriteLn(F, 'lang');
  Close(F);
  Dos.FindFirst('_*', AnyFile, D);
  WriteLn('Dos.FindFirst: ', Dos.DosError, ' ', Length(D.Name), ' ', D.Name = S, ' ', D.Size);
  Dos.FindNext(D);
  WriteLn('Dos.FindNext: ', Dos.DosError);
  WinDos.FindFirst('_*', faAnyFile, R);
  WriteLn('WinDos.FindFirst: ', WinDos.DosError, ' ', StrLen(R.Name), ' ', StrPas(R.Name) = S);
  StrPCopy(B, S);
  WinDos.FindFirst(B, faAnyFile, R);
  WriteLn('WinDos.FindFirst (Name): ', WinDos.DosError, ' ', StrLen(R.Name));
  GetFAttr(F, A);
  WriteLn('GetFAttr: ', WinDos.DosError, ' ', A);
  Dos.DosError := 0;
  WriteLn('FExpand (zu lang): [', FExpand(S), '] ', Dos.DosError);
  FileExpand(B, B);
  WriteLn('FileExpand: ', StrPas(StrEnd(B) - 255) = S);
  {$I-}
  Reset(F);
  ReadLn(F, S);
  Close(F);
  E := IOResult;
  WriteLn('Reset: ', E, ' ', S);
  Erase(F);
  E := IOResult;
  WriteLn('Erase: ', E);
  {$I+}
  Dos.FindFirst('_*', AnyFile, D);
  WriteLn('weg: ', Dos.DosError)
end.
