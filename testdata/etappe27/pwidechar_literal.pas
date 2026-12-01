program PWideCharLiteral;
{ PWideChar-Literale (Etappe 27): als Wert, Wertparameter, typisierte
  Konstante und Anfangswert; UTF-16 mit #0, Zeichen ab U+10000 als
  Surrogatpaar; Write mit und ohne Breite; Literale sind schreibgeschützt. }
const
  Gruss: PWideChar = 'Grüße';
  Name = 'Ada';
var
  Global: PWideChar = 'global €';
  P: PWideChar;
  N: Integer;

function Laenge(S: PWideChar): Integer;
var
  I: Integer;
begin
  I := 0;
  if S <> nil then
    while S[I] <> #0 do
      Inc(I);
  Laenge := I
end;

procedure Lokal;
var
  L: PWideChar = 'lokal';
begin
  WriteLn(L, ' ', Laenge(L))
end;

begin
  P := 'Hallo';
  WriteLn(P, ' ', Laenge(P), ' ', Ord(P[1]));
  WriteLn(Gruss, ' ', Laenge(Gruss), ' ', Global, ' ', Laenge(Global));
  P := '😀';
  WriteLn(Laenge('😀'), ' ', Ord(P[0]), ' ', Ord(P[1]), ' ', Laenge(''), ' ', Laenge(nil));
  P := #$20AC;
  WriteLn(P, ' ', Laenge(P));
  P := 'x';
  WriteLn(P, Laenge(P));
  P := Name + '!' + #10#20'z';
  WriteLn(Laenge(P));
  P := 'abc';
  Write('[', P:6, '] [');
  P := 'äöü😀';
  WriteLn(P:5, '] [', PWideChar(nil):3, ']');
  Lokal;
  P := 'nur lesen';
  P[0] := 'N'
end.
