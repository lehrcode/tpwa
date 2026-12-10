{ RunError nimmt ein Byte wie in TP und Delphi, ExitCode ist ein LongInt
  (auch unter win64, wo Integer 64 Bit hat) }
program Signaturen;

var
  Alt: Pointer;
  I: Integer;

procedure Ende;
begin
  ExitProc := Alt;
  WriteLn('Ende: ExitCode ', ExitCode, ', SizeOf ', SizeOf(ExitCode))
end;

begin
  Alt := ExitProc;
  ExitProc := @Ende;
  I := 300;
  RunError(I)
end.
