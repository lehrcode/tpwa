{ Umgebungsvariable nach Namen (Etappe 43), fuer die Units Dos und Crt.
  Steht in einer eigenen Datei, damit die Zeilennummern von system.pas
  gleich bleiben.
  TP-ANNAHME: zuerst der exakte Name, dann ohne Ruecksicht auf Gross-/
  Kleinschreibung (DOS speicherte die Namen gross); fehlt der Name, ''. }
function _GetEnv(const Name: string): string;
var
  I, P: Integer;
  S, Upper, Key: string;
  Found: Boolean;

  function UpperOf(const T: string): string;
  var
    K: Integer;
  begin
    Result := T;
    for K := 1 to Length(Result) do
      Result[K] := UpCase(Result[K])
  end;

begin
  Result := '';
  Found := False;
  Upper := UpperOf(Name);
  for I := 1 to _EnvCount do
  begin
    S := _EnvStr(I);
    P := Pos('=', S);
    if P = 0 then
      P := Length(S) + 1;
    Key := Copy(S, 1, P - 1);
    if Key = Name then
    begin
      Result := Copy(S, P + 1, 255);
      Exit
    end;
    if not Found and (UpperOf(Key) = Upper) then
    begin
      Result := Copy(S, P + 1, 255);
      Found := True
    end
  end
end;
