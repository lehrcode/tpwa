program TypAt;
{$T+}
{ Typisierter @-Operator: @X ist ^T mit dem Typ der Variable X }
uses AtUnit;
type
  PInt = ^Integer;
  TRec = record
    A: Integer;
    C: Char;
    W: array[0..7] of WideChar;
  end;
  PRec = ^TRec;
  TVek = array[1..4] of Integer;
  PVek = ^TVek;
  TText = string[10];
  PText = ^TText;
  PStr = ^string;
  PSmall = ^SmallInt;
  PBasis = ^TBasis;
  TBasis = object
    X: Integer;
    procedure Zeig;
  end;
  PKind = ^TKind;
  TKind = object(TBasis)
    Y: Integer;
  end;
  TProc = procedure;
  PPInt = ^PInt;

var
  I: Integer;
  R: TRec;
  V: TVek;
  T: TText;
  S: string;
  K: TKind;
  P: Pointer;
  Q: PInt;
  Buf: packed array[0..15] of Char;
  Pr: TProc;

procedure TBasis.Zeig;
begin
  WriteLn('X = ', X);
end;

procedure Hallo;
begin
  WriteLn('Hallo');
end;

procedure Setze(P: PInt; N: Integer);
begin
  P^ := N;
end;

procedure Laenge(P: PChar);
var N: Integer;
begin
  N := 0;
  while P[N] <> #0 do Inc(N);
  WriteLn('Laenge ', N);
end;

{ Parameter, lokale Variablen, Result, untypisierte Parameter, offene Arrays }
function Lokal(A: Integer; var B: Integer; var U; var O: array of Integer): Integer;
var L: Integer; PU: PVek; PO: PInt;
begin
  L := 1;
  Setze(@L, L + A);
  Setze(@B, L);
  Setze(@Result, L * 2);
  PU := @U;              { untypisiert: Pointer }
  PU^[2] := 77;
  PO := @O;              { offenes Array: Pointer }
  PO^ := 88;
  Setze(@O[3], 99);
end;

begin
  Setze(@I, 5);
  WriteLn(I);
  Setze(@R.A, 6);
  Setze(@V[3], 7);
  WriteLn(R.A, ' ', V[3]);
  WriteLn(Lokal(10, I, V, V), ' ', I, ' ', V[1], ' ', V[2], ' ', V[4]);

  Q := @I;
  WriteLn(Q = @I, ' ', @I = Q, ' ', @I <> @V[1], ' ', @I = nil);
  P := @I;                        { Pointer nimmt jeden Zeiger }
  WriteLn(P = @I, ' ', @R = P, ' ', PInt(@I)^);
  Setze(PPInt(@Q)^, 8);
  Setze(PInt(@T), 0);             { Umwandlung bleibt moeglich }
  WriteLn(I, ' ', Length(PText(@T)^));

  S := 'lang'; T := 'kurz';
  WriteLn(PStr(@S)^, ' ', PText(@T)^);

  Buf := 'abc'#0#0#0#0#0#0#0#0#0#0#0#0#0;
  Laenge(@Buf[1]);                { ^Char ist ein PChar }
  Laenge(@Buf[0] + 2);
  WriteLn(@Buf[1] - @Buf[0]);

  K.X := 12;
  SetzeBasis(Pointer(@K));
  ZeigBasis(@Klein);
  PBasis(@K)^.Zeig;

  P := @Hallo;                    { Routinen: immer Pointer }
  Pr := Hallo;
  WriteLn(@Pr = P, ' ', @Pr = @Hallo);
  Pr := TProc(P);
  Pr;
  P := Addr(I);                   { Addr: immer Pointer }
  Q := Addr(R);
  WriteLn(Q^);
  {$IFOPT T+} WriteLn('T+'); {$ENDIF}
end.
