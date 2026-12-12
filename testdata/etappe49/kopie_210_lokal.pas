program Kopie210Lokal;
{ Lokales Objekt in schon benutztem Stack: das VMT-Feld ist trotzdem 0 }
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

procedure Muell;
var
  M: array[1..300] of Integer;
  I: Integer;
begin
  for I := 1 to 300 do
    M[I] := 7777;
  WriteLn(M[300])
end;

procedure Lokal;
var
  F: array[1..9] of TFigur;
begin
  F[7].Zeige
end;

begin
  Muell;
  Lokal
end.
