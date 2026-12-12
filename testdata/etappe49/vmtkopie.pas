program VMTKopie;
{ Messprogramm aus Etappe 49, Schritt 1; TP 7.0 gibt dasselbe aus, nur mit
  SizeOf = 4 (Integer hat dort 2 Byte). }
{$R+}
type
  TFigur = object
    X: Integer;
    constructor Init;
    procedure Zeige; virtual;
  end;
  TKreis = object(TFigur)
    R: Integer;
    constructor Init;
    procedure Zeige; virtual;
  end;
constructor TFigur.Init; begin X := 1 end;
procedure TFigur.Zeige; begin WriteLn('TFigur ', X) end;
constructor TKreis.Init; begin X := 2; R := 3 end;
procedure TKreis.Zeige; begin WriteLn('TKreis ', X, ' ', R) end;

procedure Wert(F: TFigur);
begin
  WriteLn('Wertparameter: ', TypeOf(F) = TypeOf(TKreis), ' ', SizeOf(F) = SizeOf(TFigur));
  F.Zeige
end;

var
  A, U: TFigur;
  B: TKreis;
begin
  A.Init;
  B.Init;
  A := B;
  WriteLn('Initialisiert: ', TypeOf(A) = TypeOf(TKreis), ' ', SizeOf(A) = SizeOf(TFigur));
  A.Zeige;
  Wert(B);
  U := B;  { U nie konstruiert }
  WriteLn('Uninitialisiert: ', TypeOf(U) = TypeOf(TKreis));
  U.Zeige  { 210 }
end.
