{$T+}
program Frueh;
{$T-}
uses Crt;
{$T+}
{$T+}
var C: Char; P: ^Char;
{$T+}
begin
  P := @C;
  C := 'x';
  WriteLn(P^, ' ', {$IFOPT T+} 'T+' {$ELSE} 'T-' {$ENDIF});
end.
