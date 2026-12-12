{$M 65536,0,100000}
program HeapErr;
{ Etappe 49: HeapError mit den Ergebnissen 1, 2, 7 und -1, Aufruf mit
  Size = 0, New mit Konstruktor, StrNew und WStrNew }
uses HeapU, Strings, WideStrUtils;

type
  PGross = ^TGross;
  TGross = object
    A: array[1..60000] of Byte;
    constructor Init(N: Integer);
    procedure V; virtual;
  end;
  PFeld = ^TFeld;
  TFeld = array[1..90000] of Byte;

var
  Oben, Voll: Integer;
  Letzte: Cardinal;
  Versuche: Integer;
  Block, P, Q: Pointer;
  F: PFeld;
  G, H: PGross;
  Frei: Cardinal;
  Lang: array[0..50000] of Char;
  Weit: array[0..30000] of WideChar;

constructor TGross.Init(N: Integer);
begin
  WriteLn('Rumpf ', N)
end;

procedure TGross.V;
begin
end;

function Arg(N: Integer): Integer;
begin
  WriteLn('Argument ', N);
  Arg := N
end;

function Eins(Size: Cardinal): Integer;
begin
  Eins := 1;
  if Size = 0 then
    Inc(Oben)
  else
  begin
    Inc(Voll);
    Letzte := Size
  end
end;

{ gibt beim zweiten Aufruf Speicher frei, vorher nur: noch einmal }
function Nochmal(Size: Cardinal): Integer;
begin
  Nochmal := -1;
  if Size = 0 then
    Exit;
  Inc(Versuche);
  if Versuche = 2 then
  begin
    FreeMem(Block, 80000);
    Block := nil;
    Nochmal := 7
  end
end;

{ holt selbst Speicher }
function MitGetMem(Size: Cardinal): Integer;
var
  X: Pointer;
begin
  MitGetMem := 1;
  if Size > 50 then
  begin
    GetMem(X, 40);
    WriteLn('in der Funktion: ', X <> nil);
    FreeMem(X, 40)
  end
end;

begin
  Frei := MemAvail;
  WriteLn(HeapError = nil);
  HeapError := @Eins;
  { 1: nil }
  P := @Oben;
  GetMem(P, 2000000);
  WriteLn(P = nil, ' ', Oben, ' ', Voll, ' ', Letzte);
  New(F);
  WriteLn(F <> nil, ' ', Oben, ' ', Voll);
  { mit Konstruktor: Argument ausgewertet, Rumpf nicht }
  New(G, Init(Arg(5)));
  WriteLn(G = nil, ' ', Voll, ' ', Letzte = SizeOf(TGross));
  H := New(PGross, Init(Arg(6)));
  WriteLn(H = nil, ' ', Voll);
  FillChar(Lang, 50000, 'x');
  Lang[50000] := #0;
  WriteLn(StrNew(Lang) = nil, ' ', Letzte);
  for Versuche := 0 to 29999 do
    Weit[Versuche] := 'y';
  Weit[30000] := #0;
  WriteLn(WStrNew(Weit) = nil, ' ', Letzte);
  Dispose(F);
  { aus der Freiliste bzw. oben angefuegt }
  Oben := 0;
  GetMem(P, 100); GetMem(Q, 100);
  WriteLn(Oben);
  FreeMem(P, 100);
  GetMem(P, 100);
  WriteLn(Oben);
  FreeMem(P, 100); FreeMem(Q, 100);
  New(G, Init(Arg(7)));
  Dispose(G);
  { 2 und andere: noch einmal }
  GetMem(Block, 80000);
  HeapError := @Nochmal;
  Versuche := 0;
  GetMem(P, 50000);
  WriteLn(P <> nil, ' ', Versuche, ' ', Block = nil);
  FreeMem(P, 50000);
  HeapError := @MitGetMem;
  GetMem(P, 1000000);
  WriteLn(P = nil);
  { Funktion aus einer Unit }
  ReserveAnlegen(60000);
  HeapError := @ReserveFunc;
  GetMem(P, 70000);
  WriteLn(P <> nil, ' ', Aufrufe);
  GetMem(Q, 70000);
  WriteLn(Q = nil, ' ', Aufrufe);
  FreeMem(P, 70000);
  HeapError := nil;
  WriteLn(MemAvail = Frei, ' ', MaxAvail = Frei)
end.
