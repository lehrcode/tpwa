program fib;
{ Laufzeitmessung (Etappe 33): rekursiver Fibonacci }

function Fib(N: Integer): Integer;
begin
  if N < 2 then
    Fib := N
  else
    Fib := Fib(N - 1) + Fib(N - 2)
end;

begin
  WriteLn(Fib(32))
end.
