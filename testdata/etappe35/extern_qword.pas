{ QWord an der Grenze zum Host wie Int64 (Etappe 35) }
program ExternQWord;

function AddQ(A, B: QWord): QWord; external 'test' name 'add64';

var
  Q: QWord;
begin
  Q := AddQ(High(QWord) - 5, 3);
  WriteLn(Q);
  WriteLn(AddQ(9223372036854775807, 1));
  WriteLn(AddQ(High(QWord), 1))
end.
