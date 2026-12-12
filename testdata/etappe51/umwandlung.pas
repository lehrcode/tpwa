{$F+}
program Umwandlung;
{ TFunc(P) und TProc(P) rufen ohne Klammern auf (TP 7.0) }
type
  T = function: Integer;
  U = function: Integer;
  V = function: LongInt;
  W = function: Pointer;
  TP = procedure;
  TS = function: string;
var
  PP: Pointer;
  P: Pointer; G: T; H: V; K: W; L: LongInt; I: Integer;
function F7: Integer; begin Write('<F7>'); F7 := 7 end;
function F9: LongInt; begin Write('<F9>'); F9 := 9 end;
function FP: Pointer; begin Write('<FP>'); FP := nil end;
function FS: string; begin Write('<FS>'); FS := 'str' end;
procedure PR; begin WriteLn('<PR>') end;
begin
  P := @F7; G := F7; H := F9; K := FP;
  L := LongInt(T(P)); WriteLn(L = 7);
  L := LongInt(G); WriteLn(L = 7);
  L := LongInt(H); WriteLn(L = 9);
  WriteLn(Pointer(K) = nil);
  WriteLn(Pointer(G) = P);
  WriteLn(Byte(T(P)));
  WriteLn(U(G) + 1);
  PP := @P; WriteLn(T(PP^));   I := T(P) + T(P) * 2; WriteLn(I);
  T(P);  WriteLn;
  U(G);  WriteLn;
  P := @PR; TP(P); 
  if P <> nil then TP(P) else TP(P);
  P := @FS; WriteLn(TS(P), Length(TS(P)));
  WriteLn(TS(P) + 'x')
end.
