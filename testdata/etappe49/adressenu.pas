unit AdressenU;
{ Unit zu adressen.pas }
interface

type
  TBasis = object
    constructor Init;
    procedure Laden; virtual;
  private
    procedure Geheim;
  end;

const
  UnitLaden: Pointer = @TBasis.Laden;

function GeheimAdresse: Pointer;

implementation

constructor TBasis.Init;
begin
end;

procedure TBasis.Laden;
begin
  WriteLn('Basis')
end;

procedure TBasis.Geheim;
begin
  WriteLn('geheim')
end;

function GeheimAdresse: Pointer;
begin
  GeheimAdresse := @TBasis.Geheim
end;

end.
