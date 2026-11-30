program Objekte;
type
  PFigur = ^TFigur;
  TFigur = object
    X, Y: Integer;
    constructor Init(AX, AY: Integer);
    destructor Done; virtual;
    procedure Zeige; virtual;
  private
    Geheim: Boolean;
    function Intern: Integer;
  public
    Sichtbar: Boolean;
  end;
  TKreis = object(TFigur)
    R: Integer;
    constructor Init(AX, AY: Integer);
    procedure Zeige; virtual;
  end;

constructor TFigur.Init(AX, AY: Integer);
begin
  X := AX;
  Y := AY
end;

destructor TFigur.Done;
begin
end;

procedure TFigur.Zeige;
begin
  WriteLn(X, Y)
end;

function TFigur.Intern: Integer;
begin
  Intern := X
end;

constructor TKreis.Init(AX, AY: Integer);
begin
  if not inherited Init(AX, AY) or (inherited Intern < 0) then
    Fail
end;

procedure TKreis.Zeige;
begin
  inherited Zeige;
  TFigur.Zeige
end;

var
  F: PFigur;
begin
  F := New(PFigur, Init(1, 2));
  F^.Zeige;
  Dispose(F, Done)
end.
