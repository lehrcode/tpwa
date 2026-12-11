program Ablauf;
{ Etappe 45: Kontrollfluss um case mit Sprungtabelle }
var
  Aufrufe: Integer;
  I, J: Integer;

function Naechster(X: Integer): Integer;
begin
  Inc(Aufrufe);
  Naechster := X;
end;

procedure Verschachtelt(X, Y: Integer);
begin
  case X of
    0: Write('0');
    1:
      case Y of
        0: Write('A');
        1: Write('B');
        2: Write('C');
        4: Write('D');
      else
        Write('?');
      end;
    2:
      begin
        case Y of
          0..1: Write('a');
          2: Write('b');
          3: Write('c');
          4: Write('d');
        end;
        Write(';');
      end;
    4: Write('4');
  else
    Write('x');
  end;
end;

{ Break und Continue als ganzer Zweig, der Schleifenkopf ist Sprungziel }
procedure Schleifen;
var
  N, S, K: Integer;
begin
  S := 0;
  N := 0;
  while N < 100 do
  begin
    Inc(N);
    case N mod 8 of
      0: Continue;
      1: S := S + 1;
      2: Continue;
      3: S := S + 10;
      5: if N > 60 then Break;
      6: ;
    else
      S := S + 100;
    end;
  end;
  WriteLn('while: ', N, ' ', S);
  S := 0;
  for N := 1 to 30 do
    case N of
      1, 2, 3, 4: Continue;
      5..9: S := S + N;
      10: S := S * 2;
      20: Break;
    else
      Inc(S);
    end;
  WriteLn('for: ', S);
  N := 0;
  S := 0;
  repeat
    Inc(N);
    case N and 7 of
      0: S := S + 7;
      1, 2: Continue;
      3: S := S - 1;
      4:
        while True do
        begin
          Inc(S);
          case S mod 5 of
            0: Break;
            1, 2: Continue;
            3: Inc(S);
            4: ;
          end;
        end;
    end;
  until N >= 40;
  WriteLn('repeat: ', N, ' ', S);
  { der Zweig ist selbst eine Schleife }
  for N := 0 to 5 do
    case N of
      0: ;
      1: while S > 100 do S := S - 7;
      2: repeat Inc(S) until S mod 11 = 0;
      3: for K := 1 to 3 do S := S + K;
      4: while S > 50 do Dec(S);
    end;
  WriteLn('Zweige: ', S);
  { Endlosschleife, nur das case verlaesst sie }
  N := 0;
  while True do
    case N of
      0: N := 3;
      1: N := 4;
      2: N := 1;
      3: N := 2;
      4: Break;
    end;
  WriteLn('Automat: ', N);
end;

function MitExit(X: Integer): Integer;
begin
  MitExit := -1;
  case X of
    0: Exit;
    1: Exit(10);
    2: MitExit := 20;
    3: begin MitExit := 30; Exit; end;
    5: Exit(X * X);
  else
    MitExit := 99;
  end;
  if X = 2 then Write('!');
end;

function NurZweige(X: Integer): String;
begin
  case X of
    0: NurZweige := 'null';
    1: NurZweige := 'eins';
    2: NurZweige := 'zwei';
    3: NurZweige := 'drei';
  else
    NurZweige := 'viele';
  end;
end;

{ goto: Dispatch-Schleife unter WASM }
procedure MitGoto(N: Integer);
label
  Anfang, Ende, Mitte;
var
  K: Int64;
begin
Anfang:
  Write(N, ' ');
  case N of
    0: goto Ende;
    1: begin N := 5; goto Anfang; end;
    2: goto Mitte;
    3: N := 1;
    4: N := 2;
    5: N := 4;
  else
    begin
      Write('? ');
      goto Ende;
    end;
  end;
  goto Anfang;
Mitte:
  K := N;
  case K of
    0: Write('m0 ');
    1: Write('m1 ');
    2: begin Write('m2 '); N := 0; goto Anfang; end;
    3: Write('m3 ');
  end;
Ende:
  WriteLn('Ende');
end;

procedure MitLokalen;
var
  Summe, K, M: Integer;

  procedure Innen(X: Integer);
  begin
    case X of
      0: Summe := Summe + 1;
      1: Inc(Summe, 10);
      2: Inc(Summe, 100);
      3: Inc(K, 1000);
      4: Innen(X - 1);
    end;
  end;

begin
  Summe := 0;
  K := 0;
  for M := -1 to 5 do Innen(M);
  WriteLn('innen: ', Summe, ' ', K);
end;

procedure MitGleitkomma;
var
  X, Y: Double;
  K: Integer;
begin
  X := 1.5;
  Y := 0.25;
  for K := 0 to 9 do
    case K mod 6 of
      0: X := X + Y;
      1: X := X * 2;
      2: Y := Y + X;
      3: X := X - Y / 2;
      4: Y := -Y;
    end;
  WriteLn('real: ', X:0:4, ' ', Y:0:4);
end;

procedure Meldungen(X: Integer);
var
  S: String[20];
begin
  S := '';
  case X of
    0, 10, 12..14: S := 'a';
    1, 3, 5: begin S := 'b'; S := S + S; end;
    2: ;
    4, 6..9: S := 'c';
  end;
  Write('[', S, ']');
end;

begin
  Aufrufe := 0;
  for I := 0 to 9 do
    case Naechster(I) of
      0: Write('a');
      1: Write('b');
      2, 3: Write('c');
      5: Write('d');
      7: Write('e');
    else
      Write('.');
    end;
  WriteLn(' ', Aufrufe);
  for I := 0 to 5 do
    for J := 0 to 5 do
      Verschachtelt(I, J);
  WriteLn;
  Schleifen;
  for I := -1 to 6 do Write(MitExit(I), ' ');
  WriteLn;
  for I := -1 to 4 do Write(NurZweige(I), ' ');
  WriteLn;
  MitGoto(3);
  MitGoto(7);
  MitLokalen;
  MitGleitkomma;
  for I := -1 to 15 do Meldungen(I);
  WriteLn;
end.
