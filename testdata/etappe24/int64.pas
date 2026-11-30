program Int64Test;
{ Int64 unter win32: Registerpaare, Hilfsroutinen fuer *, div, mod,
  Schieben ueber 32 Bit, Vergleiche mit gleicher oberer Haelfte. }
var
  A, B, C: Int64;
  I, N: Integer;
  W: LongInt;

function Twice(X: Int64): Int64;
begin
  Twice := X + X
end;

procedure Show(const S: string; X: Int64);
begin
  WriteLn(S, ' ', X)
end;

begin
  A := 3000000000;
  B := -7;
  Show('add', A + B);
  Show('sub', B - A);
  Show('mul', A * B);
  Show('mul2', A * A);
  Show('div', A div B);
  Show('mod', A mod B);
  Show('div-', (-A) div 7);
  Show('mod-', (-A) mod 7);
  Show('and', A and $FFFF);
  Show('or', A or 1);
  Show('xor', A xor -1);
  Show('neg', -A);
  for I := 0 to 4 do
  begin
    N := I * 16 - 1;
    if N < 0 then N := 0;
    Write(N, ': ', Int64(1) shl N, ' ', A shr N, ' ');
  end;
  WriteLn;
  Show('shl33', A shl 33);
  Show('shr33', A shr 33);
  Show('shl0', A shl 0);
  C := $100000000;
  WriteLn(C > $FFFFFFFF, ' ', C - 1 < C, ' ', Int64(-1) < 0, ' ', Int64($80000000) > 0);
  WriteLn(A = 3000000000, ' ', A <> A, ' ', B <= -7, ' ', B >= -6);
  C := $7FFFFFFFFFFFFFFF;
  Show('max', C);
  Show('min', -C - 1);
  Show('mindiv', (-C - 1) div 2);
  Show('minmod', (-C - 1) mod 10);
  W := 123456;
  Show('ext', W * Int64(W));
  W := A;
  WriteLn('wrap ', W);
  Show('twice', Twice(A));
  Show('real', Trunc(A / 7.0));
  Show('round', Round(A / 7.0));
  WriteLn(A / 2:0:1);
  C := 0;
  for I := 1 to 20 do
    C := C * 10 + I mod 10;
  Show('loop', C);
end.
