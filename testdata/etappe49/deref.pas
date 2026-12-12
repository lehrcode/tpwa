program Deref;
{ Automatische Dereferenzierung: P.Feld, P.Methode und with P do ohne ^.
  Jede Ausgabe gibt es doppelt, ohne und mit ^. }
uses DerefU;

type
  PKnoten = ^TKnoten;
  TKnoten = record
    Wert: Integer;
    Name: string[10];
    Next: PKnoten;
    Teil: record
      A, B: Byte
    end
  end;
  PFigur = ^TFigur;
  TFigur = object
    X, Y: Integer;
    Nachbar: PFigur;
    constructor Init(AX, AY: Integer);
    destructor Done; virtual;
    procedure Zeige; virtual;
    procedure Schiebe(DX, DY: Integer);
    function Summe: Integer;
    function Selbst: PFigur;
  end;
  PKreis = ^TKreis;
  TKreis = object(TFigur)
    R: Integer;
    constructor Init(AX, AY, AR: Integer);
    procedure Zeige; virtual;
  end;
  TFunk = function: PKnoten;
  TFeld = array[1..3] of PKnoten;
  TVerweis = record
    K: PKnoten;
    F: PFigur;
    Holt: TFunk
  end;

constructor TFigur.Init(AX, AY: Integer);
begin
  X := AX;
  Y := AY;
  Nachbar := nil
end;

destructor TFigur.Done;
begin
  WriteLn('Done ', X)
end;

procedure TFigur.Zeige;
begin
  WriteLn('Figur ', X, ' ', Y)
end;

procedure TFigur.Schiebe(DX, DY: Integer);
begin
  Inc(X, DX);
  Inc(Y, DY)
end;

function TFigur.Summe: Integer;
begin
  Summe := X + Y
end;

function TFigur.Selbst: PFigur;
begin
  Selbst := @Self
end;

constructor TKreis.Init(AX, AY, AR: Integer);
begin
  inherited Init(AX, AY);
  R := AR
end;

procedure TKreis.Zeige;
begin
  WriteLn('Kreis ', X, ' ', Y, ' ', R)
end;

var
  Kette: PKnoten;
  F, G: PFigur;
  Kr: PKreis;
  A: TFeld;
  V: TVerweis;
  PV: ^TVerweis;
  I: Integer;
  P: Pointer;
  Konto: PKonto;

function Erster: PKnoten;
begin
  Erster := Kette
end;

procedure Verdopple(var N: Integer);
begin
  N := N * 2
end;

procedure Anhaengen(Wert: Integer);
var
  K: PKnoten;
begin
  New(K);
  K.Wert := Wert;
  K.Name := 'K' + Chr(Ord('0') + Wert);
  K.Next := Kette;
  K.Teil.A := Wert;
  K.Teil.B := Wert + 1;
  Kette := K
end;

procedure Lokal(K: PKnoten; var R: PKnoten);
begin
  K.Wert := K.Wert + 100;
  R.Next.Wert := R^.Next^.Wert + 100
end;

begin
  for I := 3 downto 1 do
    Anhaengen(I);
  WriteLn(Kette.Wert, Kette.Next.Wert, Kette.Next.Next.Wert, ' ',
    Kette^.Wert, Kette^.Next^.Wert, Kette^.Next^.Next^.Wert);
  Kette.Next.Next.Wert := 33;
  WriteLn(Kette^.Next^.Next^.Wert, ' ', Kette.Name, Kette.Name[2], Length(Kette.Next.Name));
  WriteLn(Kette.Teil.A, Kette.Teil.B, ' ', Kette.Next.Teil.B);
  Verdopple(Kette.Wert);
  Inc(Kette.Next.Wert, 5);
  Lokal(Kette, Kette);
  WriteLn(Kette^.Wert, ' ', Kette^.Next^.Wert);
  { Funktionsergebnis, Prozedurvariable, Umwandlung }
  WriteLn(Erster.Wert, ' ', Erster^.Wert, ' ', Erster.Next.Wert, ' ', Erster().Wert);
  V.K := Kette;
  V.Holt := Erster;
  WriteLn(V.Holt.Wert, ' ', V.Holt^.Wert, ' ', V.K.Next.Wert);
  PV := @V;
  WriteLn(PV.K.Wert, ' ', PV.Holt.Next.Wert);
  P := Kette;
  WriteLn(PKnoten(P).Wert);
  { Elemente }
  A[1] := Kette;
  A[2] := Kette.Next;
  A[3] := Kette.Next.Next;
  for I := 1 to 3 do
    Write(A[I].Wert, ' ');
  WriteLn(A[1].Next.Wert);
  { Adressen }
  WriteLn(@Kette.Wert = @Kette^.Wert, ' ', @Kette.Next = @Kette^.Next, ' ', SizeOf(Kette.Name));
  { with }
  with Kette do
  begin
    Wert := 7;
    with Next do
      Wert := 8;
    with Next.Next do
      Wert := 9
  end;
  with Kette, Teil do
    WriteLn(Wert, ' ', Next.Wert, ' ', Next.Next.Wert, ' ', A, B);
  { Objekte }
  F := New(PKreis, Init(1, 2, 3));
  G := New(PFigur, Init(4, 5));
  F.Nachbar := G;
  F.Zeige;
  F^.Zeige;
  F.Zeige();
  F.Nachbar.Zeige;
  F.Schiebe(10, 20);
  F.Nachbar.Schiebe(1, 1);
  WriteLn(F.X, ' ', F.Summe, ' ', F.Nachbar.Summe, ' ', F.Selbst.Summe, ' ', F.Selbst.Nachbar.Y);
  with F do
  begin
    Schiebe(1, 1);
    Zeige;
    WriteLn(Summe)
  end;
  with F.Nachbar do
    Zeige;
  New(Kr);
  if Kr.Init(6, 7, 8) then
    Kr.Zeige;
  Kr.Nachbar := F;
  Kr.Nachbar.Zeige;
  Dispose(Kr, Done);
  Dispose(G, Done);
  Dispose(F, Done);
  { Units }
  WriteLn(Ursprung.X, ' ', DerefU.Ursprung.Y, ' ', DerefU.Ursprung^.Y);
  Konto := New(PKonto, Init(100));
  Konto.Zahle(11);
  WriteLn(Konto.Stand)
end.
