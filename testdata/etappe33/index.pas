program index;
{ Array-Elemente als Speicheroperand mit Index (Etappe 33) }
type
  TRec = record
    A, B, C: Integer
  end;
  TFeld = array[-5..5] of Integer;
  PFeld = ^TFeld;
  PInteger = ^Integer;
var
  A0: array[0..9] of Byte;
  A1: array[1..10] of SmallInt;
  A2: TFeld;
  A3: array[1000..1010] of Int64;
  A4: array[1..5] of Double;
  A5: array[1..4] of TRec;
  M: array[1..3, -1..2] of Integer;
  P: PFeld;
  Q: PInteger;
  I, J: Integer;
  St: string;

procedure Fuelle(var F: TFeld; K: Integer);
var
  I: Integer;
begin
  for I := -5 to 5 do
    F[I] := I * K
end;

function SummeFeld(const F: TFeld): Integer;
var
  I, S: Integer;
begin
  S := 0;
  for I := Low(F) to High(F) do
    S := S + F[I];
  SummeFeld := S
end;

procedure Lokal;
var
  L: array[-2..2] of Integer;
  I: Integer;
begin
  for I := -2 to 2 do
    L[I] := I * I;
  for I := 2 downto -2 do
    Write(L[I], ' ');
  WriteLn
end;

function Element(var F: TFeld; I: Integer): Integer;
begin
  Element := F[I - 1] + F[I + 1]
end;

begin
  for I := 0 to 9 do
    A0[I] := I * 30;
  for I := 0 to 9 do
    Write(A0[I], ' ');
  WriteLn;
  for I := 1 to 10 do
    A1[I] := -I * 1000;
  for I := 10 downto 1 do
    Write(A1[I], ' ');
  WriteLn;
  for I := 1000 to 1010 do
    A3[I] := Int64(I) * 1000000000;
  WriteLn(A3[1000], ' ', A3[1005], ' ', A3[1010]);
  for I := 1 to 5 do
    A4[I] := I / 4;
  for I := 1 to 5 do
    Write(A4[I]:0:2, ' ');
  WriteLn;
  for I := 1 to 4 do
  begin
    A5[I].A := I;
    A5[I].B := I * 2;
    A5[I].C := I * 3
  end;
  for I := 1 to 4 do
    Write(A5[I].A + A5[I].B + A5[I].C, ' ');
  WriteLn;
  for I := 1 to 3 do
    for J := -1 to 2 do
      M[I, J] := I * 10 + J;
  for I := 1 to 3 do
  begin
    for J := -1 to 2 do
      Write(M[I, J], ' ');
    WriteLn
  end;
  Fuelle(A2, 3);
  WriteLn(SummeFeld(A2), ' ', Element(A2, 2));
  New(P);
  Fuelle(P^, -2);
  I := 0;
  P^[I] := 99;
  for I := -5 to 5 do
    Write(P^[I], ' ');
  WriteLn;
  Dispose(P);
  J := 2;
  Q := @A2[J];
  Q^ := 1234;
  A2[-5] := 7;
  Inc(A2[J - 1], 5);
  WriteLn(A2[2], ' ', A2[-5], ' ', A2[1]);
  Lokal;
  St := 'abcdef';
  for I := 1 to Length(St) do
    St[I] := Chr(Ord(St[I]) - 32);
  WriteLn(St)
end.
