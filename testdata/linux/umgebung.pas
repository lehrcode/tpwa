program Umgebung;
{ Argumente, ParamStr(0) und Umgebung unter linux64 }
uses Dos;
var
  I: Integer;
  P: string;
begin
  WriteLn('ParamCount = ', ParamCount);
  for I := 1 to ParamCount do
    WriteLn(I, ': [', ParamStr(I), ']');
  WriteLn('[', ParamStr(ParamCount + 1), ']');
  P := ParamStr(0);
  WriteLn('absolut: ', P[1] = '/', ', endet auf /prog: ', Copy(P, Length(P) - 4, 5) = '/prog');
  WriteLn('EnvCount = ', EnvCount);
  for I := 1 to EnvCount do
    WriteLn(EnvStr(I));
  WriteLn('[', GetEnv('A'), '] [', GetEnv('LEER'), '] [', GetEnv('FEHLT'), '] [', GetEnv('UMLAUT'), ']')
end.
