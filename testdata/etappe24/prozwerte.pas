program ProzWerte;
{ Prozedurale Werte als Code-Adressen (win32): Variablen, Vergleiche,
  typisierte Konstanten, Parameter, Funktionsergebnisse aller Typen. }
type
  TFunc = function(X: Integer): Integer;
  TProc = procedure;
  TRealFunc = function(X: Real): Real;
  TInt64Func = function(X: Int64): Int64;

function Inc1(X: Integer): Integer;
begin
  Inc1 := X + 1
end;

function Dbl(X: Integer): Integer;
begin
  Dbl := X * 2
end;

procedure Hallo;
begin
  WriteLn('Hallo')
end;

function Third(X: Real): Real;
begin
  Third := X / 3
end;

function Big(X: Int64): Int64;
begin
  Big := X * 1000000
end;

const
  Ops: array[1..2] of TFunc = (Inc1, Dbl);
  Gruss: TProc = Hallo;

var
  F: TFunc;
  P: TProc;
  R: TRealFunc;
  L: TInt64Func;
  I: Integer;

function Apply(G: TFunc; X: Integer): Integer;
begin
  Apply := G(X)
end;

begin
  F := Inc1;
  WriteLn(F(1), ' ', Apply(Dbl, 21), ' ', Apply(F, 0));
  WriteLn(@F = @Inc1, ' ', @F = @Dbl, ' ', @F <> nil);
  for I := 1 to 2 do
    Write(Ops[I](10), ' ');
  WriteLn;
  Gruss;
  P := Gruss;
  P;
  R := Third;
  WriteLn(R(1):0:6);
  L := Big;
  WriteLn(L(3000000));
  F := nil;
  WriteLn(@F = nil, ' ', @Ops[1] <> nil, ' ', @Ops[2] = @Dbl)
end.
