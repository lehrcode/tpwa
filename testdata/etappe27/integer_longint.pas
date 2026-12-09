program IntegerLongInt;
{ Integer und LongInt sind derselbe Typ (Etappe 27, wie Delphi). Unter
  win64 ist Integer Int64 (Etappe 35); dort prueft der Test dasselbe mit
  LongInt = Int64 (Etappe 37). }
type
{$IFDEF CPU64}
  LongInt = Int64;
{$ENDIF}
  PInt = ^Integer;
  TF = function(X: LongInt): Integer;
  TA = object
    procedure M(X: Integer); virtual;
    constructor Init;
  end;
  TB = object(TA)
    procedure M(X: LongInt); virtual;
  end;

procedure Setze(var X: LongInt; V: Integer);
begin
  X := V
end;

procedure Tausche(var A: Integer; var B: LongInt);
var
  T: Integer;
begin
  T := A;
  A := B;
  B := T
end;

function Doppelt(X: Integer): LongInt;
begin
  Doppelt := 2 * X
end;

function Spaeter(X: Integer): Integer; forward;
function Spaeter(X: Integer): Integer;
begin
  Spaeter := X + 1
end;

procedure TA.M(X: Integer);
begin
  WriteLn('TA.M ', X)
end;

constructor TA.Init;
begin
end;

procedure TB.M(X: LongInt);
begin
  WriteLn('TB.M ', X)
end;

var
  I: Integer;
  L: LongInt;
  P: PInt;
  Q: ^LongInt;
  F: TF;
  B: TB;
  A: ^TA;
begin
  Setze(I, 42);
  L := 7;
  Tausche(L, I);
  WriteLn(I, ' ', L);
  P := @L;
  Q := P;
  Q^ := 100;
  WriteLn(L, ' ', P^);
  F := Doppelt;
  WriteLn(F(21), ' ', Spaeter(1), ' ', SizeOf(Integer) = SizeOf(LongInt), ' ', High(Integer) = High(LongInt));
  B.Init;
  A := @B;
  A^.M(5)
end.
