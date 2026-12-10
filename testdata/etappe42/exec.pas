{ Exec gibt es unter wasip1 nicht: Runtime error 1 (Invalid function
  number), wie os/exec in Go unter wasip1. SwapVectors ist ohne Wirkung,
  DosVersion bleibt 5.0. }
program ExecWasi;

uses Dos;

begin
  WriteLn('DosVersion ', Lo(DosVersion), '.', Hi(DosVersion));
  WriteLn('DosExitCode ', DosExitCode);
  SwapVectors;
  Exec('prog.exe', 'a b');
  WriteLn('nie')
end.
