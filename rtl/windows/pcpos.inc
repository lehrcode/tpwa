{ Teil von system.pas (Windows, Etappe 34/36; PCPos auch Linux, Etappe 56):
  Stellen der Laufzeitfehler ueber Code-Adressen. Eingebunden mit $I, damit die Zeilen der uebrigen
  Laufzeit (und damit die Stellen unter wasip1) gleich bleiben. Die Tabelle
  der Code-Adressen hat je Eintrag den Versatz in .text (LongWord) und die
  Stelle ab diesem Versatz (LongInt), aufsteigend sortiert. }
type
  PLongWord = ^LongWord;

{ Stelle zur Code-Adresse Addr aus der Tabelle (Etappe 34): 0 = keine
  (ausserhalb von .text oder die vorgemerkte), -1 = die des Aufrufers ueber
  [ebp+4] bzw. [rbp+8], -2 = die des Aufrufers ueber [esp] bzw. [rsp] }
function PCPos(Addr: Cardinal): LongInt;
var
  T, Lo, Hi, Mid: Cardinal;
begin
  PCPos := 0;
  if _RtNames = 0 then
    Exit;
{$IFDEF CPU64}
  T := PCardinal(Ptr(0, _RtNames + 40))^;
  if (Addr < T) or (Addr - T >= PLongWord(Ptr(0, _RtNames + 48))^) then
    Exit;
  Addr := Addr - T;
  T := PCardinal(Ptr(0, _RtNames + 24))^;
  Lo := 0;
  Hi := PLongWord(Ptr(0, _RtNames + 32))^;
{$ELSE}
  T := PCardinal(Ptr(0, _RtNames + 24))^;
  if (Addr < T) or (Addr - T >= PCardinal(Ptr(0, _RtNames + 28))^) then
    Exit;
  Addr := Addr - T;
  T := PCardinal(Ptr(0, _RtNames + 16))^;
  Lo := 0;
  Hi := PCardinal(Ptr(0, _RtNames + 20))^;
{$ENDIF}
  { letzter Eintrag mit Versatz <= Addr }
  while Lo < Hi do
  begin
    Mid := (Lo + Hi) div 2;
    if PLongWord(Ptr(0, T + 8 * Mid))^ <= Addr then
      Lo := Mid + 1
    else
      Hi := Mid
  end;
  if Lo > 0 then
    PCPos := PLongInt(Ptr(0, T + 8 * (Lo - 1) + 4))^
end;

{$IFDEF MSWINDOWS}
{ Stelle eines Abbruchs der Hardware ueber die Code-Adresse aus dem
  Kontext der Ausnahme (Etappe 34); 0 = die vorgemerkte. Vor der ersten
  Anweisung einer Routine gilt die Stelle des Aufrufers: ueber die
  Ruecksprungadresse in der Frame-Kette weiter oben suchen. }
function FaultPos(Info: Cardinal): LongInt;
var
  Ctx, Ip, Bp: Cardinal;
  P, I: LongInt;
begin
  Ctx := PCardinal(Ptr(0, Info + SizeOf(Pointer)))^;
{$IFDEF CPU64}
  Ip := PCardinal(Ptr(0, Ctx + $F8))^;
  Bp := PCardinal(Ptr(0, Ctx + $A0))^;
{$ELSE}
  Ip := PCardinal(Ptr(0, Ctx + $B8))^;
  Bp := PCardinal(Ptr(0, Ctx + $B4))^;
{$ENDIF}
  P := PCPos(Ip);
  if P = -2 then
{$IFDEF CPU64}
    P := PCPos(PCardinal(Ptr(0, PCardinal(Ptr(0, Ctx + $98))^))^ - 1);
{$ELSE}
    P := PCPos(PCardinal(Ptr(0, PCardinal(Ptr(0, Ctx + $C4))^))^ - 1);
{$ENDIF}
  I := 0;
  while (P = -1) and (I < 64) do
  begin
    P := PCPos(PCardinal(Ptr(0, Bp + SizeOf(Pointer)))^ - 1);
    Bp := PCardinal(Ptr(0, Bp))^;
    Inc(I)
  end;
  if P < 0 then
    P := 0;
  FaultPos := P
end;

{ Stelle eines Abbruchs der Hardware nach _RtPos uebernehmen, wenn die
  Code-Adresse eine liefert (sonst bleibt die vorgemerkte). }
procedure TakeFaultPos(Info: Cardinal);
var
  P: LongInt;
begin
  P := FaultPos(Info);
  if P > 0 then
    _RtPos := P
end;
{$ENDIF}
