{ Alle Routinen der Unit Strings }
program StrTest;

uses Strings;

var
  A: array[0..63] of Char;
  B: array[0..63] of Char;
  P: PChar;
  S: string;
  I: Integer;

procedure Zeige(const Name: string; P: PChar);
begin
  if P = nil then
    WriteLn(Name, ': nil')
  else
    WriteLn(Name, ': ', P)
end;

begin
  WriteLn(StrLen(''), ' ', StrLen('abc'));
  StrCopy(A, 'Hallo');
  WriteLn(StrEnd(A) - A);
  P := StrECopy(A, 'Ha');
  WriteLn(P - A, ' ', A);
  StrCopy(A, 'abcdef');
  P := A;
  StrMove(P + 2, P, 4);              { überlappend }
  Zeige('StrMove', A);
  StrLCopy(B, 'abcdef', 3);
  Zeige('StrLCopy', B);
  StrLCopy(B, 'abc', 0);
  WriteLn('StrLCopy 0: ', StrLen(B));
  StrPCopy(A, 'aus string');
  Zeige('StrPCopy', A);
  StrCopy(A, 'eins');
  StrCat(A, 'zwei');
  Zeige('StrCat', A);
  StrLCat(A, 'dreivier', 12);
  Zeige('StrLCat', A);
  StrLCat(A, 'mehr', 5);
  Zeige('StrLCat voll', A);
  WriteLn(StrComp('abc', 'abd') < 0, ' ', StrComp('abc', 'abc'), ' ', StrComp('b', 'a') > 0,
    ' ', StrComp('ab', 'abc') < 0);
  WriteLn(StrIComp('ABC', 'abc'), ' ', StrIComp('a', 'B') < 0);
  WriteLn(StrLComp('abcX', 'abcY', 3), ' ', StrLComp('abcX', 'abcY', 4) < 0, ' ', StrLComp('x', 'y', 0));
  WriteLn(StrLIComp('ABCx', 'abcy', 3), ' ', StrLIComp('ABCx', 'abcy', 4) < 0);
  StrCopy(A, 'Banane');
  Zeige('StrScan', StrScan(A, 'n'));
  Zeige('StrScan x', StrScan(A, 'x'));
  WriteLn('StrScan #0: ', StrScan(A, #0) = StrEnd(A));
  Zeige('StrRScan', StrRScan(A, 'n'));
  Zeige('StrRScan x', StrRScan(A, 'x'));
  Zeige('StrPos', StrPos(A, 'na'));
  Zeige('StrPos x', StrPos(A, 'nx'));
  Zeige('StrPos leer', StrPos(A, ''));
  Zeige('StrUpper', StrUpper(A));
  Zeige('StrLower', StrLower(A));
  S := StrPas(A);
  WriteLn(S, ' ', Length(S));
  P := StrNew('kopiert');
  Zeige('StrNew', P);
  StrDispose(P);
  Zeige('StrNew leer', StrNew(''));
  Zeige('StrNew nil', StrNew(nil));
  StrDispose(nil);
  { StrPas schneidet nach 255 Bytes ab }
  GetMem(P, 301);
  for I := 0 to 299 do
    P[I] := 'x';
  P[300] := #0;
  S := StrPas(P);
  WriteLn(Length(S), ' ', StrLen(P));
  FreeMem(P, 301)
end.
