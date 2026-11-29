program FrDispose;
type
  TFeld = array[1..4] of LongInt;
  PFeld = ^TFeld;
procedure P;
var
  F: TFeld;
  Z: PFeld;
begin
  Z := @F;
  Dispose(Z)
end;
begin
  P
end.
