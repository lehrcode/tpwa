program interp;
{ Laufzeitmessung (Etappe 45): Stapelmaschine mit 40 Befehlen wie in
  testdata/etappe45/bytecode.pas. Jeder Befehl kommt gleich oft vor,
  zufaellig gemischt; der Stapel ist ein Ringpuffer, damit jede Folge
  erlaubt ist. Mit Laenge = 4096 sagt die CPU die Folge kaum noch voraus, dann
  bestimmen die Fehlvorhersagen die Laufzeit (docs/etappen.md). }
const
  Laenge = 512;
  Durchlaeufe = 160000;
var
  Code: array[0..Laenge - 1] of Byte;
  Stapel: array[0..255] of LongInt;
  Speicher: array[0..255] of LongInt;
  Zaehler: array[0..39] of LongInt;

procedure Erzeuge;
var
  I, J, Saat: LongInt;
  T: Byte;
begin
  for I := 0 to Laenge - 1 do
  begin
    Code[I] := I mod 40;
    Inc(Zaehler[Code[I]]);
  end;
  { mischen }
  Saat := 4711;
  for I := Laenge - 1 downto 1 do
  begin
    Saat := (Saat * 1103515245 + 12345) and $7FFFFFFF;
    J := (Saat shr 8) mod (I + 1);
    T := Code[I];
    Code[I] := Code[J];
    Code[J] := T;
  end;
  for I := 0 to 255 do
  begin
    Stapel[I] := I * 7919;
    Speicher[I] := I xor 85;
  end;
end;

function Lauf(Runden: LongInt): LongInt;
var
  PC, SP, A, R: LongInt;
begin
  A := 1;
  SP := 0;
  for R := 1 to Runden do
  begin
    PC := 0;
    while PC < Laenge do
    begin
      case Code[PC] of
        0: ;
        1: begin SP := (SP + 1) and 255; Stapel[SP] := A; end;
        2: begin A := Stapel[SP]; SP := (SP - 1) and 255; end;
        3: A := A + Stapel[SP];
        4: A := A - Stapel[SP];
        5: A := A * 3;
        6: A := A xor Stapel[SP];
        7: A := A and $00FFFFFF;
        8: A := A or 1;
        9: A := not A;
        10: A := -A;
        11: A := A shl 1;
        12: A := A shr 1;
        13: Inc(A);
        14: Dec(A);
        15: A := Speicher[A and 255];
        16: Speicher[SP] := A;
        17: A := A + PC;
        18: Stapel[SP] := Stapel[SP] + 1;
        19: if A < 0 then A := 0;
        20: if A > 1000000 then A := A div 1000;
        21: SP := (SP + 3) and 255;
        22: SP := (SP - 2) and 255;
        23: A := A + R;
        24: A := (A shl 5) or (A shr 27);
        25: Speicher[A and 255] := Speicher[SP];
        26: A := A xor $55AA55AA;
        27: A := A - SP;
        28: Stapel[SP] := A and 65535;
        29: if Odd(A) then Inc(PC);
        30: A := A + Speicher[PC and 255];
        31: A := A * 5 + 1;
        32: Stapel[SP] := -Stapel[SP];
        33: A := Stapel[(SP + 1) and 255];
        34: A := A shr 3;
        35: A := A xor (A shl 7);
        36: A := A + 12345;
        37: A := A - 54321;
        38: Speicher[PC and 255] := PC;
        39: A := A or Stapel[SP];
      end;
      Inc(PC);
    end;
  end;
  Lauf := A xor SP;
end;

var
  I, Min, Max: LongInt;
begin
  Erzeuge;
  Min := Laenge;
  Max := 0;
  for I := 0 to 39 do
  begin
    if Zaehler[I] < Min then Min := Zaehler[I];
    if Zaehler[I] > Max then Max := Zaehler[I];
  end;
  WriteLn('Haeufigkeit: ', Min, ' bis ', Max);
  WriteLn('Ergebnis: ', Lauf(Durchlaeufe));
end.
