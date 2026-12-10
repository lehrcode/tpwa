{$R+}
program Aufzaehlung;
{ Bereichsprüfung: Aufzählung und Teilbereich einer Aufzählung }
type
  TTag = (Mo, Di, Mi, Do_, Fr, Sa, So);
  TWerktag = Mo..Fr;
var
  T: TTag;
  W: TWerktag;
begin
  T := Mi;
  W := T;
  WriteLn(Ord(W));
  T := Sa;
  W := T;
  WriteLn('nicht erreicht');
end.
