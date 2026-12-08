program StelleD;
{ Fehler in einer Methode, aufgerufen über die VMT }
type
  PBasis = ^TBasis;
  TBasis = object
    Wert: LongInt;
    constructor Init;
    procedure Tu; virtual;
  end;
  PAbgeleitet = ^TAbgeleitet;
  TAbgeleitet = object(TBasis)
    procedure Tu; virtual;
  end;

constructor TBasis.Init;
begin
  Wert := 0
end;

procedure TBasis.Tu;
begin
  Wert := 1
end;

procedure TAbgeleitet.Tu;
var
  R: Real;
begin
  R := Wert;
  WriteLn(Ln(R))
end;

var
  B: PBasis;
begin
  B := New(PAbgeleitet, Init);
  B^.Tu;
  WriteLn('nicht erreicht')
end.
