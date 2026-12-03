program LongBoolTest;
{ LongBool (Etappe 29): 4 Byte, jeder Wert ungleich 0 ist True; beim Lesen
  auf False/True normalisiert, True wird als 1 gespeichert. }
type
  PLong = ^LongInt;
  TRec = record
    A: Byte;
    L: LongBool;
    B: Boolean;
  end;
var
  L, M: LongBool;
  B: Boolean;
  R: TRec;
  F: file of LongBool;
  I: LongInt;

procedure Setze(var V: LongBool; W: Boolean);
begin
  V := W
end;

function Nicht(V: LongBool): LongBool;
begin
  Nicht := not V
end;

begin
  L := True;
  WriteLn(L, ' ', PLong(@L)^, ' ', SizeOf(LongBool), ' ', SizeOf(R), ' ', Ord(L));
  B := L;
  M := B;
  WriteLn(B, ' ', M);
  L := LongBool(2);
  WriteLn(L, ' ', Ord(L), ' ', L = True, ' ', L = B, ' ', L <> False);
  PLong(@L)^ := -1;
  WriteLn(L, ' ', Ord(L), ' ', not L, ' ', L and B, ' ', L or False, ' ', L xor B);
  FillChar(R, SizeOf(R), $AA);
  WriteLn(R.L, ' ', Ord(R.L), ' ', R.L = True);
  PLong(@L)^ := 0;
  WriteLn(L, ' ', Low(LongBool), ' ', High(LongBool), ' ', LongBool(0), ' ', LongBool(-5));
  Setze(M, False);
  WriteLn(M, ' ', Nicht(M), ' ', Nicht(LongBool(7)));
  if Nicht(False) then
    WriteLn('if');
  while not M do
    M := True;
  repeat
  until M;
  WriteLn(M:6, '|', False:6, '|');
  Assign(F, 'lb.dat');
  Rewrite(F);
  Write(F, M);
  L := False;
  Write(F, L);
  Reset(F);
  Read(F, L);
  WriteLn(L, ' ', FileSize(F));
  Close(F);
  I := Ord(LongBool(100)) + Ord(True);
  WriteLn(I)
end.
