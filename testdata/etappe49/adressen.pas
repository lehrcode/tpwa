program Adressen;
{ Etappe 49: @Typ.Methode und @ auf verschachtelte Routinen (TP 7.0) }
uses AdressenU;

type
  PKind = ^TKind;
  TKind = object(TBasis)
    N: Integer;
    constructor Init;
    destructor Done; virtual;
    procedure Laden; virtual;
    procedure Eigen;
    function Wert(A: Integer): Integer;
    function Vergleich: Boolean;
  end;
  TEnkel = object(TKind)
  end;
  TEintrag = record
    Id: Integer;
    Lade, Baue: Pointer
  end;

const
  Eintrag: TEintrag = (Id: 5; Lade: @TKind.Laden; Baue: @TKind.Init);
  Tabelle: array[1..3] of Pointer = (@TKind.Wert, nil, Addr(TKind.Done));

constructor TKind.Init;
begin
  N := 1
end;

destructor TKind.Done;
begin
end;

procedure TKind.Laden;
begin
  WriteLn('Kind')
end;

procedure TKind.Eigen;
begin
end;

function TKind.Wert(A: Integer): Integer;
begin
  Wert := A + N
end;

function TKind.Vergleich: Boolean;
begin
  { im Rumpf einer Methode: auch der eigene Typ und der Vorfahr }
  Vergleich := (@TKind.Laden = Eintrag.Lade) and (@TBasis.Laden <> @TKind.Laden)
end;

procedure Oben;
begin
end;

var
  Erste, Zweite: Pointer;

procedure Aussen(Tiefe: Integer);
var
  X: Integer;

  procedure Innen;
  begin
    X := X + Tiefe
  end;

  procedure Andere;

    procedure Tief;
    begin
      X := X + 1
    end;

  begin
    Tief;
    Write(@Tief <> nil, ' ', @Tief <> @Andere, ' ', @Innen <> @Tief, ' ')
  end;

const
  Fest: Pointer = @Innen;
var
  Lokal: Pointer = @Andere;
begin
  X := 10;
  Innen;
  Andere;
  WriteLn(X, ' ', @Innen = Fest, ' ', Addr(Innen) = @Innen, ' ', Lokal = @Andere, ' ', @Innen = @Andere);
  if Tiefe = 2 then
  begin
    Erste := @Innen;
    Aussen(1);
    WriteLn(Erste = Zweite)
  end
  else
    Zweite := @Innen
end;

procedure Ungerufen(N: Integer);
var
  V: Integer;
  S: string;

  procedure Innen;
  begin
    V := V + N;
    S := S + 'x';
    WriteLn('nie')
  end;

const
  Fest: Pointer = @Innen;
begin
  if Fest = nil then
    Innen
end;

var
  P, Q: Pointer;
  K: TKind;
begin
  P := @TKind.Laden;
  Q := Addr(TKind.Laden);
  WriteLn(P = Q, ' ', P <> nil, ' ', P = Eintrag.Lade, ' ', P = @TKind.Laden);
  WriteLn(@TBasis.Laden = P, ' ', @TBasis.Laden = UnitLaden, ' ', @AdressenU.TBasis.Laden = UnitLaden);
  WriteLn(@TEnkel.Laden = P, ' ', @TEnkel.Init = @TKind.Init, ' ', @TBasis.Init = Eintrag.Baue);
  WriteLn(Tabelle[1] = @TKind.Wert, ' ', Tabelle[2] = nil, ' ', Tabelle[3] = @TKind.Done, ' ',
    @TKind.Eigen = @Oben);
  WriteLn(GeheimAdresse <> nil, ' ', SizeOf(@TKind.Eigen) = SizeOf(Pointer));
  K.Init;
  WriteLn(K.Vergleich);
  K.Laden;
  Aussen(2)
end.
