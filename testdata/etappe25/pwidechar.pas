program PWideCharTest;
{ PWideChar mit erweiterter Syntax, StringToWideChar und WideCharToString
  (Etappe 25, unter beiden Zielen). }
var
  A: array[0..19] of WideChar;
  K: array[0..3] of WideChar;
  P, Q: PWideChar;
  I: Integer;
  S: string;
begin
  P := StringToWideChar('Grüße €😀!', A, 20);
  WriteLn(P = @A[0], ' ', Ord(A[2]), ' ', Ord(A[5]), ' ', Ord(A[6]), ' ', Ord(A[7]), ' ', Ord(A[8]), ' ', Ord(A[9]));
  I := 0;
  while P[I] <> #0 do
    Inc(I);
  WriteLn('Laenge: ', I);
  S := WideCharToString(A);
  WriteLn(S, ' ', Length(S));
  Q := P + 6;
  WriteLn(Q - P, ' ', Ord(Q^), ' ', Q - A, ' ', A - Q);
  Inc(Q, 3);
  WriteLn(WideCharToString(Q), ' ', Q <> P, ' ', Q = P + 9);
  Dec(Q);
  Q[0] := 'x';
  WriteLn(WideCharToString(P));
  { zu kleines Ziel: abgeschnitten, Surrogatpaar nicht halb }
  StringToWideChar('ab😀', K, 4);
  WriteLn(WideCharToString(K), ' ', Ord(K[2]));
  StringToWideChar('abc', K, 0);
  { einzelne Surrogate werden U+FFFD }
  K[0] := WideChar($D800);
  K[1] := 'z';
  K[2] := #0;
  WriteLn(WideCharToString(K));
  P := nil;
  WriteLn(WideCharToString(P) = '', ' ', P = nil)
end.
