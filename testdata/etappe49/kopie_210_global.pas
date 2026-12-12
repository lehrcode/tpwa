program Kopie210Global;
{ Zuweisung konstruiert kein Objekt: Runtime error 210 }
type
  PFigur = ^TFigur;
  TFigur = object
    X: Integer;
    constructor Init(AX: Integer);
    destructor Done; virtual;
    procedure Zeige; virtual;
  end;
  PKreis = ^TKreis;
  TKreis = object(TFigur)
    R: Integer;
    constructor Init(AX, AR: Integer);
    procedure Zeige; virtual;
  end;

constructor TFigur.Init(AX: Integer);
begin
  X := AX
end;

destructor TFigur.Done;
begin
end;

procedure TFigur.Zeige;
begin
  WriteLn('TFigur ', X)
end;

constructor TKreis.Init(AX, AR: Integer);
begin
  inherited Init(AX);
  R := AR
end;

procedure TKreis.Zeige;
begin
  WriteLn('TKreis ', X, ' ', R);
  R := R + 1
end;

var
  A: TFigur;
  B: TKreis;
begin
  B.Init(1, 2);
  A := B;
  WriteLn(A.X);
  A.Zeige
end.
