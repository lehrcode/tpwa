{$F+}
program Formen;
{ Weitere Formen von Aufrufen ueber eine Umwandlung (TP 7.0) }
type
  TProc = procedure;
  TInt = function: Integer;
  TReal = function: Real;
  TStr = function: string;
  TPtr = function: PChar;
  TRec = record X, Y: Integer end;
  PRec = ^TRec;
  TGet = function: PRec;
  TBytes = array[1..{$IFDEF CPU64}8{$ELSE}4{$ENDIF}] of Byte;
  TObj = object
    F: Pointer;
    function Run: Integer;
  end;
var
  P: Pointer;
  B, B2: TBytes;
  A: array[1..3] of Pointer;
  R: record F: Pointer end;
  Z: array[0..3] of Char;
  Rec: TRec;
  G: TInt;
  O: TObj;
  I: Integer;
  S: string;
function Three: Integer; begin Write('*'); Three := 3 end;
function Half: Real; begin Half := 2.5 end;
function Name: string; begin Name := 'Name' end;
function Text1: PChar; begin Text1 := @Z[0] end;
function GetRec: PRec; begin GetRec := @Rec end;
procedure Hello; begin Write('Hallo ') end;
procedure Show(I: Integer); begin WriteLn('Show ', I) end;
procedure ShowF(F: TInt); begin WriteLn('ShowF ', F) end;
procedure CallIt(const Q: Pointer); begin TProc(Q) end;
procedure CallVar(var Q); begin TProc(Q) end;
function TObj.Run: Integer; begin Run := TInt(F) + 1 end;
procedure Local;
var L: Pointer;
  function Inner: Integer; begin Inner := TInt(L) * 2 end;
begin
  L := @Three; WriteLn(Inner); WriteLn(TInt(L));
  L := @Hello; TProc(L); TProc((L)); WriteLn
end;
begin
  P := @Three;
  Move(P, B, SizeOf(P)); A[2] := P; R.F := P; O.F := P; G := Three;
  WriteLn(TInt(B), TInt(A[2]), TInt(R.F), O.Run);
  Show(TInt(P)); ShowF(TInt(P)); Show(-TInt(P)); Show((TInt(P)));
  case TInt(P) of 3: WriteLn('drei') end;
  for I := TInt(P) to TInt(P) + 1 do Write(I, ' '); WriteLn;
  if (TInt(P) = 3) and (TInt(P) in [1..3]) then WriteLn('gleich');
  WriteLn(TInt(P):4, Ord(TInt(P)), Succ(TInt(P)), Abs(TInt(P)));
  S := Copy('abcdef', TInt(P), 2); WriteLn(S);
  WriteLn(@TInt(P) = P, ' ', Assigned(TInt(P)));
  B2 := TBytes(G); P := nil; Move(B2, P, SizeOf(P)); WriteLn(P = @Three);
  P := @Half; WriteLn(TReal(P):0:2, ' ', Trunc(TReal(P)), ' ', TReal(P) * 2:0:1);
  P := @Name; S := TStr(P) + '!'; WriteLn(S, ' ', Length(TStr(P)), ' ', TStr(P) = 'Name');
  Z[0] := 'a'; Z[1] := 'b'; Z[2] := #0;
  P := @Text1; WriteLn(TPtr(P)^, TPtr(P)[1], ' ', TPtr(P) + 1, ' ', TPtr(P));
  P := @GetRec; TGet(P)^.X := 7; WriteLn(TGet(P)^.X, Rec.X);
  with TGet(P)^ do Y := 8; WriteLn(Rec.Y);
  P := @Hello; CallIt(P); CallVar(P); Move(P, B, SizeOf(P)); TProc(B);
  if P <> nil then TProc(P) else TProc(P);
  A[1] := P; P := @A[1];
  repeat TProc(P^) until True; WriteLn;
  Local
end.
