program TextBuf;
{ Etappe 22a: SetTextBuf mit eigenem Puffer für Aus- und Eingabe, mit und
  ohne Size; TextRec und FileRec aus der Unit Dos. }
uses Dos;
var
  F: Text;
  G: file of LongInt;
  Puffer: array[1..1024] of Char;
  Klein: array[1..16] of Char;
  I: Integer;
  S: string;
begin
  Assign(F, 'daten.txt');
  SetTextBuf(F, Puffer);
  WriteLn(TextRec(F).BufSize, ' ', TextRec(F).Mode = fmClosed, ' ', TextRec(F).Name);
  Rewrite(F);
  WriteLn(TextRec(F).Mode = fmOutput, ' ', TextRec(F).BufPtr = @Puffer);
  for I := 1 to 100 do
    WriteLn(F, 'Zeile ', I);
  WriteLn(TextRec(F).BufPos); { alles noch im eigenen Puffer }
  Close(F);
  Assign(F, 'daten.txt');
  SetTextBuf(F, Klein, 4);
  Reset(F);
  WriteLn(TextRec(F).BufSize, ' ', TextRec(F).Mode = fmInput);
  I := 0;
  while not Eof(F) do
  begin
    ReadLn(F, S);
    Inc(I)
  end;
  WriteLn(I, ' ', S);
  Close(F);
  WriteLn(TextRec(F).Mode = fmClosed);
  Assign(G, 'zahlen.dat');
  Rewrite(G);
  WriteLn(FileRec(G).RecSize, ' ', FileRec(G).Mode = fmInOut, ' ', FileRec(G).Name);
  Close(G);
  WriteLn(TextRec(Output).Mode = fmOutput, ' ', TextRec(Input).Handle, ' ', SizeOf(TextBuf))
end.
