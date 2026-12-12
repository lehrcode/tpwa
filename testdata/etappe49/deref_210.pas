program Deref210;
{ virtueller Aufruf über P.Zeige ohne Konstruktor }
type
  PT = ^T;
  T = object
    constructor Init;
    procedure Zeige; virtual;
  end;
constructor T.Init;
begin
end;
procedure T.Zeige;
begin
  WriteLn('nie')
end;
var
  O: T;
  P: PT;
begin
  P := @O;
  WriteLn('vor');
  P.Zeige
end.
