program FrStrDispose;
uses Strings;
var
  P: PChar;
begin
  StrDispose(nil);
  WriteLn('nil ok');
  P := 'Literal';
  StrDispose(P)
end.
