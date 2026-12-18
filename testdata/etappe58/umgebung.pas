program Umgebung;
{ WinDos: GetArgCount, GetArgStr mit MaxLen und Index ausserhalb,
  GetEnvVar (vorhanden, fehlend, andere Schreibweise, derselbe Zeiger
  beim zweiten Mal). Die Umgebung kommt aus umgebung.env. }
uses WinDos, Strings;
var
  B: array[0..fsPathName] of Char;
  P, Q: PChar;
  I: Integer;

procedure Var_(Name: PChar);
begin
  P := GetEnvVar(Name);
  if P = nil then
    WriteLn('GetEnvVar ', Name, ': nil')
  else
    WriteLn('GetEnvVar ', Name, ': [', P, '] ', StrLen(P))
end;

begin
  WriteLn('GetArgCount ', GetArgCount);
  for I := -1 to GetArgCount + 1 do
  begin
    StrCopy(B, '#');
    P := GetArgStr(B, I, 5);
    if I = 0 then
      WriteLn(I, ': ', P = @B, ' ', StrLen(B) > 0)
    else
      WriteLn(I, ': [', B, '] ', P = @B)
  end;
  StrCopy(B, '#');
  WriteLn('MaxLen 0: [', GetArgStr(B, 1, 0), ']');
  WriteLn('MaxLen 255: [', GetArgStr(B, 3, 255), ']');
  Var_('NAME');
  Var_('name');
  Var_('Pfad');
  Var_('PFAD');
  Var_('FEHLT');
  Var_('NAM');
  Var_('NAME=');
  Var_('');
  P := GetEnvVar('NAME');
  Q := GetEnvVar('NAME');
  WriteLn('derselbe Zeiger: ', P = Q)
end.
