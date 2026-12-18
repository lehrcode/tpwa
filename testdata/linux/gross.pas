program Gross;
{ Datei über 4 GB (dünn besetzt): Seek, FilePos, FileSize und Truncate
  rechnen den Versatz in 64 Bit. }
type
  TBlock = array[0..1048575] of Byte;   { 1 MB }
var
  F: file of TBlock;
  B: TBlock;
  N: LongInt;
begin
  Assign(F, 'gross.dat');
  Rewrite(F);
  FillChar(B, SizeOf(B), 1);
  Write(F, B);
  Seek(F, 5000);                       { 5000 MB, über 4 GB }
  FillChar(B, SizeOf(B), 7);
  B[SizeOf(B) - 1] := 9;
  Write(F, B);
  WriteLn('FilePos = ', FilePos(F), ', FileSize = ', FileSize(F));
  Seek(F, 4097);                       { Lücke liest sich als Nullen }
  Read(F, B);
  WriteLn('Lücke: ', B[0], ' ', B[SizeOf(B) - 1]);
  Seek(F, 5000);
  Read(F, B);
  WriteLn('Block 5000: ', B[0], ' ', B[SizeOf(B) - 1], ', Eof = ', Eof(F));
  Seek(F, 4500);
  Truncate(F);
  WriteLn('nach Truncate: ', FileSize(F));
  Close(F);
  Reset(F);
  N := FileSize(F);
  Read(F, B);
  WriteLn('wieder geöffnet: ', N, ', erster Block ', B[0]);
  Close(F);
  Erase(F)
end.
