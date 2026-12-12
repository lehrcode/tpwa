program OffenStr;
type
  T = string;
  K = string[5];
  TV = procedure(var S: string; const C: string);
  TS = procedure(var S: string); stdcall;
procedure P(var A, B: OpenString; var C: T; var D: K; E: OpenString; const F: OpenString);
var
  X: LongInt absolute A;
begin
  X := High(A) + High(D)
end;
procedure Q(var S: string); stdcall;
begin
end;
begin
end.
