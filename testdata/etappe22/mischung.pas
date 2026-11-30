program Mischung;
{ Etappe 22: with über einen Zeiger, verschachtelte Routine in einer
  Methode, Objekt als Feld und als Array-Element, Wertparameter, Methode
  auf einem Funktionsergebnis, with Self, Exit im Konstruktor, New und
  Dispose ohne Konstruktor bzw. Destruktor. }
type
  TName = object
    Text: string[20];
    procedure Setze(const S: string);
    function Laenge: Integer;
  end;

  PZahl = ^TZahl;
  TZahl = object
    Wert: Integer;
    Name: TName;
    constructor Init(W: Integer);
    function Bild: string; virtual;
    procedure Zaehle(N: Integer);
  end;

  PDoppel = ^TDoppel;
  TDoppel = object(TZahl)
    function Bild: string; virtual;
  end;

procedure TName.Setze(const S: string);
begin
  Text := S
end;

function TName.Laenge: Integer;
begin
  Laenge := Length(Text)
end;

constructor TZahl.Init(W: Integer);
begin
  Wert := W;
  Name.Setze('Zahl');
  if W < 0 then
    Exit;
  with Self do
    Name.Setze('positiv')
end;

function TZahl.Bild: string;
var
  S: string;
begin
  Str(Wert, S);
  Bild := Name.Text + '=' + S
end;

procedure TZahl.Zaehle(N: Integer);

  procedure Schritt;
  begin
    Inc(Wert);
    Write(Bild, ';')
  end;

var
  I: Integer;
begin
  for I := 1 to N do
    Schritt;
  WriteLn
end;

function TDoppel.Bild: string;
begin
  Bild := inherited Bild + '!'
end;

function Erzeuge(W: Integer): TDoppel;
begin
  Result.Init(W)
end;

procedure Zeige(Z: TZahl);
begin
  WriteLn('Wert ', Z.Wert, ' ', Z.Bild)
end;

var
  P: PZahl;
  Feld: array[1..2] of TDoppel;
  Q: PDoppel;
  I: Integer;
  B: Boolean;
begin
  New(P, Init(5));
  with P^ do
  begin
    WriteLn(Bild, ' ', Name.Laenge);
    Zaehle(2)
  end;
  Dispose(P);
  P := New(PDoppel, Init(-1));
  P^.Zaehle(1);
  for I := 1 to 2 do
    Feld[I].Init(I * 10);
  Feld[2].Zaehle(1);
  WriteLn(Erzeuge(7).Bild);
  Zeige(Feld[1]);
  B := Feld[1].Init(3);
  WriteLn(B, ' ', Feld[1].Bild);
  New(Q);
  Q^.Wert := 1;
  WriteLn(SizeOf(Q^), ' ', SizeOf(TDoppel));
  Dispose(Q)
end.
