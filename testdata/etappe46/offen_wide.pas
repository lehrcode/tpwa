program OffenWide;
{ Zeichenkettenkonstanten an array of WideChar (eigene Erweiterung) }
const
  Wort = 'Größe';
  Zeichen = 'ä';
  Lang = 'äöü-0123456789äöü-0123456789äöü-0123456789äöü-0123456789äöü-0123456789' +
    'äöü-0123456789äöü-0123456789äöü-0123456789äöü-0123456789äöü-0123456789' +
    'äöü-0123456789äöü-0123456789äöü-0123456789äöü-0123456789äöü-0123456789' +
    'äöü-0123456789äöü-0123456789äöü-0123456789äöü-0123456789äöü-0123456789';

procedure Zeige(const A: array of WideChar);
var
  I: LongInt;
begin
  Write(High(A) + 1, ':');
  for I := 0 to High(A) do
    if I < 8 then
      Write(' ', Ord(A[I]));
  WriteLn(' Ende ', Ord(A[High(A)]))
end;

procedure Wert(A: array of WideChar);
begin
  A[0] := 'X';
  Zeige(A)
end;

procedure Schleife(A: array of WideChar);
var
  W: WideChar;
begin
  for W in A do
    Write(W, '|');
  WriteLn
end;

var
  F: array[1..4] of WideChar;
  W: WideChar;
begin
  Zeige('Größe');
  Zeige('ä');
  Zeige('A');
  Zeige('€');
  Zeige('');
  Zeige(#228);
  Zeige(#$20AC);
  Zeige('a😀b');
  Zeige('😀');
  Zeige(Wort);
  Zeige(Zeichen);
  Zeige(Lang);
  Wert('Größe');
  Wert('ä');
  Wert('');
  Wert(#$20AC);
  Wert('😀');
  Wert(Lang);
  Schleife(Wort);
  F[1] := 'd'; F[2] := 'e'; F[3] := 'f'; F[4] := 'ß';
  Zeige(F);
  Wert(F);
  Schleife(F);
  W := 'é';
  Zeige(W);
  Wert(W);
  WriteLn(W)
end.
