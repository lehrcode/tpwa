{$T+}
program DerefT;
{ @P.Feld mit typisiertem @-Operator: Zeiger auf den Typ des Felds }
type
  TR = record
    A: Integer;
    S: string[5]
  end;
var
  P: ^TR;
  I: ^Integer;
begin
  New(P);
  P.A := 5;
  I := @P.A;
  I^ := I^ + 1;
  WriteLn(P.A, ' ', I = @P^.A)
end.
