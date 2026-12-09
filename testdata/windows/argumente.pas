program Argumente;
{ Nur Windows (Etappe 25): Argumente aus GetCommandLineW; ParamStr(0) ist
  der volle Pfad der .exe. }
var
  I: Integer;
  P: string;
begin
  WriteLn(ParamCount);
  for I := 1 to ParamCount do
    WriteLn(I, ': [', ParamStr(I), ']');
  P := ParamStr(0);
  WriteLn(Copy(P, Length(P) - 8, 9), ' ', Pos('\', P) > 0)
end.
