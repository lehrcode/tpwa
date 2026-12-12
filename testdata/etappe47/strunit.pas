unit StrUnit;
interface
type
  TSetzer = procedure(var S: string; const T: string);
procedure Setze(var S: string; const T: string);
procedure Fuelle(var S: OpenString; C: Char);
implementation
procedure Setze(var S: string; const T: string);
begin
  S := T
end;
{ FillString aus dem Handbuch (S. 112) }
procedure Fuelle;
begin
  S[0] := Chr(High(S));
  FillChar(S[1], High(S), C)
end;
end.
