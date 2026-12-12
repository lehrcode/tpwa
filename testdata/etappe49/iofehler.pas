program IOFehler;
{ E/A-Fehler 102 bis 105 wie TP 7.0: Textdateien und andere Dateien,
  geschlossen, ohne Assign und falsch geoeffnet }
{$I-}
var
  T, U: Text;                  { U bleibt ohne Assign }
  F, G: file of Integer;       { G ebenso }
  B, C: file;                  { C ebenso }
  S: string;
  I: Integer;
  L: LongInt;
  Ok: Boolean;

procedure Zeige(const Was: string);
var
  Err: Integer;
begin
  Err := IOResult;   { vor WriteLn, das sonst selbst nichts schreibt }
  WriteLn(Was, ': ', Err)
end;

procedure Text1(var X: Text; const Wie: string);
begin
  WriteLn('-- Text ', Wie);
  Read(X, S);
  Zeige('Read');
  ReadLn(X);
  Zeige('ReadLn');
  Ok := Eof(X);
  Zeige('Eof');
  Ok := Eoln(X);
  Zeige('Eoln');
  Ok := SeekEof(X);
  Zeige('SeekEof');
  Ok := SeekEoln(X);
  Zeige('SeekEoln');
  Write(X, 'a');
  Zeige('Write');
  WriteLn(X, 1);
  Zeige('WriteLn');
  Flush(X);
  Zeige('Flush');
  Close(X);
  Zeige('Close')
end;

begin
  Assign(T, 'iofehler.tmp');
  Text1(T, 'geschlossen');
  Text1(U, 'ohne Assign');
  Reset(U);
  Zeige('Reset');
  Rewrite(U);
  Zeige('Rewrite');
  Append(U);
  Zeige('Append');

  Rewrite(T);
  Zeige('Rewrite T');
  WriteLn(T, 'Zeile');
  Text1(T, 'nach Rewrite');
  Reset(T);
  Zeige('Reset T');
  Text1(T, 'nach Reset');

  WriteLn('-- file of Integer geschlossen');
  Assign(F, 'iofehler.tmp');
  Read(F, I);
  Zeige('Read');
  Write(F, I);
  Zeige('Write');
  Ok := Eof(F);
  Zeige('Eof');
  Seek(F, 0);
  Zeige('Seek');
  L := FilePos(F);
  Zeige('FilePos');
  L := FileSize(F);
  Zeige('FileSize');
  Truncate(F);
  Zeige('Truncate');
  Close(F);
  Zeige('Close');
  WriteLn('-- file of Integer ohne Assign');
  Read(G, I);
  Zeige('Read');
  Write(G, I);
  Zeige('Write');
  Ok := Eof(G);
  Zeige('Eof');
  Seek(G, 0);
  Zeige('Seek');
  L := FilePos(G);
  Zeige('FilePos');
  L := FileSize(G);
  Zeige('FileSize');
  Truncate(G);
  Zeige('Truncate');
  Close(G);
  Zeige('Close');
  Reset(G);
  Zeige('Reset');
  Rewrite(G);
  Zeige('Rewrite');
  WriteLn('-- file geschlossen und ohne Assign');
  Assign(B, 'iofehler.tmp');
  BlockRead(B, I, 1);
  Zeige('BlockRead');
  BlockWrite(B, I, 1);
  Zeige('BlockWrite');
  BlockRead(C, I, 1);
  Zeige('BlockRead');
  BlockWrite(C, I, 1);
  Zeige('BlockWrite');
  Close(C);
  Zeige('Close');
  Reset(C, 1);
  Zeige('Reset');
  Erase(B);
  Zeige('Erase');
  Erase(C);
  Zeige('Erase ohne Assign');
  Rename(C, 'x.tmp');
  Zeige('Rename ohne Assign');
  Erase(U);
  Zeige('Erase Text ohne Assign')
end.
