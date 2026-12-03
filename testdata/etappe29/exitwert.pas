program ExitWert;
{ Exit(Wert) wie in Delphi 2009 (Etappe 29) }
type
  TPunkt = record
    X, Y: Integer;
  end;

function Teiler(N: Integer): Integer;
var
  I: Integer;
begin
  for I := 2 to N - 1 do
    if N mod I = 0 then
      Exit(I);
  Teiler := N
end;

function Name(N: Integer): string;
begin
  case N of
    1: Exit('eins');
    2: Exit('zwei')
  end;
  Name := '?'
end;

function Punkt(X: Integer): TPunkt;
var
  P: TPunkt;
begin
  P.X := X;
  P.Y := -X;
  Exit(P)
end;

function Real3(): Real;
begin
  Exit(3)
end;

function Aussen(N: Integer): Integer;
  function Innen(K: Integer): Integer;
  begin
    if K > 10 then
      Exit(K - 10);
    Innen := K
  end;
begin
  Aussen := Innen(N) * 2
end;

procedure P;
begin
  WriteLn('P vor Exit');
  Exit();
  WriteLn('nie')
end;

begin
  WriteLn(Teiler(91), ' ', Teiler(97), ' ', Name(2), ' ', Name(5));
  WriteLn(Punkt(4).X, ' ', Punkt(4).Y, ' ', Real3():0:1, ' ', Aussen(15), ' ', Aussen(3));
  P;
  Exit;
  WriteLn('nie')
end.
