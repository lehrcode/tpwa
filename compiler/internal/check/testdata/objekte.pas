program Objekte;
{ Layout von Objekttypen (Etappe 22): Vorfahren als Präfix, das VMT-Feld
  hinter den Feldern des ersten Typs mit virtuellen Methoden oder
  Konstruktor, Slots der VMT in TP-Reihenfolge. }
type
  TPunkt = object
    X, Y: Integer;
    procedure Setze(AX, AY: Integer);
  end;
  TFigur = object(TPunkt)
    Farbe: Byte;
    constructor Init;
    procedure Zeige; virtual;
    function Flaeche: Real; virtual;
  private
    Merker: Boolean;
  end;
  TKreis = object(TFigur)
    R: Real;
    function Flaeche: Real; virtual;
    destructor Done; virtual;
  end;

procedure TPunkt.Setze(AX, AY: Integer); begin end;
constructor TFigur.Init; begin end;
procedure TFigur.Zeige; begin end;
function TFigur.Flaeche: Real; begin Flaeche := 0 end;
function TKreis.Flaeche: Real; begin Flaeche := R end;
destructor TKreis.Done; begin end;

begin
end.
