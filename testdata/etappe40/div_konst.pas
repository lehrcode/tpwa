program DivKonst;
{ Etappe 40: div und mod durch Konstanten brauchen keine vorgemerkte
  Stelle (ausser durch -1 mit Vorzeichen); ein Fehler danach meldet
  trotzdem die richtige Zeile. }
const
  Werte: array[1..6] of Int64 = (0, 1, -1, 7, -100001, 123456789012);
var
  I: Integer;
  Null: LongInt;
  W: LongWord;
  Q: QWord;

procedure Zeile(X: Int64);
var
  L: LongInt;
begin
  L := LongInt(X);
  Write(X, ':');
  Write(' ', X div 1, ' ', X mod 1, ' ', X div -1, ' ', X mod -1);
  Write(' ', X div 7, ' ', X mod 7, ' ', X div 100000, ' ', X mod 100000);
  Write(' |', L div 1, ' ', L mod 1, ' ', L div -1, ' ', L mod -1);
  Write(' ', L div 7, ' ', L mod 7, ' ', L div 100000, ' ', L mod 100000);
  WriteLn
end;

procedure Teile(X: LongInt);
var
  A, B: LongInt;
begin
  A := X div 7;
  B := X mod 100000;
  WriteLn(A, ' ', B);
  WriteLn(X div Null)
end;

begin
  for I := 1 to 6 do
    Zeile(Werte[I]);
  W := 4000000000;
  WriteLn(W div 1, ' ', W mod 7, ' ', W div 100000);
  Q := QWord(18000000000000000000);
  WriteLn(Q div 1, ' ', Q mod 7, ' ', Q div 100000);
  Null := 0;
  Teile(1234567)
end.
