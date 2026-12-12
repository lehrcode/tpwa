unit AtUnit;
{ ohne T+: das Programm aendert daran nichts }
interface
type
  PWert = ^TWert;
  TWert = object
    W: Integer;
  end;
  TWert2 = object(TWert)
    Z: Integer;
  end;
var
  Klein: TWert2;

procedure SetzeBasis(P: Pointer);
procedure ZeigBasis(P: PWert);

implementation

procedure SetzeBasis(P: Pointer);
var Q: ^LongInt; B: Byte;
begin
  B := 0;
  Q := @B;        { T-: Pointer }
  Q := P;
  Inc(Q^);
  {$IFOPT T-} WriteLn('Unit T-'); {$ENDIF}
end;

procedure ZeigBasis(P: PWert);
begin
  WriteLn('W = ', P^.W);
end;

begin
  Klein.W := 3;
end.
