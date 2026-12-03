program AssignedTest;
{ Assigned (BP 7, Delphi; Etappe 29): Zeiger und Prozedurvariablen }
type
  TFunc = function(): Integer;
  PObj = ^TObj;
  TObj = object
    N: Integer;
  end;
var
  P: Pointer;
  Q: ^Integer;
  S: PChar;
  W: PWideChar;
  O: PObj;
  F: TFunc;
  Zaehler: Integer;

function Zaehle(): Integer;
begin
  Inc(Zaehler);
  Zaehle := Zaehler
end;

begin
  WriteLn(Assigned(P), ' ', Assigned(Q), ' ', Assigned(S), ' ', Assigned(W), ' ', Assigned(O), ' ', Assigned(F));
  New(Q);
  S := 'x';
  W := 'y';
  New(O);
  F := Zaehle;
  P := Q;
  Zaehler := 0;
  WriteLn(Assigned(P), ' ', Assigned(Q), ' ', Assigned(S), ' ', Assigned(W), ' ', Assigned(O), ' ', Assigned(F));
  WriteLn('ohne Aufruf: ', Zaehler);
  Dispose(Q);
  Q := nil;
  F := nil;
  WriteLn(Assigned(Q), ' ', Assigned(F))
end.
