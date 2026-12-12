program OffenObj;
{ Offene Arrays in Methoden, Konstruktoren und prozeduralen Typen }
uses
  offenunit;

type
  PSumme = ^TSumme;
  TSumme = object
    S: LongInt;
    constructor Init(A: array of LongInt; const Name: array of Char);
    procedure Dazu(const A: array of LongInt); virtual;
    function Mal(A: array of LongInt; F: LongInt): LongInt;
  end;
  TDoppelt = object(TSumme)
    procedure Dazu(const A: array of LongInt); virtual;
  end;
  TVerarbeite = procedure(var A: array of LongInt);
  TFalte = function(A: array of LongInt; const N: string): string;

constructor TSumme.Init(A: array of LongInt; const Name: array of Char);
var
  C: Char;
begin
  S := 0;
  for C in Name do
    Write(C);
  Write(' ');
  Dazu(A)
end;

procedure TSumme.Dazu(const A: array of LongInt);
var
  I: LongInt;
begin
  for I := 0 to High(A) do
    S := S + A[I]
end;

function TSumme.Mal(A: array of LongInt; F: LongInt): LongInt;
begin
  A[0] := A[0] * F;
  Dazu(A);
  Mal := S
end;

procedure TDoppelt.Dazu(const A: array of LongInt);
begin
  inherited Dazu(A);
  TSumme.Dazu(A)
end;

procedure Verdopple(var A: array of LongInt);
var
  I: LongInt;
begin
  for I := 0 to High(A) do
    A[I] := 2 * A[I]
end;

procedure Negiere(var A: array of LongInt);
var
  I: LongInt;
begin
  for I := 0 to High(A) do
    A[I] := -A[I]
end;

function Falte(A: array of LongInt; const N: string): string;
var
  T: string;
begin
  A[0] := A[0] + High(A);
  Str(A[0], T);
  Falte := N + T
end;

procedure Wende(var A: array of LongInt; V: TVerarbeite);
begin
  V(A)
end;

procedure Spaeter(A: array of LongInt; var B: array of LongInt); forward;

procedure Spaeter(A: array of LongInt; var B: array of LongInt);
begin
  B[0] := A[High(A)]
end;

const
  Werte: array[1..3] of LongInt = (1, 2, 3);
  Tabelle: array[0..1] of TVerarbeite = (Verdopple, Negiere);

var
  P: PSumme;
  D: TDoppelt;
  F: array[5..7] of LongInt;
  V: TVerarbeite;
  G: TFalte;
begin
  P := New(PSumme, Init(Werte, 'eins'));
  WriteLn(P^.S, ' ', P^.Mal(Werte, 10));
  Dispose(P);
  D.Init(Werte, 'z');
  WriteLn(D.S);
  P := @D;
  P^.Dazu(Werte);
  WriteLn(D.S);
  F[5] := 1; F[6] := 2; F[7] := 3;
  V := Verdopple;
  V(F);
  Wende(F, Tabelle[1]);
  Wende(F, V);
  WriteLn(F[5], ' ', F[6], ' ', F[7]);
  G := Falte;
  WriteLn(G(F, 'N='), ' ', G(F[7], 'M='));
  Spaeter(F, F);
  WriteLn(F[5]);
  V := UnitVerarbeite;
  V(F);
  UnitVerarbeite(F);
  WriteLn(F[5], ' ', UnitSumme(Werte), ' ', UnitSumme(F[6]))
end.
