program NichtInit;
{ Etappe 22: Ein virtueller Aufruf ohne Konstruktor ist Runtime error 210
  (in TPWA immer geprüft, in TP nur mit $R+). }
type
  TTier = object
    constructor Init;
    procedure Laut; virtual;
  end;

constructor TTier.Init;
begin
end;

procedure TTier.Laut;
begin
  WriteLn('...')
end;

var
  T: TTier;
begin
  WriteLn('vorher');
  T.Laut
end.
