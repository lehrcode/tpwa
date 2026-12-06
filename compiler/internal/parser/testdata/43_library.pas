library Mathe;

uses
  System;

var
  library, exports: Integer;

function Quadrat(X: LongInt): LongInt;
begin
  Quadrat := X * X
end;

exports
  Quadrat,
  Quadrat name 'square',
  System.UTF8Length,
  System.UTF8Length name 'u8len';

begin
  library := 1;
  exports := 2
end.
