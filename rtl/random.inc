{ Random fuer Bereiche ueber High(LongInt). Steht in einer eigenen Datei,
  damit die Zeilennummern von system.pas gleich bleiben. }

{ Random(Range: Int64): Int64 wie Delphi. Bis High(LongInt) wie _Random,
  damit die Folge dieselbe bleibt; darueber zwei Schritte des Generators als
  64-Bit-Zahl U (erst die oberen, dann die unteren 32 Bit), das Ergebnis ist
  der obere Teil von U * Range (wie _Random mit 32 Bit). }
function _Random64(Range: Int64): Int64;
var
  A, B, C, D, T, M1, M2: QWord;
begin
  if Range <= 0 then
    Result := 0
  else if Range <= High(LongInt) then
    Result := _Random(LongInt(Range))
  else
  begin
    RandSeed := RandSeed * 134775813 + 1;
    A := LongWord(RandSeed);
    RandSeed := RandSeed * 134775813 + 1;
    B := LongWord(RandSeed);
    C := QWord(Range) shr 32;
    D := QWord(Range) and $FFFFFFFF;
    T := B * D;
    M1 := A * D + (T shr 32);
    M2 := B * C + (M1 and $FFFFFFFF);
    Result := Int64(A * C + (M1 shr 32) + (M2 shr 32))
  end
end;
