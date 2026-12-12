{$F+,T+}
program Klammern;
{ Klammern um Variablen und Zeiger, Selektoren dahinter (TP 7.0) }
type
  TRec = record X, Y: Integer end;
  PRec = ^TRec;
  TObj = object
    N: Integer;
    procedure Show;
    function Twice: Integer;
  end;
var
  I: Integer; R: TRec; P: ^Integer; Q: PRec; O: TObj;
  A: array[1..3] of Integer; S: string; Z: array[0..5] of Char; C: PChar;
  X: Pointer;
procedure TObj.Show; begin WriteLn('Show ', N) end;
function TObj.Twice: Integer; begin Twice := 2 * N end;
function Get: PRec; begin Write('<Get>'); Get := @R end;
procedure Add(var V: Integer); begin V := V + 10 end;
begin
  (I) := 3; P := @I; (P)^ := (P)^ + 1; WriteLn(I, ' ', -(P)^, ' ', ((P))^);
  Integer((@I)^) := 20; WriteLn(Integer((@I)^));
  Add((P)^); Add((I)); Inc((P)^); WriteLn(I);
  R.X := 1; R.Y := 2; (R).X := 5; WriteLn((R).X, (@R = nil));
  Q := @R; (Q)^.Y := 6; WriteLn((PRec(Q))^.Y, ' ', (Get)^.Y);
  (Get)^.X := 8; WriteLn(R.X);
  with (Q)^ do X := X + 1; with (R) do WriteLn(X);
  (A)[1] := 4; (A[2]) := 5; (A)[(A)[1] - 1] := 6; WriteLn((A)[1], A[2], A[3]);
  S := 'abc'; (S)[2] := 'X'; WriteLn((S)[2], S);
  O.N := 21; (O).Show; WriteLn((O).Twice);
  S := 'hallo'#0; Move(S[1], Z, 6); C := @Z[0];
  WriteLn((C + 1)^, (1 + C)^, (C + 1)[2], (C)[0]);
  (C + 1)^ := 'A'; (C + 1)[1] := 'L'; Inc((C + 3)^); FillChar((C + 4)^, 1, '!');
  WriteLn(C, ' ', SizeOf((C + 1)^), ' ', SizeOf((P)^) = SizeOf(I));
  Move((C + 1)^, (C)^, 2); WriteLn(C);
  X := @(C + 1)^; WriteLn(PChar(X)^);
  WriteLn((@I)^ + 1);
  for (I) := 1 to 3 do Write((I)); WriteLn;
  case (P)^ of 3, 4: WriteLn('case') end;
  if (P)^ > 0 then WriteLn('if');
  WriteLn((P)^:5)
end.
