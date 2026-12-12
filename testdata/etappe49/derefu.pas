unit DerefU;
{ Unit zu deref.pas: Zeiger auf Record und Objekt mit privaten Teilen }
interface

type
  PPunkt = ^TPunkt;
  TPunkt = record
    X, Y: Integer
  end;
  PKonto = ^TKonto;
  TKonto = object
    Stand: Integer;
    constructor Init(AStand: Integer);
    procedure Zahle(N: Integer);
  private
    Geheim: Integer;
    procedure Intern;
  end;

var
  Ursprung: PPunkt;

implementation

constructor TKonto.Init(AStand: Integer);
begin
  Stand := AStand;
  Geheim := 1
end;

procedure TKonto.Zahle(N: Integer);
begin
  Inc(Stand, N);
  Intern
end;

procedure TKonto.Intern;
var
  P: PKonto;
begin
  P := @Self;
  Inc(P.Geheim)        { eigene Unit: privat sichtbar }
end;

begin
  New(Ursprung);
  Ursprung.X := 10;
  Ursprung.Y := 20
end.
