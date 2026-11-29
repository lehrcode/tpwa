{ Initialisierte Variablen: global wie Delphi, lokal als eigene Erweiterung }
program InitVar;

uses Initeinheit;

type
  TPunkt = record
    X, Y: Integer
  end;
  TFarbe = (Rot, Gruen, Blau);
  TProc = procedure;

procedure Hallo;
begin
  WriteLn('Hallo')
end;

var
  Zaehler: Integer = 5;
  Name: string[20] = 'Anna';
  Punkt: TPunkt = (X: 1; Y: 2);
  Prim: array[1..4] of Byte = (2, 3, 5, 7);
  Farben: set of TFarbe = [Rot, Blau];
  Gruss: PChar = 'Servus';
  Aktion: TProc = Hallo;
  Leer: Pointer = nil;
  R: Real = 2.5;
  Puffer: array[0..5] of Char = 'Hallo'#0;

procedure Lokal(N: Integer);
var
  I: Integer = 10;
  T: string = 'lokal';
  P: TPunkt = (X: 7; Y: 8);
  B: array[0..3] of Char = 'abc'#0;
  G: PChar = 'fest';
begin
  Inc(I, N);
  T := T + '!';
  P.X := P.X + N;
  B[0] := 'X';
  WriteLn(I, ' ', T, ' ', P.X, ' ', B, ' ', G)
end;

function Tief(N: Integer): Integer;
var
  K: Integer = 100;
begin
  K := K + N;
  if N > 0 then
    K := K + Tief(N - 1);
  Tief := K
end;

procedure Aussen;
var
  A: Integer = 3;

  procedure Innen;
  var
    B: Integer = 4;
  begin
    A := A + B;
    B := 0
  end;

begin
  Innen;
  Innen;
  WriteLn('Aussen ', A)
end;

procedure Frage;
var
  Antwort: string = 'nichts';
  Z: Integer = 1;
begin
  Write('Name? ');
  ReadLn(Antwort);
  WriteLn(Antwort, ' ', Z)
end;

begin
  WriteLn(Zaehler, ' ', Name, ' ', Punkt.X, Punkt.Y, ' ', Prim[3], ' ', Blau in Farben, ' ', Gruss);
  Aktion;
  WriteLn(Leer = nil, ' ', R:0:1, ' ', Puffer);
  Inc(Zaehler);
  Name := Name + 'bel';
  Punkt.Y := 20;
  WriteLn(Zaehler, ' ', Name, ' ', Punkt.Y);
  WriteLn('Einheit: ', Startwert, ' ', Gesehen);
  Lokal(1);
  Lokal(2);
  WriteLn(Tief(2));
  Aussen;
  Frage;
  Frage
end.
