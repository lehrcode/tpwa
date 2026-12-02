program F;
type TProc = procedure;
procedure P(); begin end;
var PV: TProc;
begin PV := P() end.
