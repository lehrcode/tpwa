{$R+}
program Ergebnis;
{ Bereichsprüfung: Funktionsergebnis über den Namen, Result und Exit(Wert) }
type
  TZiffer = 0..9;
var
  I: Integer;

function Ziffer(N: Integer): TZiffer;
begin
  Ziffer := N mod 10;
end;

function Ziffer2(N: Integer): TZiffer;
begin
  if N < 0 then Exit(0);
  Result := N;
end;

function Ziffer3(N: Integer): TZiffer;
begin
  Exit(N);
end;

begin
  WriteLn(Ziffer(1234), ' ', Ziffer2(-5), ' ', Ziffer2(7), ' ', Ziffer3(9));
  I := 10;
  WriteLn(Ziffer2(I));
  WriteLn('nicht erreicht');
end.
