program Breit;
{ WideChar-Arrays als String-Wert (UTF-8) und als PWideChar-Konstante (Erweiterung) }
type TW = array[0..5] of WideChar;
const F: array[0..3] of WideChar = 'fün'#0;
var
  W: TW; E: array[1..3] of WideChar; G: array[1..200] of WideChar; S: string; T: string[4]; I: Integer;
const
  P: PWideChar = W; P1: PWideChar = W + 1; P2: PWideChar = F + 2;
  L: array[0..1] of PWideChar = (W + 2, 'ä');
var
  V: PWideChar = F;
procedure Show(const S: string);
var I: Integer;
begin
  Write(Length(S), ':');
  for I := 1 to Length(S) do if S[I] = #0 then Write('#0') else Write(S[I]);
  WriteLn
end;
procedure Lokal; var Q: PWideChar = W + 1; begin WriteLn(Q) end;
begin
  StringToWideChar('Größe', W, 6);
  E[1] := 'ä'; E[2] := #0; E[3] := '€';
  WriteLn(P, ' ', P1, ' ', P2, ' ', L[0], ' ', L[1], ' ', V); Lokal;
  Show(W); Show(E); Show(W + 'x'); Show('x' + E + W); S := W; Show(S); T := E; Show(T);
  WriteLn(E, '|', W, '|', E: 8, '|', W: 8);
  WriteLn(E = 'ä'#0'€', ' ', W = 'Größe', ' ', W = 'Größe'#0, ' ', Length(E), ' ', Pos('ß', W));
  WriteLn(Copy(W, 1, 4), ' ', E > W);
  E[1] := WideChar($D83D); E[2] := WideChar($DE00); Show(E);
  for I := 1 to 200 do G[I] := '€';
  S := G; WriteLn(Length(S), ' ', S = G, ' ', Copy(S, 253, 3));
  G[85] := 'ä'; G[86] := #0; S := G; WriteLn(Length(S), ' ', Ord(S[255]), ' ', Ord(S[254]));
  S := 'a' + G; WriteLn(Length(S))
end.
