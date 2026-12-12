program NewTyp;
{ New(PTyp) als Funktion ohne Konstruktor (TP 7.0) }
{$M 16384,0,200000}
type
  PInt = ^Integer;
  PRec = ^TRec;
  TRec = record
    A: Integer;
    Next: PRec
  end;
  PObj = ^TObj;
  TObj = object
    X: Integer;
    constructor Init(AX: Integer);
    procedure Zeige; virtual;
  end;
  PGross = ^TGross;
  TGross = array[1..50000] of Byte;
  PZeiger = Pointer;
var
  P: PInt;
  L, R: PRec;
  O: PObj;
  G: PGross;
  U: Pointer;
  M: LongInt;
  N: Integer;

constructor TObj.Init(AX: Integer);
begin
  X := AX
end;

procedure TObj.Zeige;
begin
  WriteLn('TObj ', X)
end;

function Voll(Size: {$IFDEF MSDOS} Word {$ELSE} Cardinal {$ENDIF}): Integer; {$IFDEF MSDOS} far; {$ENDIF}
begin
  Voll := 1
end;

procedure Fuelle(Q: PInt; W: Integer);
begin
  Q^ := W;
  WriteLn(Q^);
  Dispose(Q)
end;

function Knoten(A: Integer; Next: PRec): PRec;
var
  K: PRec;
begin
  K := New(PRec);
  K^.A := A;
  K^.Next := Next;
  Knoten := K
end;

begin
  M := MemAvail;
  P := New(PInt);
  P^ := 5;
  WriteLn(P^);
  Dispose(P);
  Fuelle(New(PInt), 6);
  P := PInt(New(PInt));
  Dispose(P);
  U := New(PInt);
  WriteLn(U <> nil);
  FreeMem(U, SizeOf(Integer));
  WriteLn(M = MemAvail);

  L := Knoten(1, Knoten(2, nil));
  while L <> nil do
  begin
    Write(L^.A, ' ');
    R := L^.Next;
    Dispose(L);
    L := R
  end;
  WriteLn(M = MemAvail);

  O := New(PObj);
  O^.Init(3);
  O^.Zeige;
  Dispose(O);
  O := New(PObj, Init(4));
  O^.Zeige;
  Dispose(O);

  U := New(PZeiger);
  WriteLn(U = nil);
  WriteLn(New(Pointer) = nil);

  HeapError := @Voll;
  N := 0;
  repeat
    G := New(PGross);
    Inc(N)
  until (G = nil) or (N > 100);
  WriteLn(N > 1, ' ', G = nil)
end.
