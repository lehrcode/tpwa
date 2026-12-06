program SizeIntTest;
{ Tests fuer SizeInt (vorzeichenloser Groessentyp), vorzeichenlose Adressen
  (>= $80000000), Strings/WideStrUtils mit SizeInt sowie CPU32/CPUX86. }
uses Strings, WideStrUtils;

var
  X: LongInt;
  S, Before, After: SizeInt;
  P, Q, Buf: Pointer;
  PC1, PC2: PChar;
  CBuf: array[0..31] of Char;
  WBuf: array[0..31] of WideChar;
  I64: Int64;
begin
  { SizeInt-Grundlagen }
  WriteLn(SizeOf(SizeInt) = SizeOf(Pointer), ' ', SizeOf(SizeInt));
  WriteLn(Low(SizeInt), ' ', High(SizeInt) = $FFFFFFFF);
  S := SizeOf(X);
  WriteLn(S);
  WriteLn(Ofs(X) = SizeInt(@X));

  { Adressen >= $80000000 (vorzeichenlos) }
  P := Ptr(0, $80000000);
  Q := Ptr(0, $7FFFFFFF);
  WriteLn(SizeInt(P) = $80000000, ' ', SizeInt(Q) = $7FFFFFFF);
  I64 := Int64(P);
  WriteLn(I64);
  PC1 := PChar(P);
  PC2 := PChar(Q);
  WriteLn(PC1 <> PC2, ' ', SizeInt(PC1) > SizeInt(PC2));
  WriteLn(SizeInt(Ptr(0, $FFFF0000)) > SizeInt(PC1));
  WriteLn(SizeInt(PC2 + 1) = $80000000);
  WriteLn(PChar(Ptr(0, $80000010)) - PC1, ' ', PC1 - PChar(Ptr(0, $80000010)));

  { Heap mit SizeInt }
  Before := MemAvail;
  GetMem(Buf, 1024);
  After := MemAvail;
  WriteLn(Before - After);
  FreeMem(Buf, 1024);
  WriteLn(MemAvail = Before, ' ', MaxAvail > 100000000);

  { Strings & WideStrUtils mit SizeInt }
  StrLCopy(CBuf, 'Hallo, SizeInt!', 31);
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
{$IFDEF WIN32}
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
