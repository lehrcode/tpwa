program OpenStrDll;
{ var S: string an einer DLL: nur die Adresse, auch über eine
  Prozedurvariable ohne stdcall (dort lässt eine Hüllfunktion High weg) }
type
  TLen = function(var S: string): LongInt;
  TLenStd = function(var S: string): LongInt; stdcall;

function StrLenA(var S: string): LongInt; external 'kernel32.dll' name 'lstrlenA';
function StrLenStd(var S: string): LongInt; stdcall; external 'kernel32.dll' name 'lstrlenA';

function Eigen(var S: string): LongInt;
begin
  Eigen := High(S)
end;

{ eigene Routine mit stdcall: keine offene Länge }
function Std(var S: string): LongInt; stdcall;
begin
  Std := High(S)
end;

var
  V: TLen;
  W: TLenStd;
  S: string;
  K: string[9];
begin
  FillChar(S, SizeOf(S), 0);
  FillChar(K, SizeOf(K), 0);
  S := 'abc'; K := 'abcdef';
  WriteLn(StrLenA(S), ' ', StrLenStd(S));
  V := StrLenA;
  WriteLn(V(S), ' ', V(K));
  V := Eigen;
  WriteLn(V(S), ' ', V(K));
  W := StrLenStd;
  WriteLn(W(S));
  W := Std;
  WriteLn(W(S))
end.
