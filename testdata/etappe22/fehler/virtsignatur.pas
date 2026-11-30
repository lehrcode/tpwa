program VirtSignatur;
{ Virtuelle Methode mit anderer Signatur überschrieben }
type
  TA = object
    constructor Init;
    procedure M(X: Integer); virtual;
  end;
  TB = object(TA)
    procedure M(X: LongInt); virtual;
  end;
begin
end.
