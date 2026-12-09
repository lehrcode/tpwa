program AusnahmeDll;
{ Nur Windows (Etappe 39): Ausnahmen in fremdem Code. lstrlenW faengt eine
  Zugriffsverletzung selbst ab (liefert 0), die Laufzeit darf sie nicht als
  Fehler deuten. RtlMoveMemory mit nil faengt niemand: Runtime error 216 an
  der Stelle des Aufrufs, danach die Exit-Prozedur. }

function lstrlenW(S: Pointer): LongInt; stdcall; external 'kernel32.dll' name 'lstrlenW';
procedure RtlMoveMemory(Dst, Src: Pointer; Len: Cardinal); stdcall; external 'kernel32.dll' name 'RtlMoveMemory';

var
  X: Int64;

procedure Ende;
begin
  WriteLn('Exit-Prozedur, ExitCode ', ExitCode)
end;

procedure Kopiere(Tiefe: Integer);
begin
  if Tiefe > 0 then
    Kopiere(Tiefe - 1)
  else
    RtlMoveMemory(nil, @X, SizeOf(X))
end;

begin
  ExitProc := @Ende;
  WriteLn('lstrlenW: ', lstrlenW(Pointer(8)));
  X := 42;
  Kopiere(5);
  WriteLn('nicht erreicht')
end.
