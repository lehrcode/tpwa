program ImportVar;
{ var S: string ist bei external nur eine Adresse. Über eine Prozedurvariable
  ohne stdcall kommt High dazu, eine Hüllfunktion lässt es weg }
type
  TDruck = procedure(var S: string);

procedure Druck(var S: string); external 'test' name 'printstr';

procedure Eigen(var S: string);
begin
  WriteLn('eigen ', S, ' ', High(S))
end;

var
  V: TDruck;
  S: string;
  K: string[4];
begin
  S := 'direkt'; Druck(S);
  V := Druck; S := 'variabel'; V(S);
  K := 'kurz'; V(K);
  V := Eigen; V(K)
end.
