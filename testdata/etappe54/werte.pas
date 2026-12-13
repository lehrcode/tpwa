{ Char-Arrays als String-Wert: alle Elemente, auch #0 (Ausgabe wie TP 7.0) }
program Werte;
var Z, Z2: array[0..5] of Char; E, E2: array[1..4] of Char; S: string; P: PChar;
  T: string[3]; C: Char; I, K: Integer; Big: array[0..254] of Char; N: array[0..0] of Char;
procedure W(const A: string);
var I: Integer;
begin Write(Length(A), ':'); for I := 1 to Length(A) do
  if A[I] < ' ' then Write('#', Ord(A[I])) else Write(A[I]); WriteLn end;
procedure V(A: string); begin A[1] := '!'; W(A) end;
procedure PC(A: PChar); begin WriteLn('PC ', A) end;
begin
  FillChar(Z, 6, 0); Z[0] := 'a'; Z[1] := 'b'; Z2 := Z; Z2[4] := 'z';
  E[1] := '1'; E[2] := '2'; E[3] := #0; E[4] := '4'; E2 := E;
  S := Z; W(S); S := E; W(S); S := Z + 'x'; W(S); S := E + 'x'; W(S);
  S := 'a' + Z + E; W(S); S := Z + Z; W(S);
  T := E; W(T); T := Z; W(T); W(Z); W(E); V(Z); V(E); W(E + Z); PC(Z);
  WriteLn(Length(Z), ' ', Length(E), ' ', Pos('b', Z), ' ', Pos('4', E));
  W(Copy(E, 2, 3)); W(Copy(Z, 2, 3)); W(Concat(Z, E));
  WriteLn(Z = 'ab', ' ', Z = 'ab'#0#0#0#0, ' ', Z = Z2, ' ', E = E2, ' ', Z < Z2);
  WriteLn(E = '12'#0'4', ' ', E < '2', ' ', 'ab' = Z, ' ', Z > 'ab');
  S := 'ab'; WriteLn(Z = S, ' ', S < Z); C := 'a'; N[0] := 'a';
  WriteLn(N = C, ' ', N = 'a', ' ', Z = C);
  P := Z; WriteLn(P = Z, ' ', Z = P);
  Write(Z, '|'); Write(E, '|'); Write(Z: 8, '|'); Write(E: 8, '|'); WriteLn(Z + '|');
  E[1] := '4'; E[2] := '2'; E[3] := ' '; E[4] := ' ';
  Val(E, I, K); WriteLn(I, ' ', K); E[3] := '1'; E[4] := '0'; Val(E, I, K); WriteLn(I, ' ', K);
  FillChar(Z, 6, 0); Z[0] := '7'; Val(Z, I, K); WriteLn(I, ' ', K);
  FillChar(Big, 255, 'q'); S := Big; WriteLn(Length(S)); S := Big + 'xy'; WriteLn(Length(S), S[255]);
  S := 'xy' + Big; WriteLn(Length(S), S[1], S[255]);
  S := 'uv'; Insert(E, S, 2); W(S);
  for C := 'a' to 'a' do; case Z[0] of '7': WriteLn('ok') end
end.
