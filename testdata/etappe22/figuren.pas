program Figuren;
{ Etappe 22: Vererbung über drei Stufen, statische und virtuelle Methoden,
  polymorphe Liste über PFigur, inherited und Vorfahr.Methode, New als
  Prozedur und als Funktion, polymorphes Dispose (Speicher über MemAvail),
  TypeOf-Vergleich und SizeOf(Self). }
type
  PFigur = ^TFigur;
  TFigur = object
    X, Y: Integer;
    constructor Init(AX, AY: Integer);
    destructor Done; virtual;
    function Name: string; virtual;
    procedure Zeige; virtual;
    procedure Verschiebe(DX, DY: Integer);
    function Groesse: Integer;
  end;

  PKreis = ^TKreis;
  TKreis = object(TFigur)
    R: Integer;
    constructor Init(AX, AY, AR: Integer);
    function Name: string; virtual;
    procedure Zeige; virtual;
  end;

  PRing = ^TRing;
  TRing = object(TKreis)
    Innen: Integer;
    constructor Init(AX, AY, AR, AI: Integer);
    destructor Done; virtual;
    function Name: string; virtual;
    procedure Zeige; virtual;
  end;

var
  Zerstoert: Integer;

constructor TFigur.Init(AX, AY: Integer);
begin
  X := AX;
  Y := AY
end;

destructor TFigur.Done;
begin
  Inc(Zerstoert)
end;

function TFigur.Name: string;
begin
  Name := 'Figur'
end;

procedure TFigur.Zeige;
begin
  WriteLn(Name, ' bei ', X, ',', Y)
end;

procedure TFigur.Verschiebe(DX, DY: Integer);
begin
  X := X + DX;
  Y := Y + DY;
  Zeige { virtuell: die Methode des tatsächlichen Typs }
end;

function TFigur.Groesse: Integer;
begin
  Groesse := SizeOf(Self)
end;

constructor TKreis.Init(AX, AY, AR: Integer);
begin
  inherited Init(AX, AY);
  R := AR
end;

function TKreis.Name: string;
begin
  Name := 'Kreis'
end;

procedure TKreis.Zeige;
begin
  TFigur.Zeige; { Schreibweise von TP 5.5 }
  WriteLn('  Radius ', R)
end;

constructor TRing.Init(AX, AY, AR, AI: Integer);
begin
  TKreis.Init(AX, AY, AR);
  Innen := AI
end;

destructor TRing.Done;
begin
  WriteLn('Ring wird zerstört');
  inherited Done
end;

function TRing.Name: string;
begin
  Name := 'Ring'
end;

procedure TRing.Zeige;
begin
  inherited Zeige;
  WriteLn('  innen ', Innen)
end;

var
  Liste: array[1..3] of PFigur;
  I: Integer;
  K: PKreis;
  Vorher: Cardinal;
begin
  Vorher := MemAvail;
  New(Liste[1], Init(1, 2));
  Liste[2] := New(PKreis, Init(3, 4, 5));
  New(K, Init(0, 0, 1));
  Liste[3] := New(PRing, Init(6, 7, 8, 2));
  for I := 1 to 3 do
    Liste[I]^.Zeige;
  Liste[2]^.Verschiebe(10, 10);
  WriteLn(Liste[1]^.Groesse, ' ', Liste[2]^.Groesse, ' ', Liste[3]^.Groesse);
  WriteLn(SizeOf(TFigur), ' ', SizeOf(TKreis), ' ', SizeOf(TRing));
  WriteLn(TypeOf(Liste[2]^) = TypeOf(TKreis), ' ', TypeOf(Liste[3]^) = TypeOf(TKreis));
  K^.Zeige;
  Dispose(K, Done);
  for I := 1 to 3 do
    Dispose(Liste[I], Done);
  WriteLn('Zerstört: ', Zerstoert);
  WriteLn('Speicher gleich: ', MemAvail = Vorher)
end.
