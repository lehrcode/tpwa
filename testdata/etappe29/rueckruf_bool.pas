program RueckrufBool;
{ Boolean-Parameter einer Routine mit cdecl/stdcall (Rückruf) werden beim
  Eintritt normalisiert: nur das unterste Byte zählt, wie bei bool in C
  (Etappe 29). Aufgerufen über eine Prozedurvariable mit LongInt-Parameter,
  wie es fremder Code tun könnte. }
type
  TBoolProc = procedure(B: Boolean); cdecl;
  TLongProc = procedure(L: LongInt); cdecl;
  TBoolFunc = function(): Boolean; stdcall;
  TLongFunc = function(): LongInt; stdcall;

procedure Zeige(B: Boolean); cdecl;
begin
  WriteLn(B, ' ', Ord(B), ' ', B = True)
end;

function Roh(): LongInt; stdcall;
begin
  Roh := $100
end;

var
  P: TLongProc;
  F: TBoolFunc;
begin
  P := TLongProc(@Zeige);
  P($100);
  P($102);
  P($01);
  P($FF);
  P(0);
  { Ergebnis als Boolean über einen prozeduralen Typ mit stdcall: nur das
    unterste Byte }
  F := TBoolFunc(@Roh);
  WriteLn(F())
end.
