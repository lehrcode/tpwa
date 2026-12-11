program FehlerZeiger;
{ Etappe 45: Selektor ueber einen Zeiger, der nil ist }
type
  PByte = ^Byte;
var
  B: Byte;

procedure Zeige(P: PByte);
begin
  case
    P^ of
    0: WriteLn('null');
    1: WriteLn('eins');
    2: WriteLn('zwei');
    3: WriteLn('drei');
  else
    WriteLn('sonst');
  end;
end;

begin
  B := 2;
  Zeige(@B);
  B := 77;
  Zeige(@B);
  Zeige(nil);
end.
