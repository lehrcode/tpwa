program OpenStr;
{ Offene String-Parameter wie im Handbuch (S. 111/112), immer aktiv }
uses StrUnit;
type
  TName = string;
  TKurz = string[5];
  TRec = record
    A: string[3];
    B: LongInt;
    C: TKurz
  end;
  PKurz = ^TKurz;
  TFunk = function(var S: string): LongInt;
  TBasis = object
    N: string[7];
    constructor Init(var S: string);
    procedure Hol(var S: string); virtual;
  end;
  TKind = object(TBasis)
    procedure Hol(var S: OpenString); virtual;
  end;
  PBasis = ^TBasis;
var
  S1: string[10];
  S2: string[20];
  S3: string;
  K: TKurz;
  R: TRec;
  F: array[1..3] of string[4];
  P: PKurz;
  V: TSetzer;
  W: TFunk;
  B: TBasis;
  Ki: TKind;
  PB: PBasis;
  I: LongInt;

procedure AssignStr(var S: OpenString);
begin
  S := '0123456789ABCDEF'
end;

procedure Zeige(var S: string);
begin
  WriteLn('<', S, '> ', Length(S), ' ', Low(S), '..', High(S), ' ', SizeOf(S))
end;

{ Weitergabe behält die Länge, auch über den Typnamen }
procedure Weiter(var S: string; Tiefe: LongInt);

  procedure Innen;
  begin
    S := S + 'innen';
    Zeige(S)
  end;

begin
  if Tiefe > 0 then
    Weiter(S, Tiefe - 1)
  else
  begin
    AssignStr(S);
    Zeige(S);
    S := 'x';
    Innen;
    Innen
  end
end;

procedure Name(var N: TName);
begin
  N := 'Donaudampfschiff'
end;

procedure UeberName(var S: string);
begin
  Name(S);
  Zeige(S)
end;

{ alle Routinen, die kürzen }
procedure Rtl(var S: string);
begin
  S := 'abc';
  Insert('12345678', S, 2);
  WriteLn(S);
  Str(1234567890, S);
  WriteLn(S);
  Str(3.14159: 12: 8, S);
  WriteLn(S, '|');
  S := Copy('Hallo Welt', 1, 8) + '!';
  WriteLn(S);
  Delete(S, 1, 1);
  WriteLn(S);
  S := 'Q';
  WriteLn(S);
  ReadLn(S);
  WriteLn(S)
end;

{ Wert- und const-Parameter bleiben normale Strings }
procedure Wert(A: OpenString; const B: OpenString; C: string);
begin
  A := A + '0123456789ABCDEF';
  WriteLn(A, ' ', High(A), ' ', High(B), ' ', High(C), ' ', B, ' ', C)
end;

{ mehrere, gemischt mit anderen Parametern }
function Tausche(var A, B: string; N: LongInt; var C: string): LongInt;
var
  T: string;
begin
  T := A; A := B; B := T;
  C := A + B;
  Tausche := N + High(A) + High(B) + High(C)
end;

function Laenge(var S: string): LongInt;
begin
  S := S + '+++++++++';
  Laenge := High(S) * 1000 + Length(S)
end;

{ Überlagerung: eigener Typ }
procedure Ueberlagert(var S: string);
var
  L: Byte absolute S;
  T: string[2] absolute S;
begin
  S := '123456789';
  WriteLn(L, ' ', High(S), ' ', High(T));
  T := 'abcd';
  WriteLn(S)
end;

procedure Schleife(var S: string);
var
  I: Byte;
  C: Char;
begin
  S := '';
  for I := 1 to High(S) do
    S := S + Chr(Ord('a') + I);
  for C in S do
    Write(C, '.');
  WriteLn
end;

constructor TBasis.Init(var S: string);
begin
  S := 'Konstruktor';
  N := S
end;

procedure TBasis.Hol(var S: string);
begin
  S := 'Basis:' + N
end;

procedure TKind.Hol(var S: OpenString);
begin
  inherited Hol(S);
  S := 'K' + S
end;

procedure Verdeckt;
type
  OpenString = string[2];
var
  X: OpenString;
begin
  X := 'abc';
  WriteLn(X, ' ', High(X))
end;

begin
  AssignStr(S1); AssignStr(S2); AssignStr(S3);
  WriteLn(S1, ' ', S2, ' ', S3);
  Zeige(S1); Zeige(S2); Zeige(S3);
  Fuelle(S1, '*'); Zeige(S1);
  Fuelle(K, '#'); Zeige(K);
  Fuelle(S3, '-'); WriteLn(Length(S3));

  Weiter(S1, 3);
  Weiter(K, 0);
  UeberName(S1);
  Name(K); Zeige(K);

  R.B := 12345;
  AssignStr(R.A); AssignStr(R.C);
  WriteLn(R.A, ' ', R.B, ' ', R.C);
  with R do
    Setze(A, 'with');
  WriteLn(R.A);
  for I := 1 to 3 do
    Setze(F[I], 'Feld' + Chr(Ord('0') + I));
  WriteLn(F[1], ' ', F[2], ' ', F[3]);
  New(P);
  AssignStr(P^);
  Zeige(P^);

  Rtl(S1);
  Rtl(K);
  Wert(S1, K, 'C');
  S1 := 'eins'; S2 := 'zweiundzwanzig';
  WriteLn(Tausche(S1, S2, 1000, K));
  WriteLn(S1, ' ', S2, ' ', K);

  V := Setze;
  V(S1, 'über eine Prozedurvariable');
  WriteLn(S1);
  W := Laenge;
  WriteLn(W(K), ' ', K);
  Ueberlagert(S1);
  Schleife(S1);
  Schleife(P^);

  B.Init(S1);
  WriteLn(S1, ' ', B.N);
  Ki.Init(S2);
  Ki.Hol(S2); Zeige(S2);
  Ki.Hol(S1); Zeige(S1);
  New(PB, Init(K));
  PB^.Hol(K); Zeige(K);
  Verdeckt
end.
