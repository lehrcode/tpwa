program AbsoluteTest;
{ absolute auf Variablen (Etappe 46): alle Arten von Zielen }
uses
  Dos, absunit;

type
  TPaar = record
    Lo, Hi: Word;
  end;
  TWorte = array[0..3] of Word;
  PByteFeld = ^TByteFeld;
  TByteFeld = array[0..1000] of Byte;
  TZaehler = object
    N: LongInt;
    M: LongInt;
    constructor Init(AN: LongInt);
    procedure Zeige; virtual;
  end;

const
  Tafel: array[0..3] of Byte = (1, 2, 3, 4);
  TafelLang: LongInt = $01020304;

var
  Text: string[20];
  Laenge: Byte absolute Text;
  Bytes: array[0..20] of Byte absolute Text;
  L: LongInt;
  LP: TPaar absolute L;
  LB: array[0..3] of Byte absolute LP;     { Kette }
  D: Double;
  DW: TWorte absolute D;
  Init: LongInt = $11223344;
  InitB: Byte absolute Init;
  TafelL: LongInt absolute Tafel;
  TafelB: Byte absolute TafelLang;
  F: System.Text;
  FR: TextRec absolute F;
  AusRec: TextRec absolute Output;
  UnitB: Byte absolute UnitWert;
  UnitC: Byte absolute absunit.UnitWert;
  Absolute: LongInt;
  Z: TZaehler;

constructor TZaehler.Init(AN: LongInt);
var
  Felder: array[0..1] of LongInt absolute Self;
begin
  N := AN;
  Felder[1] := 2 * AN;
end;

procedure TZaehler.Zeige;
var
  Erstes: LongInt absolute Self;
begin
  WriteLn('Self: ', N, ' ', M, ' ', Erstes)
end;

procedure Null(var X; Groesse: LongInt);
var
  B: array[0..1000] of Byte absolute X;
  I: LongInt;
begin
  for I := 0 to Groesse - 1 do
    B[I] := 0
end;

function Pruefsumme(const X; Groesse: LongInt): LongInt;
var
  B: TByteFeld absolute X;
  I, S: LongInt;
begin
  S := 0;
  for I := 0 to Groesse - 1 do
    S := S + B[I];
  Pruefsumme := S
end;

function Tauschen(W: Word): Word;
var
  E: array[0..1] of Byte absolute W;
  A: array[0..1] of Byte absolute Result;
begin
  A[0] := E[1];
  A[1] := E[0]
end;

function Doppelt(S: string): string;
var
  N: Byte absolute S;
  R: Byte absolute Result;
begin
  Result := S + S;
  R := N + 1
end;

procedure VarParam(var V: LongInt; const C: string);
var
  B: Byte absolute V;
  N: Byte absolute C;
begin
  B := N
end;

procedure Aussen;
var
  X: LongInt;
  B: Byte absolute X;

  procedure Innen;
  var
    P: TPaar absolute X;
    X: Word absolute X;                    { das äußere X }
  begin
    P.Hi := 1;
    X := 2;
    B := B + 1
  end;

begin
  X := 0;
  Innen;
  WriteLn('verschachtelt: ', X)
end;

procedure Lokal(A: LongInt);
var
  R: Single;
  RL: LongInt absolute R;
  G: Word absolute L;
  Q: QWord;
  QL: array[0..1] of LongWord absolute Q;
  S: set of 0..31;
  SL: LongInt absolute S;
  K: LongInt absolute TafelLang;
begin
  R := 1;
  WriteLn('Single 1: ', RL);
  RL := $40490FDB;
  WriteLn(R: 0: 4);
  G := 7;
  WriteLn('global: ', L);
  Q := 0;
  QL[1] := 1;
  WriteLn('QWord: ', Q);
  S := [0, 3];
  WriteLn('Menge: ', SL, ' ', K)
end;

begin
  Text := 'Hallo';
  WriteLn(Laenge, ' ', Bytes[1]);
  Laenge := 2;
  WriteLn(Text);

  L := $12345678;
  WriteLn(LP.Lo, ' ', LP.Hi, ' ', LB[0], ' ', LB[3]);
  LP.Hi := 1;
  LB[0] := 0;
  WriteLn(L);
  Inc(LB[1]);
  Dec(LP.Lo, 2);
  WriteLn(L, ' ', SizeOf(LB), ' ', SizeOf(Laenge));

  D := 1;
  WriteLn(DW[3], ' ', DW[0]);
  DW[3] := $4000;
  WriteLn(D: 0: 1);

  WriteLn(InitB, ' ', TafelL, ' ', TafelB);
  InitB := 0;
  WriteLn(Init);

  Assign(F, 'x.txt');
  WriteLn(FR.Mode = fmClosed);
  Rewrite(F);
  WriteLn(FR.Mode = fmOutput, ' ', AusRec.Mode = fmOutput);
  Close(F);
  Erase(F);

  UnitWert := 300;
  WriteLn(UnitB, ' ', UnitC, ' ', UnitPaar.Lo);
  UnitPaar.Hi := 1;
  WriteLn(UnitWert);

  Null(D, SizeOf(D));
  WriteLn(D: 0: 1, ' ', Pruefsumme(Tafel, 4));
  WriteLn(Tauschen($1234) = $3412, ' ', Doppelt('abc'));
  VarParam(L, 'zwölf');
  WriteLn(LB[0]);
  Aussen;
  Lokal(5);

  Absolute := 3;
  WriteLn(Absolute);
  Z.Init(4);
  Z.Zeige
end.
