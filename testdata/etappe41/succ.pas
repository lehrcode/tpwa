{$R+}
program SuccTest;
{ Bereichsprüfung: Succ und Pred auf Aufzählungen (TP-ANNAHME) }
type
  TAmpel = (Rot, Gelb, Gruen);
var
  A: TAmpel;
  B: Byte;
begin
  A := Rot;
  A := Succ(A);
  WriteLn(Ord(A), ' ', Ord(Pred(A)));
  B := 255;
  WriteLn(Succ(B));     { Byte ist kein Teilbereich: Ergebnis ist Integer }
  A := Gruen;
  WriteLn(Ord(Succ(A)));
  WriteLn('nicht erreicht');
end.
