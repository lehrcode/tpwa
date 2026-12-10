program Adressen64;
{ Etappe 37: Adressen oberhalb von 4 GB (der Heap nur mit
  AllocationPreference, siehe testdata/README.md; das Image liegt seit
  Etappe 40 ab $400000, unter 2 GB), Zeigerarithmetik in 64 Bit, grosser
  Heap, Arrays mit Index, Copy/Fill bis 64 Byte }
type
  PRec = ^TRec;
  TRec = record
    A: Int64;
    B: array[1..20] of Byte;
    C: Double;
    N: PRec
  end;
var
  G: array[0..99] of LongInt;
  P, Q: PRec;
  X: TRec;
  S, T: string[40];
  I: Integer;
  K: LongInt;
  Buf: array[0..63] of Byte;
  Mehr: array[0..99] of Byte;
  Gross: Pointer;
  A, E: PChar;
begin
  WriteLn(Cardinal(@G) < $80000000, ' ', Cardinal(@G) mod 4 = 0);
  for I := 0 to 99 do
    G[I] := I * I;
  K := 37;
  WriteLn(G[K], ' ', G[K - 1] + G[K + 1], ' ', G[99]);
  New(P);
  P^.A := $123456789AB;
  FillChar(P^.B, SizeOf(P^.B), 7);
  P^.C := 2.5;
  P^.N := nil;
  New(Q);
  Q^ := P^;
  Q^.N := P;
  WriteLn(Q^.A, ' ', Q^.B[20], ' ', Q^.C:0:1, ' ', Q^.N^.A = P^.A, ' ', Q^.N^.N = nil);
  X := Q^;
  WriteLn(X.B[1] + X.B[13], ' ', Cardinal(Q) <> Cardinal(P));
  Dispose(P);
  Dispose(Q);
  S := 'Hallo';
  T := S + ', Welt';
  WriteLn(T, ' ', Length(T));
  for I := 1 to 63 do
  begin
    FillChar(Buf, SizeOf(Buf), 0);
    FillChar(Buf, I, I);
    Move(Buf, Mehr[1], I);
    Mehr[0] := 0;
    if (Buf[I - 1] <> I) or (Buf[I] <> 0) or (Mehr[I] <> I) then
      WriteLn('Fehler bei ', I)
  end;
  { 600 MB am Stück: Anfang und Ende beschreiben, P - Q in 64 Bit }
  GetMem(Gross, 600000000);
  A := Gross;
  E := A + 599999999;
  A^ := 'A';
  E^ := 'E';
  WriteLn(E - A, ' ', (E - 1) - A, ' ', A^, E^, ' ', Int64(E) - Int64(A), ' ', Int64(Gross) > 0);
  FreeMem(Gross, 600000000);
  for I := 0 to 63 do
    Buf[I] := I;
  Move(Buf[0], Buf[3], 40);
  Move(Buf[10], Buf[2], 20);
  for I := 0 to 24 do
    Write(Buf[I], ' ');
  WriteLn
end.
