program Konst;
{ Etappe 60: typisierte Konstanten, initialisierte Variablen und lokale
  Variablen mit gepackten Records (Daten im Modul, im Frame). }
type
  TPunkt = packed record
    Art: Char;
    X, Y: Double;
    N: LongInt
  end;
{$A2}
  TPaar = record
    K: Byte;
    V: Int64
  end;
{$A8}
const
  Ursprung: TPunkt = (Art: 'u'; X: 0.5; Y: -1.25; N: 1000);
  Paare: array[1..2] of TPaar = ((K: 1; V: 1234567890123), (K: 2; V: -5));
var
  Ziel: TPunkt = (Art: 'z'; X: 2.5; Y: 3.5; N: -7);

procedure Lokal;
var
  P: TPunkt;
  Q: array[0..3] of TPunkt;
  I: Integer;
begin
  P := Ursprung;
  P.N := P.N + 1;
  for I := 0 to 3 do
  begin
    Q[I] := P;
    Q[I].X := I * 1.5
  end;
  WriteLn(P.Art, ' ', P.N, ' ', Q[3].X:0:1, ' ', Q[2].Y:0:2)
end;

begin
  WriteLn(Ursprung.Art, ' ', Ursprung.X:0:2, ' ', Ursprung.Y:0:2, ' ', Ursprung.N);
  WriteLn(Paare[1].K, ' ', Paare[1].V, ' ', Paare[2].K, ' ', Paare[2].V);
  WriteLn(Ziel.Art, ' ', Ziel.X:0:1, ' ', Ziel.Y:0:1, ' ', Ziel.N);
  Lokal
end.
