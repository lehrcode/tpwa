unit AbsUnit;

interface

type
  TUnitPaar = record
    Lo, Hi: Word;
  end;

var
  UnitWert: LongInt;
  UnitPaar: TUnitPaar absolute UnitWert;

implementation

end.
