program Extern;
{ Objekte sind an der Grenze zu external nicht erlaubt }
type
  TA = object
    X: Integer;
  end;

procedure Q(const A: TA); external 'test' name 'q';

begin
end.
