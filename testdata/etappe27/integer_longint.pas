program IntegerLongInt;
{ Integer und LongInt sind derselbe Typ (Etappe 27, wie Delphi). Unter
  win64 ist Integer dagegen Int64 (Etappe 35), LongInt bleibt 32 Bit.
  TGleich ist der feste Typ, der jeweils mit Integer identisch ist:
  LongInt auf 32-Bit-Zielen, Int64 unter win64 (Etappe 37). }
type
{$IFDEF CPU64}
  TGleich = Int64;
{$ELSE}
  TGleich = LongInt;
{$ENDIF}
  PInt = ^Integer;
  TF = function(X: TGleich): Integer;
  TA = object
    procedure M(X: Integer); virtual;
    constructor Init;
  end;
  TB = object(TA)
    procedure M(X: TGleich); virtual;
  end;

procedure Setze(var X: TGleich; V: Integer);
begin
  X := V
end;

procedure Tausche(var A: Integer; var B: TGleich);
var
  T: Integer;
begin
  T := A;
  A := B;
  B := T
end;

function Doppelt(X: Integer): TGleich;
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

procedure TB.M(X: TGleich);
begin
  WriteLn('TB.M ', X)
end;

var
  I: Integer;
  L: TGleich;
  P: PInt;
  Q: ^TGleich;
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
  WriteLn(F(21), ' ', Spaeter(1), ' ', SizeOf(Integer) = SizeOf(TGleich), ' ', High(Integer) = High(TGleich));
  B.Init;
  A := @B;
  A^.M(5)
end.
