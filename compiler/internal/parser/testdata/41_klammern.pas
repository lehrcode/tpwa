program Klammern;
{ leere Klammern (Etappe 28) }
type
  T = function(): Integer; stdcall;
procedure P();
begin
end;
begin
  P();
  WriteLn()
end.
