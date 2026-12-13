

{ ------------------- Char- und WideChar-Arrays als String (Etappe 54) }

{ Die Count (hoechstens 255) Elemente ab P als UTF-8, auch die #0 darin, wie
  ein Char-Array in TP; nach 255 Bytes abgeschnitten (nur ganze Zeichen). }
function _WideBufToStr(P: PWideChar; Count: LongInt): string;
var
  Buf: array[0..255] of WideChar;
  Part: string;
  I, L: LongInt;
begin
  Move(P^, Buf, Count * 2);
  Buf[Count] := #0;
  Result := '';
  I := 0;
  while True do
  begin
    Part := WideCharToString(@Buf[I]);
    L := 255 - Length(Result);
    if Length(Part) > L then
    begin
      { vor einem Folgebyte (10xxxxxx) nicht trennen }
      while (L > 0) and (Ord(Part[L + 1]) and $C0 = $80) do
        Dec(L);
      Result := Result + Copy(Part, 1, L);
      Exit
    end;
    Result := Result + Part;
    while Ord(Buf[I]) <> 0 do
      Inc(I);
    if (I >= Count) or (Length(Result) = 255) then
      Exit;
    Result := Result + #0;
    Inc(I)
  end
end;

{ S bis vor das erste #0: Char-Arrays als Dateiname und in Val }
function _UpToZero(const S: string): string;
var
  N: LongInt;
begin
  N := Pos(#0, S);
  if N = 0 then
    Result := S
  else
    Result := Copy(S, 1, N - 1)
end;
