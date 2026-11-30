unit Geom;
{ Etappe 22: Objekttyp mit private- und public-Abschnitten (mehrfach,
  Felder nach public), benutzt von unit_ok.pas und den Fehlertests. }
interface

type
  TBasis = object
  private
    Geheim: Integer;
    procedure Intern;
  public
    Wert: Integer;
    constructor Init(W: Integer);
    procedure Zeige; virtual;
  private
    Noch: Integer;
  public
    function Doppelt: Integer;
  end;

procedure Teste(var B: TBasis);

implementation

constructor TBasis.Init(W: Integer);
begin
  Wert := W;
  Geheim := W * 10;
  Noch := 1
end;

procedure TBasis.Intern;
begin
  Inc(Noch)
end;

procedure TBasis.Zeige;
begin
  Intern;
  WriteLn('Basis ', Wert, ' ', Geheim, ' ', Noch)
end;

function TBasis.Doppelt: Integer;
begin
  Doppelt := 2 * Wert
end;

procedure Teste(var B: TBasis);
begin
  B.Geheim := 99; { innerhalb der Unit erlaubt }
  B.Intern;
  B.Zeige
end;

end.
