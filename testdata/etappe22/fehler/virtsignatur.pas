program VirtSignatur;
{ Virtuelle Methode mit anderer Signatur überschrieben }
type
  TA = object
    constructor Init;
    procedure M(X: Integer); virtual;
  end;
  TB = object(TA)
    procedure M(X: Word); virtual;
  end;
begin
end.
