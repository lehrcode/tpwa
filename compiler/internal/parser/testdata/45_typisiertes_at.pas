{$T-}
program TypisiertesAt;
{$T+}
type TProc = procedure;
var I: Integer; P: ^Integer; Q: TProc; Z: Pointer;
begin
  P := @I;
  Z := @@Q
end.
