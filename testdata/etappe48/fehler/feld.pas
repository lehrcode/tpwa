program Feld;
{$T+}
type PByte = ^Byte;
var R: record A: SmallInt; end;
procedure Q(P: PByte); begin end;
begin
  Q(@R.A);
end.
