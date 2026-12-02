program Klammern;
{ Leere Klammern () bei Deklaration und Aufruf (Etappe 28, wie Delphi) }
uses KlammerUnit;
type
  TProc = procedure();
  TFunc = function(): Integer;
  TGet = function(): TProc;
  TObj = object
    N: Integer;
    constructor Init();
    procedure Zeige(); virtual;
    function Wert(): Integer;
    destructor Done(); virtual;
  end;
  TKind = object(TObj)
    procedure Zeige(); virtual;
  end;
  PKind = ^TKind;

var
  Zaehler: Integer;

procedure Eins();
begin
  Inc(Zaehler);
  WriteLn('Eins ', Zaehler)
end;

procedure Zwei; forward;

function Drei(): Integer;
begin
  Drei := 3
end;

function Waehle(): TProc;
begin
  Waehle := Zwei
end;

procedure Zwei();
begin
  WriteLn('Zwei')
end;

constructor TObj.Init();
begin
  N := 10
end;

procedure TObj.Zeige;
begin
  WriteLn('TObj ', N)
end;

function TObj.Wert(): Integer;
begin
  Wert := N * 2
end;

destructor TObj.Done();
begin
  WriteLn('Done')
end;

procedure TKind.Zeige();
begin
  inherited Zeige();
  WriteLn('TKind ', Wert())
end;

var
  P: TProc;
  F: TFunc;
  G: TGet;
  K: PKind;
  O: TKind;
begin
  Eins();
  Eins;
  WriteLn(Drei() + Drei, ' ', Zahl(), ' ', Zahl);
  Hallo();
  P := Eins;            { Zuweisung der Routine }
  P();
  P := Waehle();        { Aufruf: Ergebnis zuweisen }
  P();
  G := Waehle;
  P := G();
  P();
  F := Drei;
  WriteLn(F(), ' ', F, ' ', @F = @Drei);
  O.Init();
  O.Zeige();
  New(K, Init());
  K^.N := 5;
  K^.Zeige;
  Dispose(K, Done());
  WriteLn();
  WriteLn(ParamCount(), ' ', Random() < 1.0, ' ', IOResult());
  Halt()
end.
