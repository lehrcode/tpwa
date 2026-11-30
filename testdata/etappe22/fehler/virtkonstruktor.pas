program VirtKonstruktor;
{ Konstruktoren sind nie virtuell }
type
  TA = object
    constructor Init; virtual;
  end;
begin
end.
