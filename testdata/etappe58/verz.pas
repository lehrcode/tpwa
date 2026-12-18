program Verz;
{ WinDos: CreateDir, SetCurDir, GetCurDir und RemoveDir melden Fehler in
  DosError statt als Laufzeitfehler. Das aktuelle Verzeichnis wird ohne
  den Anfang (das Verzeichnis beim Start) ausgegeben. }
uses WinDos, Strings;
var
  Start, B: array[0..fsPathName] of Char;
  P: PChar;
  F: Text;

procedure Zeige(const Was: string);
var
  T: string;
  I, E: Integer;
begin
  E := DosError;   { GetCurDir setzt DosError }
  GetCurDir(B, 0);
  T := Copy(StrPas(B), StrLen(Start) + 1, 255);
  for I := 1 to Length(T) do
    if T[I] = '\' then
      T[I] := '/';
  if (T <> '') and (T[1] = '/') then
    Delete(T, 1, 1);
  WriteLn(Was, ': DosError ', E, ', [', T, ']')
end;

begin
  P := GetCurDir(Start, 0);
  WriteLn('GetCurDir: ', P = @Start, ' ', DosError, ' ', StrLen(Start) > 0);
  CreateDir('neu');
  Zeige('CreateDir neu');
  CreateDir('neu');
  WriteLn('CreateDir neu (gibt es): ', DosError);
  SetCurDir('neu');
  Zeige('SetCurDir neu');
  CreateDir('tief');
  SetCurDir('tief');
  Zeige('SetCurDir tief');
  SetCurDir('..\..');
  Zeige('SetCurDir ..\..');
  SetCurDir('nichtda');
  Zeige('SetCurDir nichtda');
  Assign(F, 'neu/datei'); Rewrite(F); Close(F);
  RemoveDir('neu');
  WriteLn('RemoveDir neu (nicht leer): ', DosError);
  RemoveDir('neu/tief');
  WriteLn('RemoveDir neu/tief: ', DosError);
  Erase(F);
  RemoveDir('neu');
  WriteLn('RemoveDir neu: ', DosError);
  SetCurDir('neu');
  WriteLn('SetCurDir neu (weg): ', DosError);
  WriteLn('IOResult: ', IOResult)
end.
