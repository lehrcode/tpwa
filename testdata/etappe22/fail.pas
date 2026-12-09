program FailTest;
{ Etappe 22: Fail bei New (Ergebnis nil, kein Speicherverlust) und bei
  statischem Aufruf (Ergebnis False). }
type
  PKonto = ^TKonto;
  TKonto = object
    Stand: LongInt;
    constructor Init(Anfang: LongInt);
    destructor Done; virtual;
  end;

  PSpar = ^TSpar;
  TSpar = object(TKonto)
    Zins: Integer;
    constructor Init(Anfang: LongInt; AZins: Integer);
  end;

constructor TKonto.Init(Anfang: LongInt);
begin
  if Anfang < 0 then
    Fail;
  Stand := Anfang
end;

destructor TKonto.Done;
begin
end;

constructor TSpar.Init(Anfang: LongInt; AZins: Integer);
begin
  if not inherited Init(Anfang) then
    Fail;
  Zins := AZins
end;

var
  P: PKonto;
  S: PSpar;
  K: TKonto;
  Vorher: Cardinal;
begin
  Vorher := MemAvail;
  New(P, Init(100));
  WriteLn(P <> nil, ' ', P^.Stand);
  Dispose(P, Done);
  New(P, Init(-1));
  WriteLn(P = nil);
  S := New(PSpar, Init(-5, 3));
  WriteLn(S = nil);
  S := New(PSpar, Init(50, 3));
  WriteLn(S^.Stand, ' ', S^.Zins);
  Dispose(S, Done);
  WriteLn(MemAvail = Vorher);
  WriteLn(K.Init(7), ' ', K.Stand);
  WriteLn(K.Init(-7), ' ', K.Stand)
end.
