program AusnahmeRegister;
{ Nur Windows (Etappe 40): Ausnahme in fremdem Code (RtlMoveMemory mit
  nil), waehrend jeder Pascal-Frame darunter Registervariablen hat. Windows
  wickelt durch die gesicherten Register (UWOP_SAVE_NONVOL/SAVE_XMM128)
  bis zum Filter fuer unbehandelte Ausnahmen ab: Runtime error 216 an der
  Stelle des Aufrufs, danach die Exit-Prozedur. }

procedure RtlMoveMemory(Dst, Src: Pointer; Len: Cardinal); stdcall; external 'kernel32.dll' name 'RtlMoveMemory';

var
  X: Int64;
  Tiefe: Integer;

procedure Ende;
begin
  WriteLn('Exit-Prozedur, ExitCode ', ExitCode, ', Tiefe ', Tiefe)
end;

procedure Kopiere(N: Integer; F: Double);
var
  I, S: Integer;
  D: Double;
begin
  S := 0;
  D := F;
  for I := 1 to N do
  begin
    S := S + I;
    D := D * 1.25
  end;
  Tiefe := Tiefe + 1;
  if N > 0 then
    Kopiere(N - 1, D + S)
  else
    RtlMoveMemory(nil, @X, SizeOf(X))
end;

var
  I, S: Integer;
begin
  ExitProc := @Ende;
  S := 0;
  for I := 1 to 10 do
    S := S + I;
  X := S;
  Kopiere(5, 1.5);
  WriteLn('nicht erreicht ', S)
end.
