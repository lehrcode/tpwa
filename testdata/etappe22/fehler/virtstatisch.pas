program VirtStatisch;
{ Virtuelle Methode statisch überdeckt }
type
  TA = object
    constructor Init;
    procedure M; virtual;
  end;
  TB = object(TA)
    procedure M;
  end;
begin
end.
