program Teilmenge;
{ Prueft die Etappe-36-Teilmenge unter win64: Static Links, 6 Parameter
  (Register + Stack), indirekter Aufruf, grosser Frame (>= 4 KB, Stack-Proben),
  Copy/Fill und 64-Bit-Arithmetik. }
type
  TOp = function(A, B: Integer): Integer;

function Summe6(A, B, C, D, E, F: Integer): Integer;
begin
  Summe6 := A + B * 2 + C * 3 + D * 4 + E * 5 + F * 6
end;

function Mal(A, B: Integer): Integer;
begin
  Mal := A * B
end;

function Aussen(Start: Integer): Integer;
var
  Z: Integer;
  procedure Innen(Delta: Integer);
  begin
    Z := Z + Delta + Start
  end;
begin
  Z := 10;
  Innen(5);
  Innen(7);
  Aussen := Z
end;

function GrosserFrame(V: Byte): Integer;
var
  Buf: array[0..16383] of Byte;
  Buf2: array[0..16383] of Byte;
begin
  FillChar(Buf, SizeOf(Buf), V);
  Move(Buf, Buf2, SizeOf(Buf));
  GrosserFrame := Buf2[0] + Buf2[8192] + Buf2[16383]
end;

var
  Op: TOp;
  Big: Int64;
  U: QWord;
begin
  Op := Mal;
  Big := 1000000000000;
  U := QWord(Big) * 3;
  WriteLn(SizeOf(Pointer), ' ', SizeOf(Integer), ' ', SizeOf(Cardinal));
  WriteLn(Summe6(1, 2, 3, 4, 5, 6), ' ', Op(6, 7), ' ', Aussen(100));
  WriteLn(GrosserFrame(11), ' ', Big div 1000000, ' ', U div 1000000000)
end.
