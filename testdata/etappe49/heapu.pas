unit HeapU;
{ HeapError-Funktion aus einer Unit: gibt beim ersten Mal eine Reserve frei }
interface

var
  Aufrufe: Integer;

procedure ReserveAnlegen(N: Cardinal);
function ReserveFunc(Size: Cardinal): Integer;

implementation

var
  Reserve: Pointer;
  Groesse: Cardinal;

procedure ReserveAnlegen(N: Cardinal);
begin
  GetMem(Reserve, N);
  Groesse := N
end;

function ReserveFunc(Size: Cardinal): Integer;
begin
  ReserveFunc := 0;
  if Size > 0 then
  begin
    Inc(Aufrufe);
    if Reserve <> nil then
    begin
      FreeMem(Reserve, Groesse);
      Reserve := nil;
      ReserveFunc := 2
    end
    else
      ReserveFunc := 1
  end
end;

end.
