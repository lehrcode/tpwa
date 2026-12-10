program RegvarTypen;
{ Etappe 40: Registervariablen aller Ganzzahlbreiten. Ein Byte-Zaehler
  laeuft ueber 255 (Kuerzen bei jedem Schreiben), ShortInt und SmallInt
  werden negativ, Word laeuft ueber, Boolean wechselt, ein Double sammelt
  auf; dazu mehr Kandidaten, als es Register gibt. }
var
  B: Byte;
  Sh: ShortInt;
  Sm: SmallInt;
  W: Word;
  L: LongInt;
  Q: Int64;
  Fl: Boolean;
  Acc: Double;
  I: Integer;
  P: ^Integer;
  Wert: Integer;

procedure Viele;
var
  V1, V2, V3, V4, V5, V6, V7, V8, V9, V10, I: Integer;
  D1, D2, D3, D4, D5, D6, D7, D8, D9, D10, D11, D12: Double;
begin
  V1 := 0; V2 := 0; V3 := 0; V4 := 0; V5 := 0; V6 := 0; V7 := 0; V8 := 0; V9 := 0; V10 := 0;
  D1 := 0; D2 := 0; D3 := 0; D4 := 0; D5 := 0; D6 := 0; D7 := 0; D8 := 0; D9 := 0; D10 := 0;
  D11 := 0; D12 := 0;
  for I := 1 to 100 do
  begin
    V1 := V1 + 1; V2 := V2 + 2; V3 := V3 + 3; V4 := V4 + 4; V5 := V5 + 5;
    V6 := V6 + 6; V7 := V7 + 7; V8 := V8 + 8; V9 := V9 + 9; V10 := V10 + I;
    D1 := D1 + 0.25; D2 := D2 + 0.5; D3 := D3 + 0.75; D4 := D4 + 1; D5 := D5 + 1.25;
    D6 := D6 + 1.5; D7 := D7 + 1.75; D8 := D8 + 2; D9 := D9 + 2.25; D10 := D10 + 2.5;
    D11 := D11 + 2.75; D12 := D12 + I / 4
  end;
  WriteLn(V1, ' ', V2, ' ', V3, ' ', V4, ' ', V5, ' ', V6, ' ', V7, ' ', V8, ' ', V9, ' ', V10);
  WriteLn(D1:0:2, ' ', D2:0:2, ' ', D3:0:2, ' ', D4:0:2, ' ', D5:0:2, ' ', D6:0:2, ' ',
    D7:0:2, ' ', D8:0:2, ' ', D9:0:2, ' ', D10:0:2, ' ', D11:0:2, ' ', D12:0:2)
end;

begin
  B := 250;
  Sh := 5;
  Sm := 100;
  W := 65530;
  L := 0;
  Q := 0;
  Fl := False;
  Acc := 0;
  for I := 1 to 300 do
  begin
    B := B + 1;
    Sh := Sh - 1;
    Sm := Sm - 3;
    W := W + 1;
    L := L + B;
    Q := Q + Int64(Sh) * 1000000000;
    Fl := not Fl;
    Acc := Acc + 0.1
  end;
  WriteLn('B=', B, ' Sh=', Sh, ' Sm=', Sm, ' W=', W, ' L=', L, ' Q=', Q, ' Fl=', Fl);
  WriteLn('Acc=', Acc:0:6);
  Sh := -128;
  for I := 1 to 3 do
    Sh := Sh - 1;
  WriteLn('Sh=', Sh);
  Wert := 5;
  P := @Wert;
  for I := 1 to 10 do
    P^ := P^ + I;
  WriteLn('Wert=', Wert);
  Viele
end.
