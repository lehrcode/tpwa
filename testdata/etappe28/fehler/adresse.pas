program F;
function F(): Integer; begin F := 1 end;
var Q: Pointer;
begin Q := @F() end.
