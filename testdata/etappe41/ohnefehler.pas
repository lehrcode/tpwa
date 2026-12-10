{$R+}
program OhneFehler;
(* Mit {$R+} ohne Verstoß: dieselbe Ausgabe wie ohne *)
type
  TFarbe = (Rot, Gruen, Blau);
  TIndex = 1..10;
var
  A: array[TIndex] of Integer;
  S: string;
  F: TFarbe;
  I: Integer;
  B: Byte;
  K: TIndex;
  Summe: LongInt;
begin
  for I := 1 to 10 do A[I] := I * I;
  Summe := 0;
  for K := Low(TIndex) to High(TIndex) do Summe := Summe + A[K];
  WriteLn('Summe ', Summe);
  S := 'Hallo';
  for I := 1 to Length(S) do S[I] := UpCase(S[I]);
  WriteLn(S);
  for F := Rot to Blau do Write(Ord(F), ' ');
  WriteLn;
  B := 0;
  for I := 1 to 255 do B := B + 1;
  WriteLn(B, ' ', Chr(B - 190));
  I := 300;
  B := Byte(I);          { Typumwandlung: nicht geprüft }
  WriteLn(B);
end.
