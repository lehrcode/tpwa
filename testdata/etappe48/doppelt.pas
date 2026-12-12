program Doppelt;
{ @@P ist die Adresse der Prozedurvariable P, @P ihr Wert }
type
  TFunc = function: Integer;
  PFunc = ^TFunc;
  TRec = record
    N: Integer;
    F: TFunc;
  end;
var
  F, G: TFunc;
  P: Pointer;
  R: TRec;
  A: array[1..3] of TFunc;
  Q: PFunc;

function Eins: Integer; begin Eins := 1; end;
function Zwei: Integer; begin Zwei := 2; end;

procedure Setze(Ziel: PFunc; Wert: Pointer);
begin
  Ziel^ := TFunc(Wert);
end;

procedure Innen(var V: TFunc; W: TFunc);
var L: TFunc;
begin
  L := W;
  WriteLn(L, ' ', W, ' ', V);
  Setze(@@L, @Zwei);
  Setze(@@W, @Eins);
  Setze(@@V, @Zwei);
  WriteLn(L, ' ', W, ' ', V);
end;

begin
  F := Eins;
  G := Eins;
  WriteLn(@F = @G, ' ', @@F = @@G, ' ', @@F = nil);
  Setze(@@F, @Zwei);
  WriteLn(F, ' ', G);
  Setze(@@R.F, @Eins);
  Setze(@@A[2], @Zwei);
  WriteLn(R.F, ' ', A[2]);
  Innen(G, Eins);
  WriteLn(G);
  Q := @@A[2];
  P := @@Q^;
  WriteLn(P = @A[2], ' ', P = @@A[2], ' ', Q^);
end.
