program Groesse0Fehler;
{ FreeMem(nil, N) mit N > 0 bleibt Runtime error 204 }
var
  P: Pointer;
  N: Cardinal;
begin
  P := nil;
  N := 0;
  FreeMem(P, N);
  N := 8;
  WriteLn('vor');
  FreeMem(P, N)
end.
