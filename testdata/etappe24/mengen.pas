program Mengen;
{ Mengen unter win32 mit SSE2: Vereinigung, Schnitt, Differenz,
  Vergleiche und in. }
type
  TFarbe = (Rot, Gruen, Blau, Gelb);
  TBytes = set of Byte;
var
  A, B, C: TBytes;
  F: set of TFarbe;
  Ch: set of Char;
  I: Integer;

procedure Show(const S: string; M: TBytes);
var
  I: Integer;
begin
  Write(S, ':');
  for I := 0 to 255 do
    if I in M then
      Write(' ', I);
  WriteLn
end;

begin
  A := [1, 3, 5, 200, 255];
  B := [3, 4, 5, 128, 255];
  Show('A+B', A + B);
  Show('A*B', A * B);
  Show('A-B', A - B);
  Show('B-A', B - A);
  C := A;
  WriteLn(A = C, ' ', A <> B, ' ', [3, 5] <= A, ' ', [3, 4] <= A, ' ', A >= [1, 200], ' ', A = [], ' ', [] <= A);
  WriteLn(200 in A, ' ', 4 in A, ' ', 255 in A * B, ' ', 0 in A);
  F := [Rot, Blau];
  F := F + [Gelb] - [Rot];
  WriteLn(Rot in F, ' ', Blau in F, ' ', Gelb in F, ' ', F = [Blau, Gelb]);
  Ch := ['a'..'z', 'A'..'Z'];
  I := 0;
  while I < 128 do
  begin
    if Chr(I) in Ch - ['b'..'y', 'B'..'Y'] then
      Write(Chr(I));
    Inc(I)
  end;
  WriteLn;
  A := [];
  for I := 1 to 10 do
    A := A + [I * I];
  Show('Quadrate', A)
end.
