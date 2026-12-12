program Ohne;
{ Vorgabe T-: @X ist ein Pointer }
type PRec = ^TRec; TRec = record A, B: SmallInt; end;
var I: LongInt; P: PRec; C: ^Char;
begin
  I := $00020001;
  P := @I;
  WriteLn(P^.A, ' ', P^.B);
  C := @I;
  WriteLn(Ord(C^));
end.
