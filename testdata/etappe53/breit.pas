program Breit;
{ dasselbe mit WideChar-Arrays und PWideChar (Erweiterung) }
var
  W: array[0..9] of WideChar; P: PWideChar; I: Integer;
begin
  StringToWideChar('Grüße', W, 10);
  P := W + 2; WriteLn(P, ' ', P - W);
  I := 3; WriteLn(W + I, ' ', 1 + W, ' ', W + 4 - 1);
  (W + 1)^ := 'R'; (W + 1)[1] := 'Ü'; WriteLn(W);
  WriteLn((W + 5) - (W + 1), ' ', W + 0 = W)
end.
