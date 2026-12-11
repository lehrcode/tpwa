program Marken;
{ Etappe 45: Marken ausserhalb des Selektortyps, doppelte, ueberlappende und
  leere Marken; die Sprungtabelle verhaelt sich wie die Vergleichskette }
var
  I: LongInt;
  L: LongInt;
  W: LongWord;

procedure ByteTabelle(X: Byte);
begin
  case X of
    -2, -1: Write('n');
    0: Write('a');
    1: Write('b');
    2: Write('c');
  else
    Write('.');
  end;
end;

procedure ByteOben(X: Byte);
begin
  case X of
    253: Write('a');
    254: Write('b');
    255: Write('c');
    256: Write('d');
    257..300: Write('e');
  else
    Write('.');
  end;
end;

procedure ByteKette(X: Byte);
begin
  case X of
    -1: Write('n');
    0: Write('a');
    300: Write('z');
  else
    Write('.');
  end;
end;

{ mehr als 32 Bit: gekuerzt wie in der Vergleichskette }
procedure LangTabelle(X: LongInt);
begin
  case X of
    $FFFFFFFE: Write('a');
    $FFFFFFFF: Write('b');
    0: Write('c');
    1: Write('d');
  else
    Write('.');
  end;
end;

procedure LangTabelle2(X: LongInt);
begin
  case X of
    5000000000: Write('a');
    5000000001: Write('b');
    5000000002: Write('c');
    5000000004: Write('d');
  else
    Write('.');
  end;
end;

procedure LangKette(X: LongInt);
begin
  case X of
    5000000000: Write('a');
    $FFFFFFFF: Write('b');
  else
    Write('.');
  end;
end;

{ erster Zweig gewinnt }
procedure DoppeltTabelle(X: LongInt);
begin
  case X of
    1..3: Write('a');
    2, 4: Write('b');
    4: Write('c');
    0..6: Write('d');
    5: Write('e');
    7: Write('f');
  else
    Write('.');
  end;
end;

procedure DoppeltKette(X: LongInt);
begin
  case X of
    1..3: Write('a');
    0..6: Write('d');
    2: Write('e');
  else
    Write('.');
  end;
end;

{ leere Bereiche }
procedure LeerTabelle(X: LongInt);
begin
  case X of
    9..5: Write('x');
    1: Write('a');
    2: Write('b');
    3: Write('c');
    4: Write('d');
    2000000000..-2000000000: Write('y');
  else
    Write('.');
  end;
end;

procedure LeerKette(X: LongInt);
begin
  case X of
    9..5: Write('x');
    4..3: Write('y');
    7..6, 1: Write('a');
    2..1: Write('z');
  else
    Write('.');
  end;
end;

{ alle Marken in einem Zweig, auch der leere Zweig }
procedure Einzweig(X: LongInt);
begin
  case X of
    0, 2, 4, 6, 8: Write('g');
  end;
  case X of
    1, 3, 5, 7, 9: ;
  else
    Write('-');
  end;
  case X of
    0, 1, 2, 3: ;
  end;
end;

begin
  for I := 0 to 4 do ByteTabelle(I);
  ByteTabelle(254); ByteTabelle(255);
  Write(' ');
  for I := 250 to 255 do ByteOben(I);
  ByteOben(0); ByteOben(1); ByteOben(44);
  Write(' ');
  ByteKette(0); ByteKette(255); ByteKette(44);
  WriteLn;
  for I := -4 to 3 do LangTabelle(I);
  Write(' ');
  L := 705032704;
  for I := -2 to 6 do LangTabelle2(L + I);
  Write(' ');
  LangKette(L); LangKette(-1); LangKette(0);
  WriteLn;
  for I := -1 to 8 do DoppeltTabelle(I);
  Write(' ');
  for I := -1 to 8 do DoppeltKette(I);
  WriteLn;
  for I := 0 to 10 do LeerTabelle(I);
  LeerTabelle(2000000000);
  Write(' ');
  for I := 0 to 10 do LeerKette(I);
  WriteLn;
  for I := -1 to 10 do Einzweig(I);
  WriteLn;
  W := 4294967295;
  case W of
    4294967295: WriteLn('max');
    4294967294: WriteLn('max-1');
    4294967293: WriteLn('max-2');
    4294967292: WriteLn('max-3');
  end;
end.
