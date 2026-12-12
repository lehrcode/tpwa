program Kopie;
{ Etappe 49: Zuweisung und Wertübergabe von Objekten mit VMT-Feld. TKreis.Zeige
  schreibt R; liefe sie für den Speicher eines TFigur, änderte sie den
  Nachbarn. }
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
  TPaar = record
    Vor: Integer;
    A, B: TFigur;
    Nach: Integer
  end;
  TFeld = array[1..6] of TFigur;

var
  A, U, V: TFigur;
  Wache: Integer;
  B: TKreis;
  P: PFigur;
  K: PKreis;
  S, S2: TPaar;
  F, F2: TFeld;
  I: Integer;
  Frei: Cardinal;

procedure Typ(var O: TFigur);
begin
  if TypeOf(O) = TypeOf(TFigur) then
    Write('F ')
  else if TypeOf(O) = TypeOf(TKreis) then
    Write('K ')
  else if TypeOf(O) = nil then
    Write('0 ')
  else
    Write('? ')
end;

procedure Wert(O: TFigur; Nach: Integer);
begin
  Typ(O);
  O.Zeige;
  O.X := 99;
  if Nach <> 12345 then
    WriteLn('Nachbar geändert')
end;

procedure WertKreis(O: TKreis);
begin
  Typ(O);
  O.Zeige
end;

procedure Feldwert(O: TFeld);
var
  I: Integer;
begin
  for I := 1 to 6 do
    Typ(O[I]);
  WriteLn(O[6].X)
end;

function Erzeuge(X: Integer): TFigur;
begin
  Result.Init(X)
end;

function Kopiere(var O: TFigur): TFigur;
begin
  Kopiere := O
end;

function Kopiere2(var O: TFigur): TFigur;

  procedure Innen;
  begin
    Result := O
  end;

begin
  Innen
end;

function Roh(X: Integer): TFigur;
begin
  Result.X := X          { nie konstruiert }
end;

procedure Muell;
var
  M: array[1..200] of Integer;
  I: Integer;
begin
  for I := 1 to 200 do
    M[I] := 7777;
  if M[3] <> 7777 then
    WriteLn('?')
end;

procedure Lokal;
var
  Vor: Integer;
  L: TFigur;
  Nach: Integer;
  S: TPaar;
  F: TFeld;
  I: Integer;
begin
  Vor := 1;
  Nach := 2;
  Typ(L); Typ(S.A); Typ(S.B);
  for I := 1 to 6 do
    Typ(F[I]);
  WriteLn;
  L := B;
  Typ(L);
  L := Erzeuge(5);
  Typ(L);
  L.Zeige;
  L := B;
  L.Zeige;
  WriteLn(Vor, Nach)
end;

begin
  Wache := 12345;
  Frei := MemAvail;
  A.Init(1);
  B.Init(2, 3);
  { gleicher Typ, Nachfahr -> Vorfahr }
  V.Init(8);
  A := V; Typ(A); A.Zeige;
  A := B; Typ(A); A.Zeige;
  WriteLn(SizeOf(A) = SizeOf(TFigur), ' ', Wache);
  { nie konstruiert: Felder ja, VMT nein }
  U := A; Typ(U); WriteLn(U.X);
  U := B; Typ(U); WriteLn(U.X);
  { Ziel hinter einem Zeiger }
  K := New(PKreis, Init(10, 20));
  P := K;
  A := P^; Typ(A); A.Zeige;
  P^ := V; Typ(P^); P^.Zeige;       { bleibt TKreis, R bleibt }
  P^ := B; Typ(P^); P^.Zeige;       { nur die Felder von TFigur }
  WriteLn(SizeOf(P^) = SizeOf(TKreis));
  Dispose(P, Done);
  P := New(PFigur, Init(11));
  P^ := B; Typ(P^); P^.Zeige;
  Dispose(P, Done);
  WriteLn(MemAvail = Frei);
  { Wertparameter }
  Wert(B, 12345);
  Wert(A, 12345);
  Wert(Erzeuge(4), 12345);
  Wert(Roh(6), 12345);              { nie konstruierte Quelle }
  WertKreis(B);
  WriteLn(B.X, ' ', B.R, ' ', A.X);
  { Funktionsergebnisse }
  Kopiere(B).Zeige;
  Kopiere2(B).Zeige;
  V := Kopiere(B); Typ(V); V.Zeige;
  U.X := 0;
  U := Roh(7); Typ(U); WriteLn(U.X);      { Ergebnis nie konstruiert }
  U := Erzeuge(9); Typ(U); U.Zeige;       { wird konstruiert }
  K := New(PKreis, Init(1, 2));
  P := K;
  P^ := Erzeuge(12); Typ(P^); P^.Zeige;   { bleibt TKreis }
  Dispose(P, Done);
  Muell;
  Lokal;
  { Heap: benutzter Speicher }
  GetMem(P, 4 * SizeOf(TPaar));
  FillChar(P^, 4 * SizeOf(TPaar), 77);
  FreeMem(P, 4 * SizeOf(TPaar));
  New(P);
  Typ(P^);
  P^ := Erzeuge(13); Typ(P^); P^.Zeige;
  Dispose(P, Done);
  { Records und Arrays als Ganzes }
  S.Vor := 1; S.Nach := 2;
  S.A.Init(21);
  S2.B.Init(22);
  S2 := S;
  Typ(S2.A); Typ(S2.B); S2.A.Zeige;
  S.A := B; S.B := B;
  Typ(S.A); Typ(S.B); WriteLn(S.Vor, S.Nach, ' ', S.A.X);
  for I := 1 to 5 do
    F[I].Init(I);
  F2 := F;
  Feldwert(F2);
  F[3] := B;
  for I := 1 to 5 do
    F[I].Zeige;
  { for-in: wie eine Zuweisung an die Laufvariable }
  for A in F2 do
    Write(A.X, ' ');
  Typ(A);
  WriteLn;
  WriteLn(Wache, ' ', MemAvail = Frei)
end.
