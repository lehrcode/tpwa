{ PChar und erweiterte Syntax (TP 7) }
program PCharTest;

uses Strings;

const
  Gruss: PChar = 'Hallo';
  Welt = 'Welt';

var
  P, Q: PChar;
  Buf: array[0..15] of Char;
  Lang: PChar;
  I: Integer;
  C: Char;

procedure Zeige(S: PChar);
begin
  WriteLn('[', S, ']')
end;

begin
  P := 'abc';
  WriteLn(P, ' ', P[1], ' ', StrLen(P));
  Zeige(Gruss);
  Zeige(Welt);
  Zeige('x');
  Zeige('');
  Zeige(#65#66);
  Zeige(#$20AC);                { WideChar als UTF-8 }
  WriteLn(StrLen(#$20AC));
  P := 'ab' + 'cd';
  WriteLn(P);
  { null-basiertes Char-Array als Puffer }
  StrCopy(Buf, 'Puffer');
  Buf[0] := 'p';
  WriteLn(Buf, ' ', StrLen(Buf));
  P := Buf;
  P[1] := 'U';
  WriteLn(Buf);
  { Zeigerarithmetik }
  Q := P + 3;
  WriteLn(Q, ' ', Q - P, ' ', Q^, ' ', Q[1]);
  Q := 2 + P;
  WriteLn(Q[0]);
  Q := P + 3;
  Q := Q - 1;
  WriteLn(Q);
  Inc(Q);
  Inc(Q, 2);
  WriteLn(Q);
  Dec(Q, 3);
  WriteLn(Q);
  WriteLn(P = Buf, ' ', Q <> P, ' ', P <> nil);
  { Write mit Breite, nil }
  WriteLn('<', Gruss:8, '><', Buf:3, '>');
  P := nil;
  WriteLn('<', P, '>');
  { Text über 255 Bytes auf dem Heap }
  GetMem(Lang, 1001);
  Lang[0] := #0;
  for I := 1 to 100 do
    StrCat(Lang, '0123456789');
  WriteLn(StrLen(Lang), ' ', Lang[999], ' ', StrEnd(Lang) - Lang);
  C := Lang[500];
  WriteLn(C);
  FreeMem(Lang, 1001)
end.
