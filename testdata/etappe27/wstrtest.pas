{ Alle Routinen der Unit WideStrUtils (Etappe 27) }
program WideStrTest;

uses WideStrUtils;

var
  A: array[0..63] of WideChar;
  B: array[0..63] of WideChar;
  P: PWideChar;
  S: string;
  I: Integer;

procedure Zeige(const Name: string; P: PWideChar);
begin
  if P = nil then
    WriteLn(Name, ': nil')
  else
    WriteLn(Name, ': ', P)
end;

begin
  WriteLn(WStrLen(''), ' ', WStrLen('abc'), ' ', WStrLen('😀'), ' ', WStrLen('äöü'));
  WStrCopy(A, 'Hallo');
  WriteLn(WStrEnd(A) - A);
  P := WStrECopy(A, 'Ha');
  WriteLn(P - A, ' ', A);
  WStrCopy(A, 'abcdef');
  P := A;
  WStrMove(P + 2, P, 4);              { überlappend }
  Zeige('WStrMove', A);
  WStrLCopy(B, 'abcdef', 3);
  Zeige('WStrLCopy', B);
  WStrLCopy(B, 'abc', 0);
  WriteLn('WStrLCopy 0: ', WStrLen(B));
  WStrPCopy(A, 'aus string – Grüße 😀');
  Zeige('WStrPCopy', A);
  WriteLn(WStrLen(A));
  WStrCopy(A, 'eins');
  WStrCat(A, 'zwei');
  Zeige('WStrCat', A);
  WStrLCat(A, 'dreivier', 12);
  Zeige('WStrLCat', A);
  WStrLCat(A, 'mehr', 5);
  Zeige('WStrLCat voll', A);
  WriteLn(WStrComp('abc', 'abd') < 0, ' ', WStrComp('abc', 'abc'), ' ', WStrComp('b', 'a') > 0,
    ' ', WStrComp('ab', 'abc') < 0, ' ', WStrComp('€', 'z') > 0);
  WriteLn(WStrIComp('ABC', 'abc'), ' ', WStrIComp('a', 'B') < 0, ' ', WStrIComp('Ä', 'ä') <> 0);
  WriteLn(WStrLComp('abcX', 'abcY', 3), ' ', WStrLComp('abcX', 'abcY', 4) < 0, ' ', WStrLComp('x', 'y', 0));
  WriteLn(WStrLIComp('ABCx', 'abcy', 3), ' ', WStrLIComp('ABCx', 'abcy', 4) < 0);
  WStrCopy(A, 'Banane');
  Zeige('WStrScan', WStrScan(A, 'n'));
  Zeige('WStrScan x', WStrScan(A, 'x'));
  WriteLn('WStrScan #0: ', WStrScan(A, #0) = WStrEnd(A));
  Zeige('WStrRScan', WStrRScan(A, 'n'));
  Zeige('WStrRScan x', WStrRScan(A, 'x'));
  Zeige('WStrPos', WStrPos(A, 'na'));
  Zeige('WStrPos x', WStrPos(A, 'nx'));
  Zeige('WStrPos leer', WStrPos(A, ''));
  Zeige('WStrUpper', WStrUpper(A));
  Zeige('WStrLower', WStrLower(A));
  WStrCopy(A, 'größe €');
  Zeige('WStrUpper Umlaut', WStrUpper(A));
  S := WStrPas(A);
  WriteLn(S, ' ', Length(S));
  P := WStrNew('kopiert 😀');
  Zeige('WStrNew', P);
  WriteLn(WStrLen(P));
  WStrDispose(P);
  Zeige('WStrNew leer', WStrNew(''));
  Zeige('WStrNew nil', WStrNew(nil));
  WStrDispose(nil);
  { WStrPas schneidet nach 255 Bytes an einer Zeichengrenze ab }
  GetMem(P, 2 * 201);
  for I := 0 to 199 do
    P[I] := 'ä';
  P[200] := #0;
  S := WStrPas(P);
  WriteLn(Length(S), ' ', WStrLen(P));
  FreeMem(P, 2 * 201)
end.
