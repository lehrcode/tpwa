program Ausrichtung;
{ Etappe 60: Layout von Records und Objekten mit packed und $A n }
type
  TP = packed record
    B: Byte; W: Word; L: LongInt; I: Int64; S: set of Char
  end;
{$A1}
  T1 = record B: Byte; W: Word; L: LongInt; I: Int64 end;
{$A2}
  T2 = record B: Byte; W: Word; L: LongInt; I: Int64 end;
  TInnen = record
    B: Byte;
    case Byte of
      0: (L: LongInt);
      1: (D: Double; C: Byte)
  end;
{$A4}
  T4 = record B: Byte; W: Word; L: LongInt; I: Int64; Innen: TInnen end;
{$A+}
  T8 = record B: Byte; W: Word; L: LongInt; I: Int64; P: TP end;
  TO1 = packed object
    B: Byte;
    procedure M; virtual;
  end;
{$A2}
  TO2 = object(TO1)
    W: LongInt;
    procedure M; virtual;
  end;
{$A8}
  TO8 = object(TO2)
    D: Double;
  end;
var
  V1: T1; V2: T2; V4: T4; V8: T8; VP: TP;
procedure TO1.M; begin end;
procedure TO2.M; begin end;
begin
end.
