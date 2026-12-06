library Mathe;

uses
  HilfsUnit;

type
  PLongInt = ^LongInt;

var
  library, exports: LongInt;

function Quadrat(X: LongInt): LongInt;
begin
  Quadrat := X * X
end;

function Summe(P: Pointer; N: LongInt): Int64;
var
  I: LongInt;
begin
  Result := 0;
  for I := 0 to N - 1 do
    Result := Result + PLongInt(LongInt(P) + 4 * I)^
end;

function HalbSingle(X: Single): Single;
begin
  HalbSingle := X / 2.0
end;

function PlusReal(A, B: Real): Real;
begin
  PlusReal := A + B
end;

function CompPlus(A, B: Comp): Comp;
begin
  CompPlus := A + B
end;

function UnsignedInc(X: LongWord): LongWord;
begin
  UnsignedInc := X + 1
end;

function NichtBool(B: Boolean): Boolean;
begin
  NichtBool := not B
end;

function IstWahr(B: LongBool): LongBool;
begin
  if B then
    IstWahr := True
  else
    IstWahr := False
end;

function NaechstesZeichen(C: Char): Char;
begin
  NaechstesZeichen := Chr(Ord(C) + 1)
end;

function WideCode(W: WideChar): LongInt;
begin
  WideCode := Ord(W)
end;

procedure Inkrement(var X: LongInt);
begin
  Inc(X)
end;

function StrLaenge(const S: string): LongInt;
begin
  StrLaenge := Length(S)
end;

function WideTextLen(P: System.PWideChar): LongInt;
var
  S: string;
begin
  S := WideCharToString(P);
  WideTextLen := UTF8Length(S)
end;

function Alloc(N: LongInt): Pointer;
var
  P: Pointer;
begin
  GetMem(P, N);
  Alloc := P
end;

procedure Free(P: Pointer; N: LongInt);
begin
  FreeMem(P, N)
end;

function IdentSumme: LongInt;
begin
  IdentSumme := library + exports
end;

{ Re-Export einer external-Routine (ohne eigenen Pascal-Aufruf) }
function ExtTwice(X: Single): Single; external 'test' name 'twice';
function ExtAdd(A, B: LongInt): LongInt; external 'test' name 'add';

exports
  Quadrat,
  Quadrat name 'square',
  Summe,
  HalbSingle,
  PlusReal,
  CompPlus,
  UnsignedInc,
  NichtBool,
  IstWahr,
  NaechstesZeichen,
  WideCode,
  Inkrement,
  StrLaenge,
  WideTextLen,
  Alloc,
  Free,
  IdentSumme,
  HilfsUnit.MalZwei,
  HilfsUnit.MalZwei name 'double',
  System.UTF8Length,
  ExtTwice,
  ExtAdd name 'host_add';

begin
  library := 10;
  exports := 32;
  WriteLn('Mathe init')
end.
