{$T-}
program Puffer;
{ Null-basierte Char-Arrays als Operand von + und - (TP 7.0); Vorgaben der
  Schalter Q, G und Y in IFOPT }
type
  TBuf = array[0..9] of Char;
  TRec = record N: Integer; A: TBuf end;
const
  Fest: array[0..3] of Char = 'xyz'#0;
var
  B: TBuf; P: PChar; Q: ^TBuf; R: TRec; I: Integer; W: Word; L: LongInt;
  M: array[0..1] of TBuf; X: Pointer;
procedure Show(S: PChar); begin Write('[', S, ']') end;
procedure Lokal(A: TBuf; var V: TBuf);
var C: TBuf;
  procedure Innen;
  begin
    C := A; (C + 1)^ := '-'; Show(C + 0); Show(A + 2); Show(V + 4); WriteLn
  end;
begin
  Innen
end;
begin
  FillChar(B, SizeOf(B), 0); FillChar(M, SizeOf(M), 0);
  for I := 0 to 7 do B[I] := Chr(Ord('a') + I);
  P := B + 7; WriteLn(P, ' ', P - B, ' ', P[0]);
  P := 3 + B; WriteLn(P);
  I := 2; W := 4; L := 5;
  WriteLn(B + I, ' ', B + W, ' ', B + L, ' ', B + 1 + 2);
  P := B + 5 - 2; WriteLn(P);
  P := B - 3; WriteLn(P + 3);
  Q := @B; WriteLn(Q^ + 6);
  R.A := B; WriteLn(R.A + 5);
  with R do WriteLn(A + I);
  M[1] := B; WriteLn(M[1] + 1, ' ', M[I - 1] + 3);
  (B + 1)^ := 'B'; (B + 1)[1] := 'C'; Inc((B + 3)^); WriteLn(B);
  WriteLn((B + 4)^, (B + 4)[1]);
  I := (B + 5) - B; WriteLn(I, ' ', B - (B + 5), ' ', (B + 5) - (B + 1));
  WriteLn(B + 0 = B, ' ', B = B + 1, ' ', B + 1 <> nil);
  WriteLn(Fest + 1);
  X := B + 6; WriteLn(PChar(X));
  Show(B + 2); Show(B); WriteLn;
  Lokal(B, B);
  {$IFOPT Q-} Write('Q- '); {$ENDIF} {$IFOPT Q+} Write('Q+ '); {$ENDIF}
  {$IFOPT G-} Write('G- '); {$ENDIF} {$IFOPT G+} Write('G+ '); {$ENDIF}
  {$IFOPT Y+} Write('Y+ '); {$ENDIF} {$IFOPT Y-} Write('Y- '); {$ENDIF}
  {$Q+} {$IFOPT Q+} Write('Q+ '); {$ENDIF} {$Q-}
  WriteLn
end.
