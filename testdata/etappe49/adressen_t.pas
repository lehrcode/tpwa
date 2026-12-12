{$T+}
program AdressenT;
{ @Typ.Methode und @Routine bleiben mit $T+ ein Pointer }
type
  TObj = object
    procedure M;
  end;

procedure TObj.M;
begin
end;

procedure Aussen;
var
  I: ^Integer;
  B: ^Byte;

  procedure Innen;
  begin
  end;

begin
  I := @TObj.M;
  B := @TObj.M;
  WriteLn(Pointer(I) = Pointer(B));
  I := @Innen;
  B := @Innen;
  WriteLn(Pointer(I) = Pointer(B), ' ', Pointer(I) <> @TObj.M)
end;

begin
  Aussen
end.
