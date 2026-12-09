{ QWord in Text und Zahl (Etappe 35). Steht in einer eigenen Datei, damit
  die Zeilennummern von system.pas gleich bleiben. }

{ QWord als Dezimalzahl, rechtsbuendig auf Width Zeichen }
function _StrQWord(V: QWord; Width: LongInt): string;
begin
  Result := '';
  repeat
    Result := Chr(48 + LongInt(V mod 10)) + Result;
    V := V div 10
  until V = 0;
  while Length(Result) < Width do
    Result := ' ' + Result
end;

procedure _WriteQWord(var F: TTextRec; V: QWord; Width: LongInt);
begin
  _WriteStr(F, _StrQWord(V, Width), 0)
end;

{ Val fuer QWord: [Leerzeichen] [+] [$] Ziffern, dezimal bis
  18446744073709551615, hexadezimal bis 16 Ziffern. Code ist bei einem
  ungueltigen Zeichen dessen Position, bei Ueberlauf oder einem negativen
  Wert die Laenge von S (wie bei LongWord). }
function _ValQWord(const S: string; var Code: Integer): QWord;
var
  I, N, D, Base, Digits: LongInt;
  V: QWord;
  Neg: Boolean;
begin
  _ValQWord := 0;
  Code := 0;
  N := Length(S);
  I := SkipSign(S, Neg);
  Base := 10;
  if (I <= N) and (S[I] = '$') then
  begin
    Base := 16;
    Inc(I)
  end;
  if I > N then
  begin
    Code := I;
    Exit
  end;
  V := 0;
  Digits := 0;
  while I <= N do
  begin
    D := Digit(S[I]);
    if (D < 0) or (D >= Base) then
    begin
      Code := I;
      Exit
    end;
    if Base = 16 then
    begin
      if (V <> 0) or (D <> 0) then
        Inc(Digits);
      if Digits > 16 then
      begin
        Code := N;
        Exit
      end;
      V := (V shl 4) or QWord(D)
    end
    else
    begin
      if V > (High(QWord) - QWord(D)) div 10 then
      begin
        Code := N;
        Exit
      end;
      V := V * 10 + QWord(D)
    end;
    Inc(I)
  end;
  { TP-ANNAHME: wie bei LongWord ist ein negativer Wert ein Ueberlauf. }
  if Neg and (V <> 0) then
  begin
    Code := N;
    Exit
  end;
  _ValQWord := V
end;

function _ReadQWord(var F: TTextRec): QWord;
var
  T: string;
  Code: Integer;
begin
  _ReadQWord := 0;
  if ReadNumber(F, T) then
  begin
    _ReadQWord := _ValQWord(T, Code);
    if Code <> 0 then
      InOutRes := 106
  end
end;
