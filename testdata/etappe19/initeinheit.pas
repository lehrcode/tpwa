unit Initeinheit;

interface

var
  Startwert: Integer = 42;
  Gesehen: Integer;

implementation

var
  Intern: string = 'intern';

begin
  { der Anfangswert steht schon vor dem Initialisierungsteil fest }
  Gesehen := Startwert + Length(Intern)
end.
