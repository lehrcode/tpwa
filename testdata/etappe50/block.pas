program Block;
{ BlockRead und BlockWrite mit P^ }
var
  F: file;
  P: Pointer;
  S: string;
  I: Integer;
begin
  Assign(F, 'block.tmp');
  Rewrite(F, 1);
  S := 'Hallo';
  P := @S;
  BlockWrite(F, P^, 6);
  GetMem(P, 0);
  BlockWrite(F, P^, 0);
  BlockRead(F, P^, 0);
  Close(F);
  Reset(F, 1);
  WriteLn(FileSize(F));
  GetMem(P, 256);
  BlockRead(F, P^, FileSize(F));
  WriteLn(string(P^));
  Close(F);
  Erase(F);
  FreeMem(P, 256);
  {$I-}
  P := nil;
  Rewrite(F, 1);
  I := IOResult;
  BlockWrite(F, P^, 1)
end.
