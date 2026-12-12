program Kopie210Heap;
{ New in schon benutztem Heap: das VMT-Feld ist trotzdem 0 }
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

type
  TMuell = array[1..1000] of Byte;
var
  Q: ^TMuell;
  P: PFigur;
begin
  GetMem(Q, 1000);
  FillChar(Q^, 1000, 77);
  FreeMem(Q, 1000);
  New(P);
  P^.X := 1;
  WriteLn(P^.X);
  P^.Zeige
end.
