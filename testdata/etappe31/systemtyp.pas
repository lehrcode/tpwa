program SystemTyp;
{ Qualifizierte Typnamen aus System (auch aus rtl/system.pas, Etappe 31) }
var
  A: System.PChar;
  B: System.PWideChar;
  C: System.Integer;
begin
  A := 'Hallo';
  B := 'Welt';
  C := 42;
  WriteLn(A, ' ', B, ' ', C)
end.
