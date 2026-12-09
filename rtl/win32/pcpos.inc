{ Teil von system.pas (nur win32, Etappe 34): Stellen der Laufzeitfehler
  ueber Code-Adressen. Eingebunden mit $I, damit die Zeilen der uebrigen
  Laufzeit (und damit die Stellen unter wasip1) gleich bleiben. Die Tabelle
  der Code-Adressen (Zeiger und Anzahl bei _RtNames + 16/20, Anfang und
  Laenge von .text bei + 24/28) hat je Eintrag den Versatz in .text und die
  Stelle ab diesem Versatz, aufsteigend sortiert. }

{ Stelle zur Code-Adresse Addr aus der Tabelle (Etappe 34): 0 = keine
  (ausserhalb von .text oder die vorgemerkte), -1 = die des Aufrufers ueber
  [ebp+4], -2 = die des Aufrufers ueber [esp] }
function PCPos(Addr: Cardinal): LongInt;
var
  T, Lo, Hi, Mid: Cardinal;
begin
  PCPos := 0;
  if _RtNames = 0 then
    Exit;
  T := PCardinal(Ptr(0, _RtNames + 24))^;
  if (Addr < T) or (Addr - T >= PCardinal(Ptr(0, _RtNames + 28))^) then
    Exit;
  Addr := Addr - T;
  T := PCardinal(Ptr(0, _RtNames + 16))^;
  Lo := 0;
  Hi := PCardinal(Ptr(0, _RtNames + 20))^;
  { letzter Eintrag mit Versatz <= Addr }
  while Lo < Hi do
  begin
    Mid := (Lo + Hi) div 2;
    if PCardinal(Ptr(0, T + 8 * Mid))^ <= Addr then
      Lo := Mid + 1
    else
      Hi := Mid
  end;
  if Lo > 0 then
    PCPos := PLongInt(Ptr(0, T + 8 * (Lo - 1) + 4))^
end;

{ Stelle eines Abbruchs der Hardware ueber die Code-Adresse aus dem
  Kontext der Ausnahme (Etappe 34); 0 = die vorgemerkte. Vor der ersten
  Anweisung einer Routine gilt die Stelle des Aufrufers: ueber die
  Ruecksprungadresse in der ebp-Kette weiter oben suchen. }
function FaultPos(Info: Cardinal): LongInt;
var
  Ctx, Eip, Ebp: Cardinal;
  P, I: LongInt;
begin
  Ctx := PCardinal(Ptr(0, Info + SizeOf(Pointer)))^;
  Eip := PCardinal(Ptr(0, Ctx + $B8))^;
  Ebp := PCardinal(Ptr(0, Ctx + $B4))^;
  P := PCPos(Eip);
  if P = -2 then
    P := PCPos(PCardinal(Ptr(0, PCardinal(Ptr(0, Ctx + $C4))^))^ - 1);
  I := 0;
  while (P = -1) and (I < 64) do
  begin
    P := PCPos(PCardinal(Ptr(0, Ebp + 4))^ - 1);
    Ebp := PCardinal(Ptr(0, Ebp))^;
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
