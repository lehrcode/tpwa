program Rekursion202;
{ Etappe 39: Stapelueberlauf durch Rekursion mit grossen Frames (ueber 4 KB,
  mit Stack-Proben unter Windows) ist Runtime error 202 an der Deklaration
  der Routine; die Exit-Prozedur laeuft nicht mehr (Stack fast erschoepft). }
{$M 262144}
var
  Tiefe: LongInt;

function Tief(N: LongInt): LongInt;
var
  Feld: array[0..1499] of LongInt;
begin
  Inc(Tiefe);
  Feld[N mod 1500] := N;
  Tief := Tief(N + 1) + Feld[N mod 1500]
end;

begin
  WriteLn('vorher');
  WriteLn(Tief(0))
end.
