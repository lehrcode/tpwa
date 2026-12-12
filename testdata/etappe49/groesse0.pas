program Groesse0;
{ Etappe 49: GetMem(P, 0) und New fuer einen Typ der Groesse 0 liefern nil,
  FreeMem(P, 0) tut nichts }
type
  TLeer = record
  end;
var
  P, Q: Pointer;
  L: ^TLeer;
  N: Cardinal;
  I: Integer;
  Frei: Cardinal;

function Zaehle: Cardinal;
begin
  Inc(I);
  Zaehle := 0
end;

begin
  GetMem(Q, 16);
  Frei := MemAvail;
  P := @I;
  GetMem(P, 0);
  WriteLn(P = nil);
  P := @I;
  N := 0;
  GetMem(P, N);
  WriteLn(P = nil);
  L := @I;
  New(L);
  WriteLn(L = nil, ' ', SizeOf(L^));
  Dispose(L);
  FreeMem(Q, 0);
  FreeMem(Q, N);
  P := nil;
  FreeMem(P, N);
  P := @I;
  FreeMem(P, 0);
  I := 0;
  FreeMem(P, Zaehle);
  WriteLn(I, ' ', MemAvail = Frei);
  FreeMem(Q, 16);
  WriteLn(MemAvail > Frei)
end.
