program Gleitkomma;
{ Etappe 37: Umwandlungen zwischen Gleitkomma und Ganzzahlen (SSE2),
  Trunc/Round mit 64 Bit, Int/Frac, Single und Comp im Speicher }
var
  D, E: Double;
  R: Real;
  S: Single;
  C: Comp;
  I: Int64;
  Q: QWord;
  L: LongInt;
  W: LongWord;
  N: Integer;
begin
  D := 2.5;
  WriteLn(Trunc(D), ' ', Round(D), ' ', Trunc(-D), ' ', Round(-D), ' ', Round(3.5), ' ', Round(-3.5));
  WriteLn(Int(2.7):0:1, ' ', Int(-2.7):0:1, ' ', Frac(2.75):0:2, ' ', Frac(-2.75):0:2);
  WriteLn(Int(1E300) = 1E300, ' ', Int(4503599627370497.0):0:0, ' ', Int(-0.5):0:1);
  { Ganzzahlen nach Double }
  I := High(Int64);
  D := I;
  WriteLn(D:0:0);
  Q := High(QWord);
  D := Q;
  WriteLn(D:0:0);
  Q := 9223372036854775809;
  D := Q;
  WriteLn(D:0:0);
  Q := 12345;
  D := Q;
  WriteLn(D:0:0);
  W := High(LongWord);
  D := W;
  L := Low(LongInt);
  E := L;
  WriteLn(D:0:0, ' ', E:0:0);
  { Single: Runden beim Speichern }
  S := 0.1;
  D := S;
  WriteLn(D:0:12, ' ', S = 0.1, ' ', S + 1:0:3);
  S := 16777217;
  WriteLn(S:0:0);
  { Comp: gerundet zur geraden Zahl }
  C := 2.5;
  R := C;
  WriteLn(R:0:1);
  C := 3.5;
  WriteLn(C:0:1);
  C := -1234567890123;
  I := C;
  WriteLn(I);
  { Vergleiche mit NaN-freien Werten und Rechnen }
  D := 1 / 3;
  E := D * 3;
  WriteLn(E = 1, ' ', D < E, ' ', D >= E, ' ', -D:0:6, ' ', Abs(-D):0:6, ' ', Sqrt(2):0:6);
  D := 0;
  E := -D;
  WriteLn(E:0:1, ' ', D = E);
  N := 7;
  D := N / 2;
  WriteLn(D:0:1, ' ', N * 1.5:0:1);
  { Trunc und Round mit 64 Bit (Integer unter win64) }
  D := 1E18;
  WriteLn(Trunc(D), ' ', Round(D + 0.5), ' ', Trunc(-D), ' ', Round(-D - 0.5));
  D := 9007199254740993.0;
  I := Trunc(D);
  WriteLn(I, ' ', Round(-9.2233720368547748E18));
  { außerhalb des Bereichs: Laufzeitfehler 207 }
  D := 1E19;
  WriteLn(Trunc(D))
end.
