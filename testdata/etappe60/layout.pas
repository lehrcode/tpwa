program Layout;
{ Etappe 60: Versaetze und SizeOf mit packed record und $A1 ... $A8.
  Ein Feld liegt an min(eigene Ausrichtung, n), der Record an
  min(groesstes Feld, n), wie bei MSVC und Delphi. Pointer hat unter
  win64 und linux64 8 Byte (layout.win64.out). }
type
  TPacked = packed record
    B: Byte; W: Word; L: LongInt; I: Int64; D: Double; P: Pointer
  end;
{$A1}
  T1 = record
    B: Byte; W: Word; L: LongInt; I: Int64; D: Double; P: Pointer
  end;
{$A2}
  T2 = record
    B: Byte; W: Word; L: LongInt; I: Int64; D: Double; P: Pointer
  end;
{$A4}
  T4 = record
    B: Byte; W: Word; L: LongInt; I: Int64; D: Double; P: Pointer
  end;
{$ALIGN 8}
  T8 = record
    B: Byte; W: Word; L: LongInt; I: Int64; D: Double; P: Pointer
  end;
{$A-}
  TMinus = record
    B: Byte; L: LongInt
  end;
{$A+}
  TPlus = record
    B: Byte; L: LongInt
  end;
  { verschachtelt: das innere Record behaelt seine Ausrichtung (8), das
    aeussere setzt es an min(8, 2) }
{$A2}
  TAussen = record
    B: Byte;
    Innen: T8;
    C: Byte
  end;
{$A8}
  TMitPacked = record
    B: Byte;
    Innen: TPacked;
    W: Word
  end;
  TFeld = array[0..2] of TPacked;
  TVariante = packed record
    Tag: Byte;
    case Byte of
      0: (B: Byte);
      1: (L: LongInt; W: Word);
      2: (D: Double)
  end;
  TStr = packed record
    B: Byte;
    S: string[5];
    M: set of Char;
    C: Comp;
    E: Extended;
    X: Single
  end;
  { Objekte: das VMT-Feld folgt der Ausrichtung wie ein Zeiger }
  TObjP = packed object
    B: Byte;
    constructor Init;
    procedure Zeige; virtual;
  end;
{$A2}
  TObj2 = object
    B: Byte;
    constructor Init;
    procedure Zeige; virtual;
  end;
{$A8}
  TObj8 = object
    B: Byte;
    constructor Init;
    procedure Zeige; virtual;
  end;
  TObjKind = object(TObjP)
    W: Word;
  end;

var
  R1: T1; R2: T2; R4: T4; R8: T8; RP: TPacked;
  A: TAussen; M: TMitPacked; V: TVariante; S: TStr;
  OP: TObjP; O2: TObj2; O8: TObj8; OK: TObjKind;

constructor TObjP.Init; begin end;
procedure TObjP.Zeige; begin end;
constructor TObj2.Init; begin end;
procedure TObj2.Zeige; begin end;
constructor TObj8.Init; begin end;
procedure TObj8.Zeige; begin end;

function O(Feld, Basis: Pointer): LongInt;
begin
  O := LongInt(Cardinal(Feld) - Cardinal(Basis))
end;

begin
  WriteLn('packed: ', SizeOf(TPacked), ' ', O(@RP.W, @RP), ' ', O(@RP.L, @RP), ' ', O(@RP.I, @RP), ' ',
    O(@RP.D, @RP), ' ', O(@RP.P, @RP));
  WriteLn('A1: ', SizeOf(T1), ' ', O(@R1.W, @R1), ' ', O(@R1.L, @R1), ' ', O(@R1.I, @R1), ' ',
    O(@R1.D, @R1), ' ', O(@R1.P, @R1));
  WriteLn('A2: ', SizeOf(T2), ' ', O(@R2.W, @R2), ' ', O(@R2.L, @R2), ' ', O(@R2.I, @R2), ' ',
    O(@R2.D, @R2), ' ', O(@R2.P, @R2));
  WriteLn('A4: ', SizeOf(T4), ' ', O(@R4.W, @R4), ' ', O(@R4.L, @R4), ' ', O(@R4.I, @R4), ' ',
    O(@R4.D, @R4), ' ', O(@R4.P, @R4));
  WriteLn('A8: ', SizeOf(T8), ' ', O(@R8.W, @R8), ' ', O(@R8.L, @R8), ' ', O(@R8.I, @R8), ' ',
    O(@R8.D, @R8), ' ', O(@R8.P, @R8));
  WriteLn('A- und A+: ', SizeOf(TMinus), ' ', SizeOf(TPlus));
  WriteLn('verschachtelt: ', SizeOf(TAussen), ' ', O(@A.Innen, @A), ' ', O(@A.C, @A));
  WriteLn('mit packed: ', SizeOf(TMitPacked), ' ', O(@M.Innen, @M), ' ', O(@M.W, @M));
  WriteLn('Array: ', SizeOf(TFeld));
  WriteLn('Variante: ', SizeOf(TVariante), ' ', O(@V.B, @V), ' ', O(@V.L, @V), ' ', O(@V.W, @V), ' ', O(@V.D, @V));
  WriteLn('Strings: ', SizeOf(TStr), ' ', O(@S.S, @S), ' ', O(@S.M, @S), ' ', O(@S.C, @S), ' ', O(@S.E, @S), ' ',
    O(@S.X, @S));
  WriteLn('Objekte: ', SizeOf(TObjP), ' ', SizeOf(TObj2), ' ', SizeOf(TObj8), ' ', SizeOf(TObjKind), ' ',
    O(@OK.W, @OK));
  {$A1}
  {$IFOPT A+} WriteLn('A1: A+'); {$ELSE} WriteLn('A1: A-'); {$ENDIF}
  {$A4}
  {$IFOPT A+} WriteLn('A4: A+'); {$ELSE} WriteLn('A4: A-'); {$ENDIF}
  OP.Init;
  O2.Init;
  O8.Init;
  OK.Init;
  OP.Zeige;
  OK.Zeige;
  WriteLn('virtuell: ok')
end.
