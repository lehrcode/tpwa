program WFrDispose;
uses WideStrUtils;
var
  P: PWideChar;
begin
  WStrDispose(nil);
  WriteLn('nil ok');
  P := 'Literal';
  WStrDispose(P)
end.
