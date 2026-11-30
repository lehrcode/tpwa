program Statisch;
{ Etappe 22: Objekte als globale und lokale Variablen ohne Heap,
  Wertzuweisung Nachfahr -> Vorfahr, var-Parameter, with, typisierte
  Konstante und initialisierte Variable eines Objekttyps. }
type
  TPunkt = object
    X, Y: Integer;
    procedure Setze(AX, AY: Integer);
    function Summe: Integer;
    procedure Zeige;
  end;

  TPunkt3 = object(TPunkt)
    Z: Integer;
    function Summe: Integer;
    procedure Zeige;
  end;

  TZaehler = object
    N: Integer;
    constructor Init;
    procedure Erhoehe; virtual;
  end;

  TDoppel = object(TZaehler)
    procedure Erhoehe; virtual;
  end;

procedure TPunkt.Setze(AX, AY: Integer);
begin
  X := AX;
  Y := AY
end;

function TPunkt.Summe: Integer;
begin
  Summe := X + Y
end;

procedure TPunkt.Zeige;
begin
  WriteLn('(', X, ', ', Y, ') = ', Summe)
end;

function TPunkt3.Summe: Integer;
begin
  Summe := inherited Summe + Z
end;

procedure TPunkt3.Zeige;
begin
  WriteLn('(', X, ', ', Y, ', ', Z, ') = ', Summe)
end;

constructor TZaehler.Init;
begin
  N := 0
end;

procedure TZaehler.Erhoehe;
begin
  Inc(N)
end;

procedure TDoppel.Erhoehe;
begin
  Inc(N, 2)
end;

procedure Verdopple(var P: TPunkt);
begin
  P.Setze(P.X * 2, P.Y * 2)
end;

procedure Dreimal(var Z: TZaehler);
var
  I: Integer;
begin
  for I := 1 to 3 do
    Z.Erhoehe
end;

const
  Ursprung: TPunkt = (X: 0; Y: 0);
  Ecke: TPunkt3 = (X: 1; Y: 2; Z: 3);

var
  A: TPunkt;
  B: TPunkt3;
  Z: TZaehler;
  D: TDoppel;
  Start: TZaehler = (N: 10);

procedure Lokal;
var
  P: TPunkt3;
begin
  P.Setze(4, 5);
  P.Z := 6;
  P.Zeige;
  with P do
  begin
    Setze(Z, Z);
    Zeige
  end
end;

begin
  A.Setze(1, 2);
  A.Zeige;
  B.Setze(3, 4);
  B.Z := 5;
  B.Zeige;
  A := B; { Nachfahr an Vorfahr }
  A.Zeige;
  Verdopple(B); { Nachfahr als var-Argument }
  B.Zeige;
  Ursprung.Zeige;
  Ecke.Zeige;
  Lokal;
  Z.Init;
  D.Init;
  Dreimal(Z);
  Dreimal(D); { virtuell über den var-Parameter }
  WriteLn(Z.N, ' ', D.N);
  Start.Erhoehe; { das VMT-Feld setzt der Compiler }
  WriteLn(Start.N)
end.
