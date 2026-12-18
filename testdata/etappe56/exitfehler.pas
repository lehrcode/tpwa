program ExitFehler;
{ Etappe 56: Ein Fehler der Hardware in einer Exit-Prozedur (nach einem
  ersten der Hardware) ersetzt den ersten; die Kette läuft weiter. Unter
  linux64 kommt das zweite Signal während des ersten Handlers an. }
type
  PLong = ^LongInt;
var
  A, B: LongInt;
  Alt: Pointer;

procedure Zweite;
begin
  WriteLn('zweite Exit-Prozedur, ExitCode ', ExitCode)
end;

procedure Erste;
var
  P: PLong;
begin
  ExitProc := @Zweite;
  WriteLn('erste Exit-Prozedur, ExitCode ', ExitCode);
  P := Ptr(0, $7FFFFFF0);
  WriteLn(P^)
end;

begin
  ExitProc := @Erste;
  A := 1;
  B := 0;
  WriteLn(A div B)
end.
