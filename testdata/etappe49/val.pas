program ValTP;
{ Etappe 49: Val wie TP 7.0: fehlende Ziffern um den Punkt, Code bei
  Ueberlauf. Gemessen sind die Faelle fuer Real und LongInt. }
var
  F: Text;

procedure R(const S: string);
var
  X: Real;
  Code: Integer;
begin
  X := -1;
  Val(S, X, Code);
  Write('R ', S, ': ');
  if Code = 0 then
    WriteLn(X:0:3)
  else
    WriteLn('Code ', Code)
end;

procedure L(const S: string);
var
  X: LongInt;
  Code: Integer;
begin
  Val(S, X, Code);
  WriteLn('L ', S, ': ', X, ' ', Code)
end;

procedure W(const S: string);
var
  X: LongWord;
  Code: Integer;
begin
  Val(S, X, Code);
  WriteLn('W ', S, ': ', X, ' ', Code)
end;

procedure I(const S: string);
var
  X: Int64;
  Code: Integer;
begin
  Val(S, X, Code);
  WriteLn('I ', S, ': ', X, ' ', Code)
end;

procedure Q(const S: string);
var
  X: QWord;
  Code: Integer;
begin
  Val(S, X, Code);
  WriteLn('Q ', S, ': ', X, ' ', Code)
end;

procedure Lies;
var
  A, B, C: Real;
  N: LongInt;
begin
  Assign(F, 'val.txt');
  Rewrite(F);
  WriteLn(F, '.5 5. -.25');
  WriteLn(F, '2147483648');
  Close(F);
  Reset(F);
  ReadLn(F, A, B, C);
  WriteLn(A:0:2, ' ', B:0:2, ' ', C:0:2);
  {$I-}
  ReadLn(F, N);
  {$I+}
  WriteLn(IOResult);
  Close(F);
  Erase(F)
end;

begin
  R('.5'); R('-.5'); R('+.5'); R('5.'); R('5.e2'); R('.'); R('.e2'); R('-.');
  R('e5'); R('-'); R(''); R('.x'); R('5.x'); R('5.5.5'); R('1.5e'); R('1e+'); R(' 7.25'); R('..');
  L('2147483647'); L('2147483648'); L('-2147483648'); L('-2147483649');
  L('4294967295'); L('99999999999'); L('21474836480000'); L('0002147483648');
  L('$FFFFFFFF'); L('$1000000000'); L('$00000000012'); L('-$10'); L('-$80000000');
  L('+2147483648'); L('21474836x'); L(''); L('$'); L('-'); L('12a');
  W('4294967295'); W('4294967296'); W('4294967300'); W('42949672950'); W('$FFFFFFFF');
  W('$100000000'); W('-1'); W('-0'); W('-$1');
  I('9223372036854775807'); I('9223372036854775808'); I('-9223372036854775808');
  I('-9223372036854775809'); I('9223372036854775810'); I('92233720368547758070');
  I('$FFFFFFFFFFFFFFFF'); I('$10000000000000000'); I('-$1');
  Q('18446744073709551615'); Q('18446744073709551616'); Q('18446744073709551620');
  Q('184467440737095516150'); Q('$FFFFFFFFFFFFFFFF'); Q('$10000000000000000'); Q('-5'); Q('-0');
  Lies
end.
