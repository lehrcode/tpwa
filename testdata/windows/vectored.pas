program Vectored;
{ Nur Windows (Etappe 39): Eine Zugriffsverletzung im eigenen Code meldet
  der Vectored Exception Handler der Laufzeit, bevor Windows abwickelt;
  ein eigener Filter fuer unbehandelte Ausnahmen (er ersetzt den der
  Laufzeit) kommt deshalb nicht zum Zug. Dazu die Reserve fuer den Stack
  nach einem Ueberlauf (SetThreadStackGuarantee, 32 KB). }

type
  TFilter = function(Info: Pointer): LongInt; stdcall;

function SetUnhandledExceptionFilter(F: TFilter): Pointer; stdcall;
  external 'kernel32.dll' name 'SetUnhandledExceptionFilter';
function SetThreadStackGuarantee(var Size: LongWord): LongWord; stdcall;
  external 'kernel32.dll' name 'SetThreadStackGuarantee';

var
  P: ^LongInt;
  Reserve: LongWord;

function EigenerFilter(Info: Pointer): LongInt; stdcall;
begin
  WriteLn('eigener Filter: falsch');
  Halt(3);
  EigenerFilter := 0
end;

begin
  Reserve := 0;
  SetThreadStackGuarantee(Reserve);
  WriteLn('Reserve: ', Reserve);
  SetUnhandledExceptionFilter(EigenerFilter);
  P := Ptr(0, $7FFFFFF0);
  WriteLn(P^)
end.
