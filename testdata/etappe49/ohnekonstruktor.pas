program OhneKonstruktor;
{ Etappe 49: virtuelle Methoden ohne Konstruktor. TBasis hat keinen, erst
  TKind führt einen ein; er setzt das VMT-Feld, das schon TBasis hat. }
type
  PBasis = ^TBasis;
  TBasis = object
    N: LongInt;
    procedure Setze(A: LongInt);
    procedure Rufe;
    procedure Zeige; virtual;
  end;
  PKind = ^TKind;
  TKind = object(TBasis)
    M: LongInt;
    constructor Init(A: LongInt);
    destructor Done; virtual;
    procedure Zeige; virtual;
  end;
  TOhne = object
    N: LongInt
  end;

procedure TBasis.Setze(A: LongInt);
begin
  N := A
end;

procedure TBasis.Rufe;
begin
  Zeige
end;

procedure TBasis.Zeige;
begin
  WriteLn('Basis ', N)
end;

constructor TKind.Init(A: LongInt);
begin
  Setze(A);
  M := 2 * A
end;

destructor TKind.Done;
begin
  WriteLn('Done ', N)
end;

procedure TKind.Zeige;
begin
  WriteLn('Kind ', N, ' ', M)
end;

procedure Wert(B: TBasis);
begin
  B.Zeige           { Wertparameter: VMT des Parametertyps }
end;

var
  B: TBasis;
  K: TKind;
  P: PBasis;
  Q: PKind;
begin
  WriteLn(SizeOf(TBasis) > SizeOf(TOhne), ' ', SizeOf(TKind) > SizeOf(TBasis));
  B.Setze(5);
  WriteLn(B.N, ' ', TypeOf(B) = nil, ' ', SizeOf(B) = SizeOf(TBasis));
  K.Init(3);
  K.Rufe;
  K.Zeige;
  New(P);
  P^.Setze(6);
  WriteLn(P^.N, ' ', TypeOf(P^) = nil);
  Dispose(P);
  Q := New(PKind, Init(4));
  P := Q;
  P^.Rufe;
  Dispose(Q, Done);
  Wert(B);
  Wert(K)
end.
