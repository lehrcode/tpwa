program Zeiger;
{ P^ mit P: Pointer ist eine Variable ohne Typ (TP 7.0) }
type
  PInt = ^Integer;
  TRec = record
    A: Byte;
    B: Char
  end;
  TArr = array[1..4] of Byte;
  TStr = string[10];
  TSet = set of 0..15;
  TProc = procedure;
  TObj = object
    X: Byte;
    procedure Zeige;
  end;
const
  K: Pointer = nil;
var
  P, Q: Pointer;
  PP: ^Pointer;
  A, C: TArr;
  R: record
    P: Pointer
  end;
  L: array[1..2] of Pointer;
  I: Integer;
  S: string;
  X: Real;
  O: TObj;
  Pr: TProc;

procedure TObj.Zeige;
begin
  WriteLn('Objekt ', X)
end;

procedure Hallo; {$IFDEF MSDOS} far; {$ENDIF}
begin
  WriteLn('Hallo')
end;

procedure Zeigen;
var
  J: Integer;
begin
  for J := 1 to 4 do
    Write(A[J], ' ');
  WriteLn
end;

function Adr: Pointer;
begin
  Adr := @A
end;

procedure Setze(var V; N, W: Integer);
begin
  WriteLn('SizeOf(V): ', SizeOf(V));
  FillChar(V, N, W)
end;

procedure Lies(const V);
begin
  WriteLn('Lies: ', TArr(V)[2])
end;

procedure Plus(var B: Byte);
begin
  B := B + 1
end;

begin
  P := @A;
  WriteLn('SizeOf(P^): ', SizeOf(P^));
  FillChar(P^, 4, 1);
  Zeigen;
  Q := @C;
  FillChar(Q^, 4, 7);
  Move(Q^, P^, 2);
  Zeigen;
  Move(P^, C, 4);
  WriteLn(C[1], C[2], C[3], C[4]);

  { jeder Ausdruck vom Typ Pointer }
  FillChar(Adr^, 1, 9);
  R.P := @A[2];
  FillChar(R.P^, 1, 8);
  L[1] := @A[3];
  FillChar(L[1]^, 1, 5);
  PP := @L[1];
  WriteLn(Byte(PP^^));
  FillChar(Pointer(L[1])^, 1, 6);
  Zeigen;

  { Parameter ohne Typ }
  Setze(P^, 2, 3);
  Lies(P^);
  Lies(Adr^);
  Zeigen;

  { Umwandlungen }
  Byte(P^) := 10;
  Inc(Byte(P^));
  Plus(Byte(P^));
  WriteLn(Byte(P^), ' ', A[1]);
  TRec(P^).B := 'A';
  with TRec(P^) do
    WriteLn(A, B);
  TArr(P^)[3] := 33;
  Zeigen;
  P := @I;
  Integer(P^) := 5;
  Integer(P^) := Integer(P^) + 1;
  WriteLn(I);
  P := @S;
  S := 'abc';
  WriteLn(string(P^), ' ', TStr(P^), ' ', Length(string(P^)));
  string(P^) := 'neu';
  WriteLn(S);
  X := 1.5;
  P := @X;
  WriteLn(Real(P^):0:2);
  P := @Q;
  Pointer(P^) := @I;
  WriteLn(Q = @I, ' ', PInt(P^)^);
  PInt(P^)^ := 77;
  WriteLn(I);
  O.X := 4;
  P := @O;
  TObj(P^).Zeige;
  Pr := Hallo;
  P := @@Pr;
  Pr := TProc(P^);
  Pr;
  I := 0;
  P := @I;
  TSet(P^) := [];

  { Adressen }
  WriteLn(@P^ = P, ' ', Addr(P^) = P, ' ', Ofs(P^) = Ofs(I), ' ', @K^ = nil);

  { Groesse 0 }
  New(P);
  WriteLn(P = nil);
  Dispose(P);
  P := @I;
  Dispose(P);
  WriteLn(P = @I);
  GetMem(P, 0);
  FillChar(P^, 0, 1);
  Move(P^, A, 0);
  Move(A, P^, 0);
  WriteLn('fertig')
end.
