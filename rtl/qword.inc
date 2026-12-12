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

{ Val fuer QWord: dezimal bis 18446744073709551615, hexadezimal bis 16
  Ziffern. TP-ANNAHME: Wie bei LongWord ist ein negativer Wert ein
  Ueberlauf. }
function _ValQWord(const S: string; var Code: Integer): QWord;
var
  Neg: Boolean;
begin
  _ValQWord := ValMagnitude(S, Code, Neg, High(QWord), 0, 16)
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
