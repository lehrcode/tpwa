

{ ------------------------------------- HeapError (TP 6.0, Etappe 49) }

type
  { Size = 0 meldet nur, dass ein Block oben am Heap angefuegt wurde }
  THeapFunc = function(Size: Cardinal): Integer;

{ New und GetMem: Groesse 0 ergibt nil. Scheitert die Anforderung,
  entscheidet die Funktion in HeapError: 0 = Runtime error 203, 1 = nil,
  alles andere = noch einmal versuchen; ohne Funktion (nil) gilt 203. Die
  Funktion darf selbst Speicher holen und freigeben. Sie merkt eigene
  Quelltextstellen vor, deshalb wird danach die des Aufrufers wieder
  eingesetzt. }
function _NewMem(Size: Cardinal): Pointer;
var
  P: Pointer;
  F: THeapFunc;
  Top: Cardinal;
  R: Integer;
  Pos: LongInt;
begin
  _NewMem := nil;
  if Size = 0 then
    Exit;
  Pos := _GetPos;
  repeat
    Top := HeapPtr;
    P := _GetMem(Size);
    F := THeapFunc(HeapError);
    if P <> nil then
    begin
      _NewMem := P;
      if (HeapPtr <> Top) and (@F <> nil) then
      begin
        F(0);
        _SetPos(Pos)
      end;
      Exit
    end;
    R := 0;
    if @F <> nil then
    begin
      R := F(Size);
      _SetPos(Pos)
    end;
    if R = 0 then
      _RunError(203)
  until R = 1
end;
