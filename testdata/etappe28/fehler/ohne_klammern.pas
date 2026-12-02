program F;
type TProc = procedure;
procedure Q; begin end;
function Waehle(): TProc; begin Waehle := Q end;
var P: TProc;
begin P := Waehle end.
