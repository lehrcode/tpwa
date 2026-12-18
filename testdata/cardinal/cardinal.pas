program CardinalTest;
{ Tests fuer Cardinal (vorzeichenloser Groessentyp), vorzeichenlose Adressen
  (>= $80000000), Strings/WideStrUtils mit Cardinal sowie CPU32/CPUX86
  (CPUX86 nur unter win32 und linux32). }
uses Strings, WideStrUtils;

var
  X: LongInt;
  S, Before, After: Cardinal;
  P, Q, Buf: Pointer;
  PC1, PC2: PChar;
  CBuf: array[0..31] of Char;
  WBuf: array[0..31] of WideChar;
  I64: Int64;
begin
  { Cardinal-Grundlagen }
  WriteLn(SizeOf(Cardinal) = SizeOf(Pointer), ' ', SizeOf(Cardinal));
  WriteLn(Low(Cardinal), ' ', High(Cardinal) = $FFFFFFFF);
  S := SizeOf(X);
  WriteLn(S);
  WriteLn(Ofs(X) = Cardinal(@X));

  { Adressen >= $80000000 (vorzeichenlos) }
  P := Ptr(0, $80000000);
  Q := Ptr(0, $7FFFFFFF);
  WriteLn(Cardinal(P) = $80000000, ' ', Cardinal(Q) = $7FFFFFFF);
  I64 := Int64(P);
  WriteLn(I64);
  PC1 := PChar(P);
  PC2 := PChar(Q);
  WriteLn(PC1 <> PC2, ' ', Cardinal(PC1) > Cardinal(PC2));
  WriteLn(Cardinal(Ptr(0, $FFFF0000)) > Cardinal(PC1));
  WriteLn(Cardinal(PC2 + 1) = $80000000);
  WriteLn(PChar(Ptr(0, $80000010)) - PC1, ' ', PC1 - PChar(Ptr(0, $80000010)));

  { Heap mit Cardinal }
  Before := MemAvail;
  GetMem(Buf, 1024);
  After := MemAvail;
  WriteLn(Before - After);
  FreeMem(Buf, 1024);
  WriteLn(MemAvail = Before, ' ', MaxAvail > 100000000);

  { Strings & WideStrUtils mit Cardinal }
  StrLCopy(CBuf, 'Hallo, Cardinal!', 31);
  S := StrLen(CBuf);
  WriteLn(S, ' ', StrLComp(CBuf, 'Hallo', 5) = 0);
  WStrLCopy(WBuf, 'Grüße', 31);
  S := WStrLen(WBuf);
  WriteLn(S, ' ', WStrLComp(WBuf, 'Grü', 3) = 0);

  { Bedingte Symbole CPU32 und CPUX86 }
{$IFDEF CPU32}
  WriteLn('CPU32 ok');
{$ELSE}
  WriteLn('CPU32 fehlt');
{$ENDIF}
{$IFDEF WIN32} {$DEFINE X86} {$ENDIF}
{$IFDEF LINUX32} {$DEFINE X86} {$ENDIF}
{$IFDEF X86}
  {$IFDEF CPUX86}
  WriteLn('CPUX86 ok');
  {$ELSE}
  WriteLn('CPUX86 fehlt');
  {$ENDIF}
{$ELSE}
  {$IFDEF CPUX86}
  WriteLn('CPUX86 unerwartet');
  {$ELSE}
  WriteLn('CPUX86 ok');
  {$ENDIF}
{$ENDIF}
end.
