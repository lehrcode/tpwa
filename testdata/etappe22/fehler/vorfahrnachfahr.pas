program VorfahrNachfahr;
{ Vorfahr an Nachfahr ist nicht zuweisungsverträglich }
type
  TA = object
    X: Integer;
  end;
  TB = object(TA)
    Y: Integer;
  end;
var
  A: TA;
  B: TB;
begin
  B := A
end.
