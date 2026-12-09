{ Etappe 35: zeigergrosse Typen der Unit Windows, MSWINDOWS und QWord an
  der Grenze zu kernel32 }
program QWordWin;
uses Windows;

function QueryPerformanceFrequency(var Freq: QWord): BOOL; stdcall;
  external 'kernel32.dll' name 'QueryPerformanceFrequency';
function QueryPerformanceCounter(var Count: QWord): BOOL; stdcall;
  external 'kernel32.dll' name 'QueryPerformanceCounter';
function MulDiv(Number, Numerator, Denominator: LongInt): LongInt; stdcall;
  external 'kernel32.dll' name 'MulDiv';

var
  F, A, B: QWord;
  P: LONG_PTR;
  H: HWND;
begin
{$IFDEF MSWINDOWS}
  WriteLn('MSWINDOWS');
{$ENDIF}
  WriteLn(SizeOf(LONG_PTR), ' ', SizeOf(INT_PTR), ' ', SizeOf(UINT_PTR), ' ', SizeOf(ULONG_PTR), ' ', SizeOf(SIZE_T));
  WriteLn(SizeOf(WPARAM), ' ', SizeOf(LPARAM), ' ', SizeOf(LRESULT), ' ', SizeOf(HWND), ' ', SizeOf(HInstance));
  WriteLn(High(UINT_PTR), ' ', Low(LONG_PTR));
  F := 0;
  WriteLn(QueryPerformanceFrequency(F), ' ', F > 0);
  QueryPerformanceCounter(A);
  QueryPerformanceCounter(B);
  WriteLn(B >= A, ' ', A > 0);
  H := 0;
  P := GetWindowLongPtrW(H, -16);
  WriteLn(P);
  WriteLn(MulDiv(7, 6, 2));
  WriteLn(HInstance <> 0)
end.
