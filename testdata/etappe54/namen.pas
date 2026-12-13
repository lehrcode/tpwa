program Namen;
{ Puffer in Val und als Dateinamen: bis #0 (gemessen) }
var
  Z: array[0..9] of Char; E: array[1..4] of Char; W: array[0..9] of WideChar;
  I, K: Integer; R: Real; F: Text; S: string;
procedure Load(T: string);
begin FillChar(Z, 10, 0); Move(T[1], Z, Length(T)); Z[8] := 'q' end;
begin
  Load('12'); Val(Z, I, K); WriteLn(I, ' ', K);
  Load('1.5'); Val(Z, R, K); WriteLn(R:0:2, ' ', K);
  E[1] := '3'; E[2] := '4'; E[3] := #0; E[4] := #0; Val(E, I, K); WriteLn(I, ' ', K);
  StringToWideChar('77', W, 10); Val(W, I, K); WriteLn(I, ' ', K);
  {$I-}
  Load('D1'); MkDir(Z); WriteLn(IOResult); ChDir('D1'); WriteLn(IOResult);
  ChDir('..'); WriteLn(IOResult); RmDir(Z); WriteLn(IOResult);
  Load('a.txt'); Assign(F, Z); Rewrite(F); WriteLn(F, Z, '|'); Close(F); WriteLn(IOResult);
  Assign(F, 'a.txt'); Reset(F); ReadLn(F, S); WriteLn(S); Close(F);
  StringToWideChar('ü.txt', W, 10); Rename(F, W); WriteLn(IOResult);
  Assign(F, 'ü.txt'); Erase(F); WriteLn(IOResult)
end.
