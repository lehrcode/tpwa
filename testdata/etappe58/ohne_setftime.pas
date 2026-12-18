program OhneSetFTime;
uses WinDos;
var
  F: file;
begin
  Assign(F, 'x');
  SetFTime(F, 0)
end.
