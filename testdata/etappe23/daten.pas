program Daten;
{ Etappe 23: Records, Arrays, Strings, with, typisierte Konstanten,
  Funktionen mit String-Ergebnis, Prozedurvariablen und eine
  Exit-Prozedur (beides über die Funktionstabelle). }
type
  TPunkt = record
    X, Y: Integer;
    Name: string[10];
  end;
  TOp = function(A, B: Integer): Integer;

const
  Primzahlen: array[1..5] of Byte = (2, 3, 5, 7, 11);

var
  P, Q: TPunkt;
  Feld: array[0..9] of Integer;
  S, T: string;
  I: Integer;
  Op: TOp;
  AltExit: Pointer;

procedure Zahl(N: LongInt);
begin
  if N < 0 then
  begin
    Write('-');
    N := -N
  end;
  if N >= 10 then
    Zahl(N div 10);
  Write(Chr(Ord('0') + N mod 10))
end;

function Plus(A, B: Integer): Integer;
begin
  Plus := A + B
end;

function Mal(A, B: Integer): Integer;
begin
  Mal := A * B
end;

function Gruss(const Name: string): string;
begin
  Gruss := 'Hallo, ' + Name + '!'
end;

procedure Verschiebe(var R: TPunkt; DX: Integer);
begin
  R.X := R.X + DX
end;

procedure Ende;
begin
  ExitProc := AltExit;
  WriteLn('Exit-Prozedur')
end;

begin
  AltExit := ExitProc;
  ExitProc := @Ende;
  P.X := 3;
  P.Y := 4;
  P.Name := 'Punkt';
  Q := P;
  Verschiebe(Q, 10);
  with Q do
  begin
    Write(Name, ' ');
    Zahl(X);
    Write(',');
    Zahl(Y);
    WriteLn
  end;
  for I := 0 to 9 do
    Feld[I] := I * I;
  Zahl(Feld[3] + Feld[9]);
  WriteLn;
  for I := 1 to 5 do
  begin
    Zahl(Primzahlen[I]);
    Write(' ')
  end;
  WriteLn;
  S := Gruss('Welt');
  WriteLn(S);
  T := Copy(S, 8, 4);
  WriteLn(T, ' ', Length(S) = 12, ' ', S > T, ' ', Pos('Welt', S) = 8);
  Op := Plus;
  Zahl(Op(6, 7));
  Write(' ');
  Op := Mal;
  Zahl(Op(6, 7));
  WriteLn
end.
